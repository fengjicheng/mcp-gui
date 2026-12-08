package handle

import (
	"fmt"
	"log/slog"
	"strings"

	"sap-gui-mcp/sapgui"
)

type commandDispatch struct {
	RawCommand        string
	NormalizedCommand string
	DispatchMethod    string
	TransactionCode   string
	SessionEffect     string
}

const (
	sessionEffectSameSession    = "same_session"
	sessionEffectCreatesSession = "creates_session"
)

func isBareTransactionCode(command string) bool {
	if command == "" || strings.HasPrefix(command, "/") || strings.ContainsAny(command, " \t\r\n=") {
		return false
	}
	for _, r := range command {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			continue
		}
		return false
	}
	return true
}

func normalizeCommandDispatch(command string) commandDispatch {
	trimmed := strings.TrimSpace(command)
	dispatch := commandDispatch{
		RawCommand:        command,
		NormalizedCommand: trimmed,
		DispatchMethod:    "SendCommand",
		SessionEffect:     sessionEffectSameSession,
	}
	if isBareTransactionCode(trimmed) {
		dispatch.NormalizedCommand = "/n" + trimmed
		dispatch.DispatchMethod = "StartTransaction"
		dispatch.TransactionCode = trimmed
	}
	if len(trimmed) > 2 && strings.EqualFold(trimmed[:2], "/o") && isBareTransactionCode(trimmed[2:]) {
		dispatch.SessionEffect = sessionEffectCreatesSession
	}
	return dispatch
}

func validateCommandConfirmation(command string, confirmed bool) error {
	normalized := normalizeCommandDispatch(command).NormalizedCommand
	lower := strings.ToLower(normalized)
	dangerous := strings.HasPrefix(lower, "/n") || lower == "/i" || strings.HasPrefix(lower, "/$")
	if dangerous && !confirmed {
		return fmt.Errorf("SAP command %q can discard unsaved work or reset shared state; retry with confirm=true to explicitly authorize it", normalized)
	}
	return nil
}

func (s *Server) resolveWindowContext(session *sapgui.GuiSession, explicitWindowID string) (*windowContext, error) {
	windowID := strings.TrimSpace(explicitWindowID)

	var component *sapgui.GuiComponent
	var err error
	if windowID != "" {
		component, err = session.FindById(windowID)
		if err != nil {
			return nil, fmt.Errorf("failed to find window '%s': %w", windowID, err)
		}
		if !isComponentAlive(component) {
			component.Release()
			if windowID == "wnd[0]" {
				return nil, fmt.Errorf("window 'wnd[0]' is unavailable; the session may be closed")
			}
			return s.resolveWindowContext(session, "")
		}
	} else {
		component = s.acquireActiveWindowComponent(session)
		if component == nil {
			return nil, fmt.Errorf("failed to resolve active window: wnd[0] unavailable")
		}
	}
	defer component.Release()

	componentID, err := componentID(component)
	if err != nil {
		return nil, fmt.Errorf("read resolved window id: %w", err)
	}
	ctx := &windowContext{
		ID:   componentID,
		Type: component.Type(),
	}

	if mainWindow := component.AsGuiMainWindow(); mainWindow != nil {
		if title, err := mainWindow.Title(); err == nil {
			ctx.Title = title
		}
		return ctx, nil
	}

	if modalWindow := component.AsGuiModalWindow(); modalWindow != nil {
		if title, err := modalWindow.Title(); err == nil {
			ctx.Title = title
		}
		if isPopupDialog, err := modalWindow.IsPopupDialog(); err == nil {
			ctx.IsPopupDialog = isPopupDialog
			if isPopupDialog {
				if popupDialogText, err := modalWindow.PopupDialogText(); err == nil {
					ctx.PopupDialogText = popupDialogText
				}
			}
		}
		return ctx, nil
	}

	if frameWindow := component.AsGuiFrameWindow(); frameWindow != nil {
		if title, err := frameWindow.VContainerText(); err == nil {
			ctx.Title = title
		}
	}

	return ctx, nil
}

// isComponentAlive verifies the underlying COM dispatch is still usable.

func isComponentAlive(component *sapgui.GuiComponent) bool {
	if component == nil {
		return false
	}
	if id, err := component.Id(); err != nil || id == "" {
		return false
	}
	if typ := component.Type(); typ == "" {
		return false
	}
	return true
}

// acquireActiveWindowComponent tries ActiveWindow first, then falls back to
// wnd[0] when the active window handle has gone stale (e.g., a popup was
// dismissed between COM calls). Returns nil only when the session itself is
// unusable.

func (s *Server) acquireActiveWindowComponent(session *sapgui.GuiSession) *sapgui.GuiComponent {
	if component, err := session.ActiveWindow(); err == nil && component != nil {
		if isComponentAlive(component) {
			return component
		}
		component.Release()
	}
	if component, err := session.FindById("wnd[0]"); err == nil && component != nil {
		if isComponentAlive(component) {
			return component
		}
		component.Release()
	}
	return nil
}

// listActiveWindows returns a snapshot of every GuiMainWindow / GuiModalWindow
// currently attached to the session. Each entry carries is_modal, is_active and,
// for modal windows, is_popup_dialog / popup_dialog_text so callers can tell at
// a glance whether a dialog needs attention before operating on the main screen.

func (s *Server) listActiveWindows(session *sapgui.GuiSession) []map[string]interface{} {
	children, err := session.Children()
	if err != nil {
		return nil
	}
	defer children.Release()

	activeWindowID := ""
	if activeWindow, err := session.ActiveWindow(); err == nil && activeWindow != nil {
		activeWindowID = observableComponentID(activeWindow)
		activeWindow.Release()
	}

	count, countErr := children.Count()
	if countErr != nil {
		slog.Warn("count session windows failed", "error", countErr)
		return nil
	}
	windows := make([]map[string]interface{}, 0, count)
	for i := 0; i < int(count); i++ {
		comp, err := children.ElementAt(i)
		if err != nil {
			continue
		}
		compType := comp.Type()
		if compType != "GuiMainWindow" && compType != "GuiModalWindow" {
			comp.Release()
			continue
		}

		compID := observableComponentID(comp)
		info := map[string]interface{}{
			"id":        compID,
			"name":      observableComponentName(comp),
			"type":      compType,
			"is_modal":  compType == "GuiModalWindow",
			"is_active": compID == activeWindowID,
		}

		if mainWindow := comp.AsGuiMainWindow(); mainWindow != nil {
			if title, err := mainWindow.Title(); err == nil && title != "" {
				info["title"] = title
			}
		} else if modalWindow := comp.AsGuiModalWindow(); modalWindow != nil {
			if title, err := modalWindow.Title(); err == nil && title != "" {
				info["title"] = title
			}
			if isPopupDialog, err := modalWindow.IsPopupDialog(); err == nil {
				info["is_popup_dialog"] = isPopupDialog
				if isPopupDialog {
					if popupDialogText, err := modalWindow.PopupDialogText(); err == nil && popupDialogText != "" {
						info["popup_dialog_text"] = popupDialogText
					}
				}
			}
		}

		windows = append(windows, info)
		comp.Release()
	}
	return windows
}
