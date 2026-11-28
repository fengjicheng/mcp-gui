package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiStatusBarLink 表示 SAP GUI 中的状态栏链接控件。
// GuiStatusBarLink extends GuiVComponent。
// 参考 SAP GUI Scripting API 8.00 PL08 第 227 页。
type GuiStatusBarLink struct {
	GuiVComponent
}

// ============================================================
// 方法 (Methods)
// ============================================================

// Press 模拟点击服务请求链接。
// API: Press()
func (l *GuiStatusBarLink) Press() error {
	err := utils.CallVoidMethod(l.comObj, "Press")
	if err != nil {
		return fmt.Errorf("Press failed: %v", err)
	}
	return nil
}
