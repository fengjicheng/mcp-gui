package handle

import (
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

func PressButtonResponse(data map[string]interface{}) (*mcp.CallToolResult, error) {
	return JSONResponse(cleanPressButtonResultMap(data))
}

func PressButtonSuccessResponse(data map[string]interface{}) (*mcp.CallToolResult, error) {
	if data == nil {
		data = map[string]interface{}{}
	}
	data["success"] = true
	return PressButtonResponse(data)
}

func cleanPressButtonResultMap(data map[string]interface{}) map[string]interface{} {
	promotePipeWorkerStableResultFields(data, data["worker_response"])
	out := map[string]interface{}{
		"success": valueOr(data, "success", false),
	}
	if pressed, ok := data["pressed"]; ok {
		out["pressed"] = pressed
	} else {
		out["pressed"] = false
	}
	copyPresent(out, data, "element_id")
	if message := cleanPressButtonMessage(data["message"]); message != "" {
		out["message"] = message
	}
	copyPresent(out, data, "error_code", "wait_state")
	copyPresent(out, data, "valid", "can_bypass", "missing_fields", "bypass")
	copyPresent(out, data, "failure")
	copyPresent(out, data,
		"dispatch_accepted",
		"retry_safe",
		"unsafe_until_verified",
		"verification_required",
		"action_result_unknown",
		"readiness_probe_required",
		"operation_state",
		"business_success",
		"pending",
		"verified",
		"verification_state",
		"action_result_unknown",
		"source_session_id",
		"debug_session_id",
		"debugger_verification_state",
	)
	copyPresent(out, data, "processing", "screen_changed", "window_changed", "statusbar_changed", "popup_detected", "requires_modal_dismissal", "active_windows", "modals")
	if statusbar := pressButtonStatusbar(data); len(statusbar) > 0 {
		out["statusbar"] = statusbar
	}
	if window := pressButtonWindow(data); len(window) > 0 {
		out["window"] = window
	}
	if transaction := pressButtonTransaction(data); len(transaction) > 0 {
		out["transaction"] = transaction
	}
	if success, ok := out["success"].(bool); ok && !success {
		if out["message"] == nil {
			out["message"] = "failed to press button"
		}
		applyPressButtonFrozenContract(out, data)
		return out
	}
	if semantic := copyNonEmpty(data, "semantic_result", "breakpoint_toggle_button"); len(semantic) > 0 {
		out["semantic"] = semantic
	}
	return out
}

// applyPressButtonFrozenContract 落地设计 D5 方案 1 的 F8 冻结返回契约（失败/超时分支）：
//   - 老 session（被冻结的那个）：frozen=true + unsafe_until_verified 语义标记 + 一句切换 hint。
//   - 新调试 session：优先消费严格验证完成后直接返回的 debug_session_id；旧超时响应仅在
//     detected_new_sessions 存在时使用第一个非老 session 的活跃 ID。
//
// 方案 1 核心：已超时路径不读 ses[1] 屏幕内容、不触发新 COM 读；读新 session 具体内容
// 交给 AI 后续用 inspect_sap_gui 针对 debug_session_id 自行发起。
func applyPressButtonFrozenContract(out, data map[string]interface{}) {
	oldSessionID := firstNonEmpty(
		stringFromInterface(data["source_session_id"]),
		stringFromInterface(data["session_id"]),
	)
	debugSessionID := canonicalSessionIDInput(stringFromInterface(data["debug_session_id"]))
	if debugSessionID == "" {
		for _, id := range toStringSlice(data["detected_new_sessions"]) {
			if id != "" && id != oldSessionID {
				debugSessionID = canonicalSessionIDInput(id)
				break
			}
		}
	}
	if debugSessionID == "" {
		return
	}
	out["frozen"] = true
	out["unsafe_until_verified"] = true
	out["debug_session_id"] = debugSessionID
	if oldSessionID != "" {
		out["source_session_id"] = canonicalSessionIDInput(oldSessionID)
	}
	out["hint"] = "The target session is frozen at a debugger breakpoint. Use debug_session_id with inspect_sap_gui to read the debugger screen."
}

func copyPresent(dst, src map[string]interface{}, keys ...string) {
	for _, key := range keys {
		if value, ok := src[key]; ok && !emptyPressButtonValue(value) {
			dst[key] = value
		}
	}
}

func copyNonEmpty(src map[string]interface{}, keys ...string) map[string]interface{} {
	out := map[string]interface{}{}
	copyPresent(out, src, keys...)
	return out
}

func renameCopy(dst, src map[string]interface{}, from, to string) {
	if value, ok := src[from]; ok && !emptyPressButtonValue(value) {
		dst[to] = value
	}
}

func pressButtonStatusbar(data map[string]interface{}) map[string]interface{} {
	statusbar := map[string]interface{}{}
	if after := mapValue(data["statusbar_after"]); len(after) > 0 {
		statusbar["text"] = stringFromInterface(after["text"])
		statusbar["message_type"] = stringFromInterface(after["message_type"])
		if value, ok := after["message_as_popup"]; ok {
			statusbar["message_as_popup"] = boolFromInterface(value)
		}
	} else {
		renameCopy(statusbar, data, "statusbar_after", "text")
		renameCopy(statusbar, data, "statusbar_message_type", "message_type")
		renameCopy(statusbar, data, "statusbar_message_as_popup", "message_as_popup")
	}
	return statusbar
}

func pressButtonWindow(data map[string]interface{}) map[string]interface{} {
	window := map[string]interface{}{}
	if before := mapValue(data["window_before"]); len(before) > 0 {
		window["before"] = before
	}
	if after := mapValue(data["window_after"]); len(after) > 0 {
		window["after"] = after
	}
	return window
}

func pressButtonTransaction(data map[string]interface{}) map[string]interface{} {
	transaction := map[string]interface{}{}
	renameCopy(transaction, data, "transaction_before", "before")
	renameCopy(transaction, data, "transaction_after", "after")
	return transaction
}

func mapValue(value interface{}) map[string]interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		return v
	case map[string]string:
		out := make(map[string]interface{}, len(v))
		for key, value := range v {
			out[key] = value
		}
		return out
	default:
		return nil
	}
}

func valueOr(data map[string]interface{}, key string, fallback interface{}) interface{} {
	if value, ok := data[key]; ok {
		return value
	}
	return fallback
}

func emptyPressButtonValue(value interface{}) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(v) == ""
	case []interface{}:
		return len(v) == 0
	case []string:
		return len(v) == 0
	case []map[string]interface{}:
		return len(v) == 0
	case map[string]interface{}:
		return len(v) == 0
	default:
		if strings.TrimSpace(fmt.Sprint(v)) == "" {
			return true
		}
		return false
	}
}

func cleanPressButtonMessage(value interface{}) string {
	message, ok := value.(string)
	if !ok {
		return ""
	}
	parts := strings.Split(strings.TrimSpace(message), ".")
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" && !pressButtonInstructionSentence(part) {
			kept = append(kept, part)
		}
	}
	if len(kept) == 0 {
		return strings.TrimSpace(message)
	}
	return strings.Join(kept, ". ") + "."
}

func pressButtonInstructionSentence(sentence string) bool {
	lower := strings.ToLower(strings.TrimSpace(sentence))
	for _, prefix := range []string{"do not ", "use ", "retry ", "inspect ", "call "} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return strings.Contains(lower, " use ") ||
		strings.Contains(lower, " do not ") ||
		strings.Contains(lower, " retry ") ||
		strings.Contains(lower, " inspect ") ||
		strings.Contains(lower, " call ")
}
