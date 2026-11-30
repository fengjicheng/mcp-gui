package handle

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// TableReadHandler is the unified table read handler.
// action: "info" | "rows" | "cell"
func (s *Server) TableReadHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	case "rows":
		startRow := request.GetInt("start_row", 0)
		maxRows := request.GetInt("max_rows", 100)
		return s.tablePipeReadRowsResult(ctx, request, elementID, startRow, maxRows)
	case "info":
		return s.tablePipeReadResult(ctx, request, elementID, "read_info", "table_read.info", nil)
	case "cell":
		rowIndex, err := request.RequireInt("row_index")
		if err != nil {
			return ErrorResponse("row_index is required for action 'cell': %v", err)
		}
		payload := map[string]interface{}{"row_index": int(rowIndex)}
		if column := request.GetString("column", ""); column != "" {
			payload["column"] = column
		}
		if colIndex, ok := intPayload(request.GetArguments(), "col_index"); ok {
			payload["col_index"] = colIndex
		}
		return s.tablePipeReadResult(ctx, request, elementID, "read_cell", "table_read.cell", payload)
	case "cell_info":
		rowIndex, err := request.RequireInt("row_index")
		if err != nil {
			return ErrorResponse("row_index is required for action 'cell_info': %v", err)
		}
		column, err := request.RequireString("column")
		if err != nil {
			return ErrorResponse("column is required for action 'cell_info': %v", err)
		}
		return s.tablePipeReadResult(ctx, request, elementID, "read_cell_info", "table_read.cell_info", map[string]interface{}{
			"row_index": int(rowIndex),
			"column":    column,
		})
	default:
		return ErrorResponse("Invalid action '%s'. Valid: info, rows, cell, cell_info", action)
	}
}

// TableSelectHandler is the unified table row selection handler.
func (s *Server) TableSelectHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	rowIndex, err := request.RequireInt("row_index")
	if err != nil {
		return ErrorResponse("row_index is required: %v", err)
	}
	mode := request.GetString("mode", "visible")
	selected := request.GetBool("selected", true)
	return s.tablePipeDispatchResult(ctx, request, elementID, "select", "table_select", map[string]interface{}{
		"row_index": int(rowIndex),
		"mode":      mode,
		"selected":  selected,
	})
}

// TableWriteHandler is the unified table cell write handler.
func (s *Server) TableWriteHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	args := request.GetArguments()
	rowIndex, hasRow, err := tableIntegerField(args, "row_index")
	if err != nil {
		return ErrorResponse("%s", err)
	}
	if !hasRow {
		return ErrorResponse("row_index is required")
	}
	if rowIndex < 0 {
		return ErrorResponse("row_index must be non-negative, got %d", rowIndex)
	}
	colIndex, hasColIndex, err := tableIntegerField(args, "col_index")
	if err != nil {
		return ErrorResponse("%s", err)
	}
	if hasColIndex && colIndex < 0 {
		return ErrorResponse("col_index must be non-negative, got %d", colIndex)
	}
	column := ""
	if value, exists := args["column"]; exists && value != nil {
		text, ok := value.(string)
		if !ok {
			return ErrorResponse("column must be a string")
		}
		column = strings.TrimSpace(text)
	}

	_, hasChecked := args["checked"]
	_, hasValue := args["value"]
	if hasChecked && hasValue {
		return ErrorResponse("provide either value or checked, not both")
	}
	if !hasChecked && !hasValue {
		return ErrorResponse("value or checked is required")
	}
	payload := map[string]interface{}{
		"row_index": rowIndex,
		"has_value": false,
	}
	if column != "" {
		payload["column"] = column
	}
	if hasColIndex {
		payload["col_index"] = colIndex
	}
	if hasChecked {
		checked, ok := args["checked"].(bool)
		if !ok {
			return ErrorResponse("checked must be a boolean")
		}
		payload["checked"] = checked
	} else {
		cellValue, err := tableCellText(args["value"])
		if err != nil {
			return ErrorResponse("%s", err)
		}
		payload["has_value"] = true
		payload["value"] = cellValue
	}
	return s.tablePipeDispatchResult(ctx, request, elementID, "write", "table_write", payload)
}

func (s *Server) tablePipeDispatchResult(ctx context.Context, request mcp.CallToolRequest, elementID, tableAction, actionName string, payload map[string]interface{}) (*mcp.CallToolResult, error) {
	sessionID := requestSessionID(request)
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return tablePipeErrorResponse(actionName, elementID, "", "missing_session", "missing_session_id", nil, "Cannot execute table action through pipe worker: session_id is required.")
	}

	call, err := s.callTablePipeWorker(ctx, sessionID, elementID, tableAction, payload)
	worker := pipeWorkerResultMap(call, "table-"+tableAction, sessionID)
	if err != nil {
		return tablePipeErrorResponse(actionName, elementID, sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to execute %s on %s through pipe worker: %v", actionName, responseElementID(elementID), err))
	}
	if !call.Response.Success {
		return tablePipeErrorResponse(actionName, elementID, sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to execute table action."), call.Response.Data)
	}

	result := map[string]interface{}{
		"success":             true,
		"action":              actionName,
		"element_id":          elementID,
		"session_id":          sessionID,
		"dispatch_method":     "pipe_worker",
		"dispatch_accepted":   true,
		"worker":              worker,
		"worker_response":     call.Response.Data,
		"debug_safe_dispatch": true,
		"message":             fmt.Sprintf("Table action '%s' dispatched through pipe worker", tableAction),
		"next_step_hint":      "Read inspect_sap_gui view=tree, inspect_sap_gui view=statusbar, or table_read if the next SAP GUI state is needed.",
	}
	for _, key := range []string{"row_index", "col_index", "column", "checked", "value"} {
		if value, ok := payload[key]; ok {
			result[key] = value
		}
	}
	if tableAction == "write" {
		for _, key := range tableWriteResponseFields {
			if value, ok := call.Response.Data[key]; ok {
				result[key] = value
			}
		}
	}
	return SuccessResponse(result)
}

var tableWriteResponseFields = []string{
	"write_applied",
	"dispatch_accepted",
	"business_success",
	"pending",
	"verified",
	"verification_state",
	"retry_safe",
	"action_result_unknown",
	"operation_state",
	"expected_value",
	"actual_value",
	"expected_checked",
	"actual_checked",
	"error_code",
	"message",
}

func (s *Server) tablePipeReadRowsResult(ctx context.Context, request mcp.CallToolRequest, elementID string, startRow, maxRows int) (*mcp.CallToolResult, error) {
	return s.tablePipeReadResult(ctx, request, elementID, "read_rows", "table_read.rows", map[string]interface{}{
		"start_row": startRow,
		"max_rows":  maxRows,
	})
}

func (s *Server) tablePipeReadResult(ctx context.Context, request mcp.CallToolRequest, elementID, tableAction, actionName string, payload map[string]interface{}) (*mcp.CallToolResult, error) {
	sessionID := requestSessionID(request)
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return tablePipeErrorResponse(actionName, elementID, "", "missing_session", "missing_session_id", nil, "Cannot read table rows through pipe worker: session_id is required.")
	}

	call, err := s.callTablePipeWorker(ctx, sessionID, elementID, tableAction, payload)
	worker := pipeWorkerResultMap(call, "table-"+tableAction, sessionID)
	if err != nil {
		return tablePipeErrorResponse(actionName, elementID, sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to read %s from %s through pipe worker: %v", tableAction, responseElementID(elementID), err))
	}
	if !call.Response.Success {
		return tablePipeErrorResponse(actionName, elementID, sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to read table state."), call.Response.Data)
	}

	result := map[string]interface{}{
		"action":              actionName,
		"session_id":          sessionID,
		"dispatch_method":     "pipe_worker",
		"dispatch_accepted":   true,
		"worker":              worker,
		"debug_safe_dispatch": true,
	}
	for key, value := range call.Response.Data {
		result[key] = value
	}
	return SuccessResponse(result)
}

func (s *Server) callTablePipeWorker(ctx context.Context, sessionID, elementID, tableAction string, payload map[string]interface{}) (pipeWorkerCallResult, error) {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	payload["element_id"] = elementID
	payload["table_action"] = tableAction
	return s.callPipeWorker(ctx, "table-"+tableAction, sessionID, pipeWorkerRequest{
		Tool:    "table",
		Action:  "dispatch",
		Payload: payload,
	}, pipeWorkerRequestTimeout())
}

func tablePipeErrorResponse(actionName, elementID, sessionID, waitState, errorCode string, worker map[string]interface{}, message string, workerResponses ...map[string]interface{}) (*mcp.CallToolResult, error) {
	extra := map[string]interface{}{}
	if len(workerResponses) > 0 {
		for _, key := range []string{"stage", "subtype", "type", "effective_type", "table_action"} {
			if value, ok := workerResponses[0][key]; ok {
				extra[key] = value
			}
		}
		for _, key := range tableWriteResponseFields {
			if value, ok := workerResponses[0][key]; ok {
				extra[key] = value
			}
		}
	}
	return buildPipeErrorResponse(pipeErrorOpts{
		action:          actionName,
		sessionID:       sessionID,
		elementID:       elementID,
		waitState:       waitState,
		errorCode:       errorCode,
		message:         message,
		recoveryHint:    "The MCP coordinator stayed healthy. Retry after checking SAP GUI state with check_gui_busy, inspect_sap_gui view=statusbar, table_read, or inspect_sap_gui view=tree.",
		worker:          worker,
		extra:           extra,
		workerResponses: workerResponses,
	})
}

// TableScrollHandler is the unified table scroll handler (for ALV GridView).
func (s *Server) TableScrollHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		rowIndex, err := request.RequireInt("row_index")
		if err != nil {
			return ErrorResponse("row_index is required for action 'set': %v", err)
		}
		return s.tablePipeDispatchResult(ctx, request, elementID, "scroll", "table_scroll.set", map[string]interface{}{
			"scroll_action": "set",
			"row_index":     int(rowIndex),
		})
	case "page_up", "page_down", "up", "down", "top", "bottom":
		return s.tablePipeDispatchResult(ctx, request, elementID, "scroll", "table_scroll."+action, map[string]interface{}{
			"scroll_action": action,
		})
	case "get":
		return s.tablePipeReadResult(ctx, request, elementID, "read_scroll", "table_scroll.get", nil)
	default:
		return ErrorResponse("Invalid action '%s'. Valid: up, down, page_up, page_down, top, bottom, set, get", action)
	}
}
