package handle

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

// WindowHandler is the unified window management tool handler.
// action: "close" | "maximize" | "minimize" | "restore" | "resize" | "get_info"
func (s *Server) WindowHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	case "close", "maximize", "minimize", "restore":
		actionName := "window." + action
		sessionID, missingSession := s.requirePipeFastSessionID(request, actionName, elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "window_"+action, actionName, elementID, nil)

	case "resize":
		width, err := request.RequireInt("width")
		if err != nil {
			return ErrorResponse("width is required for action 'resize': %v", err)
		}
		height, err := request.RequireInt("height")
		if err != nil {
			return ErrorResponse("height is required for action 'resize': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "window.resize", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "window_resize", "window.resize", elementID, map[string]interface{}{
			"width":         width,
			"height":        height,
			"throw_on_fail": request.GetBool("throw_on_fail", false),
		})

	case "screenshot":
		filename, err := request.RequireString("filename")
		if err != nil {
			return ErrorResponse("filename is required for action 'screenshot': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "window.screenshot", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "window_screenshot", "window.screenshot", elementID, map[string]interface{}{
			"filename":   filename,
			"image_type": request.GetInt("image_type", 2),
		})

	case "get_info":
		return s.callReadWorker(ctx, request, "window-get-info", "window", "get_info", map[string]interface{}{
			"element_id": elementID,
		})

	default:
		return ErrorResponse("Invalid action '%s'. Valid: close, maximize, minimize, restore, resize, screenshot, get_info", action)
	}
}
