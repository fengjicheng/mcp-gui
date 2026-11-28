package handle

import (
	"fmt"
	"log/slog"
	"strings"

	"sap-gui-mcp/sapgui"
)

const maxTableCellDiagnostics = 20

// isGridViewType checks if the component is a GuiGridView
func isGridViewType(typ, effectiveType string) bool {
	return strings.EqualFold(typ, "GuiGridView") || strings.EqualFold(effectiveType, "GuiGridView")
}

// isTableControlType checks if the component is a GuiTableControl
func isTableControlType(typ, effectiveType string) bool {
	effectiveFirst := strings.TrimSpace(effectiveType)
	if effectiveFirst == "" {
		effectiveFirst = typ
	}
	switch strings.ToLower(strings.TrimSpace(effectiveFirst)) {
	case "guitablecontrol":
		return true
	}
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "guitablecontrol":
		return true
	}
	return false
}

func resolveTableRuntimeType(component *sapgui.GuiComponent, elementID string) (typ, subtype, effectiveType, stage, errorCode string, err error) {
	typeInfo := component.ResolveTypeInfo()
	if typeInfo.Err != nil {
		return "", "", "", "resolve_type", "type_unavailable", fmt.Errorf("resolve table component type: %w", typeInfo.Err)
	}

	rawType := strings.TrimSpace(typeInfo.RawType)
	subtype = strings.TrimSpace(typeInfo.SubType)
	effectiveType = strings.TrimSpace(typeInfo.EffectiveType)
	if strings.EqualFold(rawType, "GuiShell") {
		specific := sapgui.CreateComponent(component, "GuiShell")
		shell, ok := specific.(*sapgui.GuiShell)
		if !ok {
			return rawType, subtype, effectiveType, "resolve_subtype", "subtype_unavailable", fmt.Errorf("%s: component factory returned %T", elementID, specific)
		}
		subtype, err = shell.SubType()
		if err != nil {
			return rawType, "", effectiveType, "resolve_subtype", "subtype_unavailable", fmt.Errorf("read GuiShell.SubType for %s: %w", elementID, err)
		}
		subtype = strings.TrimSpace(subtype)
		if strings.EqualFold(subtype, "GridView") {
			effectiveType = "GuiGridView"
		} else {
			return rawType, subtype, effectiveType, "resolve_subtype", "unsupported_runtime_subtype", fmt.Errorf("%s is not a supported table runtime subtype: type=%s subtype=%s", elementID, rawType, subtype)
		}
	}

	if !isGridViewType(rawType, effectiveType) && !isTableControlType(rawType, effectiveType) {
		return rawType, subtype, effectiveType, "resolve_subtype", "unsupported_runtime_subtype", fmt.Errorf("%s is not a supported table runtime type: type=%s subtype=%s effective_type=%s", elementID, rawType, subtype, effectiveType)
	}
	return rawType, subtype, effectiveType, "", "", nil
}

func tableDispatchDirect(req pipeWorkerRequest, elementID, action string, payload map[string]interface{}) (map[string]interface{}, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action == "" {
		return nil, fmt.Errorf("table_action is required")
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return nil, fmt.Errorf("find table %s: %w", elementID, err)
	}
	defer component.Release()

	typ, subtype, effectiveType, stage, errorCode, typeErr := resolveTableRuntimeType(component, elementID)
	if typeErr != nil {
		return map[string]interface{}{
			"element_id":     elementID,
			"type":           typ,
			"subtype":        subtype,
			"effective_type": effectiveType,
			"stage":          stage,
			"error_code":     errorCode,
		}, typeErr
	}

	data := map[string]interface{}{
		"element_id":     elementID,
		"type":           typ,
		"subtype":        subtype,
		"effective_type": effectiveType,
	}

	switch action {
	case "read_rows":
		readData, readErr := directReadTableRows(component, elementID, typ, effectiveType, payload)
		if readErr != nil {
			return nil, readErr
		}
		for key, value := range readData {
			data[key] = value
		}
	case "read_info":
		if isGridViewType(typ, effectiveType) {
			gridView := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
			rowCount, readErr := gridView.RowCount()
			if readErr != nil {
				return nil, readErr
			}
			columnCount, readErr := gridView.ColumnCount()
			if readErr != nil {
				return nil, readErr
			}
			data["element_id"] = elementID
			data["type"] = "GuiGridView"
			data["row_count"] = rowCount
			data["column_count"] = columnCount
			data["current_row"], _ = gridView.CurrentCellRow()
			data["current_column"], _ = gridView.CurrentCellColumn()
			data["message"] = fmt.Sprintf("Grid view has %d rows and %d columns", rowCount, columnCount)
			if value, readErr := gridView.FirstVisibleRow(); readErr == nil {
				data["first_visible_row"] = value
			}
			if value, readErr := gridView.VisibleRowCount(); readErr == nil {
				data["visible_row_count"] = value
			}
			if value, readErr := gridView.SelectionMode(); readErr == nil {
				data["selection_mode"] = value
			}
			if value, readErr := gridView.FrozenColumnCount(); readErr == nil {
				data["frozen_columns"] = value
			}
			if value, readErr := gridView.FirstVisibleColumn(); readErr == nil {
				data["first_visible_column"] = value
			}
		} else if isTableControlType(typ, effectiveType) {
			tableControl := sapgui.CreateComponent(component, "GuiTableControl").(*sapgui.GuiTableControl)
			rowCount, readErr := tableControl.RowCount()
			if readErr != nil {
				return nil, readErr
			}
			columns, readErr := tableControl.Columns()
			if readErr != nil {
				return nil, readErr
			}
			columnCount := 0
			if columns != nil {
				defer columns.Release()
				columnCount, _ = columns.Count()
			}
			data["element_id"] = elementID
			data["type"] = "GuiTableControl"
			data["row_count"] = rowCount
			data["column_count"] = columnCount
			data["current_row"], _ = tableControl.CurrentRow()
			data["message"] = fmt.Sprintf("Table has %d rows and %d columns", rowCount, columnCount)
		} else {
			return nil, fmt.Errorf("%s is not a supported table control type: type=%s effective_type=%s", elementID, typ, effectiveType)
		}
	case "read_cell":
		row, ok := intPayload(payload, "row_index")
		if !ok {
			return nil, fmt.Errorf("row_index is required for table read_cell")
		}
		data["element_id"] = elementID
		data["row_index"] = row
		if isGridViewType(typ, effectiveType) {
			column := stringPayload(payload, "column")
			if column == "" {
				return nil, fmt.Errorf("column is required for GridView table read_cell")
			}
			gridView := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
			value, readErr := gridView.CellValue(row, column)
			if readErr != nil {
				return nil, readErr
			}
			data["column"] = column
			data["value"] = value
		} else if isTableControlType(typ, effectiveType) {
			column, columnOK := intPayload(payload, "col_index")
			if !columnOK {
				return nil, fmt.Errorf("col_index is required for TableControl table read_cell")
			}
			tableControl := sapgui.CreateComponent(component, "GuiTableControl").(*sapgui.GuiTableControl)
			value, readErr := tableControl.GetCellValue(row, column)
			if readErr != nil {
				return nil, readErr
			}
			data["col_index"] = column
			data["value"] = value
		} else {
			return nil, fmt.Errorf("%s is not a supported table control type: type=%s effective_type=%s", elementID, typ, effectiveType)
		}
	case "read_cell_info":
		if !isGridViewType(typ, effectiveType) {
			return nil, fmt.Errorf("cell_info is only supported for GuiGridView, element %s is not a GridView", elementID)
		}
		row, rowOK := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		if !rowOK || column == "" {
			return nil, fmt.Errorf("row_index and column are required for table read_cell_info")
		}
		gridView := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
		data["element_id"] = elementID
		data["row_index"] = row
		data["column"] = column
		if value, readErr := gridView.CellChangeable(row, column); readErr == nil {
			data["changeable"] = value
		}
		if value, readErr := gridView.CellColor(row, column); readErr == nil {
			data["color"] = value
			if info, infoErr := gridView.ColorInfo(value); infoErr == nil {
				data["color_info"] = info
			}
		}
		if value, readErr := gridView.CellIcon(row, column); readErr == nil {
			data["icon"] = value
		}
		if value, readErr := gridView.CellHotspotType(row, column); readErr == nil {
			data["hotspot_type"] = value
		}
		if value, readErr := gridView.HasCellF4Help(row, column); readErr == nil {
			data["has_f4_help"] = value
		}
		if value, readErr := gridView.CellTooltip(row, column); readErr == nil && value != "" {
			data["tooltip"] = value
		}
		if value, readErr := gridView.CellType(row, column); readErr == nil {
			data["cell_type"] = value
		}
	case "read_scroll":
		if !isGridViewType(typ, effectiveType) {
			return nil, fmt.Errorf("%s is not a GuiGridView and does not support table scroll reads", elementID)
		}
		gridView := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
		row, readErr := gridView.FirstVisibleRow()
		if readErr != nil {
			return nil, readErr
		}
		data["first_visible_row"] = row
	case "select":
		row, ok := intPayload(payload, "row_index")
		if !ok {
			return nil, fmt.Errorf("row_index is required for table select")
		}
		if isGridViewType(typ, effectiveType) {
			gridView := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
			err = gridView.SetCurrentCellRow(row)
		} else if isTableControlType(typ, effectiveType) {
			tableControl := sapgui.CreateComponent(component, "GuiTableControl").(*sapgui.GuiTableControl)
			mode := strings.ToLower(strings.TrimSpace(stringPayload(payload, "mode")))
			selected, selectedOK := boolPayload(payload, "selected")
			if !selectedOK {
				selected = true
			}
			if mode == "absolute" {
				err = tableControl.SelectAbsoluteRow(row, selected)
			} else {
				err = tableControl.SelectVisibleRow(row, selected)
			}
		} else {
			return nil, fmt.Errorf("%s is not a supported table control type: type=%s effective_type=%s", elementID, typ, effectiveType)
		}
	case "write":
		row, ok := intPayload(payload, "row_index")
		if !ok {
			return nil, fmt.Errorf("row_index is required for table write")
		}
		if isGridViewType(typ, effectiveType) {
			gridView := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
			column := stringPayload(payload, "column")
			if column == "" {
				return nil, fmt.Errorf("column is required for GridView table write")
			}
			if _, hasChecked := payload["checked"]; hasChecked {
				checked, checkedOK := boolPayload(payload, "checked")
				if !checkedOK {
					return nil, fmt.Errorf("checked is invalid for GridView table write")
				}
				err = gridView.ModifyCheckBox(row, column, checked)
			} else {
				value := rawStringPayload(payload, "value")
				err = gridView.ModifyCell(row, column, value)
			}
		} else if isTableControlType(typ, effectiveType) {
			tableControl := sapgui.CreateComponent(component, "GuiTableControl").(*sapgui.GuiTableControl)
			col, colOK := intPayload(payload, "col_index")
			if !colOK {
				return nil, fmt.Errorf("col_index is required for TableControl table write")
			}
			hasValue, hasValueOK := boolPayload(payload, "has_value")
			if !hasValueOK || !hasValue {
				return nil, fmt.Errorf("value is required for TableControl table write")
			}
			value := rawStringPayload(payload, "value")
			err = tableControl.SetCellValue(row, col, value)
		} else {
			return nil, fmt.Errorf("%s is not a supported table control type: type=%s effective_type=%s", elementID, typ, effectiveType)
		}
	case "scroll":
		if !isGridViewType(typ, effectiveType) {
			return nil, fmt.Errorf("%s is not a GuiGridView and does not support table scroll: type=%s effective_type=%s", elementID, typ, effectiveType)
		}
		gridView := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
		scrollAction := strings.ToLower(strings.TrimSpace(stringPayload(payload, "scroll_action")))
		targetRow := 0
		switch scrollAction {
		case "set":
			row, ok := intPayload(payload, "row_index")
			if !ok {
				return nil, fmt.Errorf("row_index is required for table scroll set")
			}
			targetRow = row
		case "top":
			targetRow = 0
		case "bottom":
			rowCount, err := gridView.RowCount()
			if err != nil {
				return nil, fmt.Errorf("get grid row count for bottom scroll: %w", err)
			}
			targetRow = rowCount - 1
		case "up", "page_up", "down", "page_down":
			currentRow, err := gridView.FirstVisibleRow()
			if err != nil {
				return nil, fmt.Errorf("get current first visible row: %w", err)
			}
			visibleRows, err := gridView.VisibleRowCount()
			if err != nil || visibleRows <= 0 {
				visibleRows = 20
			}
			if scrollAction == "up" || scrollAction == "page_up" {
				targetRow = currentRow - visibleRows
				if targetRow < 0 {
					targetRow = 0
				}
			} else {
				rowCount, err := gridView.RowCount()
				if err != nil {
					return nil, fmt.Errorf("get grid row count for down scroll: %w", err)
				}
				targetRow = currentRow + visibleRows
				if targetRow >= rowCount {
					targetRow = rowCount - 1
				}
			}
		default:
			return nil, fmt.Errorf("unsupported table scroll action %q", scrollAction)
		}
		if targetRow < 0 {
			targetRow = 0
		}
		err = gridView.SetFirstVisibleRow(targetRow)
	default:
		return nil, fmt.Errorf("unsupported table_action %q", action)
	}

	if err != nil {
		return nil, fmt.Errorf("table %s on %s: %w", action, elementID, err)
	}

	slog.Info("Pipe worker dispatched table action",
		"element_id", responseElementID(elementID),
		"table_action", action,
		"type", typ,
		"effective_type", effectiveType,
		"start_row", data["start_row"],
		"end_row", data["end_row"],
		"rows_count", data["rows_count"],
	)

	return data, nil
}

func directReadTableRows(component *sapgui.GuiComponent, elementID, typ, effectiveType string, payload map[string]interface{}) (map[string]interface{}, error) {
	startRow, _ := intPayload(payload, "start_row")
	maxRows, _ := intPayload(payload, "max_rows")
	if startRow < 0 {
		startRow = 0
	}
	if maxRows <= 0 {
		maxRows = 100
	}

	if isGridViewType(typ, effectiveType) {
		gridView := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
		return directReadGridViewRows(gridView, elementID, startRow, maxRows)
	}
	if isTableControlType(typ, effectiveType) {
		tableControl := sapgui.CreateComponent(component, "GuiTableControl").(*sapgui.GuiTableControl)
		return directReadTableControlRows(tableControl, elementID, startRow, maxRows)
	}
	return nil, fmt.Errorf("%s is not a supported table control type: type=%s effective_type=%s", elementID, typ, effectiveType)
}

func directReadTableControlRows(tableControl *sapgui.GuiTableControl, elementID string, startRow, maxRows int) (output map[string]interface{}, err error) {
	rowCount, err := tableControl.RowCount()
	if err != nil {
		return nil, fmt.Errorf("get table row count: %w", err)
	}

	columns, err := tableControl.Columns()
	if err != nil {
		return nil, fmt.Errorf("get table columns: %w", err)
	}
	defer columns.Release()

	colCount, err := columns.Count()
	if err != nil {
		return nil, fmt.Errorf("get table column count: %w", err)
	}

	endRow := startRow + maxRows
	if endRow > rowCount {
		endRow = rowCount
	}
	if endRow < startRow {
		endRow = startRow
	}

	rowsData := make([]map[string]string, 0, endRow-startRow)
	rowIndices := make([]int, 0, endRow-startRow)
	readDiagnostics := make([]map[string]interface{}, 0)
	readErrorCount := 0
	emptyRowsOmitted := 0
	if endRow > startRow {
		visibleRowCount, visibleErr := tableControl.VisibleRowCount()
		if visibleErr != nil {
			return nil, fmt.Errorf("get table visible row count: %w", visibleErr)
		}
		if visibleRowCount <= 0 {
			return nil, fmt.Errorf("table has no visible rows")
		}
		scrollbar, scrollErr := tableControl.VerticalScrollbar()
		if scrollErr != nil {
			return nil, fmt.Errorf("get table vertical scrollbar: %w", scrollErr)
		}
		originalPosition, positionErr := scrollbar.Position()
		if positionErr != nil {
			scrollbar.Release()
			return nil, fmt.Errorf("get table scroll position: %w", positionErr)
		}
		defer func() {
			restoreErr := scrollbar.SetPosition(originalPosition)
			scrollbar.Release()
			if err == nil && restoreErr != nil {
				err = fmt.Errorf("restore table scroll position: %w", restoreErr)
				output = nil
			}
		}()

		for row := startRow; row < endRow; row++ {
			visibleRow, visibleErr := ensureTableRowVisible(scrollbar, visibleRowCount, row)
			if visibleErr != nil {
				return nil, visibleErr
			}
			rowData, rowErrors := readVisibleTableRowCells(tableControl, row, visibleRow, colCount)
			readErrorCount += len(rowErrors)
			for _, item := range rowErrors {
				if len(readDiagnostics) < maxTableCellDiagnostics {
					readDiagnostics = append(readDiagnostics, item)
				}
			}
			if len(rowErrors) == 0 && tableRowIsEmpty(rowData) {
				emptyRowsOmitted++
				continue
			}
			rowsData = append(rowsData, rowData)
			rowIndices = append(rowIndices, row)
		}
	}
	if readErrorCount > 0 {
		return nil, fmt.Errorf("read table rows failed for %d cells: %v", readErrorCount, readDiagnostics)
	}

	output = map[string]interface{}{
		"element_id":         elementID,
		"type":               "GuiTableControl",
		"start_row":          startRow,
		"end_row":            endRow - 1,
		"total_rows":         rowCount,
		"col_count":          colCount,
		"rows_data":          rowsData,
		"row_indices":        rowIndices,
		"rows_count":         len(rowsData),
		"scanned_rows":       endRow - startRow,
		"empty_rows_omitted": emptyRowsOmitted,
		"truncated":          endRow < rowCount,
		"next_start_row": func() interface{} {
			if endRow < rowCount {
				return endRow
			}
			return nil
		}(),
		"hint": "rows_data contains only the requested page. If truncated=true, call table_read action=rows again with start_row=next_start_row.",
	}
	return output, nil
}

func ensureTableRowVisible(scrollbar *sapgui.GuiScrollbar, visibleRowCount, absoluteRow int) (int, error) {
	position, err := scrollbar.Position()
	if err != nil {
		return 0, fmt.Errorf("get table scroll position: %w", err)
	}
	if absoluteRow < position || absoluteRow >= position+visibleRowCount {
		minimum, err := scrollbar.Minimum()
		if err != nil {
			return 0, fmt.Errorf("get table minimum scroll position: %w", err)
		}
		maximum, err := scrollbar.Maximum()
		if err != nil {
			return 0, fmt.Errorf("get table maximum scroll position: %w", err)
		}
		if maximum < minimum {
			return 0, fmt.Errorf("invalid table scroll range %d..%d", minimum, maximum)
		}
		targetPosition := max(minimum, min(absoluteRow, maximum))
		if err := scrollbar.SetPosition(targetPosition); err != nil {
			return 0, fmt.Errorf("scroll table to row %d: %w", absoluteRow, err)
		}
		position, err = scrollbar.Position()
		if err != nil {
			return 0, fmt.Errorf("confirm table scroll position: %w", err)
		}
	}
	visibleRow := absoluteRow - position
	if visibleRow < 0 || visibleRow >= visibleRowCount {
		return 0, fmt.Errorf("table row %d is not visible after scrolling to %d", absoluteRow, position)
	}
	return visibleRow, nil
}

func readVisibleTableRowCells(table *sapgui.GuiTableControl, absoluteRow, visibleRow, columnCount int) (map[string]string, []map[string]interface{}) {
	rowData := make(map[string]string, columnCount)
	diagnostics := make([]map[string]interface{}, 0)
	rowComponent, err := table.VisibleRow(visibleRow)
	if err != nil {
		return rowData, []map[string]interface{}{{"row": absoluteRow, "stage": "get_visible_row", "error": err.Error()}}
	}
	if rowComponent == nil {
		return rowData, []map[string]interface{}{{"row": absoluteRow, "stage": "get_visible_row", "error": "component not found"}}
	}
	defer rowComponent.Release()
	tableRow := rowComponent
	physicalCount, err := tableRow.Count()
	if err != nil {
		return rowData, []map[string]interface{}{{"row": absoluteRow, "stage": "get_cell_count", "error": err.Error()}}
	}
	readCount := min(columnCount, physicalCount)
	for column := 0; column < readCount; column++ {
		key := fmt.Sprintf("col_%d", column)
		cell, cellErr := tableRow.ElementAt(column)
		if cellErr != nil {
			diagnostics = append(diagnostics, map[string]interface{}{"row": absoluteRow, "column": column, "key": key, "stage": "get_cell", "error": cellErr.Error()})
			continue
		}
		if cell == nil {
			diagnostics = append(diagnostics, map[string]interface{}{"row": absoluteRow, "column": column, "key": key, "stage": "get_cell", "error": "component not found"})
			continue
		}
		visual := sapgui.NewGuiVComponentFromComponent(cell)
		value, valueErr := visual.Text()
		cell.Release()
		if valueErr != nil {
			diagnostics = append(diagnostics, map[string]interface{}{"row": absoluteRow, "column": column, "key": key, "stage": "read_text", "error": valueErr.Error()})
			continue
		}
		rowData[key] = value
	}
	return rowData, diagnostics
}

func tableRowIsEmpty(row map[string]string) bool {
	for _, value := range row {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}
