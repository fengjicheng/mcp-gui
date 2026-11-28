package handle

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

// ScrollbarHandler is the unified scrollbar tool handler.
// action: "up" | "down" | "to_top" | "to_bottom" | "set_position" | "get_info"
func (s *Server) ScrollbarHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	case "get_info":
		return s.callReadWorker(ctx, request, "scrollbar-get-info", "scrollbar", "get_info", map[string]interface{}{
			"element_id":  elementID,
			"scroll_type": request.GetString("scroll_type", "vertical"),
		})
	case "set_position":
		position, err := request.RequireInt("position")
		if err != nil {
			return ErrorResponse("position is required for action 'set_position': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "scrollbar.set_position", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "scrollbar_dispatch", "scrollbar.set_position", elementID, map[string]interface{}{
			"scroll_action": "set_position",
			"scroll_type":   request.GetString("scroll_type", "vertical"),
			"position":      position,
		})
	case "up", "down", "to_top", "to_bottom", "top", "bottom":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "scrollbar."+action, elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "scrollbar_dispatch", "scrollbar."+action, elementID, map[string]interface{}{
			"scroll_action": action,
			"scroll_type":   request.GetString("scroll_type", "vertical"),
		})
	default:
		return ErrorResponse("Invalid action '%s'. Valid: up, down, to_top, to_bottom, set_position, get_info", action)
	}
}
