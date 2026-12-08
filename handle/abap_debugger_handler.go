package handle

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

const (
	abapDebuggerDefaultContextLines   = 2
	abapDebuggerDefaultMaxStackFrames = 5
	abapDebuggerDefaultMaxVariables   = 8
	abapDebuggerDefaultMaxRows        = 20
	abapDebuggerMaxFrameIndex         = 199
	debuggerStepIntoButtonID          = "wnd[0]/tbar[1]/btn[5]"
	debuggerStepOverButtonID          = "wnd[0]/tbar[1]/btn[6]"
	debuggerStepOutButtonID           = "wnd[0]/tbar[1]/btn[7]"
	debuggerContinueButtonID          = "wnd[0]/tbar[1]/btn[8]"
	debuggerStopButtonID              = "wnd[0]/tbar[0]/btn[15]"
)

var abapDebuggerActions = map[string]struct {
	workerAction string
	mutates      bool
}{
	"info":               {workerAction: "info"},
	"step_into":          {workerAction: "control", mutates: true},
	"step_over":          {workerAction: "control", mutates: true},
	"step_out":           {workerAction: "control", mutates: true},
	"continue":           {workerAction: "control", mutates: true},
	"stop":               {workerAction: "control", mutates: true},
	"get_variables":      {workerAction: "read_rows"},
	"get_variable":       {workerAction: "read_variable"},
	"set_variable":       {workerAction: "write_variable", mutates: true},
	"add_variable_watch": {workerAction: "add_variable_watch", mutates: true},
	"get_call_stack":     {workerAction: "read_rows"},
	"select_stack_frame": {workerAction: "select_stack_frame", mutates: true},
	"get_breakpoints":    {workerAction: "read_rows"},
	"set_breakpoint":     {workerAction: "set_breakpoint", mutates: true},
	"delete_breakpoint":  {workerAction: "delete_breakpoint", mutates: true},
}

// AbapDebuggerHandler is a coordinator-only debugger router. SAP GUI COM is
// intentionally confined to the debug pipe worker.
func (s *Server) AbapDebuggerHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	action := strings.ToLower(strings.TrimSpace(request.GetString("action", "")))
	if action == "" {
		return abapDebuggerError("", "invalid_request", "action is required")
	}
	spec, ok := abapDebuggerActions[action]
	if !ok {
		return abapDebuggerError("", "invalid_action", fmt.Sprintf("unknown abap_debugger action %q", action))
	}

	sessionID, err := requireExplicitSessionID(request)
	if err != nil {
		return abapDebuggerError("", "missing_session_id", "session_id is required for debugger actions")
	}
	payload, err := validateAbapDebuggerPayload(request, action)
	if err != nil {
		return abapDebuggerError(sessionID, "invalid_request", err.Error())
	}

	targetSessionID, routeCode, routeMessage := s.resolveAbapDebuggerSession(sessionID)
	if routeCode != "" {
		return abapDebuggerError(sessionID, routeCode, routeMessage)
	}
	payload["action"] = action
	if spec.mutates {
		confirmationElementID := debuggerConfirmationElementID(action, payload)
		if confirmation, allowed := s.requireActionConfirmation(request, "abap_debugger", action, targetSessionID, confirmationElementID, payload); !allowed {
			return confirmation, nil
		}
	}

	if !spec.mutates {
		routedRequest := request
		arguments := cloneMap(abapDebuggerArguments(request))
		arguments["session_id"] = targetSessionID
		routedRequest.Params.Arguments = arguments
		result, callErr := s.callReadWorker(ctx, routedRequest, "abap-debugger-"+action, "debug", spec.workerAction, payload)
		if callErr != nil {
			return compactAbapDebuggerCall(pipeWorkerCallResult{}, callErr, targetSessionID, action)
		}
		return compactAbapDebuggerResult(result, targetSessionID, action)
	}

	req := pipeWorkerRequest{
		Tool:       "debug",
		Action:     spec.workerAction,
		SessionID:  targetSessionID,
		Payload:    payload,
		IsWriteOp:  true,
		RequestID:  newPipeRequestID(),
		DeadlineMS: int(pipeWorkerRequestTimeout().Milliseconds()),
	}
	call, callErr := s.callPipeWorker(ctx, "abap-debugger-"+action, targetSessionID, req, pipeWorkerRequestTimeout())
	return compactAbapDebuggerCall(call, callErr, targetSessionID, action)
}

func validateAbapDebuggerPayload(request mcp.CallToolRequest, action string) (map[string]interface{}, error) {
	arguments := abapDebuggerArguments(request)
	payload := map[string]interface{}{
		"context_lines":    abapDebuggerDefaultContextLines,
		"max_stack_frames": abapDebuggerDefaultMaxStackFrames,
		"max_variables":    abapDebuggerDefaultMaxVariables,
		"max_rows":         abapDebuggerDefaultMaxRows,
		"start_row":        0,
	}
	for key, bounds := range map[string][2]int{
		"context_lines":    {0, 10},
		"max_stack_frames": {1, 20},
		"max_variables":    {0, 20},
		"max_rows":         {1, 0},
		"start_row":        {0, 0},
	} {
		if _, present := arguments[key]; !present {
			continue
		}
		value, err := requireStrictInt(request, key)
		if err != nil {
			return nil, fmt.Errorf("%s must be an integer", key)
		}
		if value < bounds[0] || (bounds[1] > 0 && value > bounds[1]) {
			if bounds[1] > 0 {
				return nil, fmt.Errorf("%s must be in range %d..%d", key, bounds[0], bounds[1])
			}
			return nil, fmt.Errorf("%s must be at least %d", key, bounds[0])
		}
		payload[key] = value
	}

	if _, present := arguments["element_id"]; present {
		elementID, err := request.RequireString("element_id")
		if err != nil {
			return nil, fmt.Errorf("element_id must be a string")
		}
		elementID = strings.TrimSpace(elementID)
		if elementID == "" {
			return nil, errors.New("element_id must not be empty when provided")
		}
		payload["element_id"] = elementID
	}
	if _, present := arguments["line"]; present {
		line, err := requireStrictInt(request, "line")
		if err != nil || line < 1 {
			return nil, fmt.Errorf("line must be a positive integer")
		}
		payload["line"] = line
	}
	if action == "set_breakpoint" || action == "delete_breakpoint" {
		if _, ok := payload["element_id"]; !ok {
			return nil, fmt.Errorf("element_id is required for %s", action)
		}
		if _, ok := payload["line"]; !ok {
			return nil, fmt.Errorf("line is required for %s", action)
		}
	}
	if action == "get_breakpoints" {
		if _, ok := payload["element_id"]; !ok {
			return nil, errors.New("element_id is required for get_breakpoints until a stable Standard debugger breakpoint control name is verified")
		}
	}

	if _, present := arguments["frame"]; present {
		frame, err := requireStrictInt(request, "frame")
		if err != nil || frame < 0 || frame > abapDebuggerMaxFrameIndex {
			return nil, fmt.Errorf("frame must be an integer in range 0..%d", abapDebuggerMaxFrameIndex)
		}
		payload["frame"] = frame
	}
	if action == "select_stack_frame" {
		if _, ok := payload["frame"]; !ok {
			return nil, errors.New("frame is required for select_stack_frame")
		}
	}

	if action == "get_variable" || action == "set_variable" || action == "add_variable_watch" {
		name, err := request.RequireString("name")
		if err != nil || strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("name is required for %s", action)
		}
		payload["name"] = strings.TrimSpace(name)
	}
	if action == "set_variable" {
		value, err := request.RequireString("value")
		if err != nil {
			return nil, errors.New("value is required for set_variable")
		}
		payload["value"] = value
	}

	switch action {
	case "step_into", "step_over", "step_out", "continue", "stop":
		payload["control_action"] = action
	case "get_variables", "get_call_stack", "get_breakpoints":
		payload["read_role"] = map[string]string{
			"get_variables":   "variables",
			"get_call_stack":  "call_stack",
			"get_breakpoints": "breakpoints",
		}[action]
	}
	return payload, nil
}

func abapDebuggerArguments(request mcp.CallToolRequest) map[string]interface{} {
	arguments, _ := request.Params.Arguments.(map[string]interface{})
	if arguments == nil {
		return map[string]interface{}{}
	}
	return arguments
}

func (s *Server) resolveAbapDebuggerSession(sessionID string) (string, string, string) {
	sessionID = canonicalSessionIDInput(sessionID)
	known := s.sessionManager.listKnownSessions()
	var source *KnownSessionInfo
	for i := range known {
		if known[i].SessionID == sessionID {
			source = &known[i]
			break
		}
	}
	if source == nil {
		return "", "debugger_not_verified", "session is not a verified debugger session"
	}
	// Routing establishes debugger identity only. Dispatch readiness, waiting,
	// and cancellation are owned by sessionManager.beginWorkerDispatch.
	if source.DebuggerVerified {
		return source.SessionID, "", ""
	}
	if source.DebuggerCandidate && !source.DebuggerVerified {
		return "", "debugger_not_verified", "debugger candidate has not been verified"
	}
	return "", "debugger_not_verified", "session is not a verified debugger session"
}

func compactAbapDebuggerResult(result *mcp.CallToolResult, sessionID, action string) (*mcp.CallToolResult, error) {
	if result == nil {
		return abapDebuggerError(sessionID, "worker_dispatch_failed", "debugger worker returned no response")
	}
	structured, ok := result.StructuredContent.(map[string]interface{})
	if !ok {
		return abapDebuggerError(sessionID, "worker_dispatch_failed", "debugger worker returned an invalid response")
	}
	compact := compactAbapDebuggerMap(structured, sessionID, action)
	result.StructuredContent = compact
	refreshResultText(result)
	return result, nil
}

func compactAbapDebuggerCall(call pipeWorkerCallResult, callErr error, sessionID, action string) (*mcp.CallToolResult, error) {
	if callErr != nil {
		code, waitState, message := "worker_dispatch_failed", "worker_dispatch_failed", callErr.Error()
		var block *sessionDispatchBlock
		if errors.As(callErr, &block) {
			originalCode := firstNonEmpty(block.ErrorCode, "blocked_by_session_manager")
			code = originalCode
			if code == "worker_pending" || code == "session_worker_occupied" || code == "unsafe_until_verified" || code == "session_verification_pending" {
				code = "blocked_by_session_manager"
			}
			waitState = firstNonEmpty(block.WaitState, code)
			if waitState == "worker_pending" || waitState == "session_worker_occupied" || waitState == "unsafe_until_verified" || waitState == "session_verification_pending" {
				waitState = "blocked_by_session_manager"
			}
			message = block.Message
			return JSONResponse(map[string]interface{}{
				"success":    false,
				"session_id": sessionID,
				"error_code": code,
				"wait_state": waitState,
				"message":    message,
			})
		}
		return JSONResponse(map[string]interface{}{
			"success":    false,
			"session_id": sessionID,
			"error_code": code,
			"wait_state": waitState,
			"message":    message,
		})
	}
	data := cloneMap(call.Response.Data)
	if data == nil {
		data = map[string]interface{}{}
	}
	data["success"] = call.Response.Success
	if call.Response.ErrorCode != "" {
		data["error_code"] = call.Response.ErrorCode
	}
	if call.Response.WaitState != "" {
		data["wait_state"] = call.Response.WaitState
	}
	if call.Response.Message != "" {
		data["message"] = call.Response.Message
	}
	return JSONResponse(compactAbapDebuggerMap(data, sessionID, action))
}

func compactAbapDebuggerMap(data map[string]interface{}, sessionID, action string) map[string]interface{} {
	success, _ := data["success"].(bool)
	out := map[string]interface{}{
		"success":    success,
		"session_id": sessionID,
	}
	if success {
		for _, key := range abapDebuggerSuccessKeys(action) {
			if value, ok := data[key]; ok {
				out[key] = value
			}
		}
	}
	if !success {
		if blocked, _ := data["blocked_by_session_manager"].(bool); blocked {
			out["error_code"] = "blocked_by_session_manager"
			out["wait_state"] = "blocked_by_session_manager"
		}
		if blocked, _ := data["blocked_by_busy_preflight"].(bool); blocked {
			out["error_code"] = "blocked_by_session_manager"
			out["wait_state"] = "blocked_by_session_manager"
		}
		for _, key := range []string{"error_code", "wait_state", "message"} {
			if _, alreadySet := out[key]; alreadySet {
				continue
			}
			if value, ok := data[key]; ok && strings.TrimSpace(fmt.Sprint(value)) != "" {
				out[key] = value
			}
		}
		if _, ok := out["error_code"]; !ok {
			out["error_code"] = "worker_action_failed"
		}
		if _, ok := out["wait_state"]; !ok {
			out["wait_state"] = "worker_action_failed"
		}
		if _, ok := out["message"]; !ok {
			out["message"] = "Debugger worker action failed."
		}
	}
	return out
}

func abapDebuggerSuccessKeys(action string) []string {
	switch action {
	case "info":
		return []string{"source_editor_id", "location", "system", "stack", "variables", "context_complete", "context_incomplete_reason"}
	case "get_variables":
		return []string{"variables", "pagination"}
	case "get_call_stack":
		return []string{"stack", "pagination"}
	case "get_breakpoints":
		return []string{"breakpoints", "pagination"}
	case "get_variable", "set_variable":
		return []string{"variable"}
	case "add_variable_watch":
		return []string{"already_visible", "variable"}
	case "select_stack_frame":
		return []string{"selected_frame"}
	case "set_breakpoint", "delete_breakpoint":
		return []string{"breakpoint"}
	case "step_into", "step_over", "step_out", "continue", "stop":
		return []string{"control_action", "execution_state", "observation_error"}
	default:
		return nil
	}
}

func abapDebuggerError(sessionID, errorCode, message string) (*mcp.CallToolResult, error) {
	waitState := "invalid_request"
	switch errorCode {
	case "session_busy_verification_pending", "blocked_by_session_manager", "debugger_not_verified":
		waitState = errorCode
	}
	result := map[string]interface{}{
		"success":    false,
		"error_code": errorCode,
		"wait_state": waitState,
		"message":    message,
	}
	if sessionID != "" {
		result["session_id"] = sessionID
	}
	return JSONResponse(result)
}
