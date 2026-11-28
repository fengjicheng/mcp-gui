package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiStage 表示 SAP GUI 中的舞台控件。
// GuiStage extends GuiShell。
// 参考 SAP GUI Scripting API 8.00 PL08 第 219 页。
type GuiStage struct {
	GuiShell
}

// ============================================================
// 方法 (Methods)
// ============================================================

// ContextMenu 触发上下文菜单。
// API: ContextMenu(strId As String)
func (s *GuiStage) ContextMenu(strID string) error {
	err := utils.CallVoidMethod(s.comObj, "ContextMenu", strID)
	if err != nil {
		return fmt.Errorf("ContextMenu failed: %v", err)
	}
	return nil
}

// DoubleClick 触发双击事件。
// API: DoubleClick(strId As String)
func (s *GuiStage) DoubleClick(strID string) error {
	err := utils.CallVoidMethod(s.comObj, "DoubleClick", strID)
	if err != nil {
		return fmt.Errorf("DoubleClick failed: %v", err)
	}
	return nil
}

// SelectItems 选择项目。
// API: SelectItems(strItems As String)
func (s *GuiStage) SelectItems(strItems string) error {
	err := utils.CallVoidMethod(s.comObj, "SelectItems", strItems)
	if err != nil {
		return fmt.Errorf("SelectItems failed: %v", err)
	}
	return nil
}
