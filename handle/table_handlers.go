package handle

import (
	"fmt"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

// getTableControlData 获取 GuiTableControl 数据
func (s *Server) getTableControlData(table *sapgui.GuiTableControl, elementID string) (*mcp.CallToolResult, error) {
	rowCount, err := table.RowCount()
	if err != nil {
		return ErrorResponse("Failed to get row count: %v", err)
	}

	columns, err := table.Columns()
	if err != nil {
		return ErrorResponse("Failed to get columns: %v", err)
	}
	colCount := 0
	if columns != nil {
		colCount, _ = columns.Count()
	}
	selectedRow, _ := table.CurrentRow()

	return SuccessResponse(map[string]interface{}{
		"element_id":   elementID,
		"type":         "GuiTableControl",
		"row_count":    rowCount,
		"column_count": colCount,
		"current_row":  selectedRow,
		"message":      fmt.Sprintf("Table has %d rows and %d columns", rowCount, colCount),
	})
}

// getGridViewData 获取 GuiGridView 数据
func (s *Server) getGridViewData(gridView *sapgui.GuiGridView, elementID string) (*mcp.CallToolResult, error) {
	rowCount, err := gridView.RowCount()
	if err != nil {
		return ErrorResponse("Failed to get row count: %v", err)
	}

	colCount, err := gridView.ColumnCount()
	if err != nil {
		return ErrorResponse("Failed to get column count: %v", err)
	}

	selectedRow, _ := gridView.CurrentCellRow()
	selectedCol, _ := gridView.CurrentCellColumn()

	result := map[string]interface{}{
		"element_id":     elementID,
		"type":           "GuiGridView",
		"row_count":      rowCount,
		"column_count":   colCount,
		"current_row":    selectedRow,
		"current_column": selectedCol,
		"message":        fmt.Sprintf("Grid view has %d rows and %d columns", rowCount, colCount),
	}

	if firstVisibleRow, err := gridView.FirstVisibleRow(); err == nil {
		result["first_visible_row"] = firstVisibleRow
	}
	if visibleRowCount, err := gridView.VisibleRowCount(); err == nil {
		result["visible_row_count"] = visibleRowCount
	}
	if selectionMode, err := gridView.SelectionMode(); err == nil {
		result["selection_mode"] = selectionMode
	}
	if frozenColumns, err := gridView.FrozenColumnCount(); err == nil {
		result["frozen_columns"] = frozenColumns
	}
	if firstVisibleCol, err := gridView.FirstVisibleColumn(); err == nil {
		result["first_visible_column"] = firstVisibleCol
	}

	return SuccessResponse(result)
}
