//go:build windows

package handle

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"sap-gui-mcp/sapgui"
)

type debuggerReadLimits struct {
	ContextLines   int
	MaxStackFrames int
	MaxVariables   int
}

type debuggerLocation struct {
	Program string
	Include string
	Event   string
	Code    string
	Line    int
}

type debuggerSystemValues struct {
	SYSubrc       string
	SYTabix       string
	SubrcObserved bool
	TabixObserved bool
	SubrcReason   string
	TabixReason   string
}

type debuggerCodeLine struct {
	Line int
	Code string
}

type debuggerContext struct {
	Location          debuggerLocation
	CodeBefore        []debuggerCodeLine
	CodeAfter         []debuggerCodeLine
	System            debuggerSystemValues
	Stack             []map[string]interface{}
	Variables         []map[string]interface{}
	ContextComplete   bool
	IncompleteReasons []string
}

func captureDebuggerRequestContext(req pipeWorkerRequest, requestCtx *debuggerRequestContext, limits debuggerReadLimits) (debuggerContext, string, error) {
	result := debuggerContext{Stack: []map[string]interface{}{}, Variables: []map[string]interface{}{}}
	if requestCtx == nil || requestCtx.Session == nil || requestCtx.Window == nil {
		return result, "", fmt.Errorf("debugger request context is closed")
	}

	identity := debuggerIdentityEvidence{}
	fields := []struct {
		name   string
		assign func(string)
	}{
		{"PROGRAM_INFO-PROGRAM", func(value string) { identity.Program = value }},
		{"PROGRAM_INFO-INCLUDE", func(value string) { identity.Include = value }},
		{"PROGRAM_INFO-LINE", func(value string) { identity.Line = value }},
		{"PROGRAM_INFO-EVENTTYPE", func(value string) { identity.EventType = value }},
		{"PROGRAM_INFO-EVENTNAME", func(value string) { identity.EventName = value }},
	}
	for _, field := range fields {
		if value, err := requestCtx.readNamedText(field.name); err == nil {
			field.assign(strings.TrimSpace(value))
		}
	}
	result.Location.Program = identity.Program
	result.Location.Include = identity.Include
	result.Location.Event = strings.TrimSpace(strings.Join([]string{identity.EventType, identity.EventName}, " "))

	locator := newDebuggerLayoutLocator(requestCtx)
	sourceCandidate, sourceErr := locator.locateSourceEditor(req)
	sourceEditorID := ""
	if sourceErr == nil {
		sourceEditorID = firstNonEmpty(sourceCandidate.ID, sourceCandidate.Name)
		captureDebuggerLocationFromRequest(requestCtx, sourceCandidate, identity.Line, limits.ContextLines, &result)
	}

	var variableErr error
	if limits.MaxVariables > 0 {
		candidate, err := locator.locate(req, debuggerRoleVariables)
		if err != nil {
			variableErr = err
		} else if rows, err := readDebuggerRowsInRequest(requestCtx, candidate, 0, limits.MaxVariables); err != nil {
			variableErr = err
		} else {
			result.Variables = normalizeDebuggerVariableRows(rows)
		}
	}

	candidate, stackLocateErr := locator.locate(req, debuggerRoleCallStack)
	var stackErr error
	if stackLocateErr != nil {
		stackErr = stackLocateErr
	} else if rows, err := readDebuggerRowsInRequest(requestCtx, candidate, 0, limits.MaxStackFrames); err != nil {
		stackErr = err
	} else {
		result.Stack = normalizeDebuggerStackRows(rows)
		if len(result.Stack) == 0 {
			stackErr = fmt.Errorf("call stack is unavailable")
		}
	}

	result.System = captureDebuggerSystemValuesFromRequest(requestCtx, result.Variables)
	if sourceErr != nil || result.Location.Line <= 0 || strings.TrimSpace(result.Location.Code) == "" {
		result.IncompleteReasons = append(result.IncompleteReasons, "current source line unavailable")
	}
	if variableErr != nil {
		result.IncompleteReasons = append(result.IncompleteReasons, "visible variables unavailable")
	}
	if stackErr != nil {
		result.IncompleteReasons = append(result.IncompleteReasons, "call stack unavailable")
	}
	if !result.System.SubrcObserved {
		result.IncompleteReasons = append(result.IncompleteReasons, firstNonEmpty(result.System.SubrcReason, "SY-SUBRC unavailable"))
	}
	result.IncompleteReasons = uniqueDebuggerReasons(result.IncompleteReasons)
	result.ContextComplete = len(result.IncompleteReasons) == 0
	if !result.ContextComplete {
		return result, sourceEditorID, fmt.Errorf("debugger context incomplete: %s", strings.Join(result.IncompleteReasons, "; "))
	}
	return result, sourceEditorID, nil
}

func readDebuggerRowsInRequest(requestCtx *debuggerRequestContext, candidate debuggerComponentCandidate, startRow, maxRows int) (debuggerRowsResult, error) {
	control, err := openDebuggerRowControl(requestCtx, candidate)
	if err != nil {
		return debuggerRowsResult{}, err
	}
	defer control.Close()
	return control.Read(startRow, maxRows)
}

func captureDebuggerLocationFromRequest(requestCtx *debuggerRequestContext, candidate debuggerComponentCandidate, lineText string, contextLines int, result *debuggerContext) {
	line, _ := strconv.Atoi(strings.TrimSpace(lineText))
	result.Location.Line = line
	var component *sapgui.GuiComponent
	var err error
	if candidate.ID != "" {
		component, err = requestCtx.Session.FindById(candidate.ID)
	} else {
		component, err = requestCtx.Window.FindByName(candidate.Name, candidate.Type)
	}
	if err != nil || component == nil {
		return
	}
	defer component.Release()
	editor := component.AsGuiAbapEditor()
	if editor == nil {
		return
	}
	if cursorLine, _, cursorErr := editor.CursorPosition(); cursorErr == nil && cursorLine > 0 {
		line = int(cursorLine)
	}
	lineCount, countErr := editor.LineCount()
	if countErr != nil || line <= 0 || line > int(lineCount) {
		return
	}
	code, err := editor.GetLineText(int32(line))
	if err != nil {
		return
	}
	result.Location.Line = line
	result.Location.Code = strings.TrimRight(code, "\r\n")
	start := max(1, line-contextLines)
	end := min(int(lineCount), line+contextLines)
	for current := start; current < line; current++ {
		if text, err := editor.GetLineText(int32(current)); err == nil {
			result.CodeBefore = append(result.CodeBefore, debuggerCodeLine{Line: current, Code: strings.TrimRight(text, "\r\n")})
		}
	}
	for current := line + 1; current <= end; current++ {
		if text, err := editor.GetLineText(int32(current)); err == nil {
			result.CodeAfter = append(result.CodeAfter, debuggerCodeLine{Line: current, Code: strings.TrimRight(text, "\r\n")})
		}
	}
}

func captureDebuggerSystemValuesFromRequest(requestCtx *debuggerRequestContext, variables []map[string]interface{}) debuggerSystemValues {
	values := debuggerSystemValues{}
	if value, err := requestCtx.readNamedText("DISPLAY_SY_SUBRC"); err == nil && strings.TrimSpace(value) != "" {
		values.SYSubrc = strings.TrimSpace(value)
		values.SubrcObserved = true
	} else {
		values.SubrcReason = "DISPLAY_SY_SUBRC is not observable"
	}
	if value, ok := debuggerVariableValue(variables, "SY-TABIX"); ok {
		values.SYTabix = value
		values.TabixObserved = true
		return values
	}
	freeName, nameErr := requestCtx.readNamedText("DISPLAY_FREE_VAR_TEXT")
	freeValue, valueErr := requestCtx.readNamedText("DISPLAY_FREE_VAR")
	if nameErr == nil && valueErr == nil && debuggerVariableNameEqual(freeName, "SY-TABIX") {
		values.SYTabix = strings.TrimSpace(freeValue)
		values.TabixObserved = true
		return values
	}
	values.TabixReason = "SY-TABIX is not visible and the free-variable slot is not currently assigned to it"
	return values
}

func debuggerLimitsFromPayload(payload map[string]interface{}) debuggerReadLimits {
	limits := debuggerReadLimits{
		ContextLines:   abapDebuggerDefaultContextLines,
		MaxStackFrames: abapDebuggerDefaultMaxStackFrames,
		MaxVariables:   abapDebuggerDefaultMaxVariables,
	}
	if value, ok := intPayload(payload, "context_lines"); ok && value >= 0 && value <= 10 {
		limits.ContextLines = value
	}
	if value, ok := intPayload(payload, "max_stack_frames"); ok && value >= 1 && value <= 20 {
		limits.MaxStackFrames = value
	}
	if value, ok := intPayload(payload, "max_variables"); ok && value >= 0 && value <= 20 {
		limits.MaxVariables = value
	}
	return limits
}

func captureDebuggerContext(req pipeWorkerRequest, workerCtx debuggerWorkerContext, limits debuggerReadLimits) (debuggerContext, error) {
	result := debuggerContext{
		Stack:     []map[string]interface{}{},
		Variables: []map[string]interface{}{},
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		result.IncompleteReasons = append(result.IncompleteReasons, "debugger session unavailable")
		return result, fmt.Errorf("capture debugger session: %w", err)
	}
	defer session.Release()
	refreshDebuggerIdentity(session, &workerCtx)
	result.Location.Program = workerCtx.Identity.Program
	result.Location.Include = workerCtx.Identity.Include
	result.Location.Event = strings.TrimSpace(strings.Join([]string{workerCtx.Identity.EventType, workerCtx.Identity.EventName}, " "))

	captureDebuggerLocation(session, workerCtx, limits.ContextLines, &result)

	if limits.MaxVariables > 0 {
		if candidates := workerCtx.RoleCandidates[debuggerRoleVariables]; len(candidates) > 0 {
			rows, readErr := readSnapshotDebuggerRows(req, candidates[0], 0, limits.MaxVariables)
			if readErr != nil {
				result.IncompleteReasons = append(result.IncompleteReasons, "visible variables unavailable")
			} else {
				result.Variables = normalizeDebuggerVariableRows(rows)
			}
		}
	}

	if candidates := workerCtx.RoleCandidates[debuggerRoleCallStack]; len(candidates) > 0 {
		rows, readErr := readSnapshotDebuggerRows(req, candidates[0], 0, limits.MaxStackFrames)
		if readErr != nil {
			result.IncompleteReasons = append(result.IncompleteReasons, "call stack unavailable")
		} else {
			result.Stack = normalizeDebuggerStackRows(rows)
		}
	} else {
		result.IncompleteReasons = append(result.IncompleteReasons, "call stack control not discovered")
	}

	result.System = captureDebuggerSystemValues(session, workerCtx, result.Variables)
	if !result.System.SubrcObserved {
		result.IncompleteReasons = append(result.IncompleteReasons, firstNonEmpty(result.System.SubrcReason, "SY-SUBRC unavailable"))
	}
	if !result.System.TabixObserved {
		result.IncompleteReasons = append(result.IncompleteReasons, firstNonEmpty(result.System.TabixReason, "SY-TABIX unavailable"))
	}
	if result.Location.Line <= 0 || strings.TrimSpace(result.Location.Code) == "" {
		result.IncompleteReasons = append(result.IncompleteReasons, "current source line unavailable")
	}

	result.IncompleteReasons = uniqueDebuggerReasons(result.IncompleteReasons)
	result.ContextComplete = result.Location.Line > 0 && strings.TrimSpace(result.Location.Code) != "" &&
		result.System.SubrcObserved && result.System.TabixObserved && len(result.Stack) > 0 && len(result.IncompleteReasons) == 0
	return result, nil
}

func readSnapshotDebuggerRows(req pipeWorkerRequest, candidate debuggerComponentCandidate, startRow, maxRows int) (debuggerRowsResult, error) {
	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerRowsResult{}, err
	}
	defer requestCtx.Close()
	control, err := openDebuggerRowControl(requestCtx, candidate)
	if err != nil {
		return debuggerRowsResult{}, err
	}
	defer control.Close()
	return control.Read(startRow, maxRows)
}

func refreshDebuggerIdentity(session *sapgui.GuiSession, workerCtx *debuggerWorkerContext) {
	if session == nil || workerCtx == nil {
		return
	}
	fields := []struct {
		name   string
		assign func(string)
	}{
		{"PROGRAM_INFO-PROGRAM", func(value string) { workerCtx.Identity.Program = value }},
		{"PROGRAM_INFO-INCLUDE", func(value string) { workerCtx.Identity.Include = value }},
		{"PROGRAM_INFO-LINE", func(value string) { workerCtx.Identity.Line = value }},
		{"PROGRAM_INFO-EVENTTYPE", func(value string) { workerCtx.Identity.EventType = value }},
		{"PROGRAM_INFO-EVENTNAME", func(value string) { workerCtx.Identity.EventName = value }},
	}
	for _, field := range fields {
		if value, err := readDebuggerNamedText(session, *workerCtx, field.name); err == nil {
			if value = strings.TrimSpace(value); value != "" {
				field.assign(value)
			}
		}
	}
}

func captureDebuggerLocation(session *sapgui.GuiSession, workerCtx debuggerWorkerContext, contextLines int, result *debuggerContext) {
	fallbackLine, _ := strconv.Atoi(strings.TrimSpace(workerCtx.Identity.Line))
	result.Location.Line = fallbackLine
	if workerCtx.SourceEditor == nil {
		return
	}

	component, err := session.FindById(workerCtx.SourceEditor.ID)
	if err != nil || component == nil {
		return
	}
	defer component.Release()
	editor := component.AsGuiAbapEditor()
	if editor == nil {
		return
	}

	line := fallbackLine
	if cursorLine, _, cursorErr := editor.CursorPosition(); cursorErr == nil && cursorLine > 0 {
		line = int(cursorLine)
	}
	lineCount, countErr := editor.LineCount()
	if countErr != nil || line <= 0 || line > int(lineCount) {
		line = fallbackLine
	}
	if line <= 0 || (countErr == nil && line > int(lineCount)) {
		return
	}

	code, err := editor.GetLineText(int32(line))
	if err != nil {
		return
	}
	result.Location.Line = line
	result.Location.Code = strings.TrimRight(code, "\r\n")

	start := line - contextLines
	if start < 1 {
		start = 1
	}
	end := line + contextLines
	if countErr == nil && end > int(lineCount) {
		end = int(lineCount)
	}
	for current := start; current < line; current++ {
		if text, readErr := editor.GetLineText(int32(current)); readErr == nil {
			result.CodeBefore = append(result.CodeBefore, debuggerCodeLine{Line: current, Code: strings.TrimRight(text, "\r\n")})
		}
	}
	for current := line + 1; current <= end; current++ {
		if text, readErr := editor.GetLineText(int32(current)); readErr == nil {
			result.CodeAfter = append(result.CodeAfter, debuggerCodeLine{Line: current, Code: strings.TrimRight(text, "\r\n")})
		}
	}
}

func captureDebuggerSystemValues(session *sapgui.GuiSession, workerCtx debuggerWorkerContext, variables []map[string]interface{}) debuggerSystemValues {
	values := debuggerSystemValues{}
	if value, readErr := readDebuggerNamedText(session, workerCtx, "DISPLAY_SY_SUBRC"); readErr == nil && strings.TrimSpace(value) != "" {
		values.SYSubrc = strings.TrimSpace(value)
		values.SubrcObserved = true
	} else {
		values.SubrcReason = "DISPLAY_SY_SUBRC is not observable"
	}

	if value, ok := debuggerVariableValue(variables, "SY-TABIX"); ok {
		values.SYTabix = value
		values.TabixObserved = true
		return values
	}
	freeName, nameErr := readDebuggerNamedText(session, workerCtx, "DISPLAY_FREE_VAR_TEXT")
	freeValue, valueErr := readDebuggerNamedText(session, workerCtx, "DISPLAY_FREE_VAR")
	if nameErr == nil && valueErr == nil && debuggerVariableNameEqual(freeName, "SY-TABIX") {
		values.SYTabix = strings.TrimSpace(freeValue)
		values.TabixObserved = true
		return values
	}
	values.TabixReason = "SY-TABIX is not visible and the free-variable slot is not currently assigned to it"
	return values
}

func readDebuggerNamedText(session *sapgui.GuiSession, workerCtx debuggerWorkerContext, name string) (string, error) {
	window, err := session.FindById(workerCtx.WindowID)
	if err != nil {
		return "", fmt.Errorf("find debugger window: %w", err)
	}
	if window == nil {
		return "", fmt.Errorf("debugger window unavailable")
	}
	defer window.Release()
	frame := window.AsGuiFrameWindow()
	if frame == nil {
		return "", fmt.Errorf("active debugger window is not a GuiFrameWindow")
	}
	component, findErr := frame.FindByName(name, "GuiTextField")
	if findErr != nil {
		return "", fmt.Errorf("find %s: %w", name, findErr)
	}
	if component == nil {
		return "", fmt.Errorf("find %s: component not found", name)
	}
	defer component.Release()
	visual := sapgui.NewGuiVComponentFromComponent(component)
	return visual.Text()
}

func normalizeDebuggerVariableRows(rows debuggerRowsResult) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(rows.Rows))
	nameColumn, valueColumn := debuggerVariableColumnKeys(rows.Columns)
	for index, row := range rows.Rows {
		name := strings.TrimSpace(row[nameColumn])
		if nameColumn == "" || name == "" {
			continue
		}
		item := map[string]interface{}{"index": rows.absoluteRow(index), "name": name}
		if valueColumn != "" {
			item["value"] = strings.TrimSpace(row[valueColumn])
		}
		result = append(result, item)
	}
	return result
}

func normalizeDebuggerStackRows(rows debuggerRowsResult) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(rows.Rows))
	for index, row := range rows.Rows {
		compact := nonEmptyDebuggerRow(row, rows.Columns)
		if len(compact) == 0 {
			continue
		}
		item := map[string]interface{}{"index": rows.absoluteRow(index)}
		fields := []struct {
			name   string
			tokens []string
		}{
			{name: "program", tokens: []string{"program", "prog"}},
			{name: "include", tokens: []string{"include"}},
			{name: "event", tokens: []string{"event", "routine", "method"}},
			{name: "line", tokens: []string{"line"}},
		}
		for _, fieldSpec := range fields {
			field := fieldSpec.name
			tokens := fieldSpec.tokens
			if key, value, ok := debuggerRowValue(compact, rows.Columns, tokens); ok {
				if field == "line" {
					if line, convertErr := strconv.Atoi(strings.TrimSpace(value)); convertErr == nil {
						item[field] = line
					} else {
						item[field] = strings.TrimSpace(value)
					}
				} else {
					item[field] = strings.TrimSpace(value)
				}
				delete(compact, key)
			}
		}
		if frame, ok := compact["text"]; ok {
			item["frame"] = frame
			delete(compact, "text")
		}
		result = append(result, item)
	}
	return result
}

func normalizeDebuggerBreakpointRows(rows debuggerRowsResult) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(rows.Rows))
	for index, row := range rows.Rows {
		compact := nonEmptyDebuggerRow(row, rows.Columns)
		if len(compact) == 0 {
			continue
		}
		item := map[string]interface{}{"index": rows.absoluteRow(index)}
		fields := []struct {
			name   string
			tokens []string
		}{
			{name: "program", tokens: []string{"program", "prog"}},
			{name: "include", tokens: []string{"include"}},
			{name: "line", tokens: []string{"line"}},
			{name: "type", tokens: []string{"breakpoint", "watchpoint", "bp type"}},
			{name: "state", tokens: []string{"active", "enabled", "status", "state"}},
			{name: "condition", tokens: []string{"condition"}},
		}
		for _, fieldSpec := range fields {
			key, value, ok := debuggerRowValue(compact, rows.Columns, fieldSpec.tokens)
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			if fieldSpec.name == "line" {
				if line, convertErr := strconv.Atoi(value); convertErr == nil {
					item[fieldSpec.name] = line
				} else {
					item[fieldSpec.name] = value
				}
			} else {
				item[fieldSpec.name] = value
			}
			delete(compact, key)
		}
		if description, ok := compact["text"]; ok {
			item["description"] = description
		}
		result = append(result, item)
	}
	return result
}

func nonEmptyDebuggerRow(row map[string]string, columns []map[string]interface{}) map[string]string {
	result := map[string]string{}
	for _, key := range debuggerOrderedRowKeys(row, columns) {
		if value := strings.TrimSpace(row[key]); value != "" {
			result[key] = value
		}
	}
	return result
}

func debuggerOrderedRowKeys(row map[string]string, columns []map[string]interface{}) []string {
	keys := make([]string, 0, len(row))
	seen := map[string]bool{}
	for _, column := range columns {
		key := strings.TrimSpace(fmt.Sprint(column["key"]))
		if key != "" {
			keys = append(keys, key)
			seen[key] = true
		}
	}
	extra := make([]string, 0, len(row))
	for key := range row {
		if !seen[key] {
			extra = append(extra, key)
		}
	}
	sort.Strings(extra)
	return append(keys, extra...)
}

func debuggerRowValue(row map[string]string, columns []map[string]interface{}, tokens []string) (string, string, bool) {
	labels := map[string]string{}
	for _, column := range columns {
		key := strings.TrimSpace(fmt.Sprint(column["key"]))
		labels[key] = strings.ToLower(strings.TrimSpace(key + " " + fmt.Sprint(column["title"])))
	}
	for _, key := range debuggerOrderedRowKeys(row, columns) {
		value, ok := row[key]
		if !ok || strings.TrimSpace(value) == "" {
			continue
		}
		label := labels[key]
		if label == "" {
			label = strings.ToLower(key)
		}
		for _, token := range tokens {
			if strings.Contains(label, token) {
				return key, value, true
			}
		}
	}
	return "", "", false
}

func debuggerVariableValue(variables []map[string]interface{}, name string) (string, bool) {
	for _, variable := range variables {
		variableName := fmt.Sprint(variable["name"])
		if !debuggerVariableNameEqual(variableName, name) {
			continue
		}
		value, ok := variable["value"]
		if ok {
			return strings.TrimSpace(fmt.Sprint(value)), true
		}
	}
	return "", false
}

func uniqueDebuggerReasons(reasons []string) []string {
	result := make([]string, 0, len(reasons))
	seen := map[string]bool{}
	for _, reason := range reasons {
		reason = strings.TrimSpace(reason)
		if reason == "" || seen[reason] {
			continue
		}
		seen[reason] = true
		result = append(result, reason)
	}
	return result
}
