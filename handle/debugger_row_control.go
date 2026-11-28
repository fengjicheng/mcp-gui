//go:build windows

package handle

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

type debuggerRowsResult struct {
	ElementID       string
	Type            string
	Columns         []map[string]interface{}
	Rows            []map[string]string
	RowIndices      []int
	EmptyRowIndices []int
	StartRow        int
	TotalCount      int
	ScannedRows     int
	EmptyRows       int
	Truncated       bool
	NextStartRow    interface{}
	ReadErrors      []map[string]interface{}
	ReadErrorCount  int
}

func (r *debuggerRowsResult) appendRow(absoluteRow int, row map[string]string, readErrors []map[string]interface{}) {
	r.ScannedRows++
	r.ReadErrorCount += len(readErrors)
	r.ReadErrors = append(r.ReadErrors, readErrors...)
	if len(readErrors) == 0 && debuggerRowIsEmpty(row) {
		r.EmptyRows++
		r.EmptyRowIndices = append(r.EmptyRowIndices, absoluteRow)
		return
	}
	r.Rows = append(r.Rows, row)
	r.RowIndices = append(r.RowIndices, absoluteRow)
}

func (r debuggerRowsResult) absoluteRow(index int) int {
	if index >= 0 && index < len(r.RowIndices) {
		return r.RowIndices[index]
	}
	return r.StartRow + index
}

func debuggerRowIsEmpty(row map[string]string) bool {
	for _, value := range row {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}

type debuggerRowControl struct {
	request       *debuggerRequestContext
	candidate     debuggerComponentCandidate
	component     *sapgui.GuiComponent
	effectiveType string
}

func openDebuggerRowControl(request *debuggerRequestContext, candidate debuggerComponentCandidate) (*debuggerRowControl, error) {
	if request == nil || request.Session == nil {
		return nil, fmt.Errorf("debugger request context is closed")
	}
	effectiveType := firstNonEmpty(candidate.Type, candidate.RawType)
	if !isDebuggerRowType(effectiveType) {
		return nil, fmt.Errorf("debugger row control has unsupported type %s", effectiveType)
	}
	var component *sapgui.GuiComponent
	var err error
	if candidate.ID != "" {
		component, err = request.Session.FindById(candidate.ID)
	} else {
		component, err = request.Window.FindByName(candidate.Name, effectiveType)
	}
	if err != nil {
		return nil, fmt.Errorf("find debugger %s control %s: %w", effectiveType, firstNonEmpty(candidate.ID, candidate.Name), err)
	}
	if component == nil {
		return nil, fmt.Errorf("find debugger %s control %s: component not found", effectiveType, firstNonEmpty(candidate.ID, candidate.Name))
	}
	return &debuggerRowControl{request: request, candidate: candidate, component: component, effectiveType: effectiveType}, nil
}

func (c *debuggerRowControl) table() *sapgui.GuiTableControl {
	table, _ := sapgui.CreateComponent(c.component, "GuiTableControl").(*sapgui.GuiTableControl)
	return table
}

func (c *debuggerRowControl) grid() *sapgui.GuiGridView {
	grid, _ := sapgui.CreateComponent(c.component, "GuiGridView").(*sapgui.GuiGridView)
	return grid
}

func (c *debuggerRowControl) tree() *sapgui.GuiTree {
	tree, _ := sapgui.CreateComponent(c.component, "GuiTree").(*sapgui.GuiTree)
	return tree
}

func (c *debuggerRowControl) Close() {
	if c != nil && c.component != nil {
		c.component.Release()
		c.component = nil
	}
}

func (c *debuggerRowControl) Read(startRow, maxRows int) (debuggerRowsResult, error) {
	result := debuggerRowsResult{ElementID: firstNonEmpty(c.candidate.ID, c.candidate.Name), Type: c.effectiveType, StartRow: startRow}
	switch {
	case strings.EqualFold(c.effectiveType, "GuiTableControl"):
		return c.readTable(result, startRow, maxRows)
	case strings.EqualFold(c.effectiveType, "GuiGridView"):
		return c.readGrid(result, startRow, maxRows)
	case strings.EqualFold(c.effectiveType, "GuiTree"):
		return c.readTree(result, startRow, maxRows)
	default:
		return result, fmt.Errorf("unsupported debugger row control type %s", c.effectiveType)
	}
}

func (c *debuggerRowControl) WriteCell(absoluteRow int, column, value string) (string, error) {
	switch {
	case strings.EqualFold(c.effectiveType, "GuiGridView"):
		grid := c.grid()
		if grid == nil {
			return "", fmt.Errorf("debugger row control %s is not a GuiGridView", c.candidate.ID)
		}
		changeable, err := grid.CellChangeable(absoluteRow, column)
		if err != nil {
			return "", fmt.Errorf("read grid cell changeable state: %w", err)
		}
		if !changeable {
			return "", fmt.Errorf("grid cell row=%d column=%s is not changeable", absoluteRow, column)
		}
		if err := grid.ModifyCell(absoluteRow, column, value); err != nil {
			return "", fmt.Errorf("modify grid cell: %w", err)
		}
		if err := grid.PressEnter(); err != nil {
			return "", fmt.Errorf("commit grid cell: %w", err)
		}
		observed, err := grid.CellValue(absoluteRow, column)
		if err != nil {
			return "", fmt.Errorf("reread grid cell: %w", err)
		}
		return observed, nil
	case strings.EqualFold(c.effectiveType, "GuiTableControl"):
		columnIndex, err := strconv.Atoi(strings.TrimPrefix(column, "col_"))
		if err != nil {
			return "", fmt.Errorf("table column %s is not addressable", column)
		}
		return c.writeTableCell(absoluteRow, columnIndex, value)
	default:
		return "", fmt.Errorf("debugger row control %s has unsupported writable type %s", c.candidate.ID, c.effectiveType)
	}
}

func (c *debuggerRowControl) Select(absoluteRow int, rows debuggerRowsResult) error {
	switch {
	case strings.EqualFold(c.effectiveType, "GuiGridView"):
		if len(rows.Columns) == 0 {
			return fmt.Errorf("debugger grid has no selectable column")
		}
		column := strings.TrimSpace(fmt.Sprint(rows.Columns[0]["key"]))
		grid := c.grid()
		if grid == nil || column == "" {
			return fmt.Errorf("debugger grid has no selectable column")
		}
		if err := grid.SetCurrentCell(absoluteRow, column); err != nil {
			return fmt.Errorf("set debugger grid current cell: %w", err)
		}
		return grid.DoubleClick(absoluteRow, column)
	case strings.EqualFold(c.effectiveType, "GuiTableControl"):
		return c.selectTableRow(absoluteRow)
	case strings.EqualFold(c.effectiveType, "GuiTree"):
		rowOffset := -1
		for index := range rows.Rows {
			if rows.absoluteRow(index) == absoluteRow {
				rowOffset = index
				break
			}
		}
		if rowOffset < 0 {
			return fmt.Errorf("debugger tree row %d is unavailable", absoluteRow)
		}
		nodeKey := strings.TrimSpace(rows.Rows[rowOffset]["node_key"])
		tree := c.tree()
		if tree == nil || nodeKey == "" {
			return fmt.Errorf("debugger tree row %d has no node key", absoluteRow)
		}
		return tree.DoubleClickNode(nodeKey)
	default:
		return fmt.Errorf("unsupported debugger row control type %s", c.effectiveType)
	}
}

func (c *debuggerRowControl) readTable(result debuggerRowsResult, startRow, maxRows int) (output debuggerRowsResult, err error) {
	output = result
	table := c.table()
	if table == nil {
		return output, fmt.Errorf("debugger table %s is not a GuiTableControl", result.ElementID)
	}
	rowCount, err := table.RowCount()
	if err != nil {
		return output, fmt.Errorf("get debugger table row count: %w", err)
	}
	output.TotalCount = rowCount
	if startRow > rowCount {
		startRow = rowCount
		output.StartRow = startRow
	}
	visibleRowCount, err := table.VisibleRowCount()
	if err != nil {
		return output, fmt.Errorf("get debugger table visible row count: %w", err)
	}
	if visibleRowCount <= 0 && startRow < rowCount {
		return output, errors.New("debugger table has no visible rows")
	}
	columns, err := debuggerTableColumns(table)
	if err != nil {
		return output, err
	}
	if len(columns) == 0 && startRow < rowCount {
		return output, errors.New("debugger table has rows but no readable columns")
	}
	output.Columns = columns

	scrollbar, err := table.VerticalScrollbar()
	if err != nil {
		return output, fmt.Errorf("get debugger table vertical scrollbar: %w", err)
	}
	originalPosition, err := scrollbar.Position()
	if err != nil {
		scrollbar.Release()
		return output, fmt.Errorf("get debugger table scroll position: %w", err)
	}
	defer func() {
		restoreErr := scrollbar.SetPosition(originalPosition)
		scrollbar.Release()
		if err == nil && restoreErr != nil {
			err = fmt.Errorf("restore debugger table scroll position: %w", restoreErr)
		}
	}()

	endRow := min(startRow+maxRows, rowCount)
	output.Rows = make([]map[string]string, 0, endRow-startRow)
	output.RowIndices = make([]int, 0, endRow-startRow)
	for absoluteRow := startRow; absoluteRow < endRow; absoluteRow++ {
		visibleRow, visibleErr := ensureTableRowVisible(scrollbar, visibleRowCount, absoluteRow)
		if visibleErr != nil {
			return output, visibleErr
		}
		visibleRows, rowsErr := table.Rows()
		if rowsErr != nil {
			return output, fmt.Errorf("get debugger table visible rows: %w", rowsErr)
		}
		readableRows, countErr := visibleRows.Count()
		visibleRows.Release()
		if countErr != nil {
			return output, fmt.Errorf("get debugger table visible row count: %w", countErr)
		}
		if visibleRow < 0 || visibleRow >= readableRows {
			return output, fmt.Errorf("debugger table row %d maps outside visible Rows collection", absoluteRow)
		}
		row, rowErrors := readDebuggerVisibleTableCells(table, absoluteRow, visibleRow, len(columns))
		output.appendRow(absoluteRow, row, rowErrors)
	}
	if output.ReadErrorCount > 0 {
		return output, fmt.Errorf("read debugger table rows failed for %d cells", output.ReadErrorCount)
	}
	output.Truncated = endRow < rowCount
	if output.Truncated {
		output.NextStartRow = endRow
	}
	return output, nil
}

func (c *debuggerRowControl) readGrid(result debuggerRowsResult, startRow, maxRows int) (output debuggerRowsResult, err error) {
	output = result
	grid := c.grid()
	if grid == nil {
		return output, fmt.Errorf("debugger grid %s is not a GuiGridView", result.ElementID)
	}
	rowCount, err := grid.RowCount()
	if err != nil {
		return output, fmt.Errorf("get debugger grid row count: %w", err)
	}
	output.TotalCount = rowCount
	if startRow > rowCount {
		startRow = rowCount
		output.StartRow = startRow
	}
	columnOrder, err := grid.ColumnOrder()
	if err != nil {
		return output, fmt.Errorf("get debugger grid column order: %w", err)
	}
	defer columnOrder.Release()
	columnCount, err := columnOrder.Count()
	if err != nil {
		return output, fmt.Errorf("get debugger grid column count: %w", err)
	}
	columnNames := make([]string, 0, columnCount)
	for index := 0; index < columnCount; index++ {
		value, columnErr := columnOrder.ElementAt(index)
		if columnErr != nil {
			return output, fmt.Errorf("get debugger grid column %d: %w", index, columnErr)
		}
		name := strings.TrimSpace(utils.VariantValueToString(value))
		if name == "" {
			continue
		}
		columnNames = append(columnNames, name)
		title, _ := grid.DisplayedColumnTitle(name)
		output.Columns = append(output.Columns, debuggerColumnSummary(name, title))
	}
	if len(columnNames) == 0 && startRow < rowCount {
		return output, errors.New("debugger grid has rows but no readable columns")
	}

	endRow := min(startRow+maxRows, rowCount)
	output.Rows = make([]map[string]string, 0, endRow-startRow)
	output.RowIndices = make([]int, 0, endRow-startRow)
	originalFirstRow, restoreErr := grid.FirstVisibleRow()
	if restoreErr == nil {
		defer func() {
			if restore := grid.SetFirstVisibleRow(originalFirstRow); err == nil && restore != nil {
				err = fmt.Errorf("restore debugger grid first visible row: %w", restore)
			}
		}()
	}
	visibleCount, visibleErr := grid.VisibleRowCount()
	if visibleErr != nil || visibleCount <= 0 {
		visibleCount = max(endRow-startRow, 1)
	}
	for pageStart := startRow; pageStart < endRow; pageStart += visibleCount {
		if err := grid.SetFirstVisibleRow(pageStart); err != nil {
			return output, fmt.Errorf("set debugger grid first visible row to %d: %w", pageStart, err)
		}
		pageEnd := min(pageStart+visibleCount, endRow)
		for absoluteRow := pageStart; absoluteRow < pageEnd; absoluteRow++ {
			row := make(map[string]string, len(columnNames))
			readErrors := make([]map[string]interface{}, 0)
			for _, column := range columnNames {
				value, valueErr := grid.CellValue(absoluteRow, column)
				if valueErr != nil {
					readErrors = append(readErrors, map[string]interface{}{
						"row": absoluteRow, "key": column, "stage": "read_grid_cell", "error": valueErr.Error(),
					})
					continue
				}
				row[column] = value
			}
			output.appendRow(absoluteRow, row, readErrors)
		}
	}
	if output.ReadErrorCount > 0 {
		return output, fmt.Errorf("read debugger grid rows failed for %d cells", output.ReadErrorCount)
	}
	output.Truncated = endRow < rowCount
	if output.Truncated {
		output.NextStartRow = endRow
	}
	return output, nil
}

func (c *debuggerRowControl) readTree(result debuggerRowsResult, startRow, maxRows int) (debuggerRowsResult, error) {
	output := result
	tree := c.tree()
	if tree == nil {
		return output, fmt.Errorf("debugger tree %s is not a GuiTree", result.ElementID)
	}
	keys, err := tree.GetAllNodeKeys()
	if err != nil {
		return output, fmt.Errorf("get debugger tree node keys: %w", err)
	}
	output.TotalCount = len(keys)
	if startRow > len(keys) {
		startRow = len(keys)
		output.StartRow = startRow
	}
	columnNames, err := tree.GetColumnNames()
	if err != nil {
		return output, fmt.Errorf("get debugger tree column names: %w", err)
	}
	output.Columns = append(output.Columns,
		map[string]interface{}{"key": "node_key", "title": "Node Key"},
		map[string]interface{}{"key": "text", "title": "Text"},
	)
	for _, name := range columnNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		title, _ := tree.GetColumnTitleFromName(name)
		output.Columns = append(output.Columns, debuggerColumnSummary(name, title))
	}

	endRow := min(startRow+maxRows, len(keys))
	output.Rows = make([]map[string]string, 0, endRow-startRow)
	output.RowIndices = make([]int, 0, endRow-startRow)
	for absoluteRow := startRow; absoluteRow < endRow; absoluteRow++ {
		key := keys[absoluteRow]
		row := map[string]string{"node_key": key}
		readErrors := make([]map[string]interface{}, 0)
		if value, valueErr := tree.GetNodeTextByKey(key); valueErr != nil {
			readErrors = append(readErrors, map[string]interface{}{
				"row": absoluteRow, "key": "text", "stage": "read_tree_node_text", "error": valueErr.Error(),
			})
		} else {
			row["text"] = value
		}
		for _, name := range columnNames {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if value, valueErr := tree.GetItemText(key, name); valueErr != nil {
				readErrors = append(readErrors, map[string]interface{}{
					"row": absoluteRow, "key": name, "stage": "read_tree_cell", "error": valueErr.Error(),
				})
			} else {
				row[name] = value
			}
		}
		output.appendRow(absoluteRow, row, readErrors)
	}
	if output.ReadErrorCount > 0 {
		return output, fmt.Errorf("read debugger tree rows failed for %d cells", output.ReadErrorCount)
	}
	output.Truncated = endRow < len(keys)
	if output.Truncated {
		output.NextStartRow = endRow
	}
	return output, nil
}

func debuggerTableColumns(table *sapgui.GuiTableControl) ([]map[string]interface{}, error) {
	columns, err := table.Columns()
	if err != nil {
		return nil, fmt.Errorf("get debugger table columns: %w", err)
	}
	defer columns.Release()
	count, err := columns.Count()
	if err != nil {
		return nil, fmt.Errorf("get debugger table column count: %w", err)
	}
	result := make([]map[string]interface{}, 0, count)
	for index := 0; index < count; index++ {
		title := ""
		column, columnErr := table.ColumnAt(index)
		if columnErr == nil && column != nil {
			title = strings.TrimSpace(column.Title())
			column.Release()
		}
		result = append(result, debuggerColumnSummary(fmt.Sprintf("col_%d", index), title))
	}
	return result, nil
}

func readDebuggerVisibleTableCells(table *sapgui.GuiTableControl, absoluteRow, visibleRow, columnCount int) (map[string]string, []map[string]interface{}) {
	return readVisibleTableRowCells(table, absoluteRow, visibleRow, columnCount)
}

func (c *debuggerRowControl) writeTableCell(absoluteRow, columnIndex int, value string) (observed string, err error) {
	table := c.table()
	if table == nil {
		return "", fmt.Errorf("debugger row control %s is not a GuiTableControl", c.candidate.ID)
	}
	visibleRowCount, err := table.VisibleRowCount()
	if err != nil {
		return "", fmt.Errorf("get table visible row count: %w", err)
	}
	scrollbar, err := table.VerticalScrollbar()
	if err != nil {
		return "", fmt.Errorf("get table vertical scrollbar: %w", err)
	}
	originalPosition, err := scrollbar.Position()
	if err != nil {
		scrollbar.Release()
		return "", fmt.Errorf("get table scroll position: %w", err)
	}
	defer func() {
		restoreErr := scrollbar.SetPosition(originalPosition)
		scrollbar.Release()
		if restoreErr != nil {
			slog.Warn("failed to restore debugger table scroll position", "row", absoluteRow, "error", restoreErr)
		}
	}()
	visibleRow, err := ensureTableRowVisible(scrollbar, visibleRowCount, absoluteRow)
	if err != nil {
		return "", err
	}
	rowComponent, err := table.VisibleRow(visibleRow)
	if err != nil {
		return "", fmt.Errorf("get visible table row %d: %w", absoluteRow, err)
	}
	if rowComponent == nil {
		return "", fmt.Errorf("get visible table row %d: component not found", absoluteRow)
	}
	tableRow := rowComponent
	cell, err := tableRow.ElementAt(columnIndex)
	if err != nil {
		rowComponent.Release()
		return "", fmt.Errorf("get visible table cell row=%d column=%d: %w", absoluteRow, columnIndex, err)
	}
	if cell == nil {
		rowComponent.Release()
		return "", fmt.Errorf("get visible table cell row=%d column=%d: component not found", absoluteRow, columnIndex)
	}
	visual := sapgui.NewGuiVComponentFromComponent(cell)
	changeable, err := visual.Changeable()
	if err != nil || !changeable {
		cell.Release()
		rowComponent.Release()
		return "", fmt.Errorf("table cell row=%d column=%d is not changeable", absoluteRow, columnIndex)
	}
	if err := visual.SetText(value); err != nil {
		cell.Release()
		rowComponent.Release()
		return "", fmt.Errorf("set table cell: %w", err)
	}
	cell.Release()
	rowComponent.Release()
	if err := c.request.Session.SendVKey(c.request.WindowID, int(sapgui.VKeyEnter)); err != nil {
		return "", fmt.Errorf("commit table cell: %w", err)
	}
	if err := safeWaitForProcessing(c.request.Session, 10); err != nil {
		return "", fmt.Errorf("wait for table cell commit: %w", err)
	}
	visibleRow, err = ensureTableRowVisible(scrollbar, visibleRowCount, absoluteRow)
	if err != nil {
		return "", err
	}
	observed, err = readDebuggerVisibleTableCell(table, visibleRow, columnIndex)
	if err != nil {
		return "", fmt.Errorf("reread table cell row=%d column=%d: %w", absoluteRow, columnIndex, err)
	}
	return observed, nil
}

func (c *debuggerRowControl) selectTableRow(absoluteRow int) error {
	table := c.table()
	if table == nil {
		return fmt.Errorf("debugger row control %s is not a GuiTableControl", c.candidate.ID)
	}
	visibleRowCount, err := table.VisibleRowCount()
	if err != nil {
		return fmt.Errorf("get table visible row count: %w", err)
	}
	scrollbar, err := table.VerticalScrollbar()
	if err != nil {
		return fmt.Errorf("get table vertical scrollbar: %w", err)
	}
	defer scrollbar.Release()
	visibleRow, err := ensureTableRowVisible(scrollbar, visibleRowCount, absoluteRow)
	if err != nil {
		return err
	}
	if err := table.SelectVisibleRow(visibleRow, true); err != nil {
		return fmt.Errorf("select visible table row %d: %w", visibleRow, err)
	}
	return c.request.Session.SendVKey(c.request.WindowID, int(sapgui.VKeyEnter))
}

func readDebuggerVisibleTableCell(table *sapgui.GuiTableControl, visibleRow, column int) (string, error) {
	rowComponent, err := table.VisibleRow(visibleRow)
	if err != nil {
		return "", err
	}
	if rowComponent == nil {
		return "", fmt.Errorf("row component not found")
	}
	defer rowComponent.Release()
	tableRow := rowComponent
	cell, err := tableRow.ElementAt(column)
	if err != nil {
		return "", err
	}
	if cell == nil {
		return "", fmt.Errorf("cell component not found")
	}
	defer cell.Release()
	visual := sapgui.NewGuiVComponentFromComponent(cell)
	return visual.Text()
}
