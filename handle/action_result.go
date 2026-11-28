package handle

type windowContext struct {
	ID              string
	Type            string
	Title           string
	IsPopupDialog   bool
	PopupDialogText string
}

func cloneWindowContext(ctx *windowContext) map[string]interface{} {
	if ctx == nil {
		return nil
	}

	result := map[string]interface{}{
		"id":   responseElementID(ctx.ID),
		"type": ctx.Type,
	}
	if ctx.Title != "" {
		result["title"] = ctx.Title
	}
	if ctx.IsPopupDialog {
		result["is_popup_dialog"] = true
		if ctx.PopupDialogText != "" {
			result["popup_dialog_text"] = ctx.PopupDialogText
		}
	}

	return result
}

func buildModalSummary(windows []map[string]interface{}) map[string]interface{} {
	modalWindows := make([]map[string]interface{}, 0)
	for _, window := range windows {
		if isModal, ok := window["is_modal"].(bool); ok && isModal {
			modalWindows = append(modalWindows, window)
		}
	}
	return map[string]interface{}{
		"has_modal_window": len(modalWindows) > 0,
		"count":            len(modalWindows),
		"windows":          modalWindows,
	}
}
