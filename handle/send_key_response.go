package handle

import "github.com/mark3labs/mcp-go/mcp"

func SendKeyResponse(data map[string]interface{}) (*mcp.CallToolResult, error) {
	return JSONResponse(cleanSendKeyResultMap(data))
}

func SendKeySuccessResponse(data map[string]interface{}) (*mcp.CallToolResult, error) {
	if data == nil {
		data = map[string]interface{}{}
	}
	data["success"] = true
	return SendKeyResponse(data)
}

func cleanSendKeyResultMap(data map[string]interface{}) map[string]interface{} {
	promotePipeWorkerStableResultFields(data, data["worker_response"])
	out := map[string]interface{}{
		"success": valueOr(data, "success", false),
	}
	if sent, ok := data["sent"]; ok {
		out["sent"] = sent
	} else if success, ok := out["success"].(bool); ok && success {
		out["sent"] = true
	}
	copyPresent(out, data, "key", "vkey", "window_id")
	if message := cleanPressButtonMessage(data["message"]); message != "" {
		out["message"] = message
	}
	copyPresent(out, data, "error_code", "wait_state")
	copyPresent(out, data, "operation_state", "source_session_id", "debug_session_id", "debugger_verification_state", "hint")
	if success, ok := out["success"].(bool); ok && !success {
		if out["message"] == nil {
			out["message"] = "failed to send virtual key"
		}
		return out
	}
	copyPresent(out, data, "processing", "screen_changed", "window_changed", "statusbar_changed", "popup_detected", "requires_modal_dismissal", "active_windows")
	if statusbar := pressButtonStatusbar(data); len(statusbar) > 0 {
		out["statusbar"] = statusbar
	}
	if window := pressButtonWindow(data); len(window) > 0 {
		out["window"] = window
	}
	if transaction := pressButtonTransaction(data); len(transaction) > 0 {
		out["transaction"] = transaction
	}
	return out
}
