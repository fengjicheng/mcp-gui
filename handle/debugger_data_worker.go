//go:build windows

package handle

import (
	"fmt"
	"log/slog"
	"strings"
)

func handleDebuggerReadVariable(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := debuggerWorkerResponse(req, info)
	if err := validateRequest(req).RequireSessionID().RequirePayload("name").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}
	name := strings.TrimSpace(stringPayload(req.Payload, "name"))
	if name == "" {
		return errorResponse(resp, "invalid_request", "invalid_name", "name must not be empty")
	}
	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	defer requestCtx.Close()

	variable, found, readErr := readDebuggerVariable(req, requestCtx, name)
	if readErr != nil {
		return debuggerDataError(resp, "variable_read_failed", readErr.Error())
	}
	if !found {
		return debuggerDataError(resp, "variable_not_visible", fmt.Sprintf("variable %s is not safely observable", name))
	}

	return successResponse(resp, "debugger variable read", map[string]interface{}{
		"session_id": requestCtx.SessionID,
		"variable":   variable,
	})
}

func handleDebuggerWriteVariable(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := debuggerWorkerResponse(req, info)
	if err := validateRequest(req).RequireSessionID().RequirePayload("name").RequirePayload("value").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}
	name := strings.TrimSpace(stringPayload(req.Payload, "name"))
	if name == "" {
		return errorResponse(resp, "invalid_request", "invalid_name", "name must not be empty")
	}
	value := rawStringPayload(req.Payload, "value")
	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	defer requestCtx.Close()
	rows, control, readErr := debuggerVariableRows(req, requestCtx)
	if readErr != nil {
		return debuggerDataError(resp, "sap_com_error", readErr.Error())
	}
	defer control.Close()
	row, _, valueColumn, found := findDebuggerVariableRow(rows, name)
	if !found {
		nameColumn, _ := debuggerVariableColumnKeys(rows.Columns)
		if nameColumn != "" && debuggerColumnReadFailed(rows, nameColumn) {
			return debuggerDataError(resp, "variable_read_failed", fmt.Sprintf("variable name column %s could not be read safely", nameColumn))
		}
		return debuggerDataError(resp, "variable_not_visible", fmt.Sprintf("variable %s is not visible in the Standard variables control", name))
	}
	if valueColumn == "" {
		return debuggerDataError(resp, "variable_not_editable", fmt.Sprintf("variable %s has no documented value column", name))
	}
	finalValue, writeErr := control.WriteCell(row, valueColumn, value)
	if writeErr != nil {
		return debuggerDataError(resp, "variable_not_editable", writeErr.Error())
	}
	if finalValue != value {
		return debuggerDataError(resp, "variable_not_editable", fmt.Sprintf("variable value verification mismatch: expected %q observed %q", value, finalValue))
	}

	data := map[string]interface{}{
		"session_id": requestCtx.SessionID,
		"variable": map[string]interface{}{
			"name":  name,
			"value": finalValue,
		},
	}
	return successResponse(resp, "debugger variable changed", data)
}

func handleDebuggerAddVariableWatch(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := debuggerWorkerResponse(req, info)
	if err := validateRequest(req).RequireSessionID().RequirePayload("name").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}
	name := strings.TrimSpace(stringPayload(req.Payload, "name"))
	if name == "" {
		return errorResponse(resp, "invalid_request", "invalid_name", "name must not be empty")
	}
	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	defer requestCtx.Close()
	rows, control, readErr := debuggerVariableRows(req, requestCtx)
	if readErr != nil {
		return debuggerDataError(resp, "sap_com_error", readErr.Error())
	}
	defer control.Close()
	if row, _, _, found := findDebuggerVariableRow(rows, name); found {
		data := map[string]interface{}{
			"session_id":      requestCtx.SessionID,
			"already_visible": true,
			"variable":        map[string]interface{}{"name": name, "row": row},
		}
		return successResponse(resp, "debugger variable is already visible", data)
	}

	nameColumn, _ := debuggerVariableColumnKeys(rows.Columns)
	if nameColumn == "" {
		return debuggerDataError(resp, "variable_watch_not_editable", "variables control has no documented name column")
	}
	emptyRow := -1
	if len(rows.EmptyRowIndices) > 0 {
		emptyRow = rows.EmptyRowIndices[0]
	}
	unsafeNameRead := false
	for index, row := range rows.Rows {
		absoluteRow := rows.absoluteRow(index)
		if debuggerCellReadFailed(rows, absoluteRow, nameColumn) {
			unsafeNameRead = true
			continue
		}
		if strings.TrimSpace(row[nameColumn]) == "" {
			emptyRow = absoluteRow
			break
		}
	}
	if emptyRow < 0 {
		if unsafeNameRead {
			return debuggerDataError(resp, "variable_watch_read_failed", "one or more variable-name cells could not be read safely")
		}
		return debuggerDataError(resp, "variable_watch_not_editable", "no empty variable-name row is visible")
	}
	finalName, writeErr := control.WriteCell(emptyRow, nameColumn, name)
	if writeErr != nil || !debuggerVariableNameEqual(finalName, name) {
		message := "variable name write could not be verified"
		if writeErr != nil {
			message = writeErr.Error()
		}
		return debuggerDataError(resp, "variable_watch_not_editable", message)
	}

	data := map[string]interface{}{
		"session_id":      requestCtx.SessionID,
		"already_visible": false,
		"variable":        map[string]interface{}{"name": finalName, "row": emptyRow},
	}
	return successResponse(resp, "debugger variable watch added", data)
}

func handleDebuggerSelectStackFrame(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := debuggerWorkerResponse(req, info)
	if err := validateRequest(req).RequireSessionID().RequirePayload("frame").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}
	frameIndex, _ := intPayload(req.Payload, "frame")
	if frameIndex < 0 || frameIndex > abapDebuggerMaxFrameIndex {
		return errorResponse(resp, "invalid_request", "invalid_frame", fmt.Sprintf("frame must be in range 0..%d", abapDebuggerMaxFrameIndex))
	}
	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	defer requestCtx.Close()
	candidate, err := newDebuggerLayoutLocator(requestCtx).locate(req, debuggerRoleCallStack)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	control, err := openDebuggerRowControl(requestCtx, candidate)
	if err != nil {
		return debuggerDataError(resp, "sap_com_error", err.Error())
	}
	defer control.Close()
	rows, readErr := control.Read(frameIndex, 1)
	if readErr != nil {
		return debuggerDataError(resp, "sap_com_error", readErr.Error())
	}
	if frameIndex >= rows.TotalCount {
		return debuggerDataError(resp, "invalid_frame", fmt.Sprintf("frame %d is outside the call stack size %d", frameIndex, rows.TotalCount))
	}
	if selectErr := control.Select(frameIndex, rows); selectErr != nil {
		return debuggerDataError(resp, "stack_frame_not_selectable", selectErr.Error())
	}

	if waitErr := safeWaitForProcessing(requestCtx.Session, 10); waitErr != nil {
		resp.Data["selected_frame"] = frameIndex
		return debuggerDataError(resp, "stack_frame_selection_pending", waitErr.Error())
	}
	data := map[string]interface{}{"session_id": requestCtx.SessionID, "selected_frame": frameIndex}
	return successResponse(resp, "debugger stack frame selected", data)
}

func handleDebuggerSetBreakpoint(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return handleDebuggerBreakpointMutation(req, info, true)
}

func handleDebuggerDeleteBreakpoint(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return handleDebuggerBreakpointMutation(req, info, false)
}

func handleDebuggerBreakpointMutation(req pipeWorkerRequest, info pipeWorkerInfo, set bool) pipeWorkerResponse {
	resp := debuggerWorkerResponse(req, info)
	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id").RequirePayload("line").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}
	line, _ := intPayload(req.Payload, "line")
	if line < 1 {
		return errorResponse(resp, "invalid_request", "invalid_line", "line must be positive")
	}
	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	defer requestCtx.Close()
	elementID := strings.TrimSpace(stringPayload(req.Payload, "element_id"))
	if elementID == "" {
		return errorResponse(resp, "invalid_request", "invalid_element_id", "element_id must not be empty")
	}
	candidate, err := newDebuggerLayoutLocator(requestCtx).locateExplicit(elementID, debuggerRoleSourceEditor)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	component, err := requestCtx.Session.FindById(candidate.ID)
	if err != nil {
		return debuggerDataError(resp, "unsupported_layout", fmt.Sprintf("find GuiAbapEditor %s: %v", elementID, err))
	}
	if component == nil {
		return debuggerDataError(resp, "unsupported_layout", fmt.Sprintf("find GuiAbapEditor %s: component not found", elementID))
	}
	defer component.Release()
	editor := component.AsGuiAbapEditor()
	if editor == nil {
		return debuggerDataError(resp, "unsupported_layout", fmt.Sprintf("%s is not a GuiAbapEditor", elementID))
	}
	if set {
		err = editor.SetBreakpoint(int32(line))
	} else {
		err = editor.RemoveBreakpoint(int32(line))
	}
	if err != nil {
		return debuggerDataError(resp, "breakpoint_update_failed", err.Error())
	}
	observed, verifyErr := editor.GetBreakpoint(int32(line))
	if verifyErr != nil || observed != set {
		return debuggerDataError(resp, "breakpoint_verification_failed", fmt.Sprintf("breakpoint line %d verification returned set=%t error=%v", line, observed, verifyErr))
	}

	data := map[string]interface{}{
		"session_id": requestCtx.SessionID,
		"breakpoint": map[string]interface{}{"element_id": elementID, "line": line, "set": observed},
	}
	return successResponse(resp, "debugger breakpoint updated", data)
}

func debuggerVariableRows(req pipeWorkerRequest, requestCtx *debuggerRequestContext) (debuggerRowsResult, *debuggerRowControl, error) {
	candidate, err := newDebuggerLayoutLocator(requestCtx).locate(req, debuggerRoleVariables)
	if err != nil {
		return debuggerRowsResult{}, nil, err
	}
	control, err := openDebuggerRowControl(requestCtx, candidate)
	if err != nil {
		return debuggerRowsResult{}, nil, err
	}
	rows, err := control.Read(0, debuggerReadRowsLimit)
	if err != nil {
		control.Close()
		return rows, nil, err
	}
	return rows, control, nil
}

func debuggerVariableNameEqual(actual, requested string) bool {
	return strings.EqualFold(strings.TrimSpace(actual), strings.TrimSpace(requested))
}

func readDebuggerVariable(req pipeWorkerRequest, requestCtx *debuggerRequestContext, name string) (map[string]interface{}, bool, error) {
	rows, control, err := debuggerVariableRows(req, requestCtx)
	if err != nil {
		return nil, false, err
	}
	control.Close()
	if row, nameColumn, valueColumn, found := findDebuggerVariableRow(rows, name); found {
		if valueColumn == "" {
			return nil, false, fmt.Errorf("variables control has no identifiable variable-value column")
		}
		if debuggerCellReadFailed(rows, row, valueColumn) {
			return nil, false, fmt.Errorf("variable value cell row=%d column=%s could not be read safely", row, valueColumn)
		}
		rowIndex := debuggerRowOffset(rows, row)
		if rowIndex < 0 {
			return nil, false, fmt.Errorf("variable row %d is not present in the read result", row)
		}
		visibleRow := rows.Rows[rowIndex]
		value, valueOK := visibleRow[valueColumn]
		if !valueOK {
			return nil, false, fmt.Errorf("variable value cell row=%d column=%s is not present in the physical row", row, valueColumn)
		}
		return map[string]interface{}{"name": visibleRow[nameColumn], "value": value, "row": row, "source": "visible_variables"}, true, nil
	}
	nameColumn, _ := debuggerVariableColumnKeys(rows.Columns)
	if nameColumn != "" && debuggerColumnReadFailed(rows, nameColumn) {
		return nil, false, fmt.Errorf("variable name column %s could not be read safely", nameColumn)
	}
	return nil, false, nil
}

func debuggerVariableColumnKeys(columns []map[string]interface{}) (string, string) {
	nameColumn := ""
	valueColumn := ""
	nameScore := 0
	valueScore := 0
	for _, column := range columns {
		key := strings.TrimSpace(fmt.Sprint(column["key"]))
		title := strings.ToLower(strings.TrimSpace(fmt.Sprint(column["title"])))
		label := strings.ToLower(strings.TrimSpace(key + " " + title))
		candidateValueScore := 0
		switch {
		case title == "val." || title == "val":
			candidateValueScore = 100
		case title == "value":
			candidateValueScore = 90
		case !strings.Contains(label, "hexadecimal") && containsAnyDebuggerToken(label, "value", "content"):
			candidateValueScore = 60
		}
		if candidateValueScore > valueScore {
			valueColumn = key
			valueScore = candidateValueScore
		}
		candidateNameScore := 0
		switch {
		case title == "variable":
			candidateNameScore = 100
		case containsAnyDebuggerToken(label, "variable", "field", "symbol", "name", "text"):
			candidateNameScore = 50
		}
		if candidateNameScore > nameScore {
			nameColumn = key
			nameScore = candidateNameScore
		}
	}
	return nameColumn, valueColumn
}

func findDebuggerVariableRow(rows debuggerRowsResult, name string) (int, string, string, bool) {
	nameColumn, valueColumn := debuggerVariableColumnKeys(rows.Columns)
	if nameColumn == "" {
		return 0, "", valueColumn, false
	}
	for index, row := range rows.Rows {
		if debuggerVariableNameEqual(row[nameColumn], name) {
			return rows.absoluteRow(index), nameColumn, valueColumn, true
		}
	}
	return 0, nameColumn, valueColumn, false
}

func validateDebuggerVariableListRows(rows debuggerRowsResult) error {
	if len(rows.Rows) == 0 {
		if rows.ReadErrorCount > 0 {
			return fmt.Errorf("variables control returned no rows after %d cell read errors", rows.ReadErrorCount)
		}
		return nil
	}
	nameColumn, valueColumn := debuggerVariableColumnKeys(rows.Columns)
	if nameColumn == "" {
		return fmt.Errorf("variables control has no identifiable variable-name column")
	}
	if valueColumn == "" {
		return fmt.Errorf("variables control has no identifiable variable-value column")
	}
	for index, row := range rows.Rows {
		absoluteRow := rows.absoluteRow(index)
		if debuggerCellReadFailed(rows, absoluteRow, nameColumn) {
			return fmt.Errorf("variable name cell row=%d column=%s could not be read safely", absoluteRow, nameColumn)
		}
		name, nameOK := row[nameColumn]
		if !nameOK || strings.TrimSpace(name) == "" {
			return fmt.Errorf("variable name cell row=%d column=%s is not reliably present", absoluteRow, nameColumn)
		}
		if debuggerCellReadFailed(rows, absoluteRow, valueColumn) {
			return fmt.Errorf("variable value cell row=%d column=%s could not be read safely", absoluteRow, valueColumn)
		}
		if _, valueOK := row[valueColumn]; !valueOK {
			return fmt.Errorf("variable value cell row=%d column=%s is not present in the physical row", absoluteRow, valueColumn)
		}
	}
	return nil
}

func debuggerRowOffset(rows debuggerRowsResult, absoluteRow int) int {
	for index := range rows.Rows {
		if rows.absoluteRow(index) == absoluteRow {
			return index
		}
	}
	return -1
}

func debuggerCellReadFailed(rows debuggerRowsResult, absoluteRow int, column string) bool {
	for _, item := range rows.ReadErrors {
		row, rowOK := toInt(item["row"])
		if rowOK && row == absoluteRow && strings.EqualFold(strings.TrimSpace(fmt.Sprint(item["key"])), column) {
			return true
		}
	}
	return false
}

func debuggerColumnReadFailed(rows debuggerRowsResult, column string) bool {
	for _, item := range rows.ReadErrors {
		if strings.EqualFold(strings.TrimSpace(fmt.Sprint(item["key"])), column) {
			return true
		}
	}
	for _, row := range rows.Rows {
		if _, ok := row[column]; !ok {
			return true
		}
	}
	return false
}

func debuggerDataError(resp pipeWorkerResponse, errorCode, message string) pipeWorkerResponse {
	slog.Warn("debugger data action failed",
		"request_id", resp.RequestID,
		"session_id", fmt.Sprint(resp.Data["session_id"]),
		"error_code", errorCode,
		"error", message,
	)
	return errorResponse(resp, errorCode, errorCode, message)
}
