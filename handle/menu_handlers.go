package handle

import (
	"context"
	"fmt"
	"log/slog"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

// SelectMenuHandler 选择菜单项
func (s *Server) SelectMenuHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sessionID, err := requireExplicitSessionID(request)
	if err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("%s", err)
	}
	return s.selectMenuPipeFastResult(ctx, sessionID, elementID)
}

func (s *Server) selectMenuPipeFastResult(ctx context.Context, sessionID, elementID string) (*mcp.CallToolResult, error) {
	call, err := s.callPipeWorker(ctx, "session-menu", sessionID, pipeWorkerRequest{
		Tool:   "session",
		Action: "select_menu",
		Payload: map[string]interface{}{
			"menu_id": elementID,
		},
	}, pipeWorkerRequestTimeout())
	worker := pipeWorkerResultMap(call, "session-menu", sessionID)
	if err != nil {
		return selectMenuPipeErrorResponse(elementID, sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker,
			fmt.Sprintf("Failed to select menu %s through pipe worker: %v", responseElementID(elementID), err))
	}
	if !call.Response.Success {
		return selectMenuPipeErrorResponse(elementID, sessionID,
			firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"),
			firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"),
			worker,
			firstNonEmpty(call.Response.Message, "Pipe worker failed to select menu."),
			call.Response.Data)
	}
	return SuccessResponse(map[string]interface{}{
		"success":             true,
		"action":              "select_menu",
		"element_id":          elementID,
		"session_id":          sessionID,
		"dispatch_method":     "pipe_worker",
		"dispatch_accepted":   true,
		"debug_safe_dispatch": true,
		"worker":              worker,
		"worker_response":     call.Response.Data,
		"message":             "Menu selection dispatched through pipe worker without main-process SAP COM prechecks.",
		"next_step_hint":      "Call wait_for_processing, inspect_sap_gui view=statusbar, check_gui_busy, or inspect_sap_gui view=tree if the next SAP GUI state is needed.",
	})
}

func selectMenuPipeErrorResponse(elementID, sessionID, waitState, errorCode string, worker map[string]interface{}, message string, workerResponses ...map[string]interface{}) (*mcp.CallToolResult, error) {
	extra := map[string]interface{}{}
	if len(workerResponses) > 0 {
		extra["worker_response"] = workerResponses[0]
	}
	return buildPipeErrorResponse(pipeErrorOpts{
		action:       "select_menu",
		elementID:    elementID,
		sessionID:    sessionID,
		waitState:    waitState,
		errorCode:    errorCode,
		message:      message,
		recoveryHint: "The MCP coordinator did not use main-process SAP COM for this menu selection. Retry after checking SAP GUI state with inspect_sap_gui view=menus or inspect_sap_gui view=tree.",
		worker:       worker,
		workerAlways: true,
		extra:        extra,
	})
}

// buildMenuNode 构建单个菜单节点信息
func (s *Server) buildMenuNode(menu *sapgui.GuiMenu, comp *sapgui.GuiComponent) map[string]interface{} {
	name := observableComponentName(comp)
	node := map[string]interface{}{
		"id":       observableComponentID(comp),
		"name":     name,
		"text":     name,
		"enabled":  true,
		"disabled": false,
	}

	if enabled, known := menuAvailability(menu); known {
		node["enabled"] = enabled
		node["disabled"] = !enabled
	}
	if accel, err := menu.Accelerator(); err == nil && accel != "" {
		node["accelerator"] = accel
	}
	if altAccel, err := menu.AltAccelerator(); err == nil && altAccel != "" {
		node["alt_accelerator"] = altAccel
	}
	if checked, err := menu.Checked(); err == nil {
		node["checked"] = checked
	}
	if submenu, err := menu.Submenu(); err == nil {
		node["has_submenu"] = submenu
	}

	return node
}

// buildMenuTree 递归构建子菜单树
func (s *Server) buildMenuTree(menu *sapgui.GuiMenu) []map[string]interface{} {
	children, err := menu.Children()
	if err != nil {
		return nil
	}
	defer children.Release()

	count32, countErr := children.Count()
	if countErr != nil {
		slog.Warn("count menu children failed", "error", countErr)
		return nil
	}
	count := int(count32)
	if count == 0 {
		return nil
	}

	items := make([]map[string]interface{}, 0, count)
	for i := 0; i < count; i++ {
		comp, err := children.ElementAt(i)
		if err != nil {
			continue
		}

		childMenu := comp.AsGuiMenu()
		if childMenu == nil {
			comp.Release()
			continue
		}

		// 跳过禁用的菜单项
		enabled, known := menuAvailability(childMenu)
		if !known || !enabled {
			comp.Release()
			continue
		}

		node := s.buildMenuNode(childMenu, comp)

		// 递归获取子菜单
		if hasSub, err := childMenu.Submenu(); err == nil && hasSub {
			subItems := s.buildMenuTree(childMenu)
			if len(subItems) > 0 {
				node["children"] = subItems
			}
		}

		items = append(items, node)
		comp.Release()
	}

	return items
}
