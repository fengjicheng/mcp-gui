package handle

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// GridViewHandler dispatches ALV GuiGridView operations through one public tool.
func (s *Server) GridViewHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	if _, err := request.RequireString("element_id"); err != nil {
		return ErrorResponse("%s", err)
	}

	operation := strings.ToLower(strings.TrimSpace(request.GetString("operation", "")))
	switch operation {
	case "action":
		return s.GridViewActionHandler(ctx, request)
	case "selection":
		return s.GridViewSelectionHandler(ctx, request)
	case "toolbar":
		return s.GridViewToolbarHandler(ctx, request)
	case "export":
		return s.GridViewExportHandler(ctx, request)
	case "":
		return ErrorResponse("operation is required (action | selection | toolbar | export). Supported actions: operation=action action=click/double_click/press_button/is_hotspot/enter/f4/column_header/double_click_current/context_menu; operation=selection action=all/column/set_rows/get_rows/set_cell/get_cell/set_cell_row/insert/delete/duplicate; operation=toolbar action=press/context/select_menu/list_buttons/list_menu_items/column_order/selection_mode/title/set_column_width/sort; operation=export requires no action")
	default:
		return ErrorResponse("Unknown operation '%s'. Supported operations: action, selection, toolbar, export. Supported actions: operation=action action=click/double_click/press_button/is_hotspot/enter/f4/column_header/double_click_current/context_menu; operation=selection action=all/column/set_rows/get_rows/set_cell/get_cell/set_cell_row/insert/delete/duplicate; operation=toolbar action=press/context/select_menu/list_buttons/list_menu_items/column_order/selection_mode/title/set_column_width/sort; operation=export requires no action", operation)
	}
}

// GridViewActionHandler 统一 ALV 交互动作调度器
// action: click/double_click/press_button/is_hotspot/enter/f4/column_header/double_click_current/context_menu
func (s *Server) GridViewActionHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("%s", err)
	}
	action := request.GetString("action", "")
	if action == "" {
		return ErrorResponse("action is required (click | double_click | press_button | is_hotspot | enter | f4 | column_header | double_click_current | context_menu)")
	}
	switch action {
	case "click", "double_click", "press_button":
		rowIndex, err := request.RequireInt("row_index")
		if err != nil {
			return ErrorResponse("row_index is required for action '%s': %v", action, err)
		}
		column, err := request.RequireString("column")
		if err != nil {
			return ErrorResponse("column is required for action '%s': %v", action, err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_"+action, elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		payload := map[string]interface{}{
			"row_index": int(rowIndex),
			"column":    column,
		}
		if action == "press_button" {
			if confirmation, allowed := s.requireActionConfirmation(request, "grid_view", "action.press_button", sessionID, elementID, payload); !allowed {
				return confirmation, nil
			}
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, action, "grid_view_"+action, payload)
	case "enter":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_press_enter", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "press_enter", "grid_view_press_enter", nil)
	case "f4":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_press_f4", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "press_f4", "grid_view_press_f4", nil)
	case "column_header":
		column, err := request.RequireString("column")
		if err != nil {
			return ErrorResponse("column is required for action 'column_header': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_press_column_header", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "press_column_header", "grid_view_press_column_header", map[string]interface{}{
			"column": column,
		})
	case "double_click_current":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_double_click_current_cell", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "double_click_current", "grid_view_double_click_current_cell", nil)
	case "context_menu":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_context_menu", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "context_menu", "grid_view_context_menu", nil)
	}

	if action != "is_hotspot" {
		return ErrorResponse("Unknown action '%s'. Supported: click, double_click, press_button, is_hotspot, enter, f4, column_header, double_click_current, context_menu", action)
	}
	rowIndex, err := request.RequireInt("row_index")
	if err != nil {
		return ErrorResponse("row_index is required for action '%s': %v", action, err)
	}
	column, err := request.RequireString("column")
	if err != nil {
		return ErrorResponse("column is required for action '%s': %v", action, err)
	}
	return s.gridViewPipeReadResult(ctx, request, elementID, "is_hotspot", "grid_view_is_hotspot", map[string]interface{}{
		"row_index": int(rowIndex),
		"column":    column,
	})
}

// GridViewSelectionHandler 统一选择操作调度器
// action: all/column/set_rows/get_rows/set_cell/get_cell/set_cell_row/insert/delete/duplicate
func (s *Server) GridViewSelectionHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("%s", err)
	}
	action := request.GetString("action", "")
	if action == "" {
		return ErrorResponse("action is required (all | column | set_rows | get_rows | set_cell | get_cell | set_cell_row | insert | delete | duplicate)")
	}
	switch action {
	case "all":
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_selection.all", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "select_all", "grid_view_selection.all", nil)
	case "column":
		column, err := request.RequireString("column")
		if err != nil {
			return ErrorResponse("column is required for action 'column': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_selection.column", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "select_column", "grid_view_selection.column", map[string]interface{}{
			"column": column,
		})
	case "set_rows":
		rows, err := request.RequireString("rows")
		if err != nil {
			return ErrorResponse("rows is required for action 'set_rows': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_selection.set_rows", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "set_selected_rows", "grid_view_selection.set_rows", map[string]interface{}{
			"rows": rows,
		})
	case "set_cell":
		rowIndex, err := request.RequireInt("row_index")
		if err != nil {
			return ErrorResponse("row_index is required for action 'set_cell': %v", err)
		}
		column, err := request.RequireString("column")
		if err != nil {
			return ErrorResponse("column is required for action 'set_cell': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_selection.set_cell", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "set_current_cell", "grid_view_selection.set_cell", map[string]interface{}{
			"row_index": int(rowIndex),
			"column":    column,
		})
	case "set_cell_row":
		rowIndex, err := request.RequireInt("row_index")
		if err != nil {
			return ErrorResponse("row_index is required for action 'set_cell_row': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_selection.set_cell_row", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "set_current_cell_row", "grid_view_selection.set_cell_row", map[string]interface{}{
			"row_index": int(rowIndex),
		})
	case "insert", "delete", "duplicate":
		rows, err := request.RequireString("rows")
		if err != nil {
			return ErrorResponse("rows is required for action '%s': %v", action, err)
		}
		actionName := fmt.Sprintf("grid_view_rows.%s", action)
		sessionID, missingSession := s.requirePipeFastSessionID(request, actionName, elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, action+"_rows", actionName, map[string]interface{}{
			"rows": rows,
		})
	}

	switch action {
	case "get_rows":
		return s.gridViewPipeReadResult(ctx, request, elementID, "get_selected_rows", "grid_view_selection.get_rows", nil)
	case "get_cell":
		rowIndex, err := request.RequireInt("row_index")
		if err != nil {
			return ErrorResponse("row_index is required for action 'get_cell': %v", err)
		}
		column, err := request.RequireString("column")
		if err != nil {
			return ErrorResponse("column is required for action 'get_cell': %v", err)
		}
		return s.gridViewPipeReadResult(ctx, request, elementID, "get_cell", "grid_view_selection.get_cell", map[string]interface{}{
			"row_index": int(rowIndex),
			"column":    column,
		})
	default:
		return ErrorResponse("Unknown action '%s'. Supported: all, column, set_rows, get_rows, set_cell, get_cell, set_cell_row, insert, delete, duplicate", action)
	}
}

// GridViewToolbarHandler 统一工具栏和属性调度器
// action: press/context/select_menu/list_buttons/list_menu_items/column_order/selection_mode/title/set_column_width/sort
func (s *Server) GridViewToolbarHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("%s", err)
	}
	action := request.GetString("action", "")
	if action == "" {
		return ErrorResponse("action is required (press | context | select_menu | list_buttons | list_menu_items | column_order | selection_mode | title | set_column_width | sort)")
	}
	switch action {
	case "press":
		buttonID, err := request.RequireString("button_id")
		if err != nil {
			return ErrorResponse("button_id is required for action 'press': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_toolbar_press", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		payload := map[string]interface{}{"button_id": buttonID}
		if confirmation, allowed := s.requireActionConfirmation(request, "grid_view", "toolbar.press", sessionID, elementID+"/"+buttonID, payload); !allowed {
			return confirmation, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "toolbar_press", "grid_view_toolbar_press", payload)
	case "context":
		buttonID, err := request.RequireString("button_id")
		if err != nil {
			return ErrorResponse("button_id is required for action 'context': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_toolbar_context", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "toolbar_context", "grid_view_toolbar_context", map[string]interface{}{
			"button_id": buttonID,
		})
	case "list_menu_items":
		buttonID, err := request.RequireString("button_id")
		if err != nil {
			return ErrorResponse("button_id is required for action 'list_menu_items': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_toolbar.list_menu_items", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "toolbar_list_menu_items", "grid_view_toolbar.list_menu_items", map[string]interface{}{
			"button_id": buttonID,
		})
	case "select_menu":
		menuItemID, err := request.RequireString("menu_item_id")
		if err != nil {
			return ErrorResponse("menu_item_id is required for action 'select_menu': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_toolbar_select_menu", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "toolbar_select_menu", "grid_view_toolbar_select_menu", map[string]interface{}{
			"menu_item_id": menuItemID,
		})
	case "set_column_width":
		column, err := request.RequireString("column")
		if err != nil {
			return ErrorResponse("column is required for action 'set_column_width': %v", err)
		}
		width, err := request.RequireInt("width")
		if err != nil {
			return ErrorResponse("width is required for action 'set_column_width': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "grid_view_toolbar.set_column_width", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.gridViewPipeFastResult(ctx, sessionID, elementID, "set_column_width", "grid_view_toolbar.set_column_width", map[string]interface{}{
			"column": column,
			"width":  int(width),
		})
	}

	switch action {
	case "list_buttons":
		return s.gridViewPipeReadResult(ctx, request, elementID, "list_toolbar_buttons", "grid_view_toolbar.list_buttons", nil)
	case "column_order":
		return s.gridViewPipeReadResult(ctx, request, elementID, "get_column_order", "grid_view_toolbar.column_order", nil)
	case "selection_mode":
		return s.gridViewPipeReadResult(ctx, request, elementID, "get_selection_mode", "grid_view_toolbar.selection_mode", nil)
	case "title":
		return s.gridViewPipeReadResult(ctx, request, elementID, "get_title", "grid_view_toolbar.title", nil)
	case "sort":
		column, err := request.RequireString("column")
		if err != nil {
			return ErrorResponse("column is required for action 'sort': %v", err)
		}
		return s.gridViewPipeReadResult(ctx, request, elementID, "get_sort_type", "grid_view_toolbar.sort", map[string]interface{}{"column": column})
	default:
		return ErrorResponse("Unknown action '%s'. Supported: press, context, select_menu, list_buttons, list_menu_items, column_order, selection_mode, title, set_column_width, sort", action)
	}
}

func (s *Server) gridViewPipeReadResult(ctx context.Context, request mcp.CallToolRequest, elementID, gridAction, actionName string, payload map[string]interface{}) (*mcp.CallToolResult, error) {
	sessionID, missingSession := s.requirePipeFastSessionID(request, actionName, elementID)
	if missingSession != nil {
		return missingSession, nil
	}
	call, err := s.callGridViewPipeWorker(ctx, sessionID, elementID, gridAction, payload)
	worker := pipeWorkerResultMap(call, "grid-view-"+gridAction, sessionID)
	if err != nil {
		return gridViewPipeErrorResponse(actionName, elementID, "", "", sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to execute %s on %s through pipe worker: %v", actionName, responseElementID(elementID), err))
	}
	if !call.Response.Success {
		return gridViewPipeErrorResponse(actionName, elementID, "", "", sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to read grid view state."), call.Response.Data)
	}
	result := map[string]interface{}{
		"success":         true,
		"action":          actionName,
		"element_id":      elementID,
		"session_id":      sessionID,
		"dispatch_method": "pipe_worker",
		"worker":          worker,
	}
	for key, value := range call.Response.Data {
		result[key] = value
	}
	return SuccessResponse(result)
}

func (s *Server) gridViewPipeFastResult(ctx context.Context, sessionID, elementID, gridAction, actionName string, payload map[string]interface{}) (*mcp.CallToolResult, error) {
	call, err := s.callGridViewPipeWorker(ctx, sessionID, elementID, gridAction, payload)
	worker := pipeWorkerResultMap(call, "grid-view-"+gridAction, sessionID)
	if err != nil {
		return gridViewPipeErrorResponse(actionName, elementID, "", "", sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to execute %s on %s through pipe worker: %v", actionName, responseElementID(elementID), err))
	}
	if !call.Response.Success {
		return gridViewPipeErrorResponse(actionName, elementID, "", "", sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to execute grid view action."), call.Response.Data)
	}
	result := map[string]interface{}{
		"success":             true,
		"action":              actionName,
		"element_id":          elementID,
		"session_id":          sessionID,
		"dispatch_method":     "pipe_worker",
		"dispatch_accepted":   true,
		"debug_safe_dispatch": true,
		"worker":              worker,
		"worker_response":     call.Response.Data,
		"message":             "Grid view action dispatched through pipe worker without main-process SAP COM prechecks.",
		"next_step_hint":      "Call wait_for_processing, inspect_sap_gui view=statusbar, check_gui_busy, or inspect_sap_gui view=tree if the next SAP GUI state is needed.",
	}
	if gridAction == "toolbar_list_menu_items" {
		result["button_id"] = call.Response.Data["button_id"]
		result["menu_opened"] = call.Response.Data["menu_opened"]
		result["menu_items"] = call.Response.Data["menu_items"]
		result["message"] = "Grid toolbar context menu opened and listed through pipe worker without main-process SAP COM prechecks."
		result["next_step_hint"] = "Context menu is open. Next call grid_view operation=toolbar action=select_menu with menu_item_id, or context_menu_select by func_code/text."
	}
	return SuccessResponse(result)
}

func (s *Server) callGridViewPipeWorker(ctx context.Context, sessionID, elementID, gridAction string, payload map[string]interface{}) (pipeWorkerCallResult, error) {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	payload["element_id"] = elementID
	payload["grid_action"] = gridAction
	return s.callPipeWorker(ctx, "grid-view-"+gridAction, sessionID, pipeWorkerRequest{
		Tool:    "grid_view",
		Action:  "dispatch",
		Payload: payload,
	}, pipeWorkerRequestTimeout())
}

func gridViewPipeErrorResponse(actionName, elementID, elementName, elementText, sessionID, waitState, errorCode string, worker map[string]interface{}, message string, workerResponses ...map[string]interface{}) (*mcp.CallToolResult, error) {
	extra := map[string]interface{}{}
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
		recoveryHint:    "The MCP coordinator stayed healthy. Retry after checking SAP GUI state with check_gui_busy or inspect_sap_gui view=tree.",
		worker:          worker,
		workerAlways:    true,
		extra:           extra,
		workerResponses: workerResponses,
	})
}
