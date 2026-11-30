package handle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
)

type executionIntent string
type transitionExpectationKind string

const (
	executionIntentMayCreateSession  executionIntent = "may_create_session"
	executionIntentMayEnterDebugger  executionIntent = "may_enter_debugger"
	executionIntentMayChangeActivity executionIntent = "may_change_activity"
	executionIntentOrdinaryWrite     executionIntent = "ordinary_write"
	executionIntentReadOnly          executionIntent = "read_only"

	expectationKindRequested          transitionExpectationKind = "requested"
	expectationKindExternallyObserved transitionExpectationKind = "externally_observed"

	transportStateIdle     = "idle"
	transportStateOccupied = "occupied"
	transportStatePending  = "pending"
	transportStateRetired  = "retired"

	executionStateDispatching       = "dispatching"
	executionStateDispatchedUnknown = "dispatched_unknown"
	executionStateCompleted         = "completed"

	routingStateNormal            = "normal"
	routingStateDebuggerCandidate = "debugger_candidate"
	routingStateDebuggerVerified  = "debugger_verified"
	routingStateRetired           = "retired"

	actionStateDispatchedUnknown   = "dispatched_unknown"
	actionStateUnsafeUntilVerified = "unsafe_until_verified"

	debuggerVerificationPending   = "pending"
	debuggerVerificationVerifying = "verifying"
	debuggerVerificationVerified  = "verified"
	debuggerVerificationRejected  = "rejected"
	debuggerVerificationUnknown   = "unknown"
	debuggerVerificationExhausted = "counter_exhausted"

	transitionStatePending        = "pending"
	transitionStateVerifying      = "verifying"
	transitionStateResolved       = "resolved"
	transitionStateDispatchFailed = "dispatch_failed"
	transitionStateUnresolved     = "unresolved"

	transitionTypeSessionCreate   = "session_create"
	transitionTypeDebuggerHandoff = "debugger_handoff"

	transitionResultDebuggerSessionReady = "debugger_session_ready"
	transitionResultDispatchedUnknown    = "dispatched_unknown"
)

type sessionRuntimeState struct {
	SessionID               string
	Source                  string // "auto_login"|"com_enumeration"|"event_watcher"
	TransportState          string
	ExecutionState          string
	RoutingState            string
	UnsafeUntilVerified     bool
	Busy                    bool
	BusyKnown               bool
	ReadinessProbeRequired  bool
	RegisteredAt            time.Time
	LastSeenAt              time.Time
	UpdatedAt               time.Time
	System                  string
	User                    string
	Client                  string
	LastWorkerRole          string
	LastWorkerAction        string
	LastWorkerPID           int
	LastRequestID           string
	LastExecutionIntent     executionIntent
	LastExpectationKind     transitionExpectationKind
	LastDispatchAccepted    bool
	LastWorkerError         string
	LastWaitState           string
	LastErrorCode           string
	LastReadProbeRole       string
	LastReadProbeAction     string
	LastReadProbeMissingKey string
	Pending                 *sessionPendingRequest
	Retired                 bool
	DeleteAfterFinal        bool
	LifecycleEpoch          uint64
	BusyProbeRequestID      string
	BusyProbeGeneration     uint64
	BusyProbeLifecycleEpoch uint64
	DebuggerCandidate       bool
	DebuggerVerified        bool
	DebuggerCandidateSource string
	DebuggerCandidateAt     time.Time
	DebuggerVerification    string
	DebuggerEvidence        map[string]interface{}
	DebuggerVerifyInFlight  bool
	DebuggerCandidateEpoch  uint64
	DebuggerVerifyToken     uint64
	EventWorkerEpoch        string
	LastEventSequence       uint64
	EventGapCount           uint64
	LastEvent               string
	LastEventAt             time.Time
	LastProgressPercentage  int64
	LastProgressText        string
	EventReconcileRequired  bool
	IdentityVerified        bool
	SystemSessionID         string
	SessionNumber           int
	EvidenceBefore          map[string]interface{}
	EvidenceAfter           map[string]interface{}
	dispatchChanged         chan struct{}
}

type sessionPendingRequest struct {
	RequestID                string
	LifecycleEpoch           uint64
	Action                   string
	ExecutionIntent          executionIntent
	ExpectationKind          transitionExpectationKind
	SessionEffect            string
	WorkerPID                int
	StartedAt                time.Time
	ForegroundTimedOut       bool
	LateCompletion           bool
	SAPActionDispatchTracked bool
	SAPActionDispatched      bool
	DispatchAccepted         bool
}

type sessionDispatchBlock struct {
	SessionID string
	WaitState string
	ErrorCode string
	Message   string
	State     map[string]interface{}
}

type sessionTransitionExpectation struct {
	TransitionID           string
	TransitionType         string
	ExecutionIntent        executionIntent
	ExpectationKind        transitionExpectationKind
	RequestID              string
	SourceSessionID        string
	ConnectionID           string
	BaselineLifecycleEpoch uint64
	State                  string
	Result                 string
	Tool                   string
	Action                 string
	DispatchStarted        bool
	DispatchStartedAt      time.Time
	BaselineTopologyCount  int
	CandidateSessionID     string
	ResultSessionID        string
	leaseDone              chan struct{}
	handoffVerified        chan sessionTransitionOutcome
}

type sessionTransitionOutcome struct {
	TransitionID    string
	TransitionType  string
	ExecutionIntent executionIntent
	ExpectationKind transitionExpectationKind
	RequestID       string
	SourceSessionID string
	State           string
	Result          string
	ResultSessionID string
}

type sessionTransitionTombstone struct {
	BaselineLifecycleEpoch uint64
}

// sessionManager tracks session runtime state.
// It stores stable identifiers and process metadata, never COM objects.
type sessionManager struct {
	mu                         sync.RWMutex
	sessionStates              map[string]*sessionRuntimeState
	nextLifecycleEpoch         uint64
	nextDebuggerCandidateEpoch uint64
	nextDebuggerVerifyToken    uint64
	nextBusyProbeGeneration    uint64
	nextTransitionID           uint64
	transitionExpectations     map[string]*sessionTransitionExpectation
	connectionTransitionLeases map[string]*sessionTransitionExpectation
	connectionTransitionTombs  map[string]sessionTransitionTombstone
	counterExhaustedAt         map[string]time.Time
	stopChan                   chan struct{} // busy polling stop signal
	busyPollDone               chan struct{}
	prevSessionCount           int // session topology tracking
}

func newSessionManager() *sessionManager {
	return &sessionManager{
		sessionStates:              make(map[string]*sessionRuntimeState),
		transitionExpectations:     make(map[string]*sessionTransitionExpectation),
		connectionTransitionLeases: make(map[string]*sessionTransitionExpectation),
		connectionTransitionTombs:  make(map[string]sessionTransitionTombstone),
	}
}

func (m *sessionManager) clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, st := range m.sessionStates {
		m.signalSessionStateChangedLocked(st)
	}
	for _, expectation := range m.connectionTransitionLeases {
		close(expectation.leaseDone)
	}
	for _, expectation := range m.transitionExpectations {
		m.closeDebuggerHandoffLocked(expectation, nil)
	}
	m.sessionStates = make(map[string]*sessionRuntimeState)
	m.transitionExpectations = make(map[string]*sessionTransitionExpectation)
	m.connectionTransitionLeases = make(map[string]*sessionTransitionExpectation)
	m.connectionTransitionTombs = make(map[string]sessionTransitionTombstone)
}

// SessionInfo is a snapshot of session state for external consumers.
type KnownSessionInfo struct {
	SessionID                    string                 `json:"session_id"`
	Source                       string                 `json:"source"`
	System                       string                 `json:"system"`
	User                         string                 `json:"user"`
	Client                       string                 `json:"client"`
	Busy                         *bool                  `json:"busy,omitempty"`
	BusyKnown                    bool                   `json:"busy_known"`
	TransportState               string                 `json:"transport_state"`
	ExecutionState               string                 `json:"execution_state"`
	RoutingState                 string                 `json:"routing_state"`
	BusyProbeRequestID           string                 `json:"busy_probe_request_id,omitempty"`
	UnsafeUntilVerified          bool                   `json:"unsafe_until_verified"`
	Pending                      map[string]interface{} `json:"pending,omitempty"`
	DebuggerCandidate            bool                   `json:"debugger_candidate"`
	DebuggerVerified             bool                   `json:"debugger_verified"`
	DebuggerCandidateSource      string                 `json:"debugger_candidate_source,omitempty"`
	DebuggerCandidateCreatedAt   string                 `json:"debugger_candidate_created_at,omitempty"`
	DebuggerVerificationState    string                 `json:"debugger_verification_state,omitempty"`
	DebuggerVerificationEvidence map[string]interface{} `json:"debugger_verification_evidence,omitempty"`
	RegisteredAt                 time.Time              `json:"registered_at"`
	LastSeenAt                   time.Time              `json:"last_seen_at"`
	EventWorkerEpoch             string                 `json:"event_worker_epoch,omitempty"`
	LastEventSequence            uint64                 `json:"last_event_sequence,omitempty"`
	EventGapCount                uint64                 `json:"event_gap_count,omitempty"`
	LastEvent                    string                 `json:"last_event,omitempty"`
	LastEventAt                  string                 `json:"last_event_at,omitempty"`
	LastProgressPercentage       int64                  `json:"last_progress_percentage,omitempty"`
	LastProgressText             string                 `json:"last_progress_text,omitempty"`
	EventReconcileRequired       bool                   `json:"event_reconcile_required,omitempty"`
	IdentityVerified             bool                   `json:"identity_verified"`
	SystemSessionID              string                 `json:"system_session_id,omitempty"`
	SessionNumber                int                    `json:"session_number,omitempty"`
	EvidenceBefore               map[string]interface{} `json:"evidence_before,omitempty"`
	EvidenceAfter                map[string]interface{} `json:"evidence_after,omitempty"`
}

func (m *sessionManager) registerSession(sessionID, source string, metadata map[string]interface{}) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	st := m.sessionStates[sessionID]
	if st != nil && st.Retired {
		return
	}
	if st == nil {
		st = m.newSessionRuntimeStateLocked(sessionID, now)
		if st == nil {
			return
		}
		st.Source = source
		st.RegisteredAt = now
		slog.Debug("session registered", "session_id", sessionID, "source", source)
	}

	st.LastSeenAt = now
	st.UpdatedAt = now
	if metadata != nil {
		if system, ok := metadata["system"].(string); ok {
			st.System = system
		}
		if user, ok := metadata["user"].(string); ok {
			st.User = user
		}
		if client, ok := metadata["client"].(string); ok {
			st.Client = client
		}
		if busy, ok := metadata["busy"].(bool); ok {
			st.Busy = busy
			st.BusyKnown = true
		}
		if identity, ok := metadata["system_session_id"].(string); ok && strings.TrimSpace(identity) != "" {
			st.SystemSessionID = strings.TrimSpace(identity)
			st.IdentityVerified = true
		}
		if number, ok := toInt(metadata["session_number"]); ok {
			st.SessionNumber = number
		}
	}
}

func (m *sessionManager) registerDebuggerCandidateFromSessionCreated(sessionID, source string) (debuggerCandidateVerificationReservation, bool) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return debuggerCandidateVerificationReservation{}, false
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()

	st := m.sessionStates[sessionID]
	if st != nil && st.Retired {
		return debuggerCandidateVerificationReservation{}, false
	}
	if st == nil {
		st = m.newSessionRuntimeStateLocked(sessionID, now)
		if st == nil {
			return debuggerCandidateVerificationReservation{}, false
		}
	}
	if st.Source == "" {
		st.Source = source
	}
	if st.RegisteredAt.IsZero() {
		st.RegisteredAt = now
	}
	st.LastSeenAt = now
	st.UpdatedAt = now
	if !m.ensureDebuggerCandidateLocked(st, source, now) {
		return debuggerCandidateVerificationReservation{}, false
	}
	return m.reserveDebuggerCandidateVerificationLocked(sessionID, st, now, debuggerCandidateVerificationReservationOptions{})
}

func (m *sessionManager) ensureDebuggerCandidateLocked(st *sessionRuntimeState, source string, now time.Time) bool {
	if st.DebuggerCandidate {
		return true
	}
	candidateEpoch, ok := m.nextMonotonicCounterLocked("debugger_candidate_epoch", &m.nextDebuggerCandidateEpoch)
	if !ok {
		m.recordDebuggerCounterExhaustionLocked(st, "debugger_candidate_epoch_exhausted", "debugger candidate epoch space is exhausted; refusing candidate registration", now)
		return false
	}
	st.DebuggerCandidate = true
	st.DebuggerVerified = false
	st.setRoutingStateLocked(routingStateDebuggerCandidate)
	st.DebuggerCandidateSource = strings.TrimSpace(source)
	st.DebuggerCandidateAt = now
	st.DebuggerCandidateEpoch = candidateEpoch
	st.DebuggerVerification = debuggerVerificationPending
	st.DebuggerEvidence = map[string]interface{}{
		"source":     st.DebuggerCandidateSource,
		"created_at": now.Format(time.RFC3339Nano),
	}
	slog.Info("debugger session candidate registered",
		"session_id", st.SessionID,
		"source", st.DebuggerCandidateSource,
		"created_at", st.DebuggerCandidateAt,
	)
	return true
}

func (m *sessionManager) listKnownSessions() []KnownSessionInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]KnownSessionInfo, 0, len(m.sessionStates))
	for _, st := range m.sessionStates {
		if st.Retired {
			continue
		}
		var pending map[string]interface{}
		candidateCreatedAt := ""
		if !st.DebuggerCandidateAt.IsZero() {
			candidateCreatedAt = st.DebuggerCandidateAt.Format(time.RFC3339Nano)
		}
		if st.Pending != nil {
			pending = map[string]interface{}{
				"request_id":                  st.Pending.RequestID,
				"lifecycle_epoch":             st.Pending.LifecycleEpoch,
				"action":                      st.Pending.Action,
				"execution_intent":            st.Pending.ExecutionIntent,
				"expectation_kind":            st.Pending.ExpectationKind,
				"worker_pid":                  st.Pending.WorkerPID,
				"started_at":                  st.Pending.StartedAt.Format(time.RFC3339Nano),
				"foreground_timed_out":        st.Pending.ForegroundTimedOut,
				"late_completion":             st.Pending.LateCompletion,
				"sap_action_dispatch_tracked": st.Pending.SAPActionDispatchTracked,
				"sap_action_dispatched":       st.Pending.SAPActionDispatched,
			}
		}
		var busy *bool
		if st.BusyKnown {
			value := st.Busy
			busy = &value
		}
		result = append(result, KnownSessionInfo{
			SessionID:                    st.SessionID,
			Source:                       st.Source,
			System:                       st.System,
			User:                         st.User,
			Client:                       st.Client,
			Busy:                         busy,
			BusyKnown:                    st.BusyKnown,
			TransportState:               firstNonEmpty(st.TransportState, transportStateIdle),
			ExecutionState:               firstNonEmpty(st.ExecutionState, executionStateCompleted),
			RoutingState:                 firstNonEmpty(st.RoutingState, routingStateNormal),
			BusyProbeRequestID:           st.BusyProbeRequestID,
			UnsafeUntilVerified:          st.UnsafeUntilVerified,
			Pending:                      pending,
			DebuggerCandidate:            st.DebuggerCandidate,
			DebuggerVerified:             st.DebuggerVerified,
			DebuggerCandidateSource:      st.DebuggerCandidateSource,
			DebuggerCandidateCreatedAt:   candidateCreatedAt,
			DebuggerVerificationState:    st.DebuggerVerification,
			DebuggerVerificationEvidence: cloneMap(st.DebuggerEvidence),
			RegisteredAt:                 st.RegisteredAt,
			LastSeenAt:                   st.LastSeenAt,
			EventWorkerEpoch:             st.EventWorkerEpoch,
			LastEventSequence:            st.LastEventSequence,
			EventGapCount:                st.EventGapCount,
			LastEvent:                    st.LastEvent,
			LastEventAt:                  formatOptionalTime(st.LastEventAt),
			LastProgressPercentage:       st.LastProgressPercentage,
			LastProgressText:             st.LastProgressText,
			EventReconcileRequired:       st.EventReconcileRequired,
			IdentityVerified:             st.IdentityVerified,
			SystemSessionID:              st.SystemSessionID,
			SessionNumber:                st.SessionNumber,
			EvidenceBefore:               cloneMap(st.EvidenceBefore),
			EvidenceAfter:                cloneMap(st.EvidenceAfter),
		})
	}
	return result
}

type debuggerCandidateVerificationReservation struct {
	sessionID string
	lifecycle uint64
	candidate uint64
	attempt   uint64
}

type debuggerCandidateVerificationReservationOptions struct {
	completingBusyProbeRequestID string
	requireBusyFalse             bool
}

func (r debuggerCandidateVerificationReservation) valid() bool {
	return r.sessionID != "" && r.lifecycle != 0 && r.candidate != 0 && r.attempt != 0
}

func (m *sessionManager) reserveDebuggerCandidateVerificationLocked(sessionID string, st *sessionRuntimeState, now time.Time, options debuggerCandidateVerificationReservationOptions) (debuggerCandidateVerificationReservation, bool) {
	if st == nil {
		return debuggerCandidateVerificationReservation{}, false
	}
	activeBusyProbeRequestID := strings.TrimSpace(st.BusyProbeRequestID)
	completingBusyProbeRequestID := strings.TrimSpace(options.completingBusyProbeRequestID)
	busyProbeMatches := completingBusyProbeRequestID != "" && activeBusyProbeRequestID == completingBusyProbeRequestID
	if st.Retired || st.LifecycleEpoch == 0 || !st.DebuggerCandidate || st.DebuggerCandidateEpoch == 0 ||
		st.DebuggerVerified || st.DeleteAfterFinal || st.DebuggerVerifyInFlight || st.Pending != nil ||
		st.TransportState == transportStateOccupied || st.TransportState == transportStatePending ||
		(activeBusyProbeRequestID != "" && !busyProbeMatches) ||
		(completingBusyProbeRequestID != "" && !busyProbeMatches) || (st.BusyKnown && st.Busy) ||
		(options.requireBusyFalse && (!st.BusyKnown || st.Busy)) ||
		!debuggerCandidateVerificationRetryable(st.DebuggerVerification) {
		return debuggerCandidateVerificationReservation{}, false
	}
	attemptToken, ok := m.nextMonotonicCounterLocked("debugger_verification_attempt", &m.nextDebuggerVerifyToken)
	if !ok {
		m.recordDebuggerCounterExhaustionLocked(st, "debugger_verification_attempt_exhausted", "debugger verification attempt token space is exhausted; refusing verification", now)
		return debuggerCandidateVerificationReservation{}, false
	}
	st.DebuggerVerifyToken = attemptToken
	st.DebuggerVerifyInFlight = true
	st.DebuggerVerification = debuggerVerificationVerifying
	st.DebuggerEvidence = map[string]interface{}{
		"source":          st.DebuggerCandidateSource,
		"created_at":      st.DebuggerCandidateAt.Format(time.RFC3339Nano),
		"attempted_at":    now.Format(time.RFC3339Nano),
		"lifecycle_epoch": st.LifecycleEpoch,
		"candidate_epoch": st.DebuggerCandidateEpoch,
		"attempt_token":   attemptToken,
	}
	st.UpdatedAt = now
	return debuggerCandidateVerificationReservation{
		sessionID: sessionID,
		lifecycle: st.LifecycleEpoch,
		candidate: st.DebuggerCandidateEpoch,
		attempt:   attemptToken,
	}, true
}

func (m *sessionManager) completeDebuggerCandidateVerification(reservation debuggerCandidateVerificationReservation, call pipeWorkerCallResult, err error) {
	if !reservation.valid() {
		return
	}
	sessionID := reservation.sessionID
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil {
		logStaleSessionWrite("debugger_candidate_final", sessionID, "", reservation.lifecycle, 0,
			"expected_candidate_epoch", reservation.candidate,
			"expected_verification_token", reservation.attempt)
		return
	}
	if st.LifecycleEpoch != reservation.lifecycle || st.DebuggerCandidateEpoch != reservation.candidate ||
		st.DebuggerVerifyToken != reservation.attempt || !st.DebuggerVerifyInFlight {
		logStaleSessionWrite("debugger_candidate_final", sessionID, "", reservation.lifecycle, st.LifecycleEpoch,
			"expected_candidate_epoch", reservation.candidate,
			"actual_candidate_epoch", st.DebuggerCandidateEpoch,
			"expected_verification_token", reservation.attempt,
			"actual_verification_token", st.DebuggerVerifyToken,
			"verification_inflight", st.DebuggerVerifyInFlight)
		return
	}
	st.DebuggerVerifyInFlight = false
	m.signalSessionStateChangedLocked(st)
	if st.Retired || st.DeleteAfterFinal {
		m.finalizeRetiredSessionStateLocked(sessionID, st)
		return
	}

	evidence := cloneMap(call.Response.Data)
	if evidence == nil {
		evidence = map[string]interface{}{}
	}
	evidence["source"] = st.DebuggerCandidateSource
	evidence["created_at"] = st.DebuggerCandidateAt.Format(time.RFC3339Nano)
	evidence["completed_at"] = now.Format(time.RFC3339Nano)
	evidence["lifecycle_epoch"] = reservation.lifecycle
	evidence["candidate_epoch"] = reservation.candidate
	evidence["attempt_token"] = reservation.attempt
	if call.PID > 0 {
		evidence["worker_pid"] = call.PID
	}
	if waitState := strings.TrimSpace(call.Response.WaitState); waitState != "" {
		evidence["wait_state"] = waitState
	}
	if errorCode := strings.TrimSpace(call.Response.ErrorCode); errorCode != "" {
		evidence["error_code"] = errorCode
	}
	if message := strings.TrimSpace(call.Response.Message); message != "" {
		evidence["message"] = message
	}
	if err != nil {
		evidence["transport_error"] = err.Error()
	}
	st.DebuggerEvidence = evidence
	st.LastReadProbeRole = "debugger-candidate-verification"
	st.LastReadProbeAction = "session/verify_debugger_session"
	st.LastWaitState = strings.TrimSpace(call.Response.WaitState)
	st.LastErrorCode = strings.TrimSpace(call.Response.ErrorCode)
	st.UpdatedAt = now

	if busyKnown, ok := boolFromMap(call.Response.Data, "busy_known"); ok && busyKnown {
		if busy, busyOK := boolFromMap(call.Response.Data, "busy"); busyOK {
			st.BusyKnown = true
			st.Busy = busy
			if !busy {
				m.clearUnsafeIfBusyFalseLocked(st, now)
			}
		}
	}

	verificationState := strings.TrimSpace(firstStringField(call.Response.Data, "verification_state"))
	verified, verifiedKnown := boolFromMap(call.Response.Data, "verified")
	busy, busyPresent := boolFromMap(call.Response.Data, "busy")
	busyKnown, busyKnownPresent := boolFromMap(call.Response.Data, "busy_known")
	windowAccessible, windowKnown := boolFromMap(call.Response.Data, "window_accessible")
	signatureMatched, signatureKnown := boolFromMap(call.Response.Data, "signature_matched")
	strictlyVerified := err == nil && call.Response.Success && verifiedKnown && verified &&
		busyKnownPresent && busyKnown && busyPresent && !busy &&
		windowKnown && windowAccessible && signatureKnown && signatureMatched
	if strictlyVerified {
		st.DebuggerVerified = true
		st.DebuggerVerification = debuggerVerificationVerified
		st.setRoutingStateLocked(routingStateDebuggerVerified)
		m.completeDebuggerHandoffLocked(sessionID, now)
		slog.Info("debugger session candidate verified",
			"session_id", sessionID,
			"worker_pid", call.PID,
			"reason", firstStringField(call.Response.Data, "verification_reason"),
		)
		return
	}

	st.DebuggerVerified = false
	switch verificationState {
	case debuggerVerificationPending, debuggerVerificationRejected, debuggerVerificationUnknown:
		st.DebuggerVerification = verificationState
	case debuggerVerificationVerified:
		st.DebuggerVerification = debuggerVerificationUnknown
	default:
		if errors.Is(err, errPipeWorkerPending) || strings.EqualFold(call.Response.WaitState, "busy_true") {
			st.DebuggerVerification = debuggerVerificationPending
		} else if err == nil && call.Response.Success {
			st.DebuggerVerification = debuggerVerificationRejected
		} else {
			st.DebuggerVerification = debuggerVerificationUnknown
		}
	}
	if debuggerCandidateVerificationRetryable(st.DebuggerVerification) {
		st.ReadinessProbeRequired = true
	}
	if st.DebuggerVerification == debuggerVerificationRejected {
		st.setRoutingStateLocked(routingStateNormal)
		m.resetDebuggerTransitionCandidateLocked(sessionID)
	}
}

func (m *sessionManager) completeDebuggerHandoffLocked(sessionID string, now time.Time) {
	for requestID, expectation := range m.transitionExpectations {
		if expectation == nil || expectation.TransitionType != transitionTypeDebuggerHandoff || expectation.State != transitionStateVerifying || expectation.CandidateSessionID != sessionID {
			continue
		}
		expectation.State = transitionStateResolved
		expectation.Result = transitionResultDebuggerSessionReady
		expectation.ResultSessionID = sessionID
		outcome := sessionTransitionOutcome{
			TransitionID:    expectation.TransitionID,
			TransitionType:  expectation.TransitionType,
			ExecutionIntent: expectation.ExecutionIntent,
			ExpectationKind: expectation.ExpectationKind,
			RequestID:       expectation.RequestID,
			SourceSessionID: expectation.SourceSessionID,
			State:           expectation.State,
			Result:          expectation.Result,
			ResultSessionID: expectation.ResultSessionID,
		}
		if source := m.sessionStates[expectation.SourceSessionID]; source != nil && !source.Retired && !source.DeleteAfterFinal {
			source.LastExecutionIntent = expectation.ExecutionIntent
			source.LastExpectationKind = expectation.ExpectationKind
			source.LastDispatchAccepted = expectation.DispatchStarted
			if expectation.RequestID != "" {
				source.LastRequestID = expectation.RequestID
			}
			source.UnsafeUntilVerified = true
			source.ReadinessProbeRequired = true
			source.BusyKnown = false
			source.LastWaitState = transitionTypeDebuggerHandoff
			source.LastErrorCode = ""
			source.UpdatedAt = now
		}
		m.removeDebuggerTransitionLocked(requestID, expectation, &outcome)
		return
	}
}

func (m *sessionManager) resetDebuggerTransitionCandidateLocked(sessionID string) {
	for key, expectation := range m.transitionExpectations {
		if expectation == nil || expectation.TransitionType != transitionTypeDebuggerHandoff || expectation.State != transitionStateVerifying || expectation.CandidateSessionID != sessionID {
			continue
		}
		if expectation.ExpectationKind == expectationKindExternallyObserved {
			m.removeDebuggerTransitionLocked(key, expectation, nil)
			return
		}
		source := m.sessionStates[expectation.SourceSessionID]
		if source == nil || source.Pending == nil || source.Pending.RequestID != expectation.RequestID {
			m.removeDebuggerTransitionLocked(key, expectation, nil)
			return
		}
		expectation.State = transitionStatePending
		expectation.CandidateSessionID = ""
		return
	}
}

func debuggerCandidateVerificationRetryable(state string) bool {
	switch strings.TrimSpace(state) {
	case "", debuggerVerificationPending, debuggerVerificationUnknown:
		return true
	default:
		return false
	}
}

func (m *sessionManager) unregisterSession(sessionID string) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if st := m.sessionStates[sessionID]; st != nil {
		m.retireSessionRuntimeStateLocked(sessionID, st, "session unregistered")
	}
}

func requestSessionEffect(req pipeWorkerRequest) string {
	if req.Tool == "session" && req.Action == "create" {
		return sessionEffectCreatesSession
	}
	if req.Tool != "session" || req.Action != "send_command" {
		return sessionEffectSameSession
	}
	command, _ := req.Payload["command"].(string)
	return normalizeCommandDispatch(command).SessionEffect
}

func tracksSAPActionDispatch(req pipeWorkerRequest) bool {
	return strings.EqualFold(strings.TrimSpace(req.Tool), "debug") &&
		strings.EqualFold(strings.TrimSpace(req.Action), "control")
}

func classifyExecutionIntent(role string, req pipeWorkerRequest) executionIntent {
	tool := strings.ToLower(strings.TrimSpace(req.Tool))
	action := strings.ToLower(strings.TrimSpace(req.Action))
	toolAction := tool + "/" + action
	if requestSessionEffect(req) == sessionEffectCreatesSession || toolAction == "session/create" {
		return executionIntentMayCreateSession
	}
	switch toolAction {
	case "debug/control":
		return executionIntentMayEnterDebugger
	case "session/send_vkey":
		if vkey, ok := toInt(req.Payload["vkey"]); ok && vkey >= 5 && vkey <= 8 {
			return executionIntentMayChangeActivity
		}
	case "session/press_button", "component/press_button":
		buttonID := firstNonEmpty(stringPayload(req.Payload, "button_id"), stringPayload(req.Payload, "element_id"))
		if isExecuteButton(buttonID, "", "", "", "") {
			return executionIntentMayEnterDebugger
		}
	case "session/send_command":
		return executionIntentMayChangeActivity
	case "session/select_menu", "component/select_context_menu", "grid_view/export",
		"grid_view/toolbar_dispatch", "grid_view/toolbar_select_menu":
		return executionIntentMayChangeActivity
	case "grid_view/dispatch":
		switch strings.ToLower(strings.TrimSpace(stringPayload(req.Payload, "grid_action"))) {
		case "press_button", "toolbar_press", "toolbar_context", "toolbar_select_menu", "context_menu":
			return executionIntentMayChangeActivity
		}
	case "tree/dispatch":
		switch strings.ToLower(strings.TrimSpace(stringPayload(req.Payload, "tree_action"))) {
		case "press_button", "double_click", "context_menu", "select_context_menu":
			return executionIntentMayChangeActivity
		}
	case "abap_editor/dispatch":
		switch strings.ToLower(strings.TrimSpace(stringPayload(req.Payload, "editor_action"))) {
		case "execute", "debug", "debug_execute", "execute_debug":
			return executionIntentMayEnterDebugger
		}
	}
	if writeOpPolicy(role, req) {
		return executionIntentOrdinaryWrite
	}
	return executionIntentReadOnly
}

func requestSessionTransitionType(req pipeWorkerRequest) string {
	switch classifyExecutionIntent("", req) {
	case executionIntentMayCreateSession:
		return transitionTypeSessionCreate
	case executionIntentMayEnterDebugger, executionIntentMayChangeActivity:
		return transitionTypeDebuggerHandoff
	}
	return ""
}

func transitionConnection(sessionID string) string {
	parsed, err := parseSessionID(sessionID)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("con[%d]", parsed.ConnectionIndex)
}

func (m *sessionManager) connectionSessionCountLocked(connectionID string) int {
	count := 0
	for sessionID, st := range m.sessionStates {
		if st != nil && !st.Retired && transitionConnection(sessionID) == connectionID {
			count++
		}
	}
	return count
}

func (m *sessionManager) registerTransitionExpectationLocked(sessionID string, req pipeWorkerRequest, now time.Time) (*sessionTransitionExpectation, *sessionDispatchBlock) {
	transitionType := requestSessionTransitionType(req)
	if transitionType == "" {
		return nil, nil
	}
	connectionID := transitionConnection(sessionID)
	if connectionID == "" {
		return nil, &sessionDispatchBlock{SessionID: sessionID, WaitState: transitionStateDispatchFailed, ErrorCode: "invalid_session_id", Message: "session transition requires a canonical session_id"}
	}
	if existing := m.connectionTransitionLeases[connectionID]; existing != nil {
		return nil, &sessionDispatchBlock{SessionID: sessionID, WaitState: transitionStatePending, ErrorCode: "connection_transition_pending", Message: "another session transition is pending for this connection"}
	}
	st := m.sessionStates[sessionID]
	if st == nil {
		st = m.ensureSessionRuntimeStateLocked(sessionID, now)
	}
	if st == nil || st.LifecycleEpoch == 0 {
		return nil, m.lifecycleEpochExhaustedBlockLocked(sessionID)
	}
	transitionID, ok := m.nextMonotonicCounterLocked("transition_id", &m.nextTransitionID)
	if !ok {
		return nil, &sessionDispatchBlock{SessionID: sessionID, WaitState: transitionStateDispatchFailed, ErrorCode: "transition_id_exhausted", Message: "transition id space is exhausted"}
	}
	expectation := &sessionTransitionExpectation{
		TransitionID:           fmt.Sprintf("transition-%d", transitionID),
		TransitionType:         transitionType,
		ExecutionIntent:        classifyExecutionIntent("", req),
		ExpectationKind:        expectationKindRequested,
		RequestID:              strings.TrimSpace(req.RequestID),
		SourceSessionID:        sessionID,
		ConnectionID:           connectionID,
		Tool:                   strings.ToLower(strings.TrimSpace(req.Tool)),
		Action:                 strings.ToLower(strings.TrimSpace(req.Action)),
		BaselineLifecycleEpoch: m.nextLifecycleEpoch,
		BaselineTopologyCount:  m.connectionSessionCountLocked(connectionID),
		State:                  transitionStatePending,
		leaseDone:              make(chan struct{}),
	}
	if transitionType == transitionTypeDebuggerHandoff {
		expectation.handoffVerified = make(chan sessionTransitionOutcome, 1)
	}
	m.transitionExpectations[expectation.RequestID] = expectation
	m.connectionTransitionLeases[connectionID] = expectation
	slog.Info("session transition expectation registered",
		"transition_id", expectation.TransitionID,
		"transition_type", expectation.TransitionType,
		"execution_intent", expectation.ExecutionIntent,
		"expectation_kind", expectation.ExpectationKind,
		"request_id", expectation.RequestID,
		"source_session_id", expectation.SourceSessionID,
		"connection_id", expectation.ConnectionID,
		"baseline_lifecycle_epoch", expectation.BaselineLifecycleEpoch,
		"baseline_topology_count", expectation.BaselineTopologyCount,
	)
	return expectation, nil
}

func (m *sessionManager) finishTransitionLocked(req pipeWorkerRequest, state, resultSessionID string) {
	expectation := m.transitionExpectations[strings.TrimSpace(req.RequestID)]
	if expectation == nil || expectation.State != transitionStatePending {
		return
	}
	expectation.State = state
	expectation.ResultSessionID = canonicalSessionIDInput(resultSessionID)
	delete(m.connectionTransitionLeases, expectation.ConnectionID)
	close(expectation.leaseDone)
}

func (m *sessionManager) closeDebuggerHandoffLocked(expectation *sessionTransitionExpectation, outcome *sessionTransitionOutcome) {
	if expectation == nil || expectation.handoffVerified == nil {
		return
	}
	if outcome != nil {
		expectation.handoffVerified <- *outcome
	}
	close(expectation.handoffVerified)
	expectation.handoffVerified = nil
}

func (m *sessionManager) removeDebuggerTransitionLocked(key string, expectation *sessionTransitionExpectation, outcome *sessionTransitionOutcome) {
	if expectation == nil {
		return
	}
	if m.connectionTransitionLeases[expectation.ConnectionID] == expectation {
		delete(m.connectionTransitionLeases, expectation.ConnectionID)
		close(expectation.leaseDone)
	}
	m.closeDebuggerHandoffLocked(expectation, outcome)
	delete(m.transitionExpectations, key)
}

func (m *sessionManager) resolveTransitionAfterWorkerFinalLocked(st *sessionRuntimeState, req pipeWorkerRequest, call pipeWorkerCallResult, err error, now time.Time) {
	if st == nil {
		return
	}
	expectation := m.transitionExpectations[strings.TrimSpace(req.RequestID)]
	if expectation == nil || expectation.State != transitionStatePending || expectation.Result == transitionResultDebuggerSessionReady {
		return
	}
	failedBeforeDispatch := workerDispatchFailedBeforeDispatch(call, err)
	if failedBeforeDispatch {
		expectation.State = transitionStateDispatchFailed
		expectation.Result = "action_not_dispatched"
		expectation.ResultSessionID = ""
		if expectation.TransitionType == transitionTypeDebuggerHandoff {
			m.removeDebuggerTransitionLocked(strings.TrimSpace(req.RequestID), expectation, nil)
			return
		}
		delete(m.connectionTransitionLeases, expectation.ConnectionID)
		close(expectation.leaseDone)
		return
	}
	if err != nil || !call.Response.Success {
		expectation.Result = transitionResultDispatchedUnknown
		st.setExecutionStateLocked(executionStateDispatchedUnknown)
		st.UnsafeUntilVerified = true
		st.ReadinessProbeRequired = true
		return
	}
	if expectation.TransitionType == transitionTypeDebuggerHandoff && expectation.CandidateSessionID == "" {
		m.removeDebuggerTransitionLocked(strings.TrimSpace(req.RequestID), expectation, nil)
		return
	}
	// Session creation still needs topology evidence before completion.
	expectation.Result = ""
	expectation.ResultSessionID = ""
	st.LastWaitState = firstNonEmpty(st.LastWaitState, "transition_observation_pending")
	st.UpdatedAt = now
}

func (m *sessionManager) cancelDebuggerHandoffExpectationLocked(req pipeWorkerRequest) {
	requestID := strings.TrimSpace(req.RequestID)
	expectation := m.transitionExpectations[requestID]
	if expectation == nil || expectation.TransitionType != transitionTypeDebuggerHandoff {
		return
	}
	m.removeDebuggerTransitionLocked(requestID, expectation, nil)
}

func (m *sessionManager) recordTransitionTombstoneLocked(expectation *sessionTransitionExpectation) {
	if expectation == nil || expectation.State != transitionStateUnresolved {
		return
	}
	if m.connectionTransitionTombs == nil {
		m.connectionTransitionTombs = make(map[string]sessionTransitionTombstone)
	}
	m.connectionTransitionTombs[expectation.ConnectionID] = sessionTransitionTombstone{
		BaselineLifecycleEpoch: expectation.BaselineLifecycleEpoch,
	}
}

func (m *sessionManager) registerExternallyObservedDebuggerExpectationLocked(candidateSessionID string, now time.Time) (*sessionTransitionExpectation, bool) {
	candidateSessionID = canonicalSessionIDInput(candidateSessionID)
	connectionID := transitionConnection(candidateSessionID)
	if candidateSessionID == "" || connectionID == "" || m.connectionTransitionLeases[connectionID] != nil {
		return nil, false
	}
	candidate := m.sessionStates[candidateSessionID]
	if candidate == nil || candidate.LifecycleEpoch == 0 {
		return nil, false
	}
	var source *sessionRuntimeState
	sourceScore := -1
	for sessionID, st := range m.sessionStates {
		if sessionID == candidateSessionID || st == nil || st.Retired || transitionConnection(sessionID) != connectionID {
			continue
		}
		score := 0
		if st.ExecutionState == executionStateDispatchedUnknown || st.ExecutionState == executionStateDispatching {
			score += 4
		}
		if st.BusyKnown && st.Busy {
			score += 2
		}
		if st.RoutingState == routingStateNormal {
			score++
		}
		if source == nil || score > sourceScore || (score == sourceScore && st.LastSeenAt.After(source.LastSeenAt)) {
			source = st
			sourceScore = score
		}
	}
	if source == nil {
		return nil, false
	}
	transitionID, ok := m.nextMonotonicCounterLocked("transition_id", &m.nextTransitionID)
	if !ok {
		return nil, false
	}
	baselineLifecycleEpoch := candidate.LifecycleEpoch - 1
	expectation := &sessionTransitionExpectation{
		TransitionID:           fmt.Sprintf("transition-%d", transitionID),
		TransitionType:         transitionTypeDebuggerHandoff,
		ExecutionIntent:        executionIntentMayEnterDebugger,
		ExpectationKind:        expectationKindExternallyObserved,
		SourceSessionID:        source.SessionID,
		ConnectionID:           connectionID,
		Tool:                   "debug",
		Action:                 "control",
		BaselineLifecycleEpoch: baselineLifecycleEpoch,
		BaselineTopologyCount:  m.connectionSessionCountLocked(connectionID) - 1,
		State:                  transitionStateVerifying,
		CandidateSessionID:     candidateSessionID,
		leaseDone:              make(chan struct{}),
	}
	m.transitionExpectations["external:"+expectation.TransitionID] = expectation
	m.connectionTransitionLeases[connectionID] = expectation
	slog.Info("externally observed debugger transition registered",
		"transition_id", expectation.TransitionID,
		"execution_intent", expectation.ExecutionIntent,
		"expectation_kind", expectation.ExpectationKind,
		"source_session_id", expectation.SourceSessionID,
		"candidate_session_id", expectation.CandidateSessionID,
		"connection_id", expectation.ConnectionID,
		"baseline_lifecycle_epoch", expectation.BaselineLifecycleEpoch,
		"observed_at", now,
	)
	return expectation, true
}

func (m *sessionManager) handleSessionCreated(sessionID string) (debuggerCandidateVerificationReservation, bool) {
	return m.handleSessionObserved(sessionID, "event_watcher")
}

func (m *sessionManager) handleSessionObserved(sessionID, source string) (debuggerCandidateVerificationReservation, bool) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return debuggerCandidateVerificationReservation{}, false
	}
	// The watcher is the lifecycle source; registration always precedes matching.
	m.registerSession(sessionID, source, nil)
	connectionID := transitionConnection(sessionID)
	m.mu.Lock()
	resultState := m.sessionStates[sessionID]
	if tombstone, ok := m.connectionTransitionTombs[connectionID]; ok && resultState != nil && resultState.LifecycleEpoch > tombstone.BaselineLifecycleEpoch {
		newerExpectation := false
		for _, expectation := range m.transitionExpectations {
			if expectation != nil && expectation.ConnectionID == connectionID &&
				expectation.State != transitionStateResolved && expectation.State != transitionStateDispatchFailed &&
				expectation.BaselineLifecycleEpoch > tombstone.BaselineLifecycleEpoch {
				newerExpectation = true
				break
			}
		}
		if !newerExpectation {
			delete(m.connectionTransitionTombs, connectionID)
			m.mu.Unlock()
			return debuggerCandidateVerificationReservation{}, false
		}
		delete(m.connectionTransitionTombs, connectionID)
	}
	matched := false
	for _, expectation := range m.transitionExpectations {
		if expectation.TransitionType != transitionTypeSessionCreate || !expectation.DispatchStarted || expectation.State != transitionStatePending || expectation.ConnectionID != connectionID || expectation.SourceSessionID == sessionID ||
			resultState == nil || resultState.LifecycleEpoch <= expectation.BaselineLifecycleEpoch {
			continue
		}
		expectation.State = transitionStateResolved
		expectation.ResultSessionID = sessionID
		delete(m.connectionTransitionLeases, expectation.ConnectionID)
		close(expectation.leaseDone)
		matched = true
		break
	}
	debuggerRequestID := ""
	if !matched {
		for _, expectation := range m.transitionExpectations {
			if expectation.TransitionType != transitionTypeDebuggerHandoff || !expectation.DispatchStarted || expectation.State != transitionStatePending || expectation.ConnectionID != connectionID || expectation.SourceSessionID == sessionID ||
				resultState == nil || resultState.LifecycleEpoch <= expectation.BaselineLifecycleEpoch {
				continue
			}
			expectation.State = transitionStateVerifying
			expectation.CandidateSessionID = sessionID
			debuggerRequestID = expectation.RequestID
			slog.Info("debugger handoff candidate matched",
				"transition_id", expectation.TransitionID,
				"request_id", expectation.RequestID,
				"source_session_id", expectation.SourceSessionID,
				"candidate_session_id", sessionID,
				"connection_id", expectation.ConnectionID,
			)
			break
		}
	}
	externallyObserved := false
	if !matched && debuggerRequestID == "" {
		_, externallyObserved = m.registerExternallyObservedDebuggerExpectationLocked(sessionID, time.Now())
	}
	m.mu.Unlock()
	if debuggerRequestID == "" && !externallyObserved {
		return debuggerCandidateVerificationReservation{}, false
	}
	reservation, reserved := m.registerDebuggerCandidateFromSessionCreated(sessionID, source)
	return reservation, reserved
}

func (m *sessionManager) hasSessionRuntimeState(sessionID string) bool {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.sessionStates[sessionID]
	return st != nil && !st.Retired
}

// markTransitionDispatchStarted activates lifecycle matching only after the
// pipe transport accepted the action. The connection lease remains held while
// the expectation waits.
func (m *sessionManager) markTransitionDispatchStarted(req pipeWorkerRequest) bool {
	requestID := strings.TrimSpace(req.RequestID)
	if requestID == "" {
		return true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if st := m.sessionStates[canonicalSessionIDInput(req.SessionID)]; st != nil && !st.Retired && !st.DeleteAfterFinal &&
		st.Pending != nil && st.Pending.RequestID == requestID && st.Pending.LifecycleEpoch == st.LifecycleEpoch {
		st.Pending.DispatchAccepted = true
		st.LastDispatchAccepted = true
		st.UpdatedAt = time.Now()
	}
	if requestSessionTransitionType(req) == "" {
		return true
	}
	expectation := m.transitionExpectations[requestID]
	if expectation == nil || expectation.State != transitionStatePending {
		return false
	}
	expectation.DispatchStarted = true
	expectation.DispatchStartedAt = time.Now()
	return true
}

func (m *sessionManager) resetDebuggerTransitionCandidate(requestID, sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	expectation := m.transitionExpectations[strings.TrimSpace(requestID)]
	if expectation == nil || expectation.TransitionType != transitionTypeDebuggerHandoff || expectation.State != transitionStateVerifying || expectation.CandidateSessionID != canonicalSessionIDInput(sessionID) {
		return
	}
	expectation.State = transitionStatePending
	expectation.CandidateSessionID = ""
}

func (m *sessionManager) beginWorkerDispatch(ctx context.Context, sessionID, role string, req pipeWorkerRequest) (*sessionDispatchBlock, uint64) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return nil, 0
	}
	if sessionWorkerGateBypass(role, req) {
		m.mu.RLock()
		st := m.sessionStates[sessionID]
		lifecycleEpoch := uint64(0)
		if st != nil {
			lifecycleEpoch = st.LifecycleEpoch
		}
		m.mu.RUnlock()
		return nil, lifecycleEpoch
	}
	for {
		if err := ctx.Err(); err != nil {
			return &sessionDispatchBlock{SessionID: sessionID, WaitState: transitionStateDispatchFailed, ErrorCode: "dispatch_context_done", Message: "request context ended before worker dispatch"}, 0
		}
		m.mu.Lock()
		now := time.Now()
		if requestSessionTransitionType(req) != "" {
			if lease := m.connectionTransitionLeases[transitionConnection(sessionID)]; lease != nil {
				changed := lease.leaseDone
				m.mu.Unlock()
				select {
				case <-changed:
					continue
				case <-ctx.Done():
					return &sessionDispatchBlock{SessionID: sessionID, WaitState: transitionStateDispatchFailed, ErrorCode: "connection_transition_cancelled", Message: "dispatch cancelled while waiting for the pending session transition"}, 0
				}
			}
		}
		st := m.ensureSessionRuntimeStateLocked(sessionID, now)
		if st == nil {
			block := m.lifecycleEpochExhaustedBlockLocked(sessionID)
			m.mu.Unlock()
			return block, 0
		}
		if block := m.sessionDispatchBlockLocked(st, now); block != nil {
			block.SessionID = sessionID
			m.mu.Unlock()
			return block, 0
		}
		expectation, block := m.registerTransitionExpectationLocked(sessionID, req, now)
		if block != nil {
			m.mu.Unlock()
			return block, 0
		}
		intent := classifyExecutionIntent(role, req)
		expectationKind := transitionExpectationKind("")
		if expectation != nil {
			expectation.ExecutionIntent = intent
			expectationKind = expectation.ExpectationKind
		}
		st.setTransportStateLocked(transportStateOccupied)
		st.setExecutionStateLocked(executionStateDispatching)
		st.BusyKnown = false
		st.Pending = &sessionPendingRequest{RequestID: strings.TrimSpace(req.RequestID), LifecycleEpoch: st.LifecycleEpoch, Action: strings.Trim(strings.TrimSpace(req.Tool)+"/"+strings.TrimSpace(req.Action), "/"), ExecutionIntent: intent, ExpectationKind: expectationKind, SessionEffect: requestSessionEffect(req), StartedAt: now, SAPActionDispatchTracked: tracksSAPActionDispatch(req)}
		st.UpdatedAt = now
		st.LastWorkerRole = strings.TrimSpace(role)
		st.LastWorkerAction = strings.TrimSpace(req.Tool + "/" + req.Action)
		st.LastRequestID = strings.TrimSpace(req.RequestID)
		st.LastExecutionIntent = intent
		st.LastExpectationKind = expectationKind
		st.LastDispatchAccepted = false
		st.LastWorkerError = ""
		st.LastWaitState = ""
		st.LastErrorCode = ""
		m.signalSessionStateChangedLocked(st)
		lifecycleEpoch := st.LifecycleEpoch
		m.mu.Unlock()
		return nil, lifecycleEpoch
	}
}

func (m *sessionManager) markWorkerDispatchStarted(sessionID, requestID string, workerPID int) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" || strings.TrimSpace(requestID) == "" || workerPID <= 0 {
		return
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil || st.Retired || st.DeleteAfterFinal || st.Pending == nil || st.Pending.RequestID != requestID || st.Pending.LifecycleEpoch != st.LifecycleEpoch {
		return
	}
	st.Pending.WorkerPID = workerPID
	st.LastWorkerPID = workerPID
	st.UpdatedAt = now
}

func (m *sessionManager) markSAPActionDispatched(sessionID, requestID string) {
	sessionID = canonicalSessionIDInput(sessionID)
	requestID = strings.TrimSpace(requestID)
	if sessionID == "" || requestID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil || st.Retired || st.DeleteAfterFinal || st.Pending == nil || st.Pending.RequestID != requestID || st.Pending.LifecycleEpoch != st.LifecycleEpoch || !st.Pending.SAPActionDispatchTracked {
		return
	}
	st.Pending.SAPActionDispatched = true
	st.UpdatedAt = time.Now()
}

func (m *sessionManager) markWorkerDispatchForegroundTimeout(sessionID, role string, req pipeWorkerRequest) bool {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" || sessionWorkerGateBypass(role, req) {
		return false
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil || st.Pending == nil || st.Pending.RequestID != req.RequestID || st.Pending.LifecycleEpoch != st.LifecycleEpoch {
		return false
	}
	if st.Retired || st.DeleteAfterFinal {
		logStaleSessionWrite("worker_timeout", sessionID, req.RequestID, st.Pending.LifecycleEpoch, st.LifecycleEpoch)
		return false
	}
	if st.Pending.ForegroundTimedOut {
		return true
	}
	st.Pending.ForegroundTimedOut = true
	st.UpdatedAt = now
	if !writeOpPolicy(role, req) {
		st.LastWaitState = "worker_timeout"
		st.LastErrorCode = "worker_timeout"
		return true
	}
	if st.Pending.SAPActionDispatchTracked && !st.Pending.SAPActionDispatched {
		st.LastWorkerRole = strings.TrimSpace(role)
		st.LastWorkerAction = strings.Trim(strings.TrimSpace(req.Tool)+"/"+strings.TrimSpace(req.Action), "/")
		st.LastWorkerError = "worker foreground timeout before SAP action dispatch"
		st.LastWaitState = "worker_timeout"
		st.LastErrorCode = "worker_timeout"
		slog.Warn("worker foreground timed out before SAP action dispatch; final completion remains pending",
			"session_id", sessionID,
			"request_id", req.RequestID,
			"action", st.LastWorkerAction,
			"worker_pid", st.Pending.WorkerPID,
		)
		return true
	}
	st.setExecutionStateLocked(executionStateDispatchedUnknown)
	st.UnsafeUntilVerified = true
	st.ReadinessProbeRequired = true
	st.BusyKnown = false
	st.LastWorkerRole = strings.TrimSpace(role)
	st.LastWorkerAction = strings.Trim(strings.TrimSpace(req.Tool)+"/"+strings.TrimSpace(req.Action), "/")
	st.LastWorkerError = "worker foreground timeout after dispatch"
	st.LastWaitState = actionStateDispatchedUnknown
	st.LastErrorCode = actionStateDispatchedUnknown
	slog.Warn("worker dispatch foreground timed out; final completion remains pending",
		"session_id", sessionID,
		"request_id", req.RequestID,
		"action", st.LastWorkerAction,
		"worker_pid", st.Pending.WorkerPID,
	)
	return true
}

// completeWorkerDispatch is the sole owner of final dispatch completion.
func (m *sessionManager) completeWorkerDispatch(sessionID, role string, req pipeWorkerRequest, lifecycleEpoch uint64, call pipeWorkerCallResult, err error, foregroundTimedOut bool) (debuggerCandidateVerificationReservation, bool) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return debuggerCandidateVerificationReservation{}, false
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil {
		logStaleSessionWrite("worker_final", sessionID, req.RequestID, lifecycleEpoch, 0)
		return debuggerCandidateVerificationReservation{}, false
	}
	if lifecycleEpoch == 0 || st.LifecycleEpoch != lifecycleEpoch {
		logStaleSessionWrite("worker_final", sessionID, req.RequestID, lifecycleEpoch, st.LifecycleEpoch)
		return debuggerCandidateVerificationReservation{}, false
	}
	if req.Tool == "session" && req.Action == "busy" {
		if st.Retired || st.DeleteAfterFinal {
			logStaleSessionWrite("worker_final", sessionID, req.RequestID, lifecycleEpoch, st.LifecycleEpoch)
			return debuggerCandidateVerificationReservation{}, false
		}
		m.recordWorkerBusyVerificationLocked(st, role, call, err, now, false)
		return debuggerCandidateVerificationReservation{}, false
	}
	if sessionWorkerGateBypass(role, req) {
		return debuggerCandidateVerificationReservation{}, false
	}
	pending := st.Pending
	if pending == nil || pending.RequestID != req.RequestID {
		expectedLifecycle := uint64(0)
		activeRequestID := ""
		if pending != nil {
			expectedLifecycle = pending.LifecycleEpoch
			activeRequestID = pending.RequestID
		}
		logStaleSessionWrite("worker_final", sessionID, req.RequestID, expectedLifecycle, st.LifecycleEpoch,
			"active_request_id", activeRequestID)
		return debuggerCandidateVerificationReservation{}, false
	}
	if pending.LifecycleEpoch == 0 || pending.LifecycleEpoch != lifecycleEpoch || pending.LifecycleEpoch != st.LifecycleEpoch {
		logStaleSessionWrite("worker_final", sessionID, req.RequestID, pending.LifecycleEpoch, st.LifecycleEpoch)
		return debuggerCandidateVerificationReservation{}, false
	}
	if st.Retired || st.DeleteAfterFinal {
		st.Pending = nil
		m.signalSessionStateChangedLocked(st)
		m.finalizeRetiredSessionStateLocked(sessionID, st)
		slog.Info("retired session worker final settled without state mutation",
			"session_id", sessionID,
			"request_id", req.RequestID,
			"lifecycle_epoch", st.LifecycleEpoch)
		return debuggerCandidateVerificationReservation{}, false
	}
	defer m.signalSessionStateChangedLocked(st)
	if dispatched, ok := boolFromMap(call.Response.Data, "sap_action_dispatched"); ok && pending.SAPActionDispatchTracked {
		pending.SAPActionDispatched = dispatched
	}
	defer m.deleteRetiredSessionAfterFinalLocked(sessionID, st)
	pending.ForegroundTimedOut = pending.ForegroundTimedOut || foregroundTimedOut
	pending.LateCompletion = pending.ForegroundTimedOut
	st.EvidenceAfter = operationEvidence(call.Response.Data)
	workerPID := pending.WorkerPID
	if workerPID <= 0 {
		workerPID = call.PID
	}
	st.LastWorkerPID = workerPID
	writeRequest := writeOpPolicy(role, req)
	failedBeforeDispatch := workerDispatchFailedBeforeDispatch(call, err)
	actionMayHaveDispatched := !pending.SAPActionDispatchTracked || pending.SAPActionDispatched
	if pending.ForegroundTimedOut && writeRequest && actionMayHaveDispatched {
		slog.Warn("write operation timed out with possible SAP action dispatch, entering dispatched_unknown",
			"session_id", sessionID,
			"request_id", req.RequestID,
			"action", pending.Action,
			"evidence_before", st.EvidenceBefore,
			"evidence_after", st.EvidenceAfter,
			"sap_action_dispatched", pending.SAPActionDispatched)
		st.setExecutionStateLocked(executionStateDispatchedUnknown)
		st.UnsafeUntilVerified = true
		st.ReadinessProbeRequired = true
		st.BusyKnown = false
	}
	st.Pending = nil
	st.setTransportStateLocked(transportStateIdle)
	st.UpdatedAt = now
	st.LastWorkerRole = strings.TrimSpace(role)
	st.LastWorkerAction = strings.Trim(strings.TrimSpace(req.Tool)+"/"+strings.TrimSpace(req.Action), "/")
	st.LastWaitState = strings.TrimSpace(call.Response.WaitState)
	st.LastErrorCode = strings.TrimSpace(call.Response.ErrorCode)
	st.LastWorkerError = strings.TrimSpace(call.Response.Message)
	if err != nil {
		st.LastWorkerError = strings.TrimSpace(err.Error())
		st.BusyKnown = false
		st.LastWaitState = "worker_dispatch_failed"
		st.LastErrorCode = "pipe_worker_failed"
		switch {
		case pending.ForegroundTimedOut && !actionMayHaveDispatched:
			st.setExecutionStateLocked(executionStateCompleted)
		case pending.ForegroundTimedOut:
		case failedBeforeDispatch:
			st.setExecutionStateLocked(executionStateCompleted)
		case writeRequest:
			slog.Warn("write operation failed after worker started, entering dispatched_unknown",
				"session_id", sessionID,
				"request_id", req.RequestID,
				"action", pending.Action,
				"evidence_before", st.EvidenceBefore,
				"call_started", call.Started,
				"error", err)
			st.setExecutionStateLocked(executionStateDispatchedUnknown)
			st.UnsafeUntilVerified = true
			st.ReadinessProbeRequired = true
		case call.Started:
			slog.Warn("operation failed after worker started, entering dispatched_unknown",
				"session_id", sessionID,
				"request_id", req.RequestID,
				"action", pending.Action,
				"error", err)
			st.setExecutionStateLocked(executionStateDispatchedUnknown)
		}
		m.resolveTransitionAfterWorkerFinalLocked(st, req, call, err, now)
		if workerDispatchFailedBeforeDispatch(call, err) {
			m.finishTransitionLocked(req, transitionStateDispatchFailed, "")
		}
		slog.Warn("worker dispatch completed with transport error",
			"session_id", sessionID,
			"request_id", req.RequestID,
			"action", pending.Action,
			"late_completion", pending.LateCompletion,
			"error", err,
		)
		return m.reserveDebuggerCandidateVerificationLocked(sessionID, st, now, debuggerCandidateVerificationReservationOptions{})
	}
	if pending.ForegroundTimedOut && !actionMayHaveDispatched {
		st.setExecutionStateLocked(executionStateCompleted)
		st.UnsafeUntilVerified = false
	} else if !pending.ForegroundTimedOut {
		if failedBeforeDispatch {
			st.setExecutionStateLocked(executionStateCompleted)
		} else if writeRequest && actionMayHaveDispatched && !call.Response.Success {
			st.setExecutionStateLocked(executionStateDispatchedUnknown)
			st.UnsafeUntilVerified = true
			st.ReadinessProbeRequired = true
		} else {
			st.setExecutionStateLocked(executionStateCompleted)
		}
	}
	if writeRequest {
		st.BusyKnown = false
		st.ReadinessProbeRequired = true
	} else if !call.Response.Success {
		st.BusyKnown = false
	} else if !st.UnsafeUntilVerified {
		st.ReadinessProbeRequired = true
	}
	m.resolveTransitionAfterWorkerFinalLocked(st, req, call, nil, now)
	if workerDispatchFailedBeforeDispatch(call, nil) {
		m.finishTransitionLocked(req, transitionStateDispatchFailed, "")
	}
	slog.Info("worker dispatch final completion recorded",
		"session_id", sessionID,
		"request_id", req.RequestID,
		"action", pending.Action,
		"worker_pid", workerPID,
		"foreground_timed_out", pending.ForegroundTimedOut,
		"late_completion", pending.LateCompletion,
		"success", call.Response.Success,
	)
	return m.reserveDebuggerCandidateVerificationLocked(sessionID, st, now, debuggerCandidateVerificationReservationOptions{})
}

func workerDispatchFailedBeforeDispatch(call pipeWorkerCallResult, err error) bool {
	if !call.Started {
		return true
	}
	if err != nil {
		return false
	}
	if accepted, ok := boolFromMap(call.Response.Data, "dispatch_accepted"); ok && !accepted {
		return true
	}
	if dispatched, ok := boolFromMap(call.Response.Data, "sap_action_dispatched"); ok && !dispatched {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(call.Response.WaitState), "invalid_request") ||
		strings.EqualFold(strings.TrimSpace(call.Response.ErrorCode), "missing_required")
}

func (m *sessionManager) beginWorkerBusyVerification(sessionID, requestID string) uint64 {
	sessionID = canonicalSessionIDInput(sessionID)
	requestID = strings.TrimSpace(requestID)
	if sessionID == "" || requestID == "" {
		return 0
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.ensureSessionRuntimeStateLocked(sessionID, now)
	if st == nil {
		return 0
	}
	generation, ok := m.nextMonotonicCounterLocked("busy_probe_generation", &m.nextBusyProbeGeneration)
	if !ok {
		m.recordBusyProbeCounterExhaustionLocked(st, now)
		return 0
	}
	st.BusyProbeGeneration = generation
	st.BusyProbeRequestID = requestID
	st.BusyProbeLifecycleEpoch = st.LifecycleEpoch
	st.UpdatedAt = now
	return generation
}

func (m *sessionManager) beginPollingWorkerBusyVerification(sessionID, requestID string) uint64 {
	sessionID = canonicalSessionIDInput(sessionID)
	requestID = strings.TrimSpace(requestID)
	if sessionID == "" || requestID == "" {
		return 0
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil || st.Retired || st.DeleteAfterFinal || st.Pending != nil ||
		st.TransportState == transportStateOccupied || st.TransportState == transportStatePending ||
		st.DebuggerVerifyInFlight || strings.TrimSpace(st.BusyProbeRequestID) != "" {
		return 0
	}
	generation, ok := m.nextMonotonicCounterLocked("busy_probe_generation", &m.nextBusyProbeGeneration)
	if !ok {
		m.recordBusyProbeCounterExhaustionLocked(st, now)
		return 0
	}
	st.BusyProbeGeneration = generation
	st.BusyProbeRequestID = requestID
	st.BusyProbeLifecycleEpoch = st.LifecycleEpoch
	st.UpdatedAt = now
	return generation
}

func (m *sessionManager) recordBusyProbeCounterExhaustionLocked(st *sessionRuntimeState, now time.Time) {
	if st == nil {
		return
	}
	st.BusyKnown = false
	st.ReadinessProbeRequired = true
	st.LastReadProbeAction = "session/busy"
	st.LastReadProbeMissingKey = "busy"
	st.LastWaitState = "busy_probe_generation_exhausted"
	st.LastErrorCode = "busy_probe_generation_exhausted"
	st.LastWorkerError = "Busy probe generation space is exhausted; refusing verification to avoid generation reuse"
	st.UpdatedAt = now
	slog.Error("Busy probe generation exhausted; verification refused",
		"session_id", st.SessionID,
		"wait_state", st.LastWaitState,
		"error_code", st.LastErrorCode,
		"counter_exhausted", true,
	)
}

func (m *sessionManager) markWorkerBusyVerificationForegroundTimeout(sessionID, role, requestID string, generation uint64) bool {
	sessionID = canonicalSessionIDInput(sessionID)
	requestID = strings.TrimSpace(requestID)
	if sessionID == "" || requestID == "" || generation == 0 {
		return false
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil {
		logStaleSessionWrite("busy_probe_timeout", sessionID, requestID, 0, 0, "expected_generation", generation)
		return false
	}
	if st.BusyProbeRequestID != requestID || st.BusyProbeGeneration != generation || st.BusyProbeLifecycleEpoch != st.LifecycleEpoch {
		logStaleSessionWrite("busy_probe_timeout", sessionID, requestID, st.BusyProbeLifecycleEpoch, st.LifecycleEpoch,
			"expected_generation", generation, "actual_generation", st.BusyProbeGeneration,
			"active_request_id", st.BusyProbeRequestID)
		return false
	}
	if st.Retired || st.DeleteAfterFinal {
		logStaleSessionWrite("busy_probe_timeout", sessionID, requestID, st.BusyProbeLifecycleEpoch, st.LifecycleEpoch,
			"expected_generation", generation, "actual_generation", st.BusyProbeGeneration)
		return false
	}
	st.BusyKnown = false
	st.ReadinessProbeRequired = true
	st.LastReadProbeRole = strings.TrimSpace(role)
	st.LastReadProbeAction = "session/busy"
	st.LastReadProbeMissingKey = "busy"
	st.UpdatedAt = now
	slog.Warn("worker Busy verification foreground timed out; final completion remains pending",
		"session_id", sessionID,
		"role", role,
		"request_id", requestID,
		"generation", generation,
	)
	return true
}

func (m *sessionManager) completeWorkerBusyVerification(sessionID, role, requestID string, generation uint64, call pipeWorkerCallResult, err error) (debuggerCandidateVerificationReservation, bool) {
	sessionID = canonicalSessionIDInput(sessionID)
	requestID = strings.TrimSpace(requestID)
	if sessionID == "" || requestID == "" || generation == 0 {
		return debuggerCandidateVerificationReservation{}, false
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil {
		logStaleSessionWrite("busy_probe_final", sessionID, requestID, 0, 0, "expected_generation", generation)
		return debuggerCandidateVerificationReservation{}, false
	}
	if st.BusyProbeRequestID != requestID || st.BusyProbeGeneration != generation || st.BusyProbeLifecycleEpoch != st.LifecycleEpoch {
		logStaleSessionWrite("busy_probe_final", sessionID, requestID, st.BusyProbeLifecycleEpoch, st.LifecycleEpoch,
			"expected_generation", generation, "actual_generation", st.BusyProbeGeneration,
			"active_request_id", st.BusyProbeRequestID)
		return debuggerCandidateVerificationReservation{}, false
	}
	if st.Retired || st.DeleteAfterFinal {
		st.BusyProbeRequestID = ""
		st.BusyProbeLifecycleEpoch = 0
		m.signalSessionStateChangedLocked(st)
		m.finalizeRetiredSessionStateLocked(sessionID, st)
		slog.Info("retired session Busy final settled without state mutation",
			"session_id", sessionID,
			"request_id", requestID,
			"lifecycle_epoch", st.LifecycleEpoch,
			"generation", generation)
		return debuggerCandidateVerificationReservation{}, false
	}
	provedIdle := workerBusyVerificationProvedIdle(call, err)
	m.recordWorkerBusyVerificationLocked(st, role, call, err, now, true)
	reservation := debuggerCandidateVerificationReservation{}
	reserved := false
	if provedIdle {
		reservation, reserved = m.reserveDebuggerCandidateVerificationLocked(sessionID, st, now, debuggerCandidateVerificationReservationOptions{
			completingBusyProbeRequestID: requestID,
			requireBusyFalse:             true,
		})
	}
	st.BusyProbeRequestID = ""
	st.BusyProbeLifecycleEpoch = 0
	m.signalSessionStateChangedLocked(st)
	m.deleteRetiredSessionAfterFinalLocked(sessionID, st)
	return reservation, reserved
}

func (m *sessionManager) recordWorkerBusyVerificationLocked(st *sessionRuntimeState, role string, call pipeWorkerCallResult, err error, now time.Time, clearUnsafe bool) {
	st.LastReadProbeRole = strings.TrimSpace(role)
	st.LastReadProbeAction = "session/busy"
	st.UpdatedAt = now
	if err != nil || !call.Response.Success {
		st.BusyKnown = false
		st.LastReadProbeMissingKey = "busy"
		slog.Warn("session Busy property verification failed",
			"session_id", st.SessionID,
			"role", role,
			"wait_state", call.Response.WaitState,
			"error_code", call.Response.ErrorCode,
			"error", err,
		)
		return
	}
	busy, ok := boolFromMap(call.Response.Data, "busy")
	if !ok {
		st.BusyKnown = false
		st.LastReadProbeMissingKey = "busy"
		slog.Warn("session Busy property missing from worker response", "session_id", st.SessionID, "role", role)
		return
	}
	st.Busy = busy
	st.BusyKnown = true
	st.EvidenceAfter = operationEvidence(call.Response.Data)
	st.LastReadProbeMissingKey = ""
	slog.Info("session Busy property recorded", "session_id", st.SessionID, "role", role, "busy", busy)
	if busy {
		return
	}
	if clearUnsafe {
		m.clearUnsafeIfBusyFalseLocked(st, now)
	}
}

func (m *sessionManager) sessionStateSnapshot(sessionID string) map[string]interface{} {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return nil
	}
	now := time.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.sessionStates[sessionID]
	if st == nil {
		return map[string]interface{}{
			"session_id":            sessionID,
			"busy_known":            false,
			"transport_state":       transportStateIdle,
			"execution_state":       executionStateCompleted,
			"routing_state":         routingStateNormal,
			"unsafe_until_verified": false,
			"verification_required": false,
		}
	}
	snapshot := st.snapshotLocked(now)
	for _, expectation := range m.transitionExpectations {
		if expectation == nil || (expectation.SourceSessionID != sessionID && expectation.CandidateSessionID != sessionID) {
			continue
		}
		snapshot["transition"] = transitionExpectationMap(expectation)
		break
	}
	return snapshot
}

func executionIntentHasSessionTransition(intent executionIntent) bool {
	switch intent {
	case executionIntentMayCreateSession, executionIntentMayEnterDebugger, executionIntentMayChangeActivity:
		return true
	default:
		return false
	}
}

// executionWaitSnapshot returns coordinator-owned lifecycle evidence only when
// an execution-capable action is pending or has a stable transition outcome.
func (m *sessionManager) executionWaitSnapshot(sessionID string) (map[string]interface{}, bool) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return nil, false
	}
	now := time.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.sessionStates[sessionID]
	if st == nil {
		return nil, false
	}

	var expectation *sessionTransitionExpectation
	expectationScore := -1
	for _, candidate := range m.transitionExpectations {
		if candidate == nil || (candidate.SourceSessionID != sessionID && candidate.CandidateSessionID != sessionID) {
			continue
		}
		score := 0
		if st.LastRequestID != "" && candidate.RequestID == st.LastRequestID {
			score += 4
		}
		if candidate.State == transitionStatePending || candidate.State == transitionStateVerifying {
			score += 2
		}
		if candidate.SourceSessionID == sessionID {
			score++
		}
		if score > expectationScore {
			expectation = candidate
			expectationScore = score
		}
	}

	intent := st.LastExecutionIntent
	expectationKind := st.LastExpectationKind
	requestID := st.LastRequestID
	dispatchAccepted := st.LastDispatchAccepted
	workerPID := st.LastWorkerPID
	if st.Pending != nil {
		intent = st.Pending.ExecutionIntent
		expectationKind = st.Pending.ExpectationKind
		requestID = st.Pending.RequestID
		dispatchAccepted = st.Pending.DispatchAccepted
		workerPID = st.Pending.WorkerPID
	}
	if expectation != nil {
		intent = expectation.ExecutionIntent
		expectationKind = expectation.ExpectationKind
		if expectation.RequestID != "" {
			requestID = expectation.RequestID
		}
		dispatchAccepted = dispatchAccepted || expectation.DispatchStarted
	}

	operationState := st.ExecutionState
	waitState := ""
	errorCode := ""
	message := ""
	resultSessionID := sessionID
	actionResultUnknown := false
	success := true
	retrySafe := false

	expectationResult := ""
	expectationState := ""
	if expectation != nil {
		expectationResult = expectation.Result
		expectationState = expectation.State
		if expectation.ResultSessionID != "" {
			resultSessionID = expectation.ResultSessionID
		}
	}
	switch {
	case expectationState == transitionStateDispatchFailed || expectationResult == "action_not_dispatched":
		waitState = "action_not_dispatched"
		errorCode = "action_not_dispatched"
		message = "The execution action was not accepted by the SAP worker."
		operationState = "action_not_dispatched"
		success = false
		retrySafe = true
	case expectationResult == transitionResultDebuggerSessionReady:
		waitState = "debugger_handoff_verified"
		message = "A verified debugger session now owns the execution workflow."
		operationState = transitionResultDebuggerSessionReady
		actionResultUnknown = true
	case (expectationResult == transitionResultDispatchedUnknown || st.ExecutionState == executionStateDispatchedUnknown) && executionIntentHasSessionTransition(intent):
		waitState = "debugger_action_pending"
		errorCode = transitionResultDispatchedUnknown
		message = "The execution action was dispatched, but its session transition is not yet verified."
		operationState = transitionResultDispatchedUnknown
		actionResultUnknown = true
	case (st.Pending != nil && executionIntentHasSessionTransition(intent)) ||
		(expectation != nil && executionIntentHasSessionTransition(intent) && (expectationState == transitionStatePending || expectationState == transitionStateVerifying)):
		waitState = "debugger_action_pending"
		message = "The execution-capable action is still pending lifecycle resolution."
		actionResultUnknown = dispatchAccepted
	default:
		return nil, false
	}

	state := st.snapshotLocked(now)
	if expectation != nil {
		state["transition"] = transitionExpectationMap(expectation)
	}
	data := newSessionDiagnosticMap("coordinator_state", canonicalSessionIDInput(resultSessionID), waitState, errorCode, message, dispatchAccepted, state)
	if resultSessionID == "" {
		delete(data, "session_id")
	}
	data["success"] = success
	responseSourceSessionID := sessionID
	if waitState == "debugger_exited" && resultSessionID != "" {
		responseSourceSessionID = canonicalSessionIDInput(resultSessionID)
	}
	data["source_session_id"] = responseSourceSessionID
	data["stage"] = "execution_transition_state"
	data["operation_state"] = operationState
	data["retry_safe"] = retrySafe
	data["request_id"] = requestID
	data["worker_pid"] = workerPID
	data["lifecycle_epoch"] = st.LifecycleEpoch
	data["execution_intent"] = intent
	data["expectation_kind"] = expectationKind
	data["topology_count"] = m.prevSessionCount
	data["action_result_unknown"] = actionResultUnknown
	if resultSessionID != "" && waitState == "debugger_handoff_verified" {
		data["result_session_id"] = canonicalSessionIDInput(resultSessionID)
	}
	if waitState == "debugger_handoff_verified" && resultSessionID != "" {
		data["debug_session_id"] = canonicalSessionIDInput(resultSessionID)
	}
	return data, true
}

func (m *sessionManager) transitionOutcomeLocked(requestID string) (sessionTransitionOutcome, bool) {
	expectation := m.transitionExpectations[strings.TrimSpace(requestID)]
	if expectation == nil {
		return sessionTransitionOutcome{}, false
	}
	return sessionTransitionOutcome{
		TransitionID:    expectation.TransitionID,
		TransitionType:  expectation.TransitionType,
		ExecutionIntent: expectation.ExecutionIntent,
		ExpectationKind: expectation.ExpectationKind,
		RequestID:       expectation.RequestID,
		SourceSessionID: expectation.SourceSessionID,
		State:           expectation.State,
		Result:          expectation.Result,
		ResultSessionID: expectation.ResultSessionID,
	}, true
}

func (m *sessionManager) debuggerHandoffWaiter(requestID string) <-chan sessionTransitionOutcome {
	m.mu.RLock()
	defer m.mu.RUnlock()
	expectation := m.transitionExpectations[strings.TrimSpace(requestID)]
	if expectation == nil || expectation.TransitionType != transitionTypeDebuggerHandoff {
		return nil
	}
	return expectation.handoffVerified
}

func (m *sessionManager) transitionExpectationSnapshot(requestID string) map[string]interface{} {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	expectation := m.transitionExpectations[requestID]
	if expectation == nil {
		return nil
	}
	return transitionExpectationMap(expectation)
}

func transitionExpectationMap(expectation *sessionTransitionExpectation) map[string]interface{} {
	if expectation == nil {
		return nil
	}
	out := map[string]interface{}{
		"transition_id":            expectation.TransitionID,
		"transition_type":          expectation.TransitionType,
		"transition_result":        expectation.Result,
		"execution_intent":         expectation.ExecutionIntent,
		"expectation_kind":         expectation.ExpectationKind,
		"tool":                     expectation.Tool,
		"action":                   expectation.Action,
		"source_session_id":        expectation.SourceSessionID,
		"baseline_lifecycle_epoch": expectation.BaselineLifecycleEpoch,
		"baseline_topology_count":  expectation.BaselineTopologyCount,
		"dispatch_started":         expectation.DispatchStarted,
		"transition_state":         expectation.State,
	}
	if expectation.RequestID != "" {
		out["request_id"] = expectation.RequestID
	}
	if !expectation.DispatchStartedAt.IsZero() {
		out["dispatch_started_at"] = expectation.DispatchStartedAt.Format(time.RFC3339Nano)
	}
	if expectation.CandidateSessionID != "" {
		out["candidate_session_id"] = expectation.CandidateSessionID
	}
	if expectation.ResultSessionID != "" {
		out["result_session_id"] = expectation.ResultSessionID
	}
	return out
}

func (m *sessionManager) transitionOutcome(requestID string) (sessionTransitionOutcome, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.transitionOutcomeLocked(requestID)
}

func (m *sessionManager) consumeTransitionOutcomeLocked(requestID string) (sessionTransitionOutcome, bool) {
	outcome, ok := m.transitionOutcomeLocked(requestID)
	if !ok || outcome.State == transitionStatePending {
		return outcome, ok
	}
	delete(m.transitionExpectations, strings.TrimSpace(requestID))
	return outcome, true
}

func (m *sessionManager) resolveTransitionUnresolved(requestID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	expectation := m.transitionExpectations[strings.TrimSpace(requestID)]
	if expectation == nil || expectation.State != transitionStatePending {
		return
	}
	expectation.State = transitionStateUnresolved
	m.recordTransitionTombstoneLocked(expectation)
	delete(m.connectionTransitionLeases, expectation.ConnectionID)
	close(expectation.leaseDone)
}

func (m *sessionManager) waitTransitionOutcome(ctx context.Context, requestID string) (sessionTransitionOutcome, bool) {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		return sessionTransitionOutcome{}, false
	}
	for {
		m.mu.RLock()
		expectation := m.transitionExpectations[requestID]
		if expectation == nil {
			m.mu.RUnlock()
			return sessionTransitionOutcome{}, false
		}
		leaseDone := expectation.leaseDone
		terminal := expectation.State != transitionStatePending
		if terminal {
			m.mu.RUnlock()
			m.mu.Lock()
			outcome, ok := m.consumeTransitionOutcomeLocked(requestID)
			m.mu.Unlock()
			return outcome, ok
		}
		m.mu.RUnlock()
		select {
		case <-leaseDone:
		case <-ctx.Done():
			m.resolveTransitionUnresolved(requestID)
		}
	}
}

func (m *sessionManager) ensureSessionRuntimeStateLocked(sessionID string, now time.Time) *sessionRuntimeState {
	if m.sessionStates == nil {
		m.sessionStates = make(map[string]*sessionRuntimeState)
	}
	st := m.sessionStates[sessionID]
	if st == nil {
		st = m.newSessionRuntimeStateLocked(sessionID, now)
	}
	return st
}

func (m *sessionManager) newSessionRuntimeStateLocked(sessionID string, now time.Time) *sessionRuntimeState {
	lifecycleEpoch, ok := m.nextMonotonicCounterLocked("lifecycle_epoch", &m.nextLifecycleEpoch)
	if !ok {
		return nil
	}
	st := &sessionRuntimeState{
		SessionID:       sessionID,
		TransportState:  transportStateIdle,
		ExecutionState:  executionStateCompleted,
		RoutingState:    routingStateNormal,
		LifecycleEpoch:  lifecycleEpoch,
		UpdatedAt:       now,
		dispatchChanged: make(chan struct{}),
	}
	m.sessionStates[sessionID] = st
	return st
}

func (m *sessionManager) signalSessionStateChangedLocked(st *sessionRuntimeState) {
	if st == nil {
		return
	}
	if st.dispatchChanged != nil {
		close(st.dispatchChanged)
	}
	st.dispatchChanged = make(chan struct{})
}

func logStaleSessionWrite(callback, sessionID, requestID string, expectedLifecycle, actualLifecycle uint64, extra ...interface{}) {
	attrs := []interface{}{
		"callback", callback,
		"session_id", canonicalSessionIDInput(sessionID),
		"request_id", strings.TrimSpace(requestID),
		"expected_lifecycle_epoch", expectedLifecycle,
		"actual_lifecycle_epoch", actualLifecycle,
		"stale_write_rejected", true,
	}
	attrs = append(attrs, extra...)
	slog.Warn("stale session callback rejected", attrs...)
}

func (m *sessionManager) nextMonotonicCounterLocked(counterName string, counter *uint64) (uint64, bool) {
	if counter != nil && *counter != ^uint64(0) {
		*counter = *counter + 1
		return *counter, true
	}
	if m.counterExhaustedAt == nil {
		m.counterExhaustedAt = make(map[string]time.Time)
	}
	if _, exists := m.counterExhaustedAt[counterName]; !exists {
		exhaustedAt := time.Now()
		m.counterExhaustedAt[counterName] = exhaustedAt
		slog.Error("session manager monotonic counter exhausted",
			"counter", counterName,
			"exhausted_at", exhaustedAt,
		)
	}
	return 0, false
}

func (m *sessionManager) recordDebuggerCounterExhaustionLocked(st *sessionRuntimeState, errorCode, message string, now time.Time) {
	if st == nil {
		return
	}
	st.DebuggerVerified = false
	st.DebuggerVerification = debuggerVerificationExhausted
	st.LastErrorCode = strings.TrimSpace(errorCode)
	st.LastWorkerError = strings.TrimSpace(message)
	st.DebuggerEvidence = map[string]interface{}{
		"failed_at":         now.Format(time.RFC3339Nano),
		"error_code":        st.LastErrorCode,
		"message":           st.LastWorkerError,
		"counter_exhausted": true,
	}
	if st.DebuggerCandidateSource != "" {
		st.DebuggerEvidence["source"] = st.DebuggerCandidateSource
	}
	if !st.DebuggerCandidateAt.IsZero() {
		st.DebuggerEvidence["created_at"] = st.DebuggerCandidateAt.Format(time.RFC3339Nano)
	}
	st.UpdatedAt = now
}

func (m *sessionManager) lifecycleEpochExhaustedBlockLocked(sessionID string) *sessionDispatchBlock {
	state := map[string]interface{}{
		"session_id": sessionID,
		"error_code": "session_lifecycle_epoch_exhausted",
	}
	if exhaustedAt := m.counterExhaustedAt["lifecycle_epoch"]; !exhaustedAt.IsZero() {
		state["counter_exhausted_at"] = exhaustedAt.Format(time.RFC3339Nano)
	}
	return &sessionDispatchBlock{
		SessionID: sessionID,
		WaitState: "session_lifecycle_epoch_exhausted",
		ErrorCode: "session_lifecycle_epoch_exhausted",
		Message:   "Session lifecycle token space is exhausted; refusing a new lifecycle to avoid token reuse.",
		State:     state,
	}
}

func (m *sessionManager) retireSessionRuntimeStateLocked(sessionID string, st *sessionRuntimeState, reason string) {
	if st == nil || st.Retired {
		return
	}
	for key, expectation := range m.transitionExpectations {
		if expectation == nil || (expectation.State != transitionStatePending && expectation.State != transitionStateVerifying) {
			continue
		}
		sourceDestroyed := expectation.SourceSessionID == sessionID
		candidateDestroyed := expectation.CandidateSessionID == sessionID
		if !sourceDestroyed && !candidateDestroyed {
			continue
		}
		expectation.State = transitionStateResolved
		expectation.Result = transitionResultDispatchedUnknown
		if candidateDestroyed && !sourceDestroyed {
			expectation.Result = transitionResultDispatchedUnknown
			if source := m.sessionStates[expectation.SourceSessionID]; source != nil && !source.Retired && !source.DeleteAfterFinal {
				source.setExecutionStateLocked(executionStateDispatchedUnknown)
				source.UnsafeUntilVerified = true
				source.ReadinessProbeRequired = true
			}
		}
		expectation.ResultSessionID = ""
		if expectation.TransitionType == transitionTypeDebuggerHandoff {
			m.removeDebuggerTransitionLocked(key, expectation, nil)
		} else if m.connectionTransitionLeases[expectation.ConnectionID] == expectation {
			delete(m.connectionTransitionLeases, expectation.ConnectionID)
			close(expectation.leaseDone)
		}
		if sourceDestroyed {
			st.setExecutionStateLocked(executionStateCompleted)
		}
	}
	st.Retired = true
	st.setTransportStateLocked(transportStateRetired)
	st.setRoutingStateLocked(routingStateRetired)
	st.UpdatedAt = time.Now()
	if st.Pending != nil || st.BusyProbeRequestID != "" || st.DebuggerVerifyInFlight {
		pendingRequestID := ""
		if st.Pending != nil {
			pendingRequestID = st.Pending.RequestID
		}
		st.DeleteAfterFinal = true
		slog.Info("session state retained until final completion",
			"session_id", sessionID,
			"pending_request_id", pendingRequestID,
			"busy_probe_request_id", st.BusyProbeRequestID,
			"reason", reason,
		)
		return
	}
	m.signalSessionStateChangedLocked(st)
	delete(m.sessionStates, sessionID)
	slog.Info("session runtime state retired", "session_id", sessionID, "reason", reason, "lifecycle_epoch", st.LifecycleEpoch)
}

func (m *sessionManager) deleteRetiredSessionAfterFinalLocked(sessionID string, st *sessionRuntimeState) {
	m.finalizeRetiredSessionStateLocked(sessionID, st)
}

func (m *sessionManager) finalizeRetiredSessionStateLocked(sessionID string, st *sessionRuntimeState) {
	if st == nil || !st.Retired || !st.DeleteAfterFinal || st.Pending != nil || st.BusyProbeRequestID != "" || st.DebuggerVerifyInFlight {
		return
	}
	if m.sessionStates[sessionID] == st {
		m.signalSessionStateChangedLocked(st)
		delete(m.sessionStates, sessionID)
		slog.Info("retired session tombstone finalized after completion", "session_id", sessionID, "lifecycle_epoch", st.LifecycleEpoch)
	}
}

func (m *sessionManager) sessionDispatchBlockLocked(st *sessionRuntimeState, now time.Time) *sessionDispatchBlock {
	if st == nil {
		return nil
	}
	if st.Retired || st.DeleteAfterFinal {
		return &sessionDispatchBlock{
			WaitState: "session_retired",
			ErrorCode: "session_retired",
			Message:   "Session lifecycle has ended; wait for an explicit session_created event before using this session ID again.",
			State:     st.snapshotLocked(now),
		}
	}
	if strings.TrimSpace(st.BusyProbeRequestID) != "" {
		return &sessionDispatchBlock{
			WaitState: "session_busy_verification_pending",
			ErrorCode: "session_busy_verification_pending",
			Message:   "Session is reserved for Busy verification; wait for the probe to finish before dispatching another request.",
			State:     st.snapshotLocked(now),
		}
	}
	if st.DebuggerVerifyInFlight {
		return &sessionDispatchBlock{
			WaitState: "session_verification_pending",
			ErrorCode: "session_verification_pending",
			Message:   "Session is reserved for debugger candidate verification; wait for verification to finish before dispatching another request.",
			State:     st.snapshotLocked(now),
		}
	}
	if st.Pending != nil {
		return &sessionDispatchBlock{
			WaitState: "session_busy",
			ErrorCode: "session_busy",
			Message:   fmt.Sprintf("Session already has request %s (%s) in flight; the server uses single-flight mode and does not queue requests.", st.Pending.RequestID, st.Pending.Action),
			State:     st.snapshotLocked(now),
		}
	}
	if st.TransportState == transportStateOccupied || st.TransportState == transportStatePending {
		// P2 FIX: Provide precise error message distinguishing occupied from other states
		lastAction := st.LastWorkerAction
		if lastAction == "" {
			lastAction = "unknown"
		}
		return &sessionDispatchBlock{
			WaitState: "session_busy",
			ErrorCode: "session_busy",
			Message:   fmt.Sprintf("Session is occupied by another request (last action: %s); the server uses single-flight mode and does not queue requests.", lastAction),
			State:     st.snapshotLocked(now),
		}
	}
	if st.ExecutionState == executionStateDispatchedUnknown || st.UnsafeUntilVerified {
		// P2 FIX: Provide precise error message with recovery instructions
		lastAction := st.LastWorkerAction
		if lastAction == "" {
			lastAction = "unknown"
		}
		return &sessionDispatchBlock{
			WaitState: actionStateUnsafeUntilVerified,
			ErrorCode: actionStateUnsafeUntilVerified,
			Message:   fmt.Sprintf("Session has an action with unknown result (last action: %s). Call check_gui_busy scope=all_sessions or session_manage action=list and operate a verified debugger session if one is reported; do not retry the old session while it remains pending or unverified.", lastAction),
			State:     st.snapshotLocked(now),
		}
	}
	return nil
}

func (m *sessionManager) markWorkerDispatchNotAccepted(sessionID, role string, req pipeWorkerRequest, lifecycleEpoch uint64, waitState, errorCode, message string) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil {
		logStaleSessionWrite("dispatch_not_accepted", sessionID, req.RequestID, lifecycleEpoch, 0)
		return
	}
	if lifecycleEpoch == 0 || st.LifecycleEpoch != lifecycleEpoch {
		logStaleSessionWrite("dispatch_not_accepted", sessionID, req.RequestID, lifecycleEpoch, st.LifecycleEpoch)
		return
	}
	if st.Pending != nil && st.Pending.RequestID == req.RequestID {
		st.Pending = nil
	}
	if st.Retired || st.DeleteAfterFinal {
		m.signalSessionStateChangedLocked(st)
		m.finalizeRetiredSessionStateLocked(sessionID, st)
		slog.Info("retired session rejected dispatch settled without state mutation",
			"session_id", sessionID,
			"request_id", req.RequestID,
			"lifecycle_epoch", st.LifecycleEpoch)
		return
	}
	m.cancelDebuggerHandoffExpectationLocked(req)
	st.setTransportStateLocked(transportStateIdle)
	st.setExecutionStateLocked(executionStateCompleted)
	st.UpdatedAt = now
	st.LastWorkerRole = strings.TrimSpace(role)
	st.LastWorkerAction = strings.TrimSpace(req.Tool + "/" + req.Action)
	st.LastWorkerError = strings.TrimSpace(message)
	st.LastWaitState = strings.TrimSpace(waitState)
	st.LastErrorCode = strings.TrimSpace(errorCode)
	m.finishTransitionLocked(req, transitionStateDispatchFailed, "")
	m.signalSessionStateChangedLocked(st)
	m.deleteRetiredSessionAfterFinalLocked(sessionID, st)
}

func (m *sessionManager) markSessionUnsafeLocked(st *sessionRuntimeState, role, action, message string, now time.Time) {
	if st == nil {
		return
	}
	st.setTransportStateLocked(transportStateIdle)
	st.setExecutionStateLocked(executionStateDispatchedUnknown)
	st.UnsafeUntilVerified = true
	st.ReadinessProbeRequired = true
	st.BusyKnown = false
	st.UpdatedAt = now
	st.LastWorkerRole = strings.TrimSpace(role)
	st.LastWorkerAction = strings.TrimSpace(action)
	st.LastWorkerError = strings.TrimSpace(message)
	st.LastWaitState = actionStateUnsafeUntilVerified
	st.LastErrorCode = actionStateDispatchedUnknown
	m.signalSessionStateChangedLocked(st)
}

func (st *sessionRuntimeState) setTransportStateLocked(state string) {
	if st == nil {
		return
	}
	st.TransportState = state
}

func (st *sessionRuntimeState) setExecutionStateLocked(state string) {
	if st == nil {
		return
	}
	st.ExecutionState = state
}

func (st *sessionRuntimeState) setRoutingStateLocked(state string) {
	if st != nil {
		st.RoutingState = state
	}
}

func (st *sessionRuntimeState) snapshotLocked(_ time.Time) map[string]interface{} {
	out := map[string]interface{}{
		"session_id":            st.SessionID,
		"transport_state":       firstNonEmpty(st.TransportState, transportStateIdle),
		"execution_state":       firstNonEmpty(st.ExecutionState, executionStateCompleted),
		"routing_state":         firstNonEmpty(st.RoutingState, routingStateNormal),
		"unsafe_until_verified": st.UnsafeUntilVerified,
		"verification_required": st.UnsafeUntilVerified || st.ReadinessProbeRequired,
	}
	if st.LifecycleEpoch > 0 {
		out["lifecycle_epoch"] = st.LifecycleEpoch
	}
	if st.EventWorkerEpoch != "" {
		out["event_worker_epoch"] = st.EventWorkerEpoch
		out["last_event_sequence"] = st.LastEventSequence
		out["event_gap_count"] = st.EventGapCount
		out["event_reconcile_required"] = st.EventReconcileRequired
	}
	out["identity_verified"] = st.IdentityVerified
	if st.SystemSessionID != "" {
		out["system_session_id"] = st.SystemSessionID
		out["session_number"] = st.SessionNumber
	}
	if len(st.EvidenceBefore) > 0 {
		out["evidence_before"] = cloneMap(st.EvidenceBefore)
	}
	if len(st.EvidenceAfter) > 0 {
		out["evidence_after"] = cloneMap(st.EvidenceAfter)
	}
	if st.LastEvent != "" {
		out["last_event"] = st.LastEvent
		out["last_event_at"] = formatOptionalTime(st.LastEventAt)
	}
	if st.LastProgressText != "" || st.LastProgressPercentage != 0 {
		out["last_progress"] = map[string]interface{}{
			"percentage": st.LastProgressPercentage,
			"text":       st.LastProgressText,
		}
	}
	if st.Retired {
		out["retired"] = true
	}
	out["busy_known"] = st.BusyKnown
	if st.BusyKnown {
		out["busy"] = st.Busy
	}
	if st.UnsafeUntilVerified {
		out["exclusive"] = true
	}
	if st.Pending != nil {
		out["pending"] = map[string]interface{}{
			"request_id":                  st.Pending.RequestID,
			"lifecycle_epoch":             st.Pending.LifecycleEpoch,
			"action":                      st.Pending.Action,
			"execution_intent":            st.Pending.ExecutionIntent,
			"expectation_kind":            st.Pending.ExpectationKind,
			"worker_pid":                  st.Pending.WorkerPID,
			"started_at":                  st.Pending.StartedAt.Format(time.RFC3339Nano),
			"foreground_timed_out":        st.Pending.ForegroundTimedOut,
			"late_completion":             st.Pending.LateCompletion,
			"sap_action_dispatch_tracked": st.Pending.SAPActionDispatchTracked,
			"sap_action_dispatched":       st.Pending.SAPActionDispatched,
			"dispatch_accepted":           st.Pending.DispatchAccepted,
		}
	}
	if st.ReadinessProbeRequired {
		out["readiness_probe_required"] = true
	}
	if st.BusyProbeRequestID != "" {
		out["busy_probe_request_id"] = st.BusyProbeRequestID
		out["busy_probe_generation"] = st.BusyProbeGeneration
		out["busy_probe_lifecycle_epoch"] = st.BusyProbeLifecycleEpoch
	}
	if !st.UpdatedAt.IsZero() {
		out["updated_at"] = st.UpdatedAt.Format(time.RFC3339Nano)
	}
	if st.LastWorkerRole != "" {
		out["last_worker_role"] = st.LastWorkerRole
	}
	if st.LastWorkerAction != "" {
		out["last_worker_action"] = st.LastWorkerAction
	}
	if st.LastWorkerPID > 0 {
		out["last_worker_pid"] = st.LastWorkerPID
	}
	if st.LastRequestID != "" {
		out["last_request_id"] = st.LastRequestID
		out["last_dispatch_accepted"] = st.LastDispatchAccepted
	}
	if st.LastExecutionIntent != "" {
		out["last_execution_intent"] = st.LastExecutionIntent
	}
	if st.LastExpectationKind != "" {
		out["last_expectation_kind"] = st.LastExpectationKind
	}
	if st.LastWorkerError != "" {
		out["last_worker_error"] = st.LastWorkerError
	}
	if st.LastWaitState != "" {
		out["last_wait_state"] = st.LastWaitState
	}
	if st.LastErrorCode != "" {
		out["last_error_code"] = st.LastErrorCode
	}
	if st.LastReadProbeRole != "" {
		out["last_read_probe_role"] = st.LastReadProbeRole
	}
	if st.LastReadProbeAction != "" {
		out["last_read_probe_action"] = st.LastReadProbeAction
	}
	if st.LastReadProbeMissingKey != "" {
		out["last_read_probe_missing_key"] = st.LastReadProbeMissingKey
	}
	if st.DebuggerCandidate {
		out["debugger_candidate"] = true
		out["debugger_verified"] = st.DebuggerVerified
		out["debugger_candidate_source"] = st.DebuggerCandidateSource
		if !st.DebuggerCandidateAt.IsZero() {
			out["debugger_candidate_created_at"] = st.DebuggerCandidateAt.Format(time.RFC3339Nano)
		}
		out["debugger_verification_state"] = firstNonEmpty(st.DebuggerVerification, debuggerVerificationPending)
		out["debugger_candidate_epoch"] = st.DebuggerCandidateEpoch
		if len(st.DebuggerEvidence) > 0 {
			out["debugger_verification_evidence"] = cloneMap(st.DebuggerEvidence)
		}
	}
	return out
}

func (st *sessionRuntimeState) clearUnsafeVerificationLocked() {
	if st.Pending != nil {
		return
	}
	st.UnsafeUntilVerified = false
	st.ReadinessProbeRequired = false
	if st.ExecutionState == executionStateDispatchedUnknown {
		st.setExecutionStateLocked(executionStateCompleted)
	}
}

// IsUnsafeUntilVerified reports whether the canonical session state requires verification.
func (m *sessionManager) IsUnsafeUntilVerified(sessionID string) bool {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.sessionStates[sessionID]
	if st == nil {
		return false
	}
	return st.UnsafeUntilVerified
}

// ClearUnsafeUntilVerified clears unsafe only from explicit Busy=false evidence
// while no request remains pending.
func (m *sessionManager) ClearUnsafeUntilVerified(sessionID string) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.ensureSessionRuntimeStateLocked(sessionID, now)
	if st == nil {
		return
	}
	m.clearUnsafeIfBusyFalseLocked(st, now)
}

func (m *sessionManager) clearUnsafeIfBusyFalseLocked(st *sessionRuntimeState, now time.Time) bool {
	if st == nil || st.Pending != nil || !st.BusyKnown || st.Busy {
		return false
	}
	wasUnsafe := st.UnsafeUntilVerified
	st.clearUnsafeVerificationLocked()
	m.removeUnknownDebuggerTransitionLocked(st.SessionID)
	st.UpdatedAt = now
	if wasUnsafe {
		slog.Info("session unsafe state cleared by Busy=false evidence", "session_id", st.SessionID)
	}
	return true
}

func (m *sessionManager) removeUnknownDebuggerTransitionLocked(sessionID string) {
	for key, expectation := range m.transitionExpectations {
		if expectation == nil || expectation.TransitionType != transitionTypeDebuggerHandoff ||
			expectation.State != transitionStatePending || expectation.SourceSessionID != sessionID ||
			expectation.Result != transitionResultDispatchedUnknown || expectation.CandidateSessionID != "" {
			continue
		}
		m.removeDebuggerTransitionLocked(key, expectation, nil)
		return
	}
}

func sessionWorkerGateBypass(role string, req pipeWorkerRequest) bool {
	if req.Tool == "scanner" && req.Action == "detect_sessions" {
		return true
	}
	if req.Tool == "session" && req.Action == "busy" {
		return true
	}
	if req.Tool == "session" && req.Action == "list" {
		return true
	}
	if req.Tool == "session" && req.Action == "wait_processing" {
		return true
	}
	if req.Tool == "session" && req.Action == "recover_existing" {
		return true
	}
	if req.Tool == "session" && (req.Action == "login" || req.Action == "submit_login") {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(role), "scanner")
}

// writeOpPolicy 是判定某个已注册 worker tool/action 是否为写操作的唯一真相源。
// 混合读写的 dispatch 必须继续依据其 payload 子动作分类。
func writeOpPolicy(_ string, req pipeWorkerRequest) bool {
	toolAction := strings.ToLower(strings.TrimSpace(req.Tool)) + "/" + strings.ToLower(strings.TrimSpace(req.Action))
	switch toolAction {
	case "session/create",
		"session/send_vkey", "session/send_command", "session/press_button",
		"session/submit_login", "session/select_menu", "session/handle_post_login_popup", "session/login",
		"component/set_text", "component/set_focus", "component/press_button",
		"component/select_tab", "component/set_caret", "component/set_checkbox",
		"component/set_combo_box", "component/select_radio_button",
		"component/press_f4_help", "component/scroll_tab_left", "component/select_context_menu",
		"component/window_close", "component/window_maximize", "component/window_minimize",
		"component/window_restore", "component/window_resize", "component/window_screenshot",
		"component/calendar_select_date", "component/calendar_select_range",
		"component/calendar_select_month", "component/calendar_select_week",
		"component/textedit_set_part", "component/textedit_press_f4",
		"component/scrollbar_dispatch", "grid_view/export":
		return true
	case "grid_view/dispatch":
		switch strings.ToLower(strings.TrimSpace(stringPayload(req.Payload, "grid_action"))) {
		case "is_hotspot", "get_selected_rows", "get_cell", "get_current_cell", "list_toolbar_buttons", "list_menu_items", "toolbar_list_menu_items",
			"get_column_order", "get_selection_mode", "get_title", "get_sort_type":
			return false
		}
		return true
	case "tree/dispatch":
		return !strings.HasPrefix(strings.ToLower(strings.TrimSpace(stringPayload(req.Payload, "tree_action"))), "read_")
	case "table/dispatch":
		switch strings.ToLower(strings.TrimSpace(stringPayload(req.Payload, "table_action"))) {
		case "select", "write", "scroll":
			return true
		}
	case "abap_editor/dispatch":
		switch strings.ToLower(strings.TrimSpace(stringPayload(req.Payload, "editor_action"))) {
		case "set_text", "insert", "delete", "undo", "apply_edits",
			"replace_line", "insert_line", "insert_after_line", "delete_line", "replace_range",
			"set_breakpoint", "remove_breakpoint", "remove_all_breakpoints",
			"open_reference", "save", "check", "check_and_diagnose", "activate",
			"execute", "debug", "debug_execute", "execute_debug":
			return true
		case "cursor":
			line, lineOK := intPayload(req.Payload, "line")
			col, colOK := intPayload(req.Payload, "col")
			return lineOK && colOK && line >= 0 && col >= 0
		}
	case "debug/control", "debug/write_variable", "debug/add_variable_watch",
		"debug/select_stack_frame", "debug/set_breakpoint", "debug/delete_breakpoint":
		return true
	}
	return false
}

func boolFromMap(data map[string]interface{}, key string) (bool, bool) {
	if data == nil {
		return false, false
	}
	value, ok := data[key]
	if !ok {
		return false, false
	}
	typed, ok := value.(bool)
	return typed, ok
}
