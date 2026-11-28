package handle

import (
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// newDispatchDiagnosticMap 构造 block/timeout 三条诊断路径（preflight blocked、session
// manager blocked、worker timeout）共享的骨架字段（D6 收敛，纯结构提取，不改任何字段值/语义）。
// 骨架含 dispatch_method/dispatch_accepted/session_id/wait_state/error_code/message/session_state
// + enrichSessionStateFields；调用点在其上追加各自特有字段（如 blocked_by_busy_preflight、
// timeout_kind/action_result_unknown、success/last_worker_* 等）。
func newSessionDiagnosticMap(dispatchMethod, sessionID, waitState, errorCode, message string, dispatchAccepted bool, state map[string]interface{}) map[string]interface{} {
	data := map[string]interface{}{
		"dispatch_method":   dispatchMethod,
		"dispatch_accepted": dispatchAccepted,
		"session_id":        sessionID,
		"wait_state":        waitState,
		"error_code":        errorCode,
		"message":           message,
		"session_state":     state,
	}
	enrichSessionStateFields(data, state)
	return data
}

func newDispatchDiagnosticMap(sessionID, waitState, errorCode, message string, dispatchAccepted bool, state map[string]interface{}) map[string]interface{} {
	return newSessionDiagnosticMap("pipe_worker", sessionID, waitState, errorCode, message, dispatchAccepted, state)
}

func pipeWorkerPreflightBlockedCall(role, sessionID, waitState, errorCode, message string, state map[string]interface{}, extra map[string]interface{}) pipeWorkerCallResult {
	data := newDispatchDiagnosticMap(sessionID, waitState, errorCode, message, false, state)
	data["blocked_by_busy_preflight"] = true
	data["blocked_by_session_manager"] = false
	for key, value := range extra {
		data[key] = value
	}
	return pipeWorkerCallResult{
		Started: false,
		Response: pipeWorkerResponse{
			Success:   false,
			WaitState: waitState,
			ErrorCode: errorCode,
			Message:   message,
			Data:      data,
			Worker: pipeWorkerInfo{
				Role:      role,
				SessionID: sessionID,
			},
		},
	}
}

func (b *sessionDispatchBlock) Error() string {
	if b == nil {
		return ""
	}
	return b.Message
}

func pipeWorkerTimeoutResponse(role string, req pipeWorkerRequest, state map[string]interface{}, call pipeWorkerCallResult) pipeWorkerResponse {
	writeRequest := writeOpPolicy(role, req)
	dispatchTracked, sapActionDispatched := timeoutSAPActionDispatchState(req, state)
	dispatchedUnknown := writeRequest && (!dispatchTracked || sapActionDispatched)
	waitState := "worker_timeout"
	errorCode := "worker_timeout"
	message := "Pipe worker foreground wait timed out. The SAP read result is unavailable; wait for final completion and verify current GUI/session Busy state. Do not retry the old pending session."
	if writeRequest && dispatchTracked && !sapActionDispatched {
		message = "Pipe worker foreground wait timed out before the SAP action was dispatched. The worker will not dispatch the expired action; wait for final completion before retrying."
	}
	if dispatchedUnknown {
		waitState = actionStateDispatchedUnknown
		errorCode = actionStateDispatchedUnknown
		message = "Pipe worker foreground wait timed out, but the SAP action result is unknown. Do not retry the old pending session; after final completion, operate a verified debugger session if one is reported."
	}
	data := newDispatchDiagnosticMap(req.SessionID, waitState, errorCode, message, call.Started, state)
	data["success"] = false
	data["timeout"] = true
	data["worker_timeout"] = true
	data["timeout_kind"] = "pipe_worker_request_timeout"
	data["timeout_ms"] = req.DeadlineMS
	data["worker_accepted"] = call.Started
	if dispatchTracked {
		data["sap_action_dispatched"] = sapActionDispatched
	}
	if dispatchedUnknown {
		data["action_result_unknown"] = true
		// newDispatchDiagnosticMap 已 enrichSessionStateFields，state 的
		// verification_required 优先；仅在 state 未提供时用分支默认值 true。
		if _, ok := state["verification_required"]; !ok {
			data["verification_required"] = true
		}
		data["recommended_next_action"] = "check_gui_busy_scope_all_sessions"
		data["hint"] = "Use check_gui_busy scope=all_sessions or session_manage action=list, then operate a verified debugger session if one is reported. Do not retry the old pending session."
	}
	return pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Success:   false,
		WaitState: waitState,
		ErrorCode: errorCode,
		Message:   message,
		Data:      data,
		Worker: pipeWorkerInfo{
			PID:       call.PID,
			Role:      role,
			SessionID: req.SessionID,
		},
	}
}

func timeoutSAPActionDispatchState(req pipeWorkerRequest, state map[string]interface{}) (bool, bool) {
	tracked := tracksSAPActionDispatch(req)
	if !tracked {
		return false, false
	}
	pending, _ := state["pending"].(map[string]interface{})
	dispatched, _ := pending["sap_action_dispatched"].(bool)
	return true, dispatched
}

func pipeWorkerDebuggerHandoffResponse(role string, req pipeWorkerRequest, outcome sessionTransitionOutcome, call pipeWorkerCallResult) pipeWorkerResponse {
	debugSessionID := canonicalSessionIDInput(outcome.ResultSessionID)
	message := "Debugger session verified for the dispatched SAP action."
	data := map[string]interface{}{
		"success":                     true,
		"dispatch_accepted":           true,
		"action_result_unknown":       true,
		"retry_safe":                  false,
		"operation_state":             transitionResultDebuggerSessionReady,
		"source_session_id":           canonicalSessionIDInput(req.SessionID),
		"debug_session_id":            debugSessionID,
		"debugger_verification_state": debuggerVerificationVerified,
		"execution_intent":            outcome.ExecutionIntent,
		"expectation_kind":            outcome.ExpectationKind,
		"hint":                        "Use debug_session_id with inspect_sap_gui to continue in the verified debugger session.",
	}
	return pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		Kind:      "response",
		RequestID: req.RequestID,
		Success:   true,
		WaitState: transitionResultDebuggerSessionReady,
		Message:   message,
		Data:      data,
		Worker: pipeWorkerInfo{
			PID:       call.PID,
			Role:      role,
			SessionID: req.SessionID,
		},
	}
}

func enrichSessionStateFields(result, state map[string]interface{}) {
	if result == nil || state == nil {
		return
	}
	copyKeys := []string{
		"lifecycle_epoch",
		"busy_known",
		"busy",
		"transport_state",
		"execution_state",
		"routing_state",
		"unsafe_until_verified",
		"verification_required",
		"readiness_probe_required",
		"pending",
		"transition",
	}
	for _, key := range copyKeys {
		if value, ok := state[key]; ok {
			result[key] = value
		}
	}
}

func applySessionTransitionOutcome(data map[string]interface{}, sourceSessionID string, outcome sessionTransitionOutcome) {
	if data == nil {
		return
	}
	data["source_session_id"] = canonicalSessionIDInput(sourceSessionID)
	data["session_transition"] = transitionOutcomeMap(outcome)
	switch outcome.Result {
	case transitionResultDebuggerSessionReady:
		resultSessionID := canonicalSessionIDInput(outcome.ResultSessionID)
		if resultSessionID != "" {
			data["session_id"] = resultSessionID
			data["debug_session_id"] = resultSessionID
		}
		data["operation_state"] = transitionResultDebuggerSessionReady
		data["retry_safe"] = false
	case transitionResultDispatchedUnknown:
		delete(data, "session_id")
		data["success"] = true
		data["operation_state"] = transitionResultDispatchedUnknown
		data["dispatch_accepted"] = true
		data["retry_safe"] = false
	default:
		if outcome.State == transitionStateResolved {
			if resultSessionID := canonicalSessionIDInput(outcome.ResultSessionID); resultSessionID != "" {
				data["session_id"] = resultSessionID
			}
		} else if outcome.State == transitionStateUnresolved {
			delete(data, "session_id")
			data["success"] = true
			data["operation_state"] = transitionResultDispatchedUnknown
			data["dispatch_accepted"] = true
			data["retry_safe"] = false
		}
	}
}

func stateFieldBool(data map[string]interface{}, key string, values ...string) bool {
	if data == nil {
		return false
	}
	if typed, ok := data[key].(bool); ok {
		for _, value := range values {
			value = strings.ToLower(strings.TrimSpace(value))
			if value == "true" && typed {
				return true
			}
			if value == "false" && !typed {
				return true
			}
		}
		return false
	}
	current := strings.ToLower(strings.TrimSpace(firstStringField(data, key)))
	for _, value := range values {
		if current == strings.ToLower(strings.TrimSpace(value)) {
			return true
		}
	}
	return false
}

func mapsFromAny(value interface{}) []map[string]interface{} {
	if typed, ok := value.([]map[string]interface{}); ok {
		return typed
	}
	items, ok := value.([]interface{})
	if !ok {
		return nil
	}
	out := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			out = append(out, m)
		}
	}
	return out
}

// convertPipeWorkerCallToToolResult converts a pipeWorkerCallResult to *mcp.CallToolResult
func (s *Server) convertPipeWorkerCallToToolResult(call pipeWorkerCallResult, role, sessionID string) (*mcp.CallToolResult, error) {
	data := call.Response.Data
	if data == nil {
		data = make(map[string]interface{})
	}
	data["success"] = call.Response.Success
	data["dispatch_method"] = "pipe_worker"
	if call.Response.WaitState != "" {
		data["wait_state"] = call.Response.WaitState
	}
	if call.Response.ErrorCode != "" {
		data["error_code"] = call.Response.ErrorCode
	}
	if call.Response.Message != "" {
		data["message"] = call.Response.Message
	}
	data["worker"] = pipeWorkerResultMap(call, role, sessionID)

	if sessionID != "" {
		state := s.sessionManager.sessionStateSnapshot(sessionID)
		data["session_state"] = state
	}

	return JSONResponse(data)
}
