package handle

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sap-gui-mcp/config"
	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
	"strings"
	"time"
)

func gridViewDispatchDirect(req pipeWorkerRequest, elementID, action string, payload map[string]interface{}) (map[string]interface{}, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action == "" {
		return nil, fmt.Errorf("grid_action is required")
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, fmt.Errorf("resolve session for grid view: %w", err)
	}

	component, err := session.FindById(elementID)
	if err != nil {
		return nil, fmt.Errorf("find grid view %s: %w", elementID, err)
	}
	defer component.Release()

	// 使用工厂创建 GuiGridView
	gridViewInterface := sapgui.CreateComponent(component, "GuiGridView")
	gridView, ok := gridViewInterface.(*sapgui.GuiGridView)
	if !ok {
		return nil, fmt.Errorf("component %s is not a GuiGridView", elementID)
	}

	data := map[string]interface{}{}

	switch action {
	case "click":
		row, ok := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		if !ok || column == "" {
			return nil, fmt.Errorf("row_index and column are required for grid click")
		}
		err = gridView.Click(row, column)
	case "double_click":
		row, ok := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		if !ok || column == "" {
			return nil, fmt.Errorf("row_index and column are required for grid double_click")
		}
		err = gridView.DoubleClick(row, column)
	case "press_button":
		row, ok := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		if !ok || column == "" {
			return nil, fmt.Errorf("row_index and column are required for grid press_button")
		}
		err = gridView.PressButton(row, column)
	case "press_enter":
		err = gridView.PressEnter()
	case "press_f4":
		err = gridView.PressF4()
	case "press_column_header":
		column := stringPayload(payload, "column")
		if column == "" {
			return nil, fmt.Errorf("column is required for grid press_column_header")
		}
		err = gridView.PressColumnHeader(column)
	case "double_click_current":
		err = gridView.DoubleClickCurrentCell()
	case "context_menu":
		err = gridView.ContextMenu()
	case "select_all":
		err = gridView.SelectAll()
	case "select_column":
		column := stringPayload(payload, "column")
		if column == "" {
			return nil, fmt.Errorf("column is required for grid select_column")
		}
		err = gridView.SelectColumn(column)
	case "set_selected_rows":
		rows := stringPayload(payload, "rows")
		if rows == "" {
			return nil, fmt.Errorf("rows is required for grid set_selected_rows")
		}
		err = gridView.SetSelectedRows(rows)
	case "set_current_cell":
		row, ok := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		if !ok || column == "" {
			return nil, fmt.Errorf("row_index and column are required for grid set_current_cell")
		}
		err = gridView.SetCurrentCell(row, column)
	case "set_current_cell_row":
		row, ok := intPayload(payload, "row_index")
		if !ok {
			return nil, fmt.Errorf("row_index is required for grid set_current_cell_row")
		}
		err = gridView.SetCurrentCellRow(row)
	case "modify_cell":
		row, ok := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		value := rawStringPayload(payload, "value")
		if !ok || column == "" {
			return nil, fmt.Errorf("row_index and column are required for grid modify_cell")
		}
		err = gridView.ModifyCell(row, column, value)
	case "modify_checkbox":
		row, rowOK := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		checked, checkedOK := boolPayload(payload, "checked")
		if !rowOK || column == "" || !checkedOK {
			return nil, fmt.Errorf("row_index, column and checked are required for grid modify_checkbox")
		}
		err = gridView.ModifyCheckBox(row, column, checked)
	case "set_first_visible_row":
		row, ok := intPayload(payload, "row_index")
		if !ok {
			return nil, fmt.Errorf("row_index is required for grid set_first_visible_row")
		}
		err = gridView.SetFirstVisibleRow(row)
	case "insert_rows":
		rows := stringPayload(payload, "rows")
		if rows == "" {
			return nil, fmt.Errorf("rows is required for grid insert_rows")
		}
		err = gridView.InsertRows(rows)
	case "delete_rows":
		rows := stringPayload(payload, "rows")
		if rows == "" {
			return nil, fmt.Errorf("rows is required for grid delete_rows")
		}
		err = gridView.DeleteRows(rows)
	case "duplicate_rows":
		rows := stringPayload(payload, "rows")
		if rows == "" {
			return nil, fmt.Errorf("rows is required for grid duplicate_rows")
		}
		err = gridView.DuplicateRows(rows)
	case "toolbar_press":
		buttonID := stringPayload(payload, "button_id")
		if buttonID == "" {
			return nil, fmt.Errorf("button_id is required for grid toolbar_press")
		}
		err = gridView.PressToolbarButton(buttonID)
	case "toolbar_context":
		buttonID := stringPayload(payload, "button_id")
		if buttonID == "" {
			return nil, fmt.Errorf("button_id is required for grid toolbar_context")
		}
		err = gridView.PressToolbarContextButton(buttonID)
	case "toolbar_list_menu_items":
		buttonID := stringPayload(payload, "button_id")
		if buttonID == "" {
			return nil, fmt.Errorf("button_id is required for grid toolbar_list_menu_items")
		}
		if err = gridView.PressToolbarContextButton(buttonID); err != nil {
			return nil, err
		}
		items, listErr := gridToolbarMenuItems(gridView)
		if listErr != nil {
			return nil, fmt.Errorf("list toolbar menu items for button %s: %w", buttonID, listErr)
		}
		data["button_id"] = buttonID
		data["menu_opened"] = true
		data["menu_items"] = items
	case "toolbar_select_menu":
		menuItemID := stringPayload(payload, "menu_item_id")
		if menuItemID == "" {
			return nil, fmt.Errorf("menu_item_id is required for grid toolbar_select_menu")
		}
		err = gridView.SelectToolbarMenuItem(menuItemID)
	case "set_column_width":
		column := stringPayload(payload, "column")
		width, ok := intPayload(payload, "width")
		if column == "" || !ok {
			return nil, fmt.Errorf("column and width are required for grid set_column_width")
		}
		err = gridView.SetColumnWidth(column, width)
	case "is_hotspot":
		row, ok := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		if !ok || column == "" {
			return nil, fmt.Errorf("row_index and column are required for grid is_hotspot")
		}
		value, readErr := gridView.IsCellHotspot(row, column)
		if readErr != nil {
			return nil, readErr
		}
		data["row_index"] = row
		data["column"] = column
		data["is_hotspot"] = value
	case "get_selected_rows":
		value, readErr := gridView.SelectedRows()
		if readErr != nil {
			return nil, readErr
		}
		data["selected_rows"] = value
		data["message"] = fmt.Sprintf("Selected rows: %s", value)
	case "get_cell":
		row, ok := intPayload(payload, "row_index")
		column := stringPayload(payload, "column")
		if !ok || column == "" {
			return nil, fmt.Errorf("row_index and column are required for grid get_cell")
		}
		value, readErr := gridView.CellValue(row, column)
		if readErr != nil {
			return nil, readErr
		}
		data["element_id"] = elementID
		data["row_index"] = row
		data["column"] = column
		data["value"] = value
	case "get_current_cell":
		row, readErr := gridView.CurrentCellRow()
		if readErr != nil {
			return nil, readErr
		}
		column, readErr := gridView.CurrentCellColumn()
		if readErr != nil {
			return nil, readErr
		}
		data["row_index"] = row
		data["column"] = column
		data["message"] = fmt.Sprintf("Current cell is row %d, column '%s'", row, column)
	case "list_toolbar_buttons":
		count, readErr := gridView.ToolbarButtonCount()
		if readErr != nil {
			return nil, readErr
		}
		buttons := make([]map[string]interface{}, 0, count)
		for position := 0; position < count; position++ {
			buttons = append(buttons, directGridToolbarButton(gridView, position))
		}
		data["toolbar_button_count"] = count
		data["buttons"] = buttons
	case "get_column_order":
		columnOrder, readErr := gridView.ColumnOrder()
		if readErr != nil {
			return nil, readErr
		}
		if columnOrder != nil {
			defer columnOrder.Release()
		}
		columns := []string{}
		if columnOrder != nil {
			count, _ := columnOrder.Count()
			for index := 0; index < count; index++ {
				if value, itemErr := columnOrder.Item(index); itemErr == nil {
					if column, ok := value.(string); ok {
						columns = append(columns, column)
					}
				}
			}
		}
		data["column_order"] = columns
		data["message"] = fmt.Sprintf("Column order: %v", columns)
	case "get_selection_mode":
		value, readErr := gridView.SelectionMode()
		if readErr != nil {
			return nil, readErr
		}
		data["selection_mode"] = value
		data["message"] = fmt.Sprintf("Selection mode: %s", value)
	case "get_title":
		value, readErr := gridView.Title()
		if readErr != nil {
			return nil, readErr
		}
		data["title"] = value
	case "get_sort_type":
		column := stringPayload(payload, "column")
		if column == "" {
			return nil, fmt.Errorf("column is required for grid get_sort_type")
		}
		value, readErr := gridView.ColumnSortType(column)
		if readErr != nil {
			return nil, readErr
		}
		data["column"] = column
		data["sort_type"] = value
	default:
		return nil, fmt.Errorf("unsupported grid_action %q", action)
	}

	if err != nil {
		return nil, fmt.Errorf("grid_view %s on %s: %w", action, elementID, err)
	}

	slog.Info("Pipe worker dispatched grid view action",
		"element_id", responseElementID(elementID),
		"grid_action", action,
	)

	return data, nil
}

func directGridToolbarButton(gridView *sapgui.GuiGridView, position int) map[string]interface{} {
	button := map[string]interface{}{
		"position": position,
		"id":       "",
		"text":     "",
		"tooltip":  "",
		"type":     "",
		"icon":     "",
		"enabled":  false,
		"checked":  false,
	}
	if value, err := gridView.ToolbarButtonId(position); err == nil {
		button["id"] = value
	}
	if value, err := gridView.ToolbarButtonText(position); err == nil {
		button["text"] = value
	}
	if value, err := gridView.ToolbarButtonTooltip(position); err == nil {
		button["tooltip"] = value
	}
	if value, err := gridView.ToolbarButtonType(position); err == nil {
		button["type"] = value
	}
	if value, err := gridView.ToolbarButtonIcon(position); err == nil {
		button["icon"] = value
	}
	if value, err := gridView.ToolbarButtonEnabled(position); err == nil {
		button["enabled"] = value
	}
	if value, err := gridView.ToolbarButtonChecked(position); err == nil {
		button["checked"] = value
	}
	return button
}

func gridToolbarMenuItems(gridView *sapgui.GuiGridView) ([]map[string]interface{}, error) {
	menu, err := gridView.CurrentContextMenu()
	if err != nil {
		return nil, fmt.Errorf("get CurrentContextMenu: %w", err)
	}
	if menu == nil {
		return nil, fmt.Errorf("CurrentContextMenu is nil")
	}
	defer menu.Release()

	children, err := menu.Children()
	if err != nil {
		return nil, fmt.Errorf("get context menu children: %w", err)
	}
	if children == nil {
		return nil, fmt.Errorf("context menu children is nil")
	}
	defer children.Release()

	count, countErr := children.Count()
	if countErr != nil {
		return nil, fmt.Errorf("count context menu children: %w", countErr)
	}

	items := make([]map[string]interface{}, 0, count)
	for i := int32(0); i < count; i++ {
		itemComp, err := children.ElementAt(int(i))
		if err != nil {
			continue
		}

		items = append(items, map[string]interface{}{
			"position": i,
			"id":       observableComponentID(itemComp),
			"name":     observableComponentName(itemComp),
			"text":     componentTextBestEffort(itemComp),
			"type":     itemComp.Type(),
			"tooltip":  componentTooltipBestEffort(itemComp),
		})

		itemComp.Release() // Release immediately after reading properties
	}
	return items, nil
}

const (
	gridExportMenuItemID       = "&PC"
	gridExportMenuWaitTimeout  = 2 * time.Second
	gridExportMenuPollInterval = 100 * time.Millisecond
)

func waitGridToolbarMenuItems(gridView *sapgui.GuiGridView) ([]map[string]interface{}, error) {
	deadline := time.Now().Add(gridExportMenuWaitTimeout)
	var lastErr error
	var lastItems []map[string]interface{}
	for {
		items, err := gridToolbarMenuItems(gridView)
		if err == nil {
			lastItems = items
			if gridToolbarMenuContains(items, gridExportMenuItemID) {
				return items, nil
			}
			lastErr = fmt.Errorf("export context menu item %s not observed", gridExportMenuItemID)
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("CurrentContextMenu has no items")
		}
		if !time.Now().Before(deadline) {
			return lastItems, lastErr
		}
		time.Sleep(gridExportMenuPollInterval)
	}
}

func gridToolbarMenuContains(items []map[string]interface{}, menuItemID string) bool {
	menuItemID = strings.TrimSpace(menuItemID)
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(firstStringField(item, "id")), menuItemID) ||
			strings.EqualFold(strings.TrimSpace(firstStringField(item, "name")), menuItemID) {
			return true
		}
	}
	return false
}

func gridViewExportFailure(stage, errorCode string, menuItems []map[string]interface{}, err error) (map[string]interface{}, error) {
	if menuItems == nil {
		menuItems = []map[string]interface{}{}
	}
	data := map[string]interface{}{
		"stage":                    stage,
		"wait_state":               errorCode,
		"error_code":               errorCode,
		"dispatch_accepted":        true,
		"operation_state":          "failed",
		"target_menu_item_id":      gridExportMenuItemID,
		"menu_items":               menuItems,
		"export_action_dispatched": stage != "open_export_menu" && stage != "wait_export_menu" && stage != "verify_export_menu_item",
	}
	if err != nil {
		data["diagnostic_error"] = err.Error()
	}
	return data, err
}

func gridViewExportDirect(req pipeWorkerRequest, elementID, directory, filename, encoding string) (map[string]interface{}, error) {
	directory = strings.TrimSpace(directory)
	filename = strings.TrimSpace(filename)
	if directory == "" || filename == "" {
		return nil, fmt.Errorf("directory and filename are required")
	}
	if strings.TrimSpace(encoding) == "" {
		encoding = "4110"
	}
	fullPath := filepath.Join(directory, filename)
	start := time.Now()

	cfg, err := config.GetConfig()
	if err != nil {
		return gridViewExportFailure("validate_export_path", "export_config_failed", nil, err)
	}
	validatedPath, err := validateExportPath(cfg.ExportRootDir, directory, filename)
	if err != nil {
		return gridViewExportFailure("validate_export_path", "export_path_rejected", nil, err)
	}
	fullPath = validatedPath

	session, _, err := workerServerSession(req)
	if err != nil {
		return gridViewExportFailure("resolve_session", "export_session_resolve_failed", nil, fmt.Errorf("resolve session for grid export: %w", err))
	}

	component, err := session.FindById(elementID)
	if err != nil {
		return gridViewExportFailure("find_grid_view", "export_grid_not_found", nil, fmt.Errorf("find grid view %s: %w", elementID, err))
	}
	defer component.Release()

	gridViewInterface := sapgui.CreateComponent(component, "GuiGridView")
	gridView, ok := gridViewInterface.(*sapgui.GuiGridView)
	if !ok {
		return gridViewExportFailure("resolve_grid_view", "export_grid_type_mismatch", nil, fmt.Errorf("component %s is not a GuiGridView", elementID))
	}

	if err := gridView.PressToolbarContextButton("&MB_EXPORT"); err != nil {
		return gridViewExportFailure("open_export_menu", "export_menu_open_failed", nil, fmt.Errorf("open export toolbar menu: %w", err))
	}

	menuItems, err := waitGridToolbarMenuItems(gridView)
	if err != nil {
		if len(menuItems) > 0 {
			return gridViewExportFailure("verify_export_menu_item", "export_menu_item_unavailable", menuItems, fmt.Errorf("verify export context menu item %s: %w", gridExportMenuItemID, err))
		}
		return gridViewExportFailure("wait_export_menu", "export_menu_not_ready", menuItems, fmt.Errorf("wait for export context menu: %w", err))
	}
	if !gridToolbarMenuContains(menuItems, gridExportMenuItemID) {
		return gridViewExportFailure("verify_export_menu_item", "export_menu_item_unavailable", menuItems, fmt.Errorf("export context menu item %s is unavailable", gridExportMenuItemID))
	}

	if err := gridView.SelectContextMenuItem(gridExportMenuItemID); err != nil {
		return gridViewExportFailure("select_export_menu_item", "export_menu_item_select_failed", menuItems, fmt.Errorf("select local file export option: %w", err))
	}
	time.Sleep(500 * time.Millisecond)

	if present, title := popupPresent(session); present {
		if err := waitForUserDismissedModal(session, 30*time.Second); err != nil {
			return gridViewExportFailure("confirm_export_format", "export_format_user_action_required", menuItems,
				fmt.Errorf("user_action_required: export format modal %q must be handled by the user: %w", title, err))
		}
	}
	time.Sleep(500 * time.Millisecond)

	if err := setTextViaSapgui(session, "wnd[1]/usr/ctxtDY_PATH", directory); err != nil {
		return gridViewExportFailure("set_export_path", "export_path_set_failed", menuItems, fmt.Errorf("set export path: %w", err))
	}
	if err := setTextViaSapgui(session, "wnd[1]/usr/ctxtDY_FILENAME", filename); err != nil {
		return gridViewExportFailure("set_export_filename", "export_filename_set_failed", menuItems, fmt.Errorf("set export filename: %w", err))
	}
	_ = setTextViaSapgui(session, "wnd[1]/usr/ctxtDY_FILE_ENCODING", encoding)

	if err := pressButtonViaSapgui(session, "wnd[1]/tbar[0]/btn[11]"); err != nil {
		return gridViewExportFailure("save_export_file", "export_save_failed", menuItems, fmt.Errorf("press export save button: %w", err))
	}

	dialogResult := WaitAndDismissSecurityDialog(session, 60000)

	if dialogResult.Found {
		if dialogResult.Dismissed {
			slog.Info("Grid view export completed, security dialog was dismissed",
				"element_id", responseElementID(elementID),
				"dialog_title", dialogResult.Title,
				"waited_ms", dialogResult.WaitedMs,
			)
		} else {
			if dialogResult.Error != nil {
				return gridViewExportFailure("handle_security_dialog", "export_security_dialog_failed", menuItems,
					fmt.Errorf("security dialog handling failed: %w. Dialog title: %s. Manual intervention may be required", dialogResult.Error, dialogResult.Title))
			}
		}
	} else {
		slog.Debug("Grid view export completed without security dialog",
			"element_id", responseElementID(elementID),
		)
	}

	data := map[string]interface{}{
		"stage":                    "complete",
		"file_path":                fullPath,
		"directory":                directory,
		"filename":                 filename,
		"encoding":                 encoding,
		"elapsed_ms":               time.Since(start).Milliseconds(),
		"target_menu_item_id":      gridExportMenuItemID,
		"menu_items":               menuItems,
		"export_action_dispatched": true,
	}
	if info, err := os.Stat(fullPath); err == nil {
		if info.ModTime().Before(start.Add(-2 * time.Second)) {
			return gridViewExportFailure("verify_export_file", "export_file_stale", menuItems, fmt.Errorf("export destination was not updated: %s", fullPath))
		}
		data["status"] = "success"
		data["file_size"] = info.Size()
		data["message"] = fmt.Sprintf("Exported to: %s (%d bytes)", fullPath, info.Size())
	} else {
		return gridViewExportFailure("verify_export_file", "export_file_not_created", menuItems, fmt.Errorf("export completed without creating a new file: %s", fullPath))
	}
	slog.Info("Pipe worker dispatched grid view export",
		"element_id", responseElementID(elementID),
		"file_path", fullPath,
		"elapsed_ms", data["elapsed_ms"],
	)
	return data, nil
}

func directReadGridViewRows(grid *sapgui.GuiGridView, elementID string, startRow, maxRows int) (map[string]interface{}, error) {
	rowCount, err := grid.RowCount()
	if err != nil {
		return nil, fmt.Errorf("get grid row count: %w", err)
	}

	columnOrder, err := grid.ColumnOrder()
	if err != nil {
		return nil, fmt.Errorf("get grid column order: %w", err)
	}
	defer columnOrder.Release()

	columnCount, err := columnOrder.Count()
	if err != nil {
		return nil, fmt.Errorf("get column count: %w", err)
	}

	columns := make([]string, 0, columnCount)
	for i := 0; i < columnCount; i++ {
		colVal, err := columnOrder.ElementAt(i)
		if err != nil {
			continue
		}
		colStr := utils.VariantValueToString(colVal)
		if colStr != "" {
			columns = append(columns, colStr)
		}
	}

	endRow := startRow + maxRows
	if endRow > rowCount {
		endRow = rowCount
	}
	if endRow < startRow {
		endRow = startRow
	}

	originalFirstRow, restoreOK := grid.FirstVisibleRow()
	if restoreOK == nil {
		defer func() {
			if err := grid.SetFirstVisibleRow(originalFirstRow); err != nil {
				slog.Warn("Pipe worker failed to restore grid first visible row",
					"element_id", responseElementID(elementID),
					"original_first_row", originalFirstRow,
					"error", err,
				)
			}
		}()
	}

	visibleCount, err := grid.VisibleRowCount()
	if err != nil || visibleCount <= 0 {
		visibleCount = endRow - startRow
	}
	if visibleCount <= 0 {
		visibleCount = 1
	}

	rowsData := make([]map[string]string, 0, endRow-startRow)
	for pageStart := startRow; pageStart < endRow; pageStart += visibleCount {
		if err := grid.SetFirstVisibleRow(pageStart); err != nil {
			return nil, fmt.Errorf("set grid first visible row to %d: %w", pageStart, err)
		}
		pageEnd := pageStart + visibleCount
		if pageEnd > endRow {
			pageEnd = endRow
		}
		for row := pageStart; row < pageEnd; row++ {
			rowData := make(map[string]string, len(columns))
			for _, col := range columns {
				if value, err := grid.CellValue(row, col); err == nil {
					rowData[col] = value
				}
			}
			rowsData = append(rowsData, rowData)
		}
	}

	return map[string]interface{}{
		"element_id":   elementID,
		"type":         "GuiGridView",
		"start_row":    startRow,
		"end_row":      endRow - 1,
		"total_rows":   rowCount,
		"column_order": columns,
		"rows_data":    rowsData,
		"rows_count":   len(rowsData),
		"truncated":    endRow < rowCount,
		"next_start_row": func() interface{} {
			if endRow < rowCount {
				return endRow
			}
			return nil
		}(),
		"hint": "rows_data contains only the requested page. If truncated=true, call table_read action=rows again with start_row=next_start_row.",
	}, nil
}

func pressButtonViaSapgui(session *sapgui.GuiSession, buttonID string) error {
	comp, err := session.FindById(buttonID)
	if err != nil {
		return fmt.Errorf("find button %s: %w", buttonID, err)
	}
	btn := sapgui.NewGuiButtonFromComponent(comp)
	defer btn.Release()
	return btn.Press()
}

func setTextViaSapgui(session *sapgui.GuiSession, elementID, value string) error {
	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find element %s: %w", elementID, err)
	}
	defer comp.Release()
	vcomp := comp.AsGuiVComponent()
	if vcomp == nil {
		return fmt.Errorf("element %s is not a GuiVComponent", elementID)
	}
	return vcomp.SetText(value)
}
