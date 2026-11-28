package handle

import (
	"fmt"
	"strings"

	"sap-gui-mcp/sapgui"
)

// activeWindowViaSapgui 经 session 读取当前活动窗口，返回 frame window 包装与
// 信息 map（id/name/type/title）。调用方使用完毕后应调用返回窗口的 Release()。
func activeWindowViaSapgui(session *sapgui.GuiSession) (*sapgui.GuiFrameWindow, map[string]interface{}, error) {
	winComp, err := session.ActiveWindow()
	if err != nil {
		return nil, nil, fmt.Errorf("get ActiveWindow: %w", err)
	}
	if winComp == nil {
		return nil, nil, fmt.Errorf("ActiveWindow returned nil")
	}
	windowID, idErr := componentID(winComp)
	if idErr != nil {
		winComp.Release()
		return nil, nil, fmt.Errorf("read active window id: %w", idErr)
	}
	frame := winComp.AsGuiFrameWindow()
	if frame == nil {
		winComp.Release()
		return nil, nil, fmt.Errorf("active window %q is not a frame window", windowID)
	}
	title, _ := frame.Text()
	info := map[string]interface{}{
		"id":    responseElementID(windowID),
		"name":  observableComponentName(winComp),
		"type":  winComp.Type(),
		"title": strings.TrimSpace(title),
	}
	return frame, info, nil
}
