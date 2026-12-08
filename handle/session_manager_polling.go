package handle

import (
	"context"
	"log/slog"
	"strings"
	"time"
)

// SessionInfo is the pure-data topology entry consumed by coordinator polling.
type SessionInfo struct {
	SessionID string
	ConnIndex int
	SessIndex int
}

// SessionBusyInfo is the pure-data Busy result consumed by coordinator polling.
type SessionBusyInfo struct {
	SessionID string
	Busy      bool
}

// decideExclusiveState preserves the existing conservative topology decision.
func decideExclusiveState(
	sessionID, currentState string,
	allSessions []SessionInfo,
	busyMap map[string]SessionBusyInfo,
	prevCount int,
) (string, string) {
	if currentState == "idle" {
		return "idle", "already_idle"
	}
	mainInfo, ok := busyMap[sessionID]
	if !ok {
		return currentState, "main_session_not_found"
	}
	if !mainInfo.Busy {
		return "idle", "main_session_not_busy"
	}
	if len(allSessions) > prevCount && mainInfo.Busy {
		return currentState, "session_count_increased_main_busy"
	}
	return currentState, "unknown_topology_conservative"
}

// startBusyPolling starts registry-first Busy polling. The coordinator never
// initializes SAP GUI COM; topology and Busy evidence arrive from workers.
func (m *sessionManager) startBusyPolling() {
	m.mu.Lock()
	if m.stopChan != nil {
		m.mu.Unlock()
		return
	}
	m.stopChan = make(chan struct{})
	m.busyPollDone = make(chan struct{})
	stop := m.stopChan
	done := m.busyPollDone
	m.mu.Unlock()
	go func() {
		defer close(done)
		m.busyPollLoop(stop)
	}()
	slog.Info("[sessionManager] busy polling started")
}

func (m *sessionManager) stopBusyPolling() {
	m.mu.Lock()
	stop := m.stopChan
	done := m.busyPollDone
	m.stopChan = nil
	m.busyPollDone = nil
	if stop != nil {
		select {
		case <-stop:
		default:
			close(stop)
		}
	}
	m.mu.Unlock()
	if done != nil {
		<-done
	}
}

func (m *sessionManager) busyPollLoop(stop <-chan struct{}) {
	for {
		timer := time.NewTimer(m.pollInterval())
		select {
		case <-timer.C:
			m.pollAllSessions()
		case <-stop:
			timer.Stop()
			slog.Info("[sessionManager] busy polling stopped")
			return
		}
	}
}

func (m *sessionManager) pollInterval() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, st := range m.sessionStates {
		if st.UnsafeUntilVerified || st.ReadinessProbeRequired {
			return 2 * time.Second
		}
		if st.BusyKnown && st.Busy {
			return 2 * time.Second
		}
	}
	return 10 * time.Second
}

// pollAllSessions refreshes registry topology from scanner/watcher worker data,
// then probes only registered sessions whose target worker is idle.
func (m *sessionManager) pollAllSessions() {
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error("[sessionManager] panic in pollAllSessions", "error", recovered)
		}
	}()

	ctx := context.Background()
	allSessions := m.refreshRegistryFromWorkers(ctx, false)
	m.mu.Lock()
	previousCount := m.prevSessionCount
	m.prevSessionCount = len(allSessions)
	m.mu.Unlock()
	if len(allSessions) != previousCount {
		slog.Info("[sessionManager] session count changed", "prev", previousCount, "current", len(allSessions))
	}

	busyMap := make(map[string]SessionBusyInfo, len(allSessions))
	for _, session := range allSessions {
		requestID := newPipeRequestID()
		generation := m.beginPollingWorkerBusyVerification(session.SessionID, requestID)
		if generation == 0 {
			continue
		}
		call, err := defaultPipeWorkerManager.callIdleSessionBusyProbe(ctx, session.SessionID, requestID)
		reservation, reserved := m.completeWorkerBusyVerification(session.SessionID, "busy-polling", requestID, generation, call, err)
		if reserved {
			go executeDebuggerCandidateVerification(reservation)
		}
		if err != nil || !call.Response.Success {
			continue
		}
		busyKnown, busyKnownOK := boolFromMap(call.Response.Data, "busy_known")
		busy, ok := boolFromMap(call.Response.Data, "busy")
		if busyKnownOK && busyKnown && ok {
			busyMap[session.SessionID] = SessionBusyInfo{SessionID: session.SessionID, Busy: busy}
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	// Note: unsafe state clearing is now handled exclusively by recordWorkerBusyVerificationLocked
	// via the clearUnsafe parameter, which is passed as true from completeWorkerBusyVerification.
	// This ensures evidence-based recovery per the design spec.
}

func (m *sessionManager) refreshRegistryFromWorkers(ctx context.Context, forceScan bool) []SessionInfo {
	refreshStarted := time.Now()
	known := m.listKnownSessions()
	result := make([]SessionInfo, 0, len(known))
	seen := make(map[string]bool, len(known))
	topologyComplete := false
	add := func(sessionID string) {
		sessionID = canonicalSessionIDInput(sessionID)
		if sessionID == "" || seen[sessionID] {
			return
		}
		parsed, err := parseSessionID(sessionID)
		if err != nil {
			return
		}
		seen[sessionID] = true
		result = append(result, SessionInfo{
			SessionID: sessionID,
			ConnIndex: parsed.ConnectionIndex,
			SessIndex: parsed.SessionIndex,
		})
	}
	for _, session := range known {
		add(session.SessionID)
	}

	if forceScan || len(known) > 0 || defaultPipeWorkerManager.HasWorker(watcherSessionKey) {
		if scan, err := defaultPipeWorkerManager.CallScanner(ctx); err != nil {
			slog.Debug("[polling] scanner topology refresh unavailable", "error", err)
		} else {
			topologyComplete = scan.Complete
			if scan.Complete {
				result = result[:0]
				clear(seen)
			} else {
				slog.Warn("[polling] scanner returned partial topology; preserving registry state",
					"issue_count", len(scan.Diagnostics),
					"issues", scan.Diagnostics)
			}
			if scan.Complete {
				for _, session := range scan.Sessions {
					sessionID := firstStringField(session, "session_id")
					if m.hasSessionRuntimeState(sessionID) {
						m.registerSession(sessionID, "scanner_worker", nil)
					} else if reservation, reserved := m.handleSessionObserved(sessionID, "scanner_worker"); reserved {
						go executeDebuggerCandidateVerification(reservation)
					}
					add(sessionID)
				}
			}
		}
	}

	if defaultPipeWorkerManager.HasWorker(watcherSessionKey) {
		if data, err := defaultPipeWorkerManager.CallWatcher(ctx, "list_seen_sessions"); err != nil {
			slog.Debug("[polling] watcher topology refresh unavailable", "error", err)
		} else {
			for _, sessionID := range toStringSlice(data["sessions"]) {
				if m.hasSessionRuntimeState(sessionID) {
					m.registerSession(sessionID, "event_watcher", nil)
				} else if reservation, reserved := m.handleSessionObserved(sessionID, "event_watcher"); reserved {
					go executeDebuggerCandidateVerification(reservation)
				}
				add(sessionID)
			}
		}
	}
	if topologyComplete {
		m.retireSessionsMissingFromTopology(seen, refreshStarted)
	}
	return result
}

func (m *sessionManager) retireSessionsMissingFromTopology(seen map[string]bool, refreshStarted time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for sessionID, st := range m.sessionStates {
		if seen[canonicalSessionIDInput(sessionID)] || st.LastSeenAt.After(refreshStarted) {
			continue
		}
		m.retireSessionRuntimeStateLocked(sessionID, st, "absent from worker topology")
	}
}

func (m *sessionManager) recordWorkerBusyProbe(sessionID, role string, call pipeWorkerCallResult, err error) {
	sessionID = canonicalSessionIDInput(sessionID)
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.sessionStates[sessionID]
	if st == nil || st.Retired || st.DeleteAfterFinal || st.Pending != nil ||
		st.TransportState == transportStateOccupied || st.TransportState == transportStatePending || st.DebuggerVerifyInFlight {
		return
	}
	st.LastReadProbeRole = strings.TrimSpace(role)
	st.LastReadProbeAction = "session/busy"
	st.LastWaitState = strings.TrimSpace(call.Response.WaitState)
	st.LastErrorCode = strings.TrimSpace(call.Response.ErrorCode)
	st.UpdatedAt = now
	if err != nil || !call.Response.Success {
		st.BusyKnown = false
		st.ReadinessProbeRequired = true
		st.LastReadProbeMissingKey = "busy"
		if st.LastWaitState == "" {
			st.LastWaitState = "busy_probe_failed"
		}
		return
	}
	busy, ok := boolFromMap(call.Response.Data, "busy")
	if !ok {
		st.BusyKnown = false
		st.ReadinessProbeRequired = true
		st.LastReadProbeMissingKey = "busy"
		return
	}
	st.Busy = busy
	st.BusyKnown = true
	st.LastReadProbeMissingKey = ""
	if busy {
		return
	}
	if !st.UnsafeUntilVerified && !st.DeleteAfterFinal {
		st.ReadinessProbeRequired = false
	}
}
