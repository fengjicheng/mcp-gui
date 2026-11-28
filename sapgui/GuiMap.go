package sapgui

import (
	"sap-gui-mcp/utils"
)

// GuiMap 表示 SAP GUI 中的地图控件。
// GuiMap extends GuiShell。
// 参考 SAP GUI Scripting API 8.00 PL07 GuiMap Object。
type GuiMap struct {
	GuiShell
}

// ============================================================
// 方法 - GuiMap 特有 (Methods - GuiMap Specific)
// ============================================================

// Select 选择地图控件。
// API: Public Sub Select()
func (m *GuiMap) Select() error {
	err := utils.CallVoidMethod(m.comObj, "Select")
	return err
}
