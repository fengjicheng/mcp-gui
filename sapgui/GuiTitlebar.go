package sapgui

import (
	"sap-gui-mcp/utils"
)

// GuiTitlebar 标题栏
// GuiTitlebar extends GuiVContainer
// 类型前缀: titl
// 描述: 标题栏仅在 New Visual Design 模式下显示和暴露为单独对象
// 备注: 在某些事务中，标题栏可能包含 GuiGOSShell 类型的对象
type GuiTitlebar struct {
	GuiVContainer
}

// DefaultTooltip 获取默认工具提示
// 工具提示文本是从数据字典中为给定屏幕元素类型定义的短文本生成的
// 返回: 默认工具提示文本
func (t *GuiTitlebar) DefaultTooltip() (string, error) {
	return utils.GetStringProperty(t.GuiVContainer.GuiContainer.comObj, "DefaultTooltip")
}

// Height 获取组件高度（像素）
// 返回: 组件高度
func (t *GuiTitlebar) Height() (int32, error) {
	return utils.GetInt32Property(t.GuiVContainer.GuiContainer.comObj, "Height")
}

// Left 获取元素的左位置（屏幕坐标）
// 返回: 左位置坐标
func (t *GuiTitlebar) Left() (int32, error) {
	return utils.GetInt32Property(t.GuiVContainer.GuiContainer.comObj, "Left")
}

// ScreenLeft 获取组件的 X 位置（屏幕坐标）
// 返回: X 位置坐标
func (t *GuiTitlebar) ScreenLeft() (int32, error) {
	return utils.GetInt32Property(t.GuiVContainer.GuiContainer.comObj, "ScreenLeft")
}

// ScreenTop 获取组件的 Y 位置（屏幕坐标）
// 返回: Y 位置坐标
func (t *GuiTitlebar) ScreenTop() (int32, error) {
	return utils.GetInt32Property(t.GuiVContainer.GuiContainer.comObj, "ScreenTop")
}

// Text 获取/设置文本
// 此属性的值很大程度上取决于调用它的对象类型
// 对于标题栏，这通常是窗口标题
// 返回: 文本内容
func (t *GuiTitlebar) Text() (string, error) {
	return utils.GetStringProperty(t.GuiVContainer.GuiContainer.comObj, "Text")
}

// SetText 设置文本
// 注意：可以读取标题栏的 text 属性，但不能更改它
func (t *GuiTitlebar) SetText(text string) error {
	err := utils.PutVoidProperty(t.GuiVContainer.GuiContainer.comObj, "Text", text)
	return err
}

// Tooltip 获取工具提示
// 工具提示包含旨在帮助用户理解给定文本字段或按钮含义的文本
// 返回: 工具提示文本
func (t *GuiTitlebar) Tooltip() (string, error) {
	return utils.GetStringProperty(t.GuiVContainer.GuiContainer.comObj, "Tooltip")
}

// Top 获取元素的顶部坐标（屏幕坐标）
// 返回: 顶部坐标
func (t *GuiTitlebar) Top() (int32, error) {
	return utils.GetInt32Property(t.GuiVContainer.GuiContainer.comObj, "Top")
}

// Width 获取组件宽度（像素）
// 返回: 组件宽度
func (t *GuiTitlebar) Width() (int32, error) {
	return utils.GetInt32Property(t.GuiVContainer.GuiContainer.comObj, "Width")
}
