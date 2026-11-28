package handle

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// AbapEditorHandler is the unified ABAP editor tool handler.
// action: "get_text" | "set_text" | "get_line" | "get_range" | "outline" | "apply_edits" | "insert" | "delete" | "replace_line" | "insert_line" | "insert_after_line" | "delete_line" | "replace_range" | "cursor" | "info" | "undo" | "open_reference" | "save" | "execute" | "debug" | "debug_execute" | "check" | "check_and_diagnose" | "activate" | breakpoint actions

func (s *Server) AbapEditorHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	action, err := request.RequireString("action")
	if err != nil {
		return ErrorResponse("action is required: %v", err)
	}
	if strings.EqualFold(strings.TrimSpace(action), "execute") {
		return s.runAbapEditorExecuteByPipe(ctx, request, elementID)
	}
	if result, handled := s.dispatchAbapEditorReadByPipe(ctx, request, elementID, action); handled {
		return result, nil
	}
	if result, handled := s.dispatchAbapEditorWriteByPipe(ctx, request, elementID, action); handled {
		return result, nil
	}
	// Every valid action is dispatched through pipe workers above; the
	// coordinator never resolves a COM session for abap_editor.
	return ErrorResponse("Invalid action '%s'. Valid: get_text, set_text, get_line, get_range, outline, apply_edits, insert, delete, replace_line, insert_line, insert_after_line, delete_line, replace_range, cursor, info, undo, open_reference, save, execute, debug, debug_execute, execute_debug, check, check_and_diagnose, activate, set_breakpoint, remove_breakpoint, is_breakpoint_set, remove_all_breakpoints", action)
}

func (s *Server) dispatchAbapEditorReadByPipe(ctx context.Context, request mcp.CallToolRequest, elementID, action string) (*mcp.CallToolResult, bool) {
	action = strings.ToLower(strings.TrimSpace(action))
	payload := map[string]interface{}{
		"element_id":     elementID,
		"editor_action":  action,
		"requested_tool": "abap_editor",
	}

	switch action {
	case "get_text", "outline", "info":
	case "get_line", "get_range", "is_breakpoint_set":
		line, err := request.RequireInt("line")
		if err != nil {
			result, _ := ErrorResponse("line is required for action '%s': %v", action, err)
			return result, true
		}
		payload["line"] = int(line)
		if action == "get_range" {
			payload["end_line"] = request.GetInt("end_line", int(line))
		}
	case "cursor":
		line := request.GetInt("line", -1)
		col := request.GetInt("col", -1)
		if line >= 0 && col >= 0 {
			return nil, false
		}
	default:
		return nil, false
	}

	sessionID := requestSessionID(request)
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		result, _ := abapEditorPipeErrorResponse(action, elementID, "", "missing_session", "missing_session_id", nil, "Cannot read ABAP editor state through pipe worker: session_id is required.")
		return result, true
	}
	call, err := s.callPipeWorker(ctx, "abap-editor-"+action, sessionID, pipeWorkerRequest{
		Tool:    "abap_editor",
		Action:  "dispatch",
		Payload: payload,
	}, pipeWorkerRequestTimeout())
	worker := pipeWorkerResultMap(call, "abap-editor-"+action, sessionID)
	if err != nil {
		result, _ := abapEditorPipeErrorResponse(action, elementID, sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to execute abap_editor.%s on %s through pipe worker: %v", action, responseElementID(elementID), err))
		return result, true
	}
	if !call.Response.Success {
		result, _ := abapEditorPipeErrorResponse(action, elementID, sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to read ABAP editor state."), call.Response.Data)
		if structured, ok := result.StructuredContent.(map[string]interface{}); ok && len(call.Response.Data) > 0 {
			structured["worker_response"] = call.Response.Data
			refreshResultText(result)
		}
		return result, true
	}

	result := map[string]interface{}{
		"success":             true,
		"action":              "abap_editor." + action,
		"element_id":          elementID,
		"session_id":          sessionID,
		"dispatch_method":     "pipe_worker",
		"dispatch_accepted":   true,
		"worker":              worker,
		"worker_response":     call.Response.Data,
		"debug_safe_dispatch": true,
		"message":             fmt.Sprintf("ABAP editor action '%s' read through pipe worker", action),
	}
	for _, key := range []string{"text", "line", "col", "end_line", "line_count", "blocks", "cursor_line", "cursor_col", "first_visible_line", "last_visible_line", "is_modified", "undo_position", "breakpoint_set", "breakpoint_check_error"} {
		if value, ok := call.Response.Data[key]; ok {
			result[key] = value
		}
	}
	response, _ := SuccessResponse(result)
	return response, true
}

func (s *Server) dispatchAbapEditorWriteByPipe(ctx context.Context, request mcp.CallToolRequest, elementID, action string) (*mcp.CallToolResult, bool) {
	action = strings.ToLower(strings.TrimSpace(action))
	payload := map[string]interface{}{
		"element_id":     elementID,
		"editor_action":  action,
		"requested_tool": "abap_editor",
	}

	checkAfter := false
	switch action {
	case "set_text":
		if _, err := request.RequireString("value"); err != nil {
			result, _ := ErrorResponse("value is required for action 'set_text': %v", err)
			return result, true
		}
		payload["value"] = rawStringPayload(request.GetArguments(), "value")
	case "insert":
		if _, err := request.RequireString("value"); err != nil {
			result, _ := ErrorResponse("value is required for action 'insert': %v", err)
			return result, true
		}
		payload["value"] = rawStringPayload(request.GetArguments(), "value")
		payload["line"] = request.GetInt("line", -1)
		payload["col"] = request.GetInt("col", -1)
	case "delete":
		line, err := request.RequireInt("line")
		if err != nil {
			result, _ := ErrorResponse("line is required for action 'delete': %v", err)
			return result, true
		}
		col := request.GetInt("col", 0)
		endLine := request.GetInt("end_line", int(line))
		endCol := request.GetInt("end_col", -1)
		length := request.GetInt("length", -1)
		if endCol < 0 && length < 0 {
			result, _ := ErrorResponse("length or end_col is required for action 'delete'")
			return result, true
		}
		payload["line"] = int(line)
		payload["col"] = col
		payload["end_line"] = endLine
		payload["end_col"] = endCol
		payload["length"] = length
	case "cursor":
		line := request.GetInt("line", -1)
		col := request.GetInt("col", -1)
		if line < 0 || col < 0 {
			return nil, false
		}
		payload["line"] = line
		payload["col"] = col
	case "undo":
		payload["undo_position"] = request.GetInt("undo_position", -1)
	case "apply_edits":
		checkAfter = request.GetBool("check_after", false)
		edits, ok := request.GetArguments()["edits"]
		if !ok {
			result, _ := ErrorResponse("apply_edits requires at least one edit")
			return result, true
		}
		payload["edits"] = edits
	case "replace_line", "insert_line", "insert_after_line", "delete_line", "replace_range":
		checkAfter = request.GetBool("check_after", false)
		line, err := request.RequireInt("line")
		if err != nil {
			result, _ := ErrorResponse("line is required for action '%s': %v", action, err)
			return result, true
		}
		payload["line"] = int(line)
		payload["end_line"] = request.GetInt("end_line", int(line))
		payload["value"] = rawStringPayload(request.GetArguments(), "value")
	case "set_breakpoint", "remove_breakpoint":
		line, err := request.RequireInt("line")
		if err != nil {
			result, _ := ErrorResponse("line is required for action '%s': %v", action, err)
			return result, true
		}
		payload["line"] = int(line)
	case "remove_all_breakpoints":
	case "open_reference", "save", "check", "check_and_diagnose":
		payload["wait_time"] = request.GetInt("wait_time", 2000)
	case "activate":
		payload["wait_time"] = request.GetInt("wait_time", 2000)
		if request.GetBool("confirm", false) {
			objectName := strings.TrimSpace(request.GetString("object_name", ""))
			objectType := strings.TrimSpace(request.GetString("object_type", ""))
			if objectName == "" || objectType == "" {
				result, _ := abapEditorPipeErrorResponse(action, elementID, "", "invalid_request", "missing_required", nil, "Cannot confirm ABAP activation through pipe worker: confirm=true requires object_type and object_name.")
				return result, true
			}
			payload["confirm"] = true
			payload["object_name"] = objectName
			payload["object_type"] = objectType
		}
	default:
		return nil, false
	}

	sessionID := requestSessionID(request)
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		result, _ := abapEditorPipeErrorResponse(action, elementID, "", "missing_session", "missing_session_id", nil, "Cannot execute ABAP editor action through pipe worker: session_id is required.")
		return result, true
	}
	call, err := s.callPipeWorker(ctx, "abap-editor-"+action, sessionID, pipeWorkerRequest{
		Tool:    "abap_editor",
		Action:  "dispatch",
		Payload: payload,
	}, pipeWorkerRequestTimeout())
	worker := pipeWorkerResultMap(call, "abap-editor-"+action, sessionID)
	if err != nil {
		result, _ := abapEditorPipeErrorResponse(action, elementID, sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to execute abap_editor.%s on %s through pipe worker: %v", action, responseElementID(elementID), err))
		return result, true
	}
	if !call.Response.Success {
		result, _ := abapEditorPipeErrorResponse(action, elementID, sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to execute ABAP editor action."), call.Response.Data)
		if structured, ok := result.StructuredContent.(map[string]interface{}); ok && len(call.Response.Data) > 0 {
			structured["worker_response"] = call.Response.Data
			for _, key := range []string{"window_before", "activation_candidates", "activation_match_count", "object_name", "object_type", "confirmation_requested"} {
				if value, ok := call.Response.Data[key]; ok {
					structured[key] = value
				}
			}
			refreshResultText(result)
		}
		return result, true
	}

	result := map[string]interface{}{
		"success":             true,
		"action":              "abap_editor." + action,
		"element_id":          elementID,
		"session_id":          sessionID,
		"dispatch_method":     "pipe_worker",
		"dispatch_accepted":   true,
		"worker":              worker,
		"worker_response":     call.Response.Data,
		"debug_safe_dispatch": true,
		"message":             fmt.Sprintf("ABAP editor action '%s' dispatched through pipe worker", action),
		"next_step_hint":      "Read abap_editor action=info/get_text, inspect_sap_gui view=statusbar, or inspect_sap_gui view=tree if the next SAP GUI state is needed.",
	}
	for _, key := range []string{"line", "col", "end_line", "end_col", "undo_position", "affected_start", "affected_end", "edit_count"} {
		if value, ok := call.Response.Data[key]; ok {
			result[key] = value
		} else if value, ok := payload[key]; ok {
			result[key] = value
		}
	}
	for _, key := range []string{"full_replace", "replacement_line_count", "breakpoint_set", "breakpoint_verified", "breakpoint_preexisting", "breakpoints_removed", "breakpoint_check_error", "warnings", "verified", "edit_success", "line_count_before", "line_count_after", "applied"} {
		if value, ok := call.Response.Data[key]; ok {
			result[key] = value
		}
	}
	for _, key := range []string{"vkey", "vkey_name", "wait_time", "dispatch_success", "vkey_allowed", "statusbar_after", "statusbar_message_type", "statusbar_message_as_popup", "statusbar_error", "window_before", "window_after", "window_after_error", "window_changed", "has_modal_window", "is_modified_before", "is_modified", "modified_changed", "elapsed_ms", "navigation_method", "cursor_line", "cursor_col", "current_line_text", "selected_text", "reference_token", "cursor_line_error", "cursor_col_error", "confirmation_requested", "activation_confirmed", "activation_confirmation_strategy", "activation_confirmed_candidate", "activation_selected_candidate", "activation_candidates"} {
		if value, ok := call.Response.Data[key]; ok {
			result[key] = value
		}
	}
	if checkAfter {
		checkData, checkOK := s.runAbapEditorCheckAfterByPipe(ctx, request, sessionID, elementID)
		result["check_after"] = checkData
		result["check_after_business_success"] = checkOK
		editVerified := true
		if value, ok := result["verified"].(bool); ok {
			editVerified = value
		} else if value, ok := result["edit_success"].(bool); ok {
			editVerified = value
		}
		result["overall_business_success"] = editVerified && checkOK
		if finalDiagnostics, ok := checkData["final_diagnostics"]; ok {
			result["final_diagnostics"] = finalDiagnostics
		}
	}
	response, _ := SuccessResponse(result)
	if overall, ok := result["overall_business_success"].(bool); ok {
		if structured, sok := response.StructuredContent.(map[string]interface{}); sok {
			structured["success"] = overall
		}
		response.IsError = !overall
		refreshResultText(response)
	}
	if isAbapEditorPipeBusinessAction(action) {
		applyAbapEditorBusinessSemantics(response, action)
		if structured, ok := response.StructuredContent.(map[string]interface{}); ok {
			structured["business_action_dispatched_by_worker"] = true
			if action == "save" {
				structured["save_dispatched"] = true
				if businessSuccess, ok := structured["business_success"].(bool); ok {
					structured["saved"] = businessSuccess
				}
			}
			if action == "activate" && structured["activation_confirmed"] == true {
				structured["requires_confirmation"] = false
				structured["activation_confirmation_note"] = "Activation modal was confirmed through a pipe worker."
			} else if action == "activate" && structured["has_modal_window"] == true {
				structured["requires_confirmation"] = true
				structured["activation_confirmation_note"] = "Activation modal was opened through a pipe worker. Call activate with confirm=true, object_type, and object_name to confirm it through a pipe worker."
			}
		}
		refreshResultText(response)
	}
	return response, true
}

func isAbapEditorPipeBusinessAction(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "open_reference", "save", "check", "check_and_diagnose", "activate":
		return true
	default:
		return false
	}
}

// runAbapEditorCheckAfterByPipe runs a syntax check through a pipe worker
// after a successful edit (check_after=true) and returns the check result
// with ABAP business semantics applied, mirroring the former COM-side
// check_after flow.
func (s *Server) runAbapEditorCheckAfterByPipe(ctx context.Context, request mcp.CallToolRequest, sessionID, elementID string) (map[string]interface{}, bool) {
	check := map[string]interface{}{
		"action":          "abap_editor.check_and_diagnose",
		"element_id":      elementID,
		"session_id":      sessionID,
		"dispatch_method": "pipe_worker",
	}
	call, err := s.callPipeWorker(ctx, "abap-editor-check_and_diagnose", sessionID, pipeWorkerRequest{
		Tool:   "abap_editor",
		Action: "dispatch",
		Payload: map[string]interface{}{
			"element_id":     elementID,
			"editor_action":  "check_and_diagnose",
			"requested_tool": "abap_editor",
			"wait_time":      request.GetInt("wait_time", 2000),
		},
	}, pipeWorkerRequestTimeout())
	if err != nil {
		check["success"] = false
		check["business_success"] = false
		check["error"] = err.Error()
		check["message"] = "Syntax check after edit could not be dispatched through the pipe worker; the edit itself was applied."
		return check, false
	}
	for key, value := range call.Response.Data {
		check[key] = value
	}
	if !call.Response.Success {
		check["success"] = false
		check["business_success"] = false
		check["message"] = firstNonEmpty(call.Response.Message, "Pipe worker failed to run the syntax check after the edit.")
		return check, false
	}
	check["success"] = true
	wrapped := &mcp.CallToolResult{StructuredContent: check}
	applyAbapEditorBusinessSemantics(wrapped, "check_and_diagnose")
	businessSuccess, _ := check["business_success"].(bool)
	return check, businessSuccess
}

func abapEditorPipeErrorResponse(action, elementID, sessionID, waitState, errorCode string, worker map[string]interface{}, message string, workerResponses ...map[string]interface{}) (*mcp.CallToolResult, error) {
	return buildPipeErrorResponse(pipeErrorOpts{
		action:          "abap_editor." + action,
		sessionID:       sessionID,
		elementID:       elementID,
		waitState:       waitState,
		errorCode:       errorCode,
		message:         message,
		recoveryHint:    "The MCP coordinator stayed healthy. Retry after checking SAP GUI state with check_gui_busy, abap_editor reads, inspect_sap_gui view=statusbar, or inspect_sap_gui view=tree.",
		worker:          worker,
		workerResponses: workerResponses,
	})
}
