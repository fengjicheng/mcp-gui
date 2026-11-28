package handle

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

// TexteditHandler is the unified multi-line text editor tool handler.
// action: "get" | "set" | "get_line" | "set_part" | "press_f4" | "info"
func (s *Server) TexteditHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		value, err := request.RequireString("value")
		if err != nil {
			return ErrorResponse("value is required for action 'set': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "textedit.set", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "textedit_set_part", "textedit.set", elementID, map[string]interface{}{
			"part":  0,
			"value": value,
		})
	case "set_part":
		value, err := request.RequireString("value")
		if err != nil {
			return ErrorResponse("value is required for action 'set_part': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "textedit.set_part", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "textedit_set_part", "textedit.set_part", elementID, map[string]interface{}{
			"part":  request.GetInt("part", 0),
			"value": value,
		})
	case "press_f4":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "textedit.press_f4", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "textedit_press_f4", "textedit.press_f4", elementID, nil)
	}

	workerAction := "textedit_" + action
	payload := map[string]interface{}{"element_id": elementID}
	if action == "get_line" {
		line, err := request.RequireInt("line")
		if err != nil {
			return ErrorResponse("line is required for action 'get_line': %v", err)
		}
		payload["line"] = int(line)
	}
	if action != "get" && action != "get_line" && action != "info" {
		return ErrorResponse("Invalid action '%s'. Valid: get, set, get_line, set_part, press_f4, info", action)
	}
	return s.callReadWorker(ctx, request, "textedit-"+action, "component", workerAction, payload)
}
