package handle

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sap-gui-mcp/sapgui"
	"strings"
	"time"
)

func abapEditorDispatchDirect(req pipeWorkerRequest, elementID, action string, payload map[string]interface{}) (map[string]interface{}, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action == "" {
		return nil, fmt.Errorf("editor_action is required")
	}
	if isDirectAbapEditorBusinessAction(action) {
		return abapEditorBusinessActionDirect(req, elementID, action, payload)
	}
	data := map[string]interface{}{}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}

	component, err := session.FindById(elementID)
	if err != nil {
		return nil, fmt.Errorf("find ABAP editor %s: %w", elementID, err)
	}
	defer component.Release()

	editor := sapgui.NewGuiAbapEditorFromComponent(component)

	switch action {
	case "get_text":
		text, readErr := editor.Text()
		if readErr != nil {
			return nil, readErr
		}
		data["text"] = text
		data["line_count"] = len(splitAbapEditorText(text))
	case "get_line":
		line, ok := intPayload(payload, "line")
		if !ok {
			return nil, fmt.Errorf("line is required for editor get_line")
		}
		text, readErr := editor.GetLineText(int32(line))
		if readErr != nil {
			return nil, fmt.Errorf("get editor line %d: %w", line, readErr)
		}
		data["line"] = line
		data["text"] = text
	case "get_range":
		line, ok := intPayload(payload, "line")
		if !ok {
			return nil, fmt.Errorf("line is required for editor get_range")
		}
		endLine, ok := intPayload(payload, "end_line")
		if !ok {
			endLine = line
		}
		text, readErr := editor.Text()
		if readErr != nil {
			return nil, readErr
		}
		lines := splitAbapEditorText(text)
		if line < 1 || endLine < line || endLine > len(lines) {
			return nil, fmt.Errorf("line/end_line must define an ordered range within 1..%d", len(lines))
		}
		data["line"] = line
		data["end_line"] = endLine
		data["text"] = readLineRange(lines, line, endLine)
	case "outline":
		text, readErr := editor.Text()
		if readErr != nil {
			return nil, readErr
		}
		lines := splitAbapEditorText(text)
		data["line_count"] = len(lines)
		data["blocks"] = abapEditorOutline(lines)
	case "info":
		if lineCount, infoErr := editor.LineCount(); infoErr == nil {
			data["line_count"] = lineCount
		}
		curLine, curCol, curErr := editor.CursorPosition()
		if curErr == nil {
			data["cursor_line"] = curLine
			data["cursor_col"] = curCol
		}
		if firstVisible, infoErr := editor.FirstVisibleLine(); infoErr == nil {
			data["first_visible_line"] = firstVisible
		}
		if lastVisible, infoErr := editor.LastVisibleLine(); infoErr == nil {
			data["last_visible_line"] = lastVisible
		}
		if modified, infoErr := editor.IsModified(); infoErr == nil {
			data["is_modified"] = modified
		}
		if undoPosition, infoErr := editor.UndoPosition(); infoErr == nil {
			data["undo_position"] = undoPosition
		}
	case "set_text":
		value := rawStringPayload(payload, "value")
		if err := editor.SelectAll(); err != nil {
			return nil, fmt.Errorf("select all editor text: %w", err)
		}
		err = editor.ReplaceSelection(value)
		data["replacement_line_count"] = len(splitAbapEditorText(value))
		data["full_replace"] = true
	case "insert":
		value := rawStringPayload(payload, "value")
		line, lineOK := intPayload(payload, "line")
		col, colOK := intPayload(payload, "col")
		if !lineOK || line < 0 {
			curLine, curCol, err := editor.CursorPosition()
			if err != nil {
				return nil, fmt.Errorf("get editor cursor position: %w", err)
			}
			line = int(curLine)
			if !colOK || col < 0 {
				col = int(curCol)
			}
		} else if !colOK || col < 0 {
			_, curCol, err := editor.CursorPosition()
			if err != nil {
				return nil, fmt.Errorf("get editor cursor column: %w", err)
			}
			col = int(curCol)
		}
		err = editor.InsertText(value, int32(line), int32(col))
		data["line"] = line
		data["col"] = col
	case "delete":
		line, ok := intPayload(payload, "line")
		if !ok {
			return nil, fmt.Errorf("line is required for editor delete")
		}
		col, _ := intPayload(payload, "col")
		endLine, ok := intPayload(payload, "end_line")
		if !ok {
			endLine = line
		}
		endCol, ok := intPayload(payload, "end_col")
		if !ok {
			length, lengthOK := intPayload(payload, "length")
			if !lengthOK {
				return nil, fmt.Errorf("length or end_col is required for editor delete")
			}
			endCol = col + length
		}
		err = editor.DeleteRange(int32(line), int32(col), int32(endLine), int32(endCol))
		data["line"] = line
		data["col"] = col
		data["end_line"] = endLine
		data["end_col"] = endCol
	case "cursor":
		line, lineOK := intPayload(payload, "line")
		col, colOK := intPayload(payload, "col")
		if !lineOK || !colOK || line < 0 || col < 0 {
			curLine, curCol, lineErr := editor.CursorPosition()
			if lineErr != nil {
				return nil, fmt.Errorf("get editor cursor position: %w", lineErr)
			}
			data["line"] = curLine
			data["col"] = curCol
			return data, nil
		}
		err = editor.SetSelectionPosInLine(int32(line), int32(col))
		data["line"] = line
		data["col"] = col
	case "undo":
		undoPosition, ok := intPayload(payload, "undo_position")
		if !ok {
			undoPosition = -1
		}
		err = editor.Undo(int32(undoPosition))
		data["undo_position"] = undoPosition
	case "apply_edits":
		err = directApplyAbapEditorEdits(editor, payload, data)
	case "replace_line", "insert_line", "insert_after_line", "delete_line", "replace_range":
		err = directSafeAbapEditorEdit(editor, action, payload, data)
	case "set_breakpoint":
		line, ok := intPayload(payload, "line")
		if !ok {
			return nil, fmt.Errorf("line is required for editor breakpoint")
		}
		// 检查断点是否已存在（幂等性）
		alreadySet, checkErr := editor.IsBreakpointSet(int32(line))
		data["breakpoint_preexisting"] = checkErr == nil && alreadySet
		// 仅在断点不存在时设置
		if checkErr != nil || !alreadySet {
			if err = editor.SetBreakpoint(int32(line)); err != nil {
				return nil, err
			}
		}
		// 验证断点已设置
		checked, verifyErr := editor.IsBreakpointSet(int32(line))
		if verifyErr != nil {
			data["breakpoint_check_error"] = verifyErr.Error()
		}
		data["line"] = line
		data["breakpoint_set"] = checked
		data["breakpoint_verified"] = verifyErr == nil
		// 添加指导消息或错误信息
		if checked && verifyErr == nil {
			// 成功：返回指导消息
			data["message"] = fmt.Sprintf(
				"断点已在第 %d 行设置。要触发调试：请执行程序（使用 send_command 发送 =ONLI 或其他执行 OKCode）。当执行到该断点时，调试器会自动打开。",
				line,
			)
		} else {
			// 失败：标记需要读取状态栏
			data["need_statusbar"] = true
			data["message"] = fmt.Sprintf("断点设置失败（第 %d 行）", line)
		}
	case "remove_breakpoint":
		line, ok := intPayload(payload, "line")
		if !ok {
			return nil, fmt.Errorf("line is required for editor remove_breakpoint")
		}
		if err = editor.RemoveBreakpoint(int32(line)); err != nil {
			return nil, err
		}
		checked, verifyErr := editor.IsBreakpointSet(int32(line))
		if verifyErr != nil {
			data["breakpoint_check_error"] = verifyErr.Error()
		}
		data["line"] = line
		data["breakpoint_set"] = checked
		data["breakpoint_verified"] = verifyErr == nil
	case "is_breakpoint_set":
		line, ok := intPayload(payload, "line")
		if !ok {
			return nil, fmt.Errorf("line is required for editor is_breakpoint_set")
		}
		checked, checkErr := editor.IsBreakpointSet(int32(line))
		if checkErr != nil {
			data["breakpoint_check_error"] = checkErr.Error()
			return nil, checkErr
		}
		data["line"] = line
		data["breakpoint_set"] = checked
	case "remove_all_breakpoints":
		err = editor.RemoveAllBreakpoints()
		data["breakpoints_removed"] = true
	default:
		return nil, fmt.Errorf("unsupported editor_action %q", action)
	}
	if err != nil {
		return nil, fmt.Errorf("ABAP editor %s on %s: %w", action, elementID, err)
	}
	slog.Info("Pipe worker dispatched ABAP editor action",
		"element_id", responseElementID(elementID),
		"editor_action", action,
	)

	// 如果断点设置失败，读取状态栏信息
	if needStatusbar, ok := data["need_statusbar"].(bool); ok && needStatusbar {
		delete(data, "need_statusbar") // 删除临时标记
		statusbar := snapshotStatusbar(session)
		if statusbar != nil {
			data["statusbar"] = statusbar
			if msg, ok := statusbar["text"].(string); ok && msg != "" {
				line := data["line"]
				data["message"] = fmt.Sprintf(
					"断点设置失败（第 %v 行）。SAP 提示: %s",
					line,
					msg,
				)
			}
		}
	}

	return data, nil
}

func directSafeAbapEditorEdit(editor *sapgui.GuiAbapEditor, action string, payload map[string]interface{}, data map[string]interface{}) error {
	text, err := editor.Text()
	if err != nil {
		return fmt.Errorf("read current editor text before %s: %w", action, err)
	}
	lines := splitAbapEditorText(text)
	lineCount := len(lines)
	line, ok := intPayload(payload, "line")
	if !ok {
		return fmt.Errorf("line is required for editor %s", action)
	}

	endLine, ok := intPayload(payload, "end_line")
	if !ok {
		endLine = line
	}
	value := rawStringPayload(payload, "value")
	newLines := []string{}
	affectedStart := line
	affectedEnd := line

	switch action {
	case "replace_line":
		if line < 1 || line > lineCount {
			return fmt.Errorf("line must be in range 1..%d", lineCount)
		}
		newLines = append([]string{}, lines...)
		newLines[line-1] = value
	case "insert_line":
		if line < 1 || line > lineCount+1 {
			return fmt.Errorf("line must be in range 1..%d", lineCount+1)
		}
		inserted := splitAbapEditorText(value)
		newLines = make([]string, 0, len(lines)+len(inserted))
		newLines = append(newLines, lines[:line-1]...)
		newLines = append(newLines, inserted...)
		newLines = append(newLines, lines[line-1:]...)
		affectedEnd = line + len(inserted) - 1
	case "insert_after_line":
		if line < 1 || line > lineCount {
			return fmt.Errorf("line must be in range 1..%d", lineCount)
		}
		inserted := splitAbapEditorText(value)
		newLines = make([]string, 0, len(lines)+len(inserted))
		newLines = append(newLines, lines[:line]...)
		newLines = append(newLines, inserted...)
		newLines = append(newLines, lines[line:]...)
		affectedStart = line + 1
		affectedEnd = line + len(inserted)
	case "delete_line":
		if line < 1 || line > lineCount {
			return fmt.Errorf("line must be in range 1..%d", lineCount)
		}
		newLines = make([]string, 0, len(lines)-1)
		newLines = append(newLines, lines[:line-1]...)
		newLines = append(newLines, lines[line:]...)
	case "replace_range":
		if line < 1 || endLine < line || endLine > lineCount {
			return fmt.Errorf("line/end_line must define an ordered range within 1..%d", lineCount)
		}
		replacement := splitAbapEditorText(value)
		newLines = make([]string, 0, len(lines)-(endLine-line+1)+len(replacement))
		newLines = append(newLines, lines[:line-1]...)
		newLines = append(newLines, replacement...)
		newLines = append(newLines, lines[endLine:]...)
		affectedEnd = line + len(replacement) - 1
	default:
		return fmt.Errorf("unsupported safe ABAP editor action %q", action)
	}

	if err := directReplaceAbapEditorText(editor, strings.Join(newLines, "\n")); err != nil {
		return fmt.Errorf("apply %s: %w", action, err)
	}
	afterText, err := editor.Text()
	if err != nil {
		return fmt.Errorf("%s applied but verification read failed: %w", action, err)
	}
	afterLines := splitAbapEditorText(afterText)
	verifiedText := readLineRange(afterLines, affectedStart, affectedEnd)
	expectedAfter := readLineRange(newLines, affectedStart, affectedEnd)
	verified := verifiedText == expectedAfter

	data["line"] = line
	data["end_line"] = endLine
	data["affected_start"] = affectedStart
	data["affected_end"] = affectedEnd
	data["verified"] = verified
	data["edit_success"] = verified
	data["line_count_before"] = lineCount
	data["line_count_after"] = len(afterLines)
	if !verified {
		data["verification_expected"] = expectedAfter
	}
	return nil
}

func directApplyAbapEditorEdits(editor *sapgui.GuiAbapEditor, payload map[string]interface{}, data map[string]interface{}) error {
	edits, err := directParseAbapEditorBatchEdits(payload["edits"])
	if err != nil {
		return err
	}
	if len(edits) == 0 {
		return fmt.Errorf("apply_edits requires at least one edit")
	}

	text, err := editor.Text()
	if err != nil {
		return fmt.Errorf("read current editor text before apply_edits: %w", err)
	}
	lines := splitAbapEditorText(text)
	blocks := abapEditorOutline(lines)

	resolved := make([]abapEditorResolvedEdit, 0, len(edits))
	for i, edit := range edits {
		item, err := resolveAbapEditorBatchEdit(i, edit, lines, blocks)
		if err != nil {
			return fmt.Errorf("apply_edits edit %d invalid: %w", i, err)
		}
		resolved = append(resolved, item)
	}
	if err := validateAbapEditorEditConflicts(resolved); err != nil {
		return fmt.Errorf("apply_edits conflict: %w", err)
	}

	newLines := append([]string{}, lines...)
	for _, edit := range sortedAbapEditorEditsForApply(resolved) {
		replacement := splitAbapEditorText(edit.Value)
		if edit.Op == "delete_range" {
			replacement = nil
		}
		startIndex := edit.StartLine - 1
		endIndex := edit.EndLine
		if edit.StartLine > edit.EndLine {
			endIndex = edit.StartLine - 1
		}
		nextLines := make([]string, 0, len(newLines)-(endIndex-startIndex)+len(replacement))
		nextLines = append(nextLines, newLines[:startIndex]...)
		nextLines = append(nextLines, replacement...)
		nextLines = append(nextLines, newLines[endIndex:]...)
		newLines = nextLines
	}

	if err := directReplaceAbapEditorText(editor, strings.Join(newLines, "\n")); err != nil {
		return fmt.Errorf("apply batch edits: %w", err)
	}
	afterText, err := editor.Text()
	if err != nil {
		return fmt.Errorf("apply_edits applied but verification read failed: %w", err)
	}
	afterLines := splitAbapEditorText(afterText)
	verified := strings.Join(afterLines, "\n") == strings.Join(newLines, "\n")

	applied := make([]map[string]interface{}, 0, len(resolved))
	for _, edit := range resolved {
		applied = append(applied, map[string]interface{}{
			"index":       edit.Index,
			"op":          edit.Op,
			"target_kind": edit.TargetKind,
			"target_name": edit.TargetName,
			"start_line":  edit.StartLine,
			"end_line":    edit.EndLine,
		})
	}
	data["edit_count"] = len(resolved)
	data["applied"] = applied
	data["verified"] = verified
	data["edit_success"] = verified
	data["line_count_before"] = len(lines)
	data["line_count_after"] = len(afterLines)
	return nil
}

func directParseAbapEditorBatchEdits(raw interface{}) ([]abapEditorBatchEdit, error) {
	if raw == nil {
		return nil, fmt.Errorf("apply_edits requires edits")
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("parse apply_edits edits: %w", err)
	}
	var edits []abapEditorBatchEdit
	if err := json.Unmarshal(b, &edits); err == nil {
		return edits, nil
	}
	var batch abapEditorBatchRequest
	if err := json.Unmarshal(b, &batch); err != nil {
		return nil, fmt.Errorf("parse apply_edits edits: %w", err)
	}
	return batch.Edits, nil
}

func directReplaceAbapEditorText(editor *sapgui.GuiAbapEditor, value string) error {
	if err := editor.SelectAll(); err != nil {
		return fmt.Errorf("select all editor text: %w", err)
	}
	if err := editor.ReplaceSelection(value); err != nil {
		return fmt.Errorf("replace editor selection: %w", err)
	}
	return nil
}

func isDirectAbapEditorBusinessAction(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "open_reference", "save", "check", "check_and_diagnose", "activate":
		return true
	default:
		return false
	}
}

func abapEditorBusinessActionDirect(req pipeWorkerRequest, elementID, action string, payload map[string]interface{}) (map[string]interface{}, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	vkey, err := directAbapEditorBusinessVKey(action)
	if err != nil {
		return nil, err
	}
	if action == "activate" {
		if confirm, ok := boolPayload(payload, "confirm"); ok && confirm {
			return directConfirmAbapActivation(req, elementID, payload)
		}
	}
	waitTime := 2000
	if configured, ok := intPayload(payload, "wait_time"); ok && configured > 0 {
		waitTime = configured
	}
	if waitTime < 500 {
		waitTime = 500
	}

	start := time.Now()
	data := map[string]interface{}{
		"action":        "abap_editor." + action,
		"element_id":    elementID,
		"editor_action": action,
		"vkey":          int(vkey),
		"vkey_name":     vkey.String(),
		"wait_time":     waitTime,
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}

	component, err := session.FindById(elementID)
	if err != nil {
		return nil, fmt.Errorf("find ABAP editor %s: %w", elementID, err)
	}
	defer component.Release()

	editor := sapgui.NewGuiAbapEditorFromComponent(component)

	if action == "open_reference" {
		populateDirectAbapOpenReferenceContext(editor, data)
	}
	if modified, err := editor.IsModified(); err == nil {
		data["is_modified_before"] = modified
	}

	frame, beforeWindow, err := activeWindowViaSapgui(session)
	if err != nil {
		return nil, err
	}
	defer frame.Release()
	data["window_before"] = beforeWindow
	windowID := stringFromInterface(beforeWindow["id"])
	if windowID == "" {
		windowID = "wnd[0]"
	}

	allowed, err := frame.IsVKeyAllowed(int32(vkey))
	if err != nil {
		return nil, fmt.Errorf("check whether %s is allowed on %s: %w", vkey.String(), windowID, err)
	}
	data["vkey_allowed"] = allowed
	if !allowed {
		return nil, fmt.Errorf("ABAP editor action %q (%s) is not enabled on window %s", action, vkey.String(), windowID)
	}

	if err := editor.SetFocus(); err != nil {
		return nil, fmt.Errorf("focus ABAP editor %s: %w", elementID, err)
	}
	if err := frame.SendVKey(int32(vkey)); err != nil {
		return nil, fmt.Errorf("send %s to %s: %w", vkey.String(), windowID, err)
	}
	data["dispatch_success"] = true
	time.Sleep(time.Duration(waitTime) * time.Millisecond)

	populateStatusbarFlat(session, data)
	afterFrame, windowInfo, windowErr := activeWindowViaSapgui(session)
	if windowErr != nil {
		data["window_after_error"] = windowErr.Error()
	} else {
		data["window_after"] = windowInfo
		afterID := stringFromInterface(windowInfo["id"])
		data["window_changed"] = afterID != "" && afterID != windowID
		data["has_modal_window"] = afterID != "" && afterID != "wnd[0]"
		afterFrame.Release()
	}
	if modified, err := editor.IsModified(); err == nil {
		data["is_modified"] = modified
		if before, ok := data["is_modified_before"].(bool); ok {
			data["modified_changed"] = before != modified
		}
	}

	data["elapsed_ms"] = time.Since(start).Milliseconds()
	slog.Info("Pipe worker dispatched ABAP editor business action",
		"element_id", responseElementID(elementID),
		"editor_action", action,
		"elapsed_ms", data["elapsed_ms"],
	)
	return data, nil
}

func directConfirmAbapActivation(req pipeWorkerRequest, elementID string, payload map[string]interface{}) (map[string]interface{}, error) {
	objectName := strings.TrimSpace(rawStringPayload(payload, "object_name"))
	objectType := strings.TrimSpace(rawStringPayload(payload, "object_type"))
	if objectName == "" || objectType == "" {
		return nil, fmt.Errorf("object_type and object_name are required for activation confirmation")
	}
	waitTime := 2000
	if configured, ok := intPayload(payload, "wait_time"); ok && configured > 0 {
		waitTime = configured
	}
	if waitTime < 500 {
		waitTime = 500
	}

	start := time.Now()
	data := map[string]interface{}{
		"action":                 "abap_editor.activate",
		"element_id":             elementID,
		"editor_action":          "activate",
		"confirmation_requested": true,
		"object_name":            objectName,
		"object_type":            objectType,
		"vkey":                   int(sapgui.VKeyEnter),
		"vkey_name":              sapgui.VKeyEnter.String(),
		"wait_time":              waitTime,
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}

	frame, beforeWindow, err := activeWindowViaSapgui(session)
	if err != nil {
		return nil, directActivationDataError(data, err)
	}
	defer frame.Release()
	data["window_before"] = beforeWindow
	windowID := stringFromInterface(beforeWindow["id"])
	if windowID == "" {
		windowID = "wnd[0]"
	}
	if windowID == "wnd[0]" {
		return nil, directActivationDataError(data, fmt.Errorf("activation confirmation modal is not active"))
	}

	candidates := dedupeActivationCandidates(directActivationCandidatesFromWindow(session, frame))
	data["activation_candidates"] = candidates
	matches := matchingActivationCandidates(candidates, objectType, objectName)
	data["activation_match_count"] = len(matches)
	if len(matches) != 1 {
		return nil, directActivationDataError(data, fmt.Errorf("activation modal candidate match count must be exactly one, got %d", len(matches)))
	}

	selectedCandidate, err := directSelectActivationCandidate(session, candidates, matches[0])
	if err != nil {
		return nil, directActivationDataError(data, err)
	}
	selectedCandidate["confirmation_strategy"] = "explicit_table_row_selection_pipe_worker"
	data["activation_selected_candidate"] = selectedCandidate

	if err := frame.SendVKey(int32(sapgui.VKeyEnter)); err != nil {
		return nil, directActivationDataError(data, fmt.Errorf("send Enter to activation modal %s: %w", windowID, err))
	}
	data["dispatch_success"] = true
	time.Sleep(time.Duration(waitTime) * time.Millisecond)

	populateStatusbarFlat(session, data)
	afterFrame, afterInfo, windowErr := activeWindowViaSapgui(session)
	if windowErr != nil {
		data["window_after_error"] = windowErr.Error()
	} else {
		data["window_after"] = afterInfo
		afterID := stringFromInterface(afterInfo["id"])
		data["window_changed"] = afterID != "" && afterID != windowID
		data["has_modal_window"] = afterID != "" && afterID != "wnd[0]"
		afterFrame.Release()
	}

	data["activation_confirmed"] = true
	data["activation_confirmation_strategy"] = "explicit_table_row_selection_pipe_worker"
	data["activation_confirmed_candidate"] = selectedCandidate
	slog.Info("Pipe worker confirmed ABAP activation modal",
		"element_id", responseElementID(elementID),
		"window_id", responseElementID(windowID),
		"table_id", selectedCandidate["table_id"],
		"row_index", selectedCandidate["row_index"],
		"object_type", objectType,
		"object_name", objectName,
	)
	data["elapsed_ms"] = time.Since(start).Milliseconds()
	return data, nil
}

func directActivationDataError(data map[string]interface{}, err error) error {
	if err == nil {
		return nil
	}
	return &pipeWorkerDataError{Err: err, Data: data}
}

func directActivationCandidatesFromWindow(session *sapgui.GuiSession, root *sapgui.GuiFrameWindow) []map[string]interface{} {
	if root == nil {
		return nil
	}
	var candidates []map[string]interface{}
	queue := []*sapgui.GuiComponent{&root.GuiComponent}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == nil {
			continue
		}

		typ := current.Type()
		effectiveType := current.EffectiveType()
		if effectiveType == "" {
			effectiveType = typ
		}
		if isActivationTableControl(typ, effectiveType) {
			tableID := firstNonEmpty(observableComponentID(current), observableComponentName(current))
			candidates = append(candidates, directActivationCandidatesFromTable(session, tableID)...)
		}

		// 对每个节点尝试取子组件（等价于原裸 COM 对每个节点读 Children）。
		queue = append(queue, childComponents(current)...)
	}
	return candidates
}

// childComponents 返回组件的直接子组件（sapgui 封装），用于活动窗口树遍历。
// 无条件把组件视为容器读取 Children——不依赖 AsGuiContainer 的类型白名单（其过窄，
// 漏 GuiUserArea/GuiShell 等）。叶子节点 Children 不可解析时 Count() 优雅返回 0，
// 等价于原实现"对每个节点尝试 GetProperty(Children)"的行为。
func childComponents(comp *sapgui.GuiComponent) []*sapgui.GuiComponent {
	if comp == nil {
		return nil
	}
	container := &sapgui.GuiContainer{GuiComponent: *comp}
	children, err := container.Children()
	if err != nil || children == nil {
		return nil
	}
	defer children.Release()
	count32, countErr := children.Count()
	if countErr != nil {
		slog.Debug("count child components failed", "error", countErr)
		return nil
	}
	count := int(count32)
	out := make([]*sapgui.GuiComponent, 0, count)
	for i := 0; i < count; i++ {
		child, err := children.ElementAt(i)
		if err != nil || child == nil {
			continue
		}
		out = append(out, child)
	}
	return out
}

// isActivationTableControl 判定组件是否为标准表格控件（激活候选来源）。
func isActivationTableControl(typ, effectiveType string) bool {
	check := strings.ToLower(strings.TrimSpace(firstNonEmpty(effectiveType, typ)))
	switch check {
	case "guitablecontrol", "guitable", "tablecontrol", "table":
		return true
	}
	return false
}

func directActivationCandidatesFromTable(session *sapgui.GuiSession, tableID string) []map[string]interface{} {
	tableID = strings.TrimSpace(tableID)
	if tableID == "" {
		return nil
	}

	tableComponent, err := session.FindById(tableID)
	if err != nil {
		return nil
	}
	defer tableComponent.Release()

	// Use factory pattern to create GuiTableControl
	tableControl := sapgui.NewGuiTableControlFromComponent(tableComponent)

	rowCount, err := tableControl.VisibleRowCount()
	if err != nil || rowCount <= 0 {
		rowCount, err = tableControl.RowCount()
		if err != nil || rowCount <= 0 {
			return nil
		}
	}

	cols, err := tableControl.Columns()
	if err != nil {
		return nil
	}
	defer cols.Release()

	colCount, err := cols.Count()
	if err != nil || colCount <= 0 {
		return nil
	}

	var candidates []map[string]interface{}
	for row := 0; row < rowCount; row++ {
		cells := make([]string, 0, colCount)
		for col := 0; col < colCount; col++ {
			value, err := tableControl.GetCellValue(row, col)
			if err != nil {
				value = ""
			}
			cells = append(cells, strings.TrimSpace(value))
		}
		if candidate, ok := activationCandidateFromCells(tableID, row, cells); ok {
			candidates = append(candidates, candidate)
		}
	}
	return candidates
}

func directSelectActivationCandidate(session *sapgui.GuiSession, candidates []map[string]interface{}, candidate map[string]interface{}) (map[string]interface{}, error) {
	tableID := strings.TrimSpace(stringFromInterface(candidate["table_id"]))
	if tableID == "" {
		return nil, fmt.Errorf("matched candidate has no activation table id")
	}
	rowIndex, ok := intFromAny(candidate["row_index"])
	if !ok {
		return nil, fmt.Errorf("matched candidate has no row_index")
	}

	tableComponent, err := session.FindById(tableID)
	if err != nil {
		return nil, fmt.Errorf("find activation table %s: %w", tableID, err)
	}
	defer tableComponent.Release()

	tableControl := sapgui.NewGuiTableControlFromComponent(tableComponent)

	// Deselect all candidates in this table first
	for _, item := range candidates {
		itemTableID := strings.TrimSpace(stringFromInterface(item["table_id"]))
		if itemTableID != tableID {
			continue
		}
		itemRow, ok := intFromAny(item["row_index"])
		if !ok {
			continue
		}
		_ = tableControl.SelectVisibleRow(itemRow, false)
	}

	// Select the target row
	if err := tableControl.SelectVisibleRow(rowIndex, true); err != nil {
		return nil, fmt.Errorf("select activation row %d in %s: %w", rowIndex, tableID, err)
	}

	selectedCandidate := make(map[string]interface{}, len(candidate)+1)
	for key, value := range candidate {
		selectedCandidate[key] = value
	}
	return selectedCandidate, nil
}

func directAbapEditorBusinessVKey(action string) (sapgui.SapVKey, error) {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "open_reference":
		return sapgui.VKeyF2, nil
	case "save":
		return sapgui.VKeyCtrlS, nil
	case "check", "check_and_diagnose":
		return sapgui.VKeyCtrlF2, nil
	case "activate":
		return sapgui.VKeyCtrlF3, nil
	default:
		return 0, fmt.Errorf("unsupported ABAP editor business action %q", action)
	}
}

func populateDirectAbapOpenReferenceContext(editor *sapgui.GuiAbapEditor, data map[string]interface{}) {
	cursorLine, cursorCol, curErr := editor.CursorPosition()
	if curErr == nil {
		data["cursor_line"] = cursorLine
		data["cursor_col"] = cursorCol
	}
	if selected, err := editor.SelectedText(); err == nil {
		data["selected_text"] = selected
	}
	if curErr == nil {
		if text, err := editor.GetLineText(int32(cursorLine)); err == nil {
			data["current_line_text"] = text
			data["reference_token"] = inferAbapEditorTokenAtColumn(text, int32(cursorCol))
		}
	}
	if curErr != nil {
		data["cursor_position_error"] = curErr.Error()
	}
	data["navigation_method"] = "focus_editor_then_send_f2"
}
