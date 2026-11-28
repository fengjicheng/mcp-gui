package handle

import (
	"fmt"
	"log/slog"
	"sap-gui-mcp/sapgui"
	"strings"
	"time"
)

func pressButtonWithPostStateDirect(req pipeWorkerRequest, buttonID string, waitTime int) (map[string]interface{}, error) {
	req.SessionID = canonicalSessionIDInput(req.SessionID)
	buttonID = strings.TrimSpace(buttonID)
	if req.SessionID == "" || buttonID == "" {
		return nil, fmt.Errorf("session_id and button_id are required")
	}
	if waitTime < 500 {
		waitTime = 500
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"element_id": responseElementID(buttonID),
		"pressed":    false,
	}

	before := buildActionSnapshot(session)
	result["window_before"] = before["window"]
	result["transaction_before"] = stringFromInterface(before["transaction"])
	result["statusbar_before"] = stringFromInterfaceMap(before["statusbar"])

	component, err := session.FindById(buttonID)
	if err != nil {
		return nil, fmt.Errorf("failed to find button %s: %v", buttonID, err)
	}
	defer component.Release()

	button := sapgui.NewGuiButtonFromComponent(component)
	if err := button.Press(); err != nil {
		return nil, fmt.Errorf("failed to press button: %v", err)
	}
	result["pressed"] = true
	result["message"] = "button pressed"
	return result, nil
}

func sendVKeyWithPostStateDirect(req pipeWorkerRequest, windowID string, vkey int32, waitTime int) (map[string]interface{}, error) {
	req.SessionID = canonicalSessionIDInput(req.SessionID)
	windowID = firstNonEmpty(strings.TrimSpace(windowID), "wnd[0]")
	if req.SessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	if waitTime < 500 {
		waitTime = 500
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"window_id": responseElementID(windowID),
		"vkey":      int(vkey),
		"sent":      false,
	}

	before := buildActionSnapshot(session)
	result["window_before"] = before["window"]
	result["transaction_before"] = stringFromInterface(before["transaction"])
	result["statusbar_before"] = stringFromInterfaceMap(before["statusbar"])

	if err := session.SendVKey(windowID, int(vkey)); err != nil {
		return nil, fmt.Errorf("failed to send vkey %d: %v", vkey, err)
	}
	result["sent"] = true

	time.Sleep(time.Duration(waitTime) * time.Millisecond)

	after := buildActionSnapshot(session)
	result["window_after"] = after["window"]
	result["transaction_after"] = stringFromInterface(after["transaction"])
	result["statusbar_after"] = stringFromInterfaceMap(after["statusbar"])
	result["active_windows"] = after["active_windows"]
	result["processing"] = boolFromInterface(after["busy"])
	result["screen_changed"] = directSnapshotScreenChanged(before, after)
	result["window_changed"] = directSnapshotWindowChanged(before, after)
	result["statusbar_changed"] = directSnapshotStatusbarChanged(before, after)

	popup := boolFromInterface(after["popup_detected"])
	result["popup_detected"] = popup
	result["requires_modal_dismissal"] = popup
	if popup {
		result["message"] = "vkey sent; modal window is active"
	} else {
		result["message"] = "vkey sent"
	}
	return result, nil
}

func sendCommandDirect(req pipeWorkerRequest, command string) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return fmt.Errorf("command is required")
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	dispatch := normalizeCommandDispatch(command)
	method := "SendCommandAsync"
	arg := dispatch.NormalizedCommand
	if dispatch.DispatchMethod == "StartTransaction" {
		method = "StartTransaction"
		arg = dispatch.TransactionCode
	}

	if method == "StartTransaction" {
		err = session.StartTransaction(arg)
	} else {
		err = session.SendCommandAsync(arg)
	}

	if err != nil {
		return fmt.Errorf("%s %s: %w", method, arg, err)
	}
	slog.Info("Pipe worker dispatched SAP command",
		"dispatch_method", method,
		"command", command,
		"normalized_command", arg,
	)
	return nil
}

func selectMenuDirect(req pipeWorkerRequest, menuID string) error {
	menuID = strings.TrimSpace(menuID)
	if menuID == "" {
		return fmt.Errorf("menu_id is required")
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(menuID)
	if err != nil {
		return fmt.Errorf("find SAP GUI menu %s: %w", menuID, err)
	}
	defer comp.Release()

	menu := comp.AsGuiMenu()
	if menu == nil {
		return fmt.Errorf("SAP GUI component %s is not a menu", menuID)
	}
	if err := menu.Select(); err != nil {
		return fmt.Errorf("select SAP GUI menu %s: %w", menuID, err)
	}
	slog.Info("Pipe worker selected SAP menu", "menu_id", responseElementID(menuID))
	return nil
}

func setComponentTextDirect(req pipeWorkerRequest, elementID, value string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI text element %s: %w", elementID, err)
	}
	defer comp.Release()

	visual := sapgui.NewGuiVComponentFromComponent(comp)
	changeable, err := visual.Changeable()
	if err != nil {
		return fmt.Errorf("read changeable state for %s: %w", elementID, err)
	}
	if !changeable {
		return fmt.Errorf("text element %s is read-only", elementID)
	}
	if err := visual.SetText(value); err != nil {
		return fmt.Errorf("set text for %s: %w", elementID, err)
	}
	slog.Info("Pipe worker set component text", "element_id", responseElementID(elementID))
	return nil
}

func pressF4HelpDirect(req pipeWorkerRequest, elementID string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI ctext field %s: %w", elementID, err)
	}
	defer comp.Release()

	ctext := comp.AsGuiCTextField()
	if ctext == nil {
		return fmt.Errorf("SAP GUI component %s is not a CTextField", elementID)
	}
	if err := ctext.PressF4Help(); err != nil {
		return fmt.Errorf("PressF4Help on %s: %w", elementID, err)
	}
	slog.Info("Pipe worker called component method", "element_id", responseElementID(elementID), "method", "PressF4Help")
	return nil
}

func setFocusDirect(req pipeWorkerRequest, elementID string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI component %s: %w", elementID, err)
	}
	defer comp.Release()

	visual := sapgui.NewGuiVComponentFromComponent(comp)
	if err := visual.SetFocus(); err != nil {
		return fmt.Errorf("SetFocus on %s: %w", elementID, err)
	}
	slog.Info("Pipe worker called component method", "element_id", responseElementID(elementID), "method", "SetFocus")
	return nil
}

// caretPositionSetter 约束 CaretPosition 的文档化适用范围。
// SAP GUI Scripting API 8.00 PL08 只在 GuiTextField（含 GuiCTextField、
// GuiPasswordField）和 GuiLabel 上定义 CaretPosition，由 Go 类型系统在
// 派发前拦截不支持的组件类型。
type caretPositionSetter interface {
	SetCaretPosition(int) error
}

func setCaretPositionDirect(req pipeWorkerRequest, elementID string, position int) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI caret component %s: %w", elementID, err)
	}
	defer comp.Release()

	setter, ok := comp.ToSpecificType().(caretPositionSetter)
	if !ok {
		return fmt.Errorf("set caret position for %s: component type %s does not support CaretPosition", elementID, comp.Type())
	}
	if err := setter.SetCaretPosition(position); err != nil {
		return fmt.Errorf("set caret position for %s: %w", elementID, err)
	}
	slog.Info("Pipe worker set caret position", "element_id", responseElementID(elementID), "position", position)
	return nil
}

func setCheckboxDirect(req pipeWorkerRequest, elementID string, checked bool) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI checkbox %s: %w", elementID, err)
	}
	defer comp.Release()

	cb := comp.AsGuiCheckBox()
	if cb == nil {
		return fmt.Errorf("SAP GUI component %s is not a CheckBox", elementID)
	}
	if err := cb.SetSelected(checked); err != nil {
		return fmt.Errorf("set checkbox %s selected=%v: %w", elementID, checked, err)
	}
	slog.Info("Pipe worker set checkbox", "element_id", responseElementID(elementID), "checked", checked)
	return nil
}

func setComboBoxDirect(req pipeWorkerRequest, elementID, valueType, value string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI combo box %s: %w", elementID, err)
	}
	defer comp.Release()

	combo := comp.AsGuiComboBox()
	if combo == nil {
		return fmt.Errorf("SAP GUI component %s is not a ComboBox", elementID)
	}

	property := "Key"
	if strings.EqualFold(strings.TrimSpace(valueType), "text") {
		property = "Value"
		if err := combo.SetValue(value); err != nil {
			return fmt.Errorf("set combo box %s %s=%q: %w", elementID, property, value, err)
		}
	} else {
		if err := combo.SetKey(value); err != nil {
			return fmt.Errorf("set combo box %s %s=%q: %w", elementID, property, value, err)
		}
	}
	slog.Info("Pipe worker set combo box", "element_id", responseElementID(elementID), "property", property)
	return nil
}

func selectRadioButtonDirect(req pipeWorkerRequest, elementID string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI radio button %s: %w", elementID, err)
	}
	defer comp.Release()

	rb := comp.AsGuiRadioButton()
	if rb == nil {
		return fmt.Errorf("SAP GUI component %s is not a RadioButton", elementID)
	}
	if err := rb.Select(); err != nil {
		return fmt.Errorf("select radio button %s: %w", elementID, err)
	}
	slog.Info("Pipe worker selected radio button", "element_id", responseElementID(elementID))
	return nil
}

func selectTabDirect(req pipeWorkerRequest, elementID string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI tab %s: %w", elementID, err)
	}
	defer comp.Release()

	tab := comp.AsGuiTab()
	if tab == nil {
		return fmt.Errorf("SAP GUI component %s is not a Tab", elementID)
	}
	if err := tab.Select(); err != nil {
		return fmt.Errorf("select tab %s: %w", elementID, err)
	}
	slog.Info("Pipe worker selected tab", "element_id", responseElementID(elementID))
	return nil
}

func scrollTabLeftDirect(req pipeWorkerRequest, elementID string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI tab %s: %w", elementID, err)
	}
	defer comp.Release()

	tab := comp.AsGuiTab()
	if tab == nil {
		return fmt.Errorf("SAP GUI component %s is not a Tab", elementID)
	}
	if err := tab.ScrollToLeft(); err != nil {
		return fmt.Errorf("scroll tab left %s: %w", elementID, err)
	}
	slog.Info("Pipe worker scrolled tab left", "element_id", responseElementID(elementID))
	return nil
}

func selectContextMenuDirect(req pipeWorkerRequest, elementID, by, value string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI shell %s: %w", elementID, err)
	}
	defer comp.Release()

	shell := comp.AsGuiShell()
	if shell == nil {
		return fmt.Errorf("SAP GUI component %s is not a Shell", elementID)
	}

	method := ""
	switch strings.ToLower(strings.TrimSpace(by)) {
	case "func_code":
		method = "SelectContextMenuItem"
		if err := shell.SelectContextMenuItem(value); err != nil {
			return fmt.Errorf("%s %s on %s: %w", method, value, elementID, err)
		}
	case "text":
		method = "SelectContextMenuItemByText"
		if err := shell.SelectContextMenuItemByText(value); err != nil {
			return fmt.Errorf("%s %s on %s: %w", method, value, elementID, err)
		}
	default:
		return fmt.Errorf("invalid context menu selector %q", by)
	}
	slog.Info("Pipe worker selected context menu item",
		"element_id", responseElementID(elementID),
		"by", by,
		"method", method,
	)
	return nil
}

func selectTabInStripDirect(req pipeWorkerRequest, elementID, tabName string) error {
	tabName = strings.TrimSpace(tabName)
	if tabName == "" {
		return fmt.Errorf("tab_name is required")
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}

	comp, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI tab strip %s: %w", elementID, err)
	}
	defer comp.Release()

	tabStrip := comp.AsGuiTabStrip()
	if tabStrip == nil {
		return fmt.Errorf("SAP GUI component %s is not a TabStrip", elementID)
	}

	if err := tabStrip.SelectTabByName(tabName); err != nil {
		return err
	}
	slog.Info("Pipe worker selected tab in strip", "element_id", responseElementID(elementID), "tab_name", tabName)
	return nil
}

func directSnapshotWindowChanged(before, after map[string]interface{}) bool {
	beforeWindow := stringFromInterfaceMap(before["window"])
	afterWindow := stringFromInterfaceMap(after["window"])
	return firstStringField(beforeWindow, "id") != firstStringField(afterWindow, "id") ||
		firstStringField(beforeWindow, "type") != firstStringField(afterWindow, "type") ||
		firstStringField(beforeWindow, "title") != firstStringField(afterWindow, "title")
}

func directSnapshotScreenChanged(before, after map[string]interface{}) bool {
	return directSnapshotWindowChanged(before, after) ||
		stringFromInterface(before["transaction"]) != stringFromInterface(after["transaction"])
}

func directSnapshotStatusbarChanged(before, after map[string]interface{}) bool {
	beforeStatus := stringFromInterfaceMap(before["statusbar"])
	afterStatus := stringFromInterfaceMap(after["statusbar"])
	return firstStringField(beforeStatus, "text") != firstStringField(afterStatus, "text") ||
		firstStringField(beforeStatus, "message_type") != firstStringField(afterStatus, "message_type") ||
		boolFromInterface(beforeStatus["message_as_popup"]) != boolFromInterface(afterStatus["message_as_popup"])
}

// --- New snapshot subsystem (sapgui-based, field-compatible replacements) ---

func snapshotStatusbar(session *sapgui.GuiSession) map[string]interface{} {
	out := map[string]interface{}{
		"text":             "",
		"message_type":     "",
		"message_as_popup": false,
	}
	comp, err := session.FindById("wnd[0]/sbar")
	if err != nil {
		return out
	}
	defer comp.Release()
	sbar := comp.AsGuiStatusbar()
	if sbar == nil {
		return out
	}
	if text, err := sbar.Text(); err == nil {
		out["text"] = strings.TrimSpace(text)
	}
	if msgType, err := sbar.MessageType(); err == nil {
		out["message_type"] = strings.TrimSpace(msgType)
	}
	if popup, err := sbar.MessageAsPopup(); err == nil {
		out["message_as_popup"] = popup
	}
	return out
}

func snapshotTransaction(session *sapgui.GuiSession) string {
	busy, err := session.Busy()
	if err != nil || busy {
		return ""
	}
	info, err := session.Info()
	if err != nil {
		return ""
	}
	return info.Transaction()
}

func snapshotActiveWindow(session *sapgui.GuiSession) map[string]interface{} {
	comp, err := session.ActiveWindow()
	if err != nil || comp == nil {
		return nil
	}
	defer comp.Release()
	title := componentTextBestEffort(comp)
	return map[string]interface{}{
		"id":    observableComponentID(comp),
		"name":  observableComponentName(comp),
		"type":  comp.Type(),
		"title": strings.TrimSpace(title),
	}
}

func snapshotActiveWindows(session *sapgui.GuiSession) []map[string]interface{} {
	windows := []map[string]interface{}{}
	for i := 0; i < 10; i++ {
		windowID := fmt.Sprintf("wnd[%d]", i)
		comp, err := session.FindById(windowID)
		if err != nil {
			continue
		}
		typ := comp.Type()
		title := strings.TrimSpace(componentTextBestEffort(comp))
		info := map[string]interface{}{
			"id":    observableComponentID(comp),
			"type":  typ,
			"title": title,
		}
		if typ == "GuiModalWindow" {
			info["is_modal"] = true
			if buttons := snapshotWindowButtons(comp, 40); len(buttons) > 0 {
				info["buttons"] = buttons
			}
		}
		comp.Release()
		windows = append(windows, info)
	}
	return windows
}

func snapshotWindowButtons(container *sapgui.GuiComponent, budget int) []map[string]interface{} {
	if container == nil {
		return nil
	}
	type queueItem struct {
		comp  *sapgui.GuiComponent
		owned bool
	}
	queue := []queueItem{{comp: container, owned: false}}
	out := []map[string]interface{}{}
	for scanned := 0; len(queue) > 0 && scanned < budget; scanned++ {
		item := queue[0]
		queue = queue[1:]
		current := item.comp
		if current == nil {
			continue
		}

		currentType := current.Type()
		if strings.EqualFold(currentType, "GuiButton") {
			btn := map[string]interface{}{
				"id":      observableComponentID(current),
				"name":    observableComponentName(current),
				"text":    "",
				"tooltip": "",
			}
			if vc := current.AsGuiButton(); vc != nil {
				if t, err := vc.Text(); err == nil {
					btn["text"] = strings.TrimSpace(t)
				}
				if tt, err := vc.Tooltip(); err == nil {
					btn["tooltip"] = strings.TrimSpace(tt)
				}
			}
			out = append(out, btn)
			if item.owned {
				current.Release()
			}
			continue
		}

		// BFS into children
		children := childComponents(current)
		for _, child := range children {
			queue = append(queue, queueItem{comp: child, owned: true})
		}
		if item.owned {
			current.Release()
		}
	}
	// Release remaining queued items
	for _, item := range queue {
		if item.owned && item.comp != nil {
			item.comp.Release()
		}
	}
	return out
}

func buildActionSnapshot(session *sapgui.GuiSession) map[string]interface{} {
	snapshot := map[string]interface{}{}
	busy, err := session.Busy()
	if err == nil {
		snapshot["busy"] = busy
	}
	snapshot["window"] = snapshotActiveWindow(session)
	snapshot["transaction"] = snapshotTransaction(session)
	snapshot["statusbar"] = snapshotStatusbar(session)
	windows := snapshotActiveWindows(session)
	snapshot["active_windows"] = windows
	snapshot["popup_detected"] = directHasModalWindow(windows)
	return snapshot
}

func populateStatusbarFlat(session *sapgui.GuiSession, data map[string]interface{}) {
	comp, err := session.FindById("wnd[0]/sbar")
	if err != nil {
		data["statusbar_error"] = err.Error()
		return
	}
	defer comp.Release()
	sbar := comp.AsGuiStatusbar()
	if sbar == nil {
		data["statusbar_error"] = "wnd[0]/sbar is not a GuiStatusbar"
		return
	}
	if text, err := sbar.Text(); err == nil {
		data["statusbar_after"] = strings.TrimSpace(text)
	}
	if msgType, err := sbar.MessageType(); err == nil {
		data["statusbar_message_type"] = strings.TrimSpace(msgType)
	}
	if popup, err := sbar.MessageAsPopup(); err == nil {
		data["statusbar_message_as_popup"] = popup
	}
}
