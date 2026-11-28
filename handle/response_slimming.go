package handle

import "strings"

func slimSessionResponse(data map[string]interface{}) map[string]interface{} {
	if data == nil {
		return data
	}
	moveToDiagnostics(data,
		"raw_session_id",
		"system_session_id",
		"session_number",
		"connection_index",
		"session_index",
		"test_tool_mode",
		"using_config",
		"connStr",
		"session_safety_warning",
	)
	if rawID, ok := data["id"]; ok {
		diagnostics := ensureMap(data, "diagnostics")
		if _, exists := diagnostics["raw_session_id"]; !exists {
			diagnostics["raw_session_id"] = rawID
		}
		delete(data, "id")
	}
	if titlebar, ok := data["titlebar"].(map[string]interface{}); ok {
		if _, hasTitle := data["title"]; !hasTitle {
			if title := firstStringField(titlebar, "title"); title != "" {
				data["title"] = title
			}
		}
		moveNestedToDiagnostics(data, "titlebar", titlebar)
		delete(data, "titlebar")
	}
	if sessionInfo, ok := data["session"].(map[string]interface{}); ok {
		promoteSessionInfo(data, sessionInfo)
		moveNestedToDiagnostics(data, "session_info", sessionInfo)
		delete(data, "session")
	}
	if statusText, ok := data["statusbar_text"].(string); ok && strings.TrimSpace(statusText) != "" {
		statusbar := ensureMap(data, "statusbar")
		if _, exists := statusbar["message_text"]; !exists {
			statusbar["message_text"] = statusText
		}
		delete(data, "statusbar_text")
	}
	return data
}

func openSapLogonPadResponse(data map[string]interface{}) map[string]interface{} {
	if data == nil {
		return data
	}
	slimSessionResponse(data)

	out := map[string]interface{}{
		"success":                 boolFromInterface(data["success"]),
		"message":                 firstNonEmpty(firstStringField(data, "message"), "Login successful"),
		"session_id":              firstStringField(data, "session_id"),
		"system":                  firstStringField(data, "system"),
		"client":                  firstStringField(data, "client"),
		"user":                    firstStringField(data, "user"),
		"transaction":             firstStringField(data, "transaction"),
		"title":                   firstStringField(data, "title"),
		"verified":                boolFromInterface(data["verified"]),
		"required_session_checks": data["required_session_checks"],
	}

	operationState := firstStringField(data, "operation_state")
	if operationState != "" && operationState != "completed" {
		out["operation_state"] = operationState
	}
	if value, ok := data["do_not_retry_login"]; ok {
		out["do_not_retry_login"] = boolFromInterface(value)
	}
	if nextAction := firstStringField(data, "next_action"); nextAction != "" {
		out["next_action"] = nextAction
	}

	diagnostics := map[string]interface{}{}
	sourceDiagnostics, _ := data["diagnostics"].(map[string]interface{})
	if value := firstStringField(sourceDiagnostics, "system_session_id"); value != "" {
		diagnostics["system_session_id"] = value
	}
	if value := firstStringField(sourceDiagnostics, "session_safety_warning"); value != "" {
		diagnostics["session_safety_warning"] = value
	}
	if len(diagnostics) > 0 {
		out["diagnostics"] = diagnostics
	}

	return out
}

func promoteSessionInfo(data map[string]interface{}, sessionInfo map[string]interface{}) {
	for _, key := range []string{"system", "client", "user", "transaction", "program"} {
		if _, exists := data[key]; exists {
			continue
		}
		if value, ok := sessionInfo[key]; ok {
			data[key] = value
		}
	}
	if _, exists := data["screen_number"]; !exists {
		if value, ok := sessionInfo["screenNumber"]; ok {
			data["screen_number"] = value
		}
	}
}

func slimSessionResponses(sessions []map[string]interface{}) []map[string]interface{} {
	for _, session := range sessions {
		slimSessionResponse(session)
	}
	return sessions
}

func moveToDiagnostics(data map[string]interface{}, keys ...string) {
	diagnostics := ensureMap(data, "diagnostics")
	for _, key := range keys {
		value, ok := data[key]
		if !ok {
			continue
		}
		diagnostics[key] = value
		delete(data, key)
	}
	if len(diagnostics) == 0 {
		delete(data, "diagnostics")
	}
}

func moveNestedToDiagnostics(data map[string]interface{}, key string, value interface{}) {
	diagnostics := ensureMap(data, "diagnostics")
	diagnostics[key] = value
}

func ensureMap(data map[string]interface{}, key string) map[string]interface{} {
	if existing, ok := data[key].(map[string]interface{}); ok {
		return existing
	}
	created := map[string]interface{}{}
	data[key] = created
	return created
}
