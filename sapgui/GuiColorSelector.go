package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiColorSelector 表示 SAP GUI 中的颜色选择器控件
// 注意：根据 API 文档，GuiColorSelector extends GuiVComponent
// 但在当前实现中继承 GuiShell，以获得 Shell 相关功能
// 类型前缀: csel
type GuiColorSelector struct {
	GuiShell
}

// --- GuiColorSelector 特定方法（根据 SAP GUI Scripting API 文档）---

// ChangeSelection 模拟用户选择给定索引位置的颜色
// i: 颜色索引（整数）
func (c *GuiColorSelector) ChangeSelection(i int) error {
	err := utils.CallVoidMethod(c.comObj, "ChangeSelection", i)
	if err != nil {
		return fmt.Errorf("更改颜色选择失败 [索引:%d]: %v", i, err)
	}
	return nil
}

// --- 从 GuiShell 继承的方法 ---
// 可以使用 Close(), Maximize(), Minimize(), Restore(), Title(), SetTitle(), 等方法
// --- 从 GuiComponent 继承的方法 ---
// 可以使用 Id(), Name(), Type(), 等方法
