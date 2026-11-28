package handle

import (
	"context"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// HandleWorkerDiagnostics returns diagnostic information about all managed pipe workers
// joined with the session registry (Task 15). Sessions are sourced from sessionStates
// (the authoritative registry, fed by auto_login/com_enumeration/event_watcher); each
// session is enriched with worker info (PID/health) when a worker is currently mapped
// to it. Sessions without a running worker still appear with worker_* fields absent,
// giving a complete picture that the worker-only view previously lacked.
func (s *Server) HandleWorkerDiagnostics(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	diagnostics := buildSessionDiagnostics()

	result := map[string]interface{}{
		"success":       true,
		"session_count": len(diagnostics),
		"diagnostics":   diagnostics,
	}

	return JSONResponse(result)
}

// buildSessionDiagnostics joins the session registry with the pipe worker map. It is
// exported as a helper so callers do not need a Server receiver; the registry and worker
// manager are package-level singletons (defaultSessionManager / defaultPipeWorkerManager).
func buildSessionDiagnostics() []map[string]interface{} {
	sessions := defaultSessionManager.listKnownSessions()
	workerDiagsBySession := make(map[string]WorkerDiagnosticInfo)
	for _, w := range defaultPipeWorkerManager.GetWorkerDiagnostics() {
		if w.SessionID != "" && w.SessionID != watcherSessionKey {
			workerDiagsBySession[w.SessionID] = w
		}
	}

	diagnostics := make([]map[string]interface{}, 0, len(sessions))
	for _, sess := range sessions {
		diag := map[string]interface{}{
			"session_id":            sess.SessionID,
			"source":                sess.Source,
			"system":                sess.System,
			"user":                  sess.User,
			"client":                sess.Client,
			"busy_known":            sess.BusyKnown,
			"transport_state":       sess.TransportState,
			"execution_state":       sess.ExecutionState,
			"routing_state":         sess.RoutingState,
			"unsafe_until_verified": sess.UnsafeUntilVerified,
			"debugger_candidate":    sess.DebuggerCandidate,
			"debugger_verified":     sess.DebuggerVerified,
			"registered_at":         sess.RegisteredAt.Format(time.RFC3339),
			"last_seen_at":          sess.LastSeenAt.Format(time.RFC3339),
		}
		if sess.BusyKnown && sess.Busy != nil {
			diag["busy"] = *sess.Busy
		}
		if sess.Pending != nil {
			diag["pending"] = cloneMap(sess.Pending)
		}
		if sess.DebuggerCandidateSource != "" {
			diag["debugger_candidate_source"] = sess.DebuggerCandidateSource
		}
		if sess.DebuggerCandidateCreatedAt != "" {
			diag["debugger_candidate_created_at"] = sess.DebuggerCandidateCreatedAt
		}
		if sess.DebuggerVerificationState != "" {
			diag["debugger_verification_state"] = sess.DebuggerVerificationState
		}
		if len(sess.DebuggerVerificationEvidence) > 0 {
			diag["debugger_verification_evidence"] = cloneMap(sess.DebuggerVerificationEvidence)
		}
		if worker, exists := workerDiagsBySession[sess.SessionID]; exists {
			diag["worker_pid"] = worker.PID
			diag["worker_key"] = worker.Key
			diag["worker_role"] = worker.Role
			diag["worker_health"] = worker.HealthStatus
			diag["worker_pending"] = worker.Pending
			diag["seconds_since_ping"] = worker.SecondsSincePing
		}
		diagnostics = append(diagnostics, diag)
	}
	return diagnostics
}

// WorkerDiagnosticInfo contains diagnostic information for a single worker.
type WorkerDiagnosticInfo struct {
	Key              string    `json:"key"`
	Role             string    `json:"role"`
	SessionID        string    `json:"session_id"`
	PID              int       `json:"pid"`
	LastUsed         time.Time `json:"last_used"`
	LastHeartbeat    time.Time `json:"last_heartbeat"`
	HeartbeatFailed  bool      `json:"heartbeat_failed"`
	Pending          bool      `json:"pending"`
	Closed           bool      `json:"closed"`
	SecondsSinceUsed int       `json:"seconds_since_used"`
	SecondsSincePing int       `json:"seconds_since_ping"`
	HealthStatus     string    `json:"health_status"` // "healthy", "pending", "degraded", "failed", "closed"
}

// GetWorkerDiagnostics returns diagnostic info for all managed workers.
func (m *pipeWorkerManager) GetWorkerDiagnostics() []WorkerDiagnosticInfo {
	m.mu.Lock()
	workers := make([]*managedPipeWorker, 0, len(m.workers))
	for _, worker := range m.workers {
		workers = append(workers, worker)
	}
	m.mu.Unlock()

	now := time.Now()
	diagnostics := make([]WorkerDiagnosticInfo, 0, len(workers))

	for _, worker := range workers {
		pending := worker.IsPending()
		worker.stateMu.Lock()
		info := WorkerDiagnosticInfo{
			Key:              worker.key,
			Role:             worker.role,
			SessionID:        worker.sessionID,
			PID:              worker.pid,
			LastUsed:         worker.lastUsed,
			LastHeartbeat:    worker.lastHeartbeat,
			HeartbeatFailed:  worker.heartbeatFailed,
			Pending:          pending,
			Closed:           worker.closing || worker.closed,
			SecondsSinceUsed: int(now.Sub(worker.lastUsed).Seconds()),
			SecondsSincePing: int(now.Sub(worker.lastHeartbeat).Seconds()),
		}

		// Determine health status
		if worker.closing || worker.closed {
			info.HealthStatus = "closed"
		} else if pending {
			info.HealthStatus = "pending"
		} else if worker.heartbeatFailed {
			info.HealthStatus = "failed"
		} else if now.Sub(worker.lastHeartbeat) > 60*time.Second {
			info.HealthStatus = "degraded"
		} else {
			info.HealthStatus = "healthy"
		}

		worker.stateMu.Unlock()
		diagnostics = append(diagnostics, info)
	}

	return diagnostics
}
