package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiCTextField 表示 SAP GUI 中带 F4 帮助的文本字段控件
// 继承自 GuiTextField，添加 F4 帮助按钮功能
type GuiCTextField struct {
	GuiTextField
}

// PressF4Help 按下 F4 帮助按钮
// 这会打开帮助对话框，相当于用户点击了字段旁边的 F4 按钮
func (c *GuiCTextField) PressF4Help() error {
	if err := utils.CallVoidMethod(c.comObj, "Press"); err != nil {
		return fmt.Errorf("按下 F4 帮助按钮失败: %v", err)
	}
	return nil
}

// OpenHelp 打开 F4 帮助（Press 方法的别名）
func (c *GuiCTextField) OpenHelp() error {
	return c.PressF4Help()
}

// ShowHelp 显示 F4 帮助（另一个别名）
func (c *GuiCTextField) ShowHelp() error {
	return c.PressF4Help()
}

// IsCTextField 检查是否为 CTextField 类型
func (c *GuiCTextField) IsCTextField() bool {
	return true
}

// --- 继承自 GuiTextField 的所有方法 ---
// GetText, SetText, Clear, IsReadOnly, GetMaxLength, SetFocus, GetCarretPosition, SetCarretPosition
// 这些方法通过嵌入的 GuiTextField 字段可用

// --- 从 GuiComponent 继承的方法 ---
// 可以使用 Id(), Name(), Type() 等方法
