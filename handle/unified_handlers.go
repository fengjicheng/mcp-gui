package handle

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// TextHandler is the unified text get/set handler.
func (s *Server) TextHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	switch action {
	case "set":
		if _, err := request.RequireString("value"); err != nil {
			return ErrorResponse("value is required for action 'set': %v", err)
		}
		if IsPasswordElementID(elementID) {
			return ErrorResponse("password fields cannot be set through the text tool; use configured server-side login")
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "text.set", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "set_text", "text.set", elementID, map[string]interface{}{
			"value": rawStringPayload(request.GetArguments(), "value"),
		})

	case "press_f4_help":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "text.press_f4_help", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "press_f4_help", "text.press_f4_help", elementID, nil)

	case "get":
		return s.callReadWorker(ctx, request, "text-get", "component", "get_text", map[string]interface{}{
			"element_id": elementID,
		})

	default:
		return ErrorResponse("Invalid action '%s'. Valid: get, set, press_f4_help", action)
	}
}

// ElementCursorHandler is the unified focus/caret handler.
func (s *Server) ElementCursorHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	switch action {
	case "focus":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "element_cursor.focus", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "set_focus", "element_cursor.focus", elementID, nil)

	case "set_caret":
		position, err := request.RequireInt("position")
		if err != nil {
			return ErrorResponse("position is required for action 'set_caret': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "element_cursor.set_caret", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "set_caret", "element_cursor.set_caret", elementID, map[string]interface{}{"position": position})

	case "get_caret":
		return s.callReadWorker(ctx, request, "caret-get", "component", "get_caret", map[string]interface{}{
			"element_id": elementID,
		})

	default:
		return ErrorResponse("Invalid action '%s'. Valid: focus, set_caret, get_caret", action)
	}
}

// CheckboxHandler is the unified checkbox get/set handler.
func (s *Server) CheckboxHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	if action == "set" {
		checked, err := request.RequireBool("checked")
		if err != nil {
			return ErrorResponse("checked is required for action 'set': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "checkbox.set", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "set_checkbox", "checkbox.set", elementID, map[string]interface{}{"checked": checked})
	}

	switch action {
	case "get":
		return s.callReadWorker(ctx, request, "checkbox-get", "component", "get_checkbox", map[string]interface{}{
			"element_id": elementID,
		})
	default:
		return ErrorResponse("Invalid action '%s'. Valid: get, set", action)
	}
}

// ComboBoxHandler is the unified combobox get/set handler.
func (s *Server) ComboBoxHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	if action == "set" {
		value, err := request.RequireString("value")
		if err != nil {
			return ErrorResponse("value is required for action 'set': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "combo_box.set", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "set_combo_box", "combo_box.set", elementID, map[string]interface{}{
			"value":      value,
			"value_type": request.GetString("value_type", "key"),
		})
	}

	switch action {
	case "get":
		return s.callReadWorker(ctx, request, "combo-box-get", "component", "get_combo_box", map[string]interface{}{
			"element_id": elementID,
		})
	default:
		return ErrorResponse("Invalid action '%s'. Valid: get, set", action)
	}
}

// RadioButtonHandler is the unified radio button handler.
func (s *Server) RadioButtonHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	if action == "select" {
		sessionID, missingSession := s.requirePipeFastSessionID(request, "radio_button.select", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "select_radio_button", "radio_button.select", elementID, nil)
	}

	switch action {
	case "get":
		return s.callReadWorker(ctx, request, "radio-button-get", "component", "get_radio_button", map[string]interface{}{
			"element_id": elementID,
		})
	default:
		return ErrorResponse("Invalid action '%s'. Valid: get, select", action)
	}
}

// TabHandler is the unified tab handler.
func (s *Server) TabHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	tabName := ""
	if tn, err := request.RequireString("tab_name"); err == nil {
		tabName = tn
	}
	switch action {
	case "select":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "tab.select", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		payload := map[string]interface{}{}
		if tabName != "" {
			payload["tab_name"] = tabName
		}
		return s.componentPipeFastResult(ctx, sessionID, "select_tab", "tab.select", elementID, payload)
	case "scroll_left":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "tab.scroll_left", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "scroll_tab_left", "tab.scroll_left", elementID, nil)
	case "get_info":
		return s.callReadWorker(ctx, request, "tab-get-info", "component", "tab_get_info", map[string]interface{}{
			"element_id": elementID,
		})
	default:
		return ErrorResponse("Invalid action '%s'. Valid: select, scroll_left, get_info", action)
	}
}

func (s *Server) pipeFastSessionID(request mcp.CallToolRequest) string {
	return canonicalSessionIDInput(requestSessionID(request))
}

func (s *Server) requirePipeFastSessionID(request mcp.CallToolRequest, actionName, elementID string) (string, *mcp.CallToolResult) {
	sessionID := s.pipeFastSessionID(request)
	if sessionID != "" {
		return sessionID, nil
	}
	result, _ := componentPipeErrorResponse(actionName, elementID, "", "", "", "missing_session", "missing_session_id", nil, fmt.Sprintf("Cannot execute %s through pipe worker: session_id is required.", actionName))
	return "", result
}

func (s *Server) componentPipeFastResult(ctx context.Context, sessionID, workerAction, actionName, elementID string, payload map[string]interface{}) (*mcp.CallToolResult, error) {
	// Prepare payload with element_id
	if payload == nil {
		payload = make(map[string]interface{})
	}
	payload["element_id"] = elementID

	// Use pipe worker
	call, err := s.callPipeWorker(ctx, "component", sessionID, pipeWorkerRequest{
		Tool:    "component",
		Action:  workerAction,
		Payload: payload,
	}, pipeWorkerRequestTimeout())

	if err != nil {
		return componentPipeErrorResponse(actionName, elementID, "", "", sessionID, "worker_dispatch_failed", "pipe_worker_failed", nil,
			fmt.Sprintf("Failed to execute %s on %s through worker: %v", actionName, responseElementID(elementID), err))
	}

	result, err := s.convertPipeWorkerCallToToolResult(call, "component", sessionID)
	if err != nil {
		return componentPipeErrorResponse(actionName, elementID, "", "", sessionID, "worker_dispatch_failed", "conversion_failed", nil,
			fmt.Sprintf("Failed to convert worker response for %s on %s: %v", actionName, responseElementID(elementID), err))
	}

	// Extract and adapt response
	if result == nil {
		return componentPipeErrorResponse(actionName, elementID, "", "", sessionID, "worker_dispatch_failed", "null_result", nil, "Worker dispatch returned nil result")
	}

	if structured, ok := result.StructuredContent.(map[string]interface{}); ok {
		if success, _ := structured["success"].(bool); !success {
			// Failed response
			adapted := cloneMap(structured)
			adapted["action"] = actionName
			adapted["element_id"] = elementID
			adapted["session_id"] = sessionID
			return JSONResponse(adapted)
		}

		// Success response
		adapted := map[string]interface{}{
			"success":    true,
			"action":     actionName,
			"element_id": elementID,
			"session_id": sessionID,
		}
		// Merge worker response data
		for key, value := range structured {
			if key != "success" && key != "action" && key != "element_id" && key != "session_id" {
				adapted[key] = value
			}
		}
		return SuccessResponse(adapted)
	}

	return result, nil
}

func componentPipeErrorResponse(actionName, elementID, elementName, elementText, sessionID, waitState, errorCode string, worker map[string]interface{}, message string, workerResponses ...map[string]interface{}) (*mcp.CallToolResult, error) {
	extra := map[string]interface{}{
		"business_success": false,
		"verified":         true,
		"operation_state":  "failed",
	}
	if strings.TrimSpace(elementName) != "" {
		extra["element_name"] = elementName
	}
	if strings.TrimSpace(elementText) != "" {
		extra["element_text"] = elementText
	}
	return buildPipeErrorResponse(pipeErrorOpts{
		action:          actionName,
		sessionID:       sessionID,
		elementID:       elementID,
		waitState:       waitState,
		errorCode:       errorCode,
		message:         message,
		recoveryHint:    "The MCP coordinator stayed healthy. Retry only after the returned error and visible SAP state are understood.",
		worker:          worker,
		workerAlways:    true,
		extra:           extra,
		workerResponses: workerResponses,
	})
}

// ContextMenuSelectHandler selects a context-menu entry by func_code or text.
func (s *Server) ContextMenuSelectHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	by, err := request.RequireString("by")
	if err != nil {
		return ErrorResponse("by is required: %v", err)
	}
	value, err := request.RequireString("value")
	if err != nil {
		return ErrorResponse("value is required: %v", err)
	}
	if by != "func_code" && by != "text" {
		return ErrorResponse("Invalid by '%s'. Valid: func_code, text", by)
	}
	sessionID, missingSession := s.requirePipeFastSessionID(request, "context_menu_select", elementID)
	if missingSession != nil {
		return missingSession, nil
	}
	return s.componentPipeFastResult(ctx, sessionID, "select_context_menu", "context_menu_select", elementID, map[string]interface{}{
		"by":    by,
		"value": value,
	})
}
