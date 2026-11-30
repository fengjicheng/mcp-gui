package handle

import (
	"log/slog"
	"strings"
	"time"
)

func (m *sessionManager) recordSessionEvent(notification pipeWorkerNotification) {
	sessionID := canonicalSessionIDInput(notification.SessionID)
	if sessionID == "" || notification.WorkerEpoch == "" || notification.WorkerSeq == 0 {
		return
	}
	now := time.Now()
	occurredAt, err := time.Parse(time.RFC3339Nano, notification.Timestamp)
	if err != nil {
		occurredAt = now
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	state := m.ensureSessionRuntimeStateLocked(sessionID, now)
	if state == nil || state.Retired || state.DeleteAfterFinal {
		return
	}
	if state.EventWorkerEpoch != notification.WorkerEpoch {
		if state.EventWorkerEpoch != "" {
			state.EventGapCount++
			state.EventReconcileRequired = true
			state.ReadinessProbeRequired = true
			state.BusyKnown = false
		}
		state.EventWorkerEpoch = notification.WorkerEpoch
		state.LastEventSequence = 0
	}
	if notification.WorkerSeq <= state.LastEventSequence {
		return
	}
	if state.LastEventSequence != 0 && notification.WorkerSeq != state.LastEventSequence+1 {
		state.EventGapCount++
		state.EventReconcileRequired = true
		state.ReadinessProbeRequired = true
		state.BusyKnown = false
		slog.Warn("session event sequence gap", "session_id", sessionID, "previous", state.LastEventSequence, "received", notification.WorkerSeq)
	}
	state.LastEventSequence = notification.WorkerSeq
	state.LastEvent = strings.TrimSpace(notification.Event)
	state.LastEventAt = occurredAt
	state.LastSeenAt = now
	state.UpdatedAt = now

	switch notification.Event {
	case "session.request_started":
		state.Busy = true
		state.BusyKnown = true
	case "session.request_ended":
		state.Busy = false
		state.BusyKnown = true
	case "session.progress":
		state.LastProgressPercentage = eventMapInt64(notification.Payload, "percentage")
		state.LastProgressText = eventMapString(notification.Payload, "text")
	case "session.error":
		state.LastWorkerError = firstNonEmpty(eventMapString(notification.Payload, "desc1"), "SAP GUI session error event")
	case "session.event_overflow":
		state.EventReconcileRequired = true
		state.ReadinessProbeRequired = true
		state.BusyKnown = false
	}
}

func eventMapInt64(values map[string]interface{}, key string) int64 {
	switch value := values[key].(type) {
	case float64:
		return int64(value)
	case int64:
		return value
	case int:
		return int64(value)
	default:
		return 0
	}
}

func eventMapString(values map[string]interface{}, key string) string {
	value, _ := values[key].(string)
	return strings.TrimSpace(value)
}

func formatOptionalTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339Nano)
}

var evidenceKeys = [...]string{
	"round_trips",
	"transaction",
	"program",
	"screen_number",
	"session_number",
	"system_session_id",
}

func operationEvidence(data map[string]interface{}) map[string]interface{} {
	if len(data) == 0 {
		return nil
	}
	evidence := make(map[string]interface{}, len(evidenceKeys))
	for _, key := range evidenceKeys {
		if value, ok := data[key]; ok {
			evidence[key] = value
		}
	}
	if len(evidence) == 0 {
		return nil
	}
	return evidence
}

func (m *sessionManager) recordDispatchEvidenceBefore(sessionID string, req pipeWorkerRequest, call pipeWorkerCallResult) *sessionDispatchBlock {
	sessionID = canonicalSessionIDInput(sessionID)
	evidence := operationEvidence(call.Response.Data)
	m.mu.Lock()
	defer m.mu.Unlock()
	state := m.sessionStates[sessionID]
	if sessionID == "" || state == nil || state.Pending == nil || state.Retired || state.DeleteAfterFinal {
		return &sessionDispatchBlock{SessionID: sessionID, WaitState: "session_busy", ErrorCode: "session_busy", Message: "Session dispatch reservation changed before Busy evidence was recorded."}
	}
	if len(evidence) == 0 || eventMapString(evidence, "system_session_id") == "" || eventMapInt64(evidence, "session_number") <= 0 {
		m.rejectDispatchEvidenceLocked(state, req)
		state.setExecutionStateLocked(executionStateCompleted)
		state.IdentityVerified = false
		state.ReadinessProbeRequired = true
		state.BusyKnown = false
		state.LastWaitState = "session_identity_unverified"
		state.LastErrorCode = "session_identity_unverified"
		state.LastWorkerError = "Busy preflight did not return a complete session identity tuple"
		m.signalSessionStateChangedLocked(state)
		return &sessionDispatchBlock{SessionID: sessionID, WaitState: "session_identity_unverified", ErrorCode: "session_identity_unverified", Message: "Session identity could not be verified before dispatch; the target action was not executed.", State: state.snapshotLocked(time.Now())}
	}
	state.EvidenceBefore = evidence
	state.EvidenceAfter = nil
	systemSessionID := eventMapString(evidence, "system_session_id")
	sessionNumber := int(eventMapInt64(evidence, "session_number"))
	if state.SystemSessionID == "" {
		state.SystemSessionID = systemSessionID
		state.SessionNumber = sessionNumber
		state.IdentityVerified = true
		return nil
	}
	if state.SystemSessionID == systemSessionID && state.SessionNumber == sessionNumber {
		state.IdentityVerified = true
		return nil
	}

	hadPending := state.Pending != nil
	m.rejectDispatchEvidenceLocked(state, req)

	// Log identity mismatch with full context
	slog.Error("session identity mismatch detected",
		"session_id", sessionID,
		"expected_system_session_id", state.SystemSessionID,
		"actual_system_session_id", systemSessionID,
		"expected_session_number", state.SessionNumber,
		"actual_session_number", sessionNumber,
		"had_pending", hadPending,
		"lifecycle_epoch", state.LifecycleEpoch)

	if hadPending {
		state.setExecutionStateLocked(executionStateDispatchedUnknown)
		slog.Warn("identity mismatch cleared pending request, state now dispatched_unknown", "session_id", sessionID)
	} else {
		state.setExecutionStateLocked(executionStateCompleted)
	}
	state.UnsafeUntilVerified = true
	state.ReadinessProbeRequired = true
	state.IdentityVerified = false
	state.LastWaitState = "session_identity_mismatch"
	state.LastErrorCode = "session_identity_mismatch"
	state.LastWorkerError = "session locator resolved to a different SAP identity"
	m.signalSessionStateChangedLocked(state)
	return &sessionDispatchBlock{
		SessionID: sessionID,
		WaitState: "session_identity_mismatch",
		ErrorCode: "session_identity_mismatch",
		Message:   "Session locator resolved to a different SAP identity; the worker binding was invalidated before business dispatch.",
		State:     state.snapshotLocked(time.Now()),
	}
}

func (m *sessionManager) rejectDispatchEvidenceLocked(state *sessionRuntimeState, req pipeWorkerRequest) {
	state.Pending = nil
	state.setTransportStateLocked(transportStateIdle)
	m.cancelDebuggerHandoffExpectationLocked(req)
	m.finishTransitionLocked(req, transitionStateDispatchFailed, "")
}
