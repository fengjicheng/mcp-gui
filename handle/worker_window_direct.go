package handle

import (
	"fmt"
	"log/slog"
	"sap-gui-mcp/sapgui"
	"strings"
)

func windowMethodDirect(req pipeWorkerRequest, elementID, method string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find window %s: %w", elementID, err)
	}
	defer component.Release()

	window := sapgui.NewGuiFrameWindowFromComponent(component)

	switch strings.ToLower(method) {
	case "close":
		err = window.Close()
	case "maximize":
		err = window.Maximize()
	case "restore":
		err = window.Restore()
	case "iconify":
		err = window.Iconify()
	default:
		return fmt.Errorf("unsupported window method: %s", method)
	}

	if err != nil {
		return fmt.Errorf("%s window %s: %w", method, elementID, err)
	}

	slog.Info("Pipe worker executed window method",
		"element_id", responseElementID(elementID),
		"method", method,
	)
	return nil
}

func windowResizeDirect(req pipeWorkerRequest, elementID string, width, height int, throwOnFail bool) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find main window %s: %w", elementID, err)
	}
	defer component.Release()

	mainWindow := sapgui.NewGuiMainWindowFromComponent(component)

	if err := mainWindow.ResizeWorkingPane(width, height, throwOnFail); err != nil {
		return fmt.Errorf("ResizeWorkingPane %s to %dx%d: %w", elementID, width, height, err)
	}

	slog.Info("Pipe worker resized SAP GUI window",
		"element_id", responseElementID(elementID),
		"width", width,
		"height", height,
		"throw_on_fail", throwOnFail,
	)
	return nil
}

func windowHardCopyDirect(req pipeWorkerRequest, elementID, filename string, imageType int) (string, error) {
	session, _, err := workerServerSession(req)
	if err != nil {
		return "", err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return "", fmt.Errorf("find window %s: %w", elementID, err)
	}
	defer component.Release()

	window := sapgui.NewGuiFrameWindowFromComponent(component)

	savedPath, err := window.HardCopy(filename, int32(imageType))
	if err != nil {
		return "", fmt.Errorf("HardCopy %s to %s: %w", elementID, filename, err)
	}

	if savedPath == "" {
		savedPath = filename
	}

	slog.Info("Pipe worker saved SAP GUI window screenshot",
		"element_id", responseElementID(elementID),
		"filename", savedPath,
		"image_type", imageType,
	)
	return savedPath, nil
}

func scrollbarDispatchDirect(req pipeWorkerRequest, elementID, scrollType, action string, position int, hasPosition bool) (map[string]interface{}, error) {
	result := map[string]interface{}{
		"element_id":     elementID,
		"scroll_action":  action,
		"requested_type": firstNonEmpty(strings.TrimSpace(scrollType), "vertical"),
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return nil, fmt.Errorf("find scrollbar owner %s: %w", elementID, err)
	}
	defer component.Release()

	scrollbar, needsRelease, err := resolveScrollbarFromComponent(component, scrollType)
	if err != nil {
		return nil, err
	}
	if needsRelease {
		defer scrollbar.Release()
	}

	current, err := scrollbar.Position()
	if err != nil {
		return nil, fmt.Errorf("get scrollbar position for %s: %w", elementID, err)
	}
	minimum, err := scrollbar.Minimum()
	if err != nil {
		return nil, fmt.Errorf("get scrollbar minimum for %s: %w", elementID, err)
	}
	maximum, err := scrollbar.Maximum()
	if err != nil {
		return nil, fmt.Errorf("get scrollbar maximum for %s: %w", elementID, err)
	}
	pageSize, err := scrollbar.PageSize()
	if err != nil {
		return nil, fmt.Errorf("get scrollbar page size for %s: %w", elementID, err)
	}

	target := current
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "set_position":
		if !hasPosition {
			return nil, fmt.Errorf("position is required for scrollbar set_position")
		}
		target = position
	case "up":
		target = current - pageSize
		if target < minimum {
			target = minimum
		}
	case "down":
		target = current + pageSize
		if target > maximum {
			target = maximum
		}
	case "to_top", "top":
		target = minimum
	case "to_bottom", "bottom":
		target = maximum
	default:
		return nil, fmt.Errorf("unsupported scrollbar action %q", action)
	}

	if err := scrollbar.SetPosition(target); err != nil {
		return nil, fmt.Errorf("set scrollbar position for %s to %d: %w", elementID, target, err)
	}

	result["scrollbar_id"] = observableComponentID(&scrollbar.GuiComponent)
	result["scrollbar_type"] = scrollbar.Type()
	result["old_position"] = current
	result["new_position"] = target
	result["minimum"] = minimum
	result["maximum"] = maximum
	result["page_size"] = pageSize
	slog.Info("Pipe worker dispatched SAP GUI scrollbar action",
		"element_id", responseElementID(elementID),
		"scrollbar_id", result["scrollbar_id"],
		"action", action,
		"old_position", current,
		"new_position", target,
	)
	return result, nil
}

func resolveScrollbarFromComponent(component *sapgui.GuiComponent, scrollType string) (*sapgui.GuiScrollbar, bool, error) {
	// Check if component is already a scrollbar
	if scrollbar := component.AsGuiScrollbar(); scrollbar != nil {
		return scrollbar, false, nil
	}

	// Try to get scrollbar from GuiTableControl
	if tableControl := component.AsGuiTableControl(); tableControl != nil {
		var sb *sapgui.GuiScrollbar
		var err error
		if strings.EqualFold(strings.TrimSpace(scrollType), "horizontal") {
			sb, err = tableControl.HorizontalScrollbar()
		} else {
			sb, err = tableControl.VerticalScrollbar()
		}
		if err != nil {
			return nil, false, fmt.Errorf("get %s scrollbar from GuiTableControl: %w", scrollType, err)
		}
		if sb == nil {
			return nil, false, fmt.Errorf("%s scrollbar from GuiTableControl is nil", scrollType)
		}
		return sb, true, nil
	}

	// Try to get scrollbar from GuiUserArea
	if userArea := component.AsGuiUserArea(); userArea != nil {
		var sb *sapgui.GuiScrollbar
		var err error
		if strings.EqualFold(strings.TrimSpace(scrollType), "horizontal") {
			sb, err = userArea.HorizontalScrollbar()
		} else {
			sb, err = userArea.VerticalScrollbar()
		}
		if err != nil {
			return nil, false, fmt.Errorf("get %s scrollbar from GuiUserArea: %w", scrollType, err)
		}
		if sb == nil {
			return nil, false, fmt.Errorf("%s scrollbar from GuiUserArea is nil", scrollType)
		}
		return sb, true, nil
	}

	return nil, false, fmt.Errorf("component %s is not a GuiScrollbar, GuiTableControl, or GuiUserArea", component.Type())
}

func directHasModalWindow(windows []map[string]interface{}) bool {
	for _, window := range windows {
		if isModal, ok := window["is_modal"].(bool); ok && isModal {
			return true
		}
		if stringFromInterface(window["type"]) == "GuiModalWindow" {
			return true
		}
	}
	return false
}
