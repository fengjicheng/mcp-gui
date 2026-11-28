package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiToolbarControl 工具栏控件
// 类型前缀: tbar
// 表示SAP GUI中的工具栏控件，提供丰富的按钮操作功能
// 对应SAP GUI脚本API中的GuiToolbarControl接口
// 继承链: GuiToolbarControl → GuiShell → GuiVContainer → GuiContainer → GuiComponent
// 文件位置: sapgui/GuiToolbarControl.go
type GuiToolbarControl struct {
	GuiShell
}

// GetButtonChecked 获取按钮的选中状态
// 对应SAP GUI API: GetButtonChecked方法
// 参数: buttonId - 按钮ID
// 返回类型: bool
// 功能说明: 检查指定ID的按钮是否处于选中状态
// 错误处理: 如果COM对象为nil或调用失败，返回false
func (t *GuiToolbarControl) GetButtonChecked(buttonId string) bool {
	result, err := utils.CallMethodValue(t.comObj, "GetButtonChecked", buttonId)
	if err != nil {
		return false
	}
	val, _ := utils.ToBool(result)
	return val
}

// GetButtonEnabled 获取按钮的启用状态
// 对应SAP GUI API: GetButtonEnabled方法
// 参数: buttonId - 按钮ID
// 返回类型: bool
// 功能说明: 检查指定ID的按钮是否可用（启用）
// 错误处理: 如果COM对象为nil或调用失败，返回false
func (t *GuiToolbarControl) GetButtonEnabled(buttonId string) bool {
	result, err := utils.CallMethodValue(t.comObj, "GetButtonEnabled", buttonId)
	if err != nil {
		return false
	}
	val, _ := utils.ToBool(result)
	return val
}

// GetButtonIcon 获取按钮图标
// 对应SAP GUI API: GetButtonIcon方法
// 参数: buttonId - 按钮ID
// 返回类型: string
// 功能说明: 获取指定按钮的图标路径或标识符
// 错误处理: 如果COM对象为nil或调用失败，返回空字符串
func (t *GuiToolbarControl) GetButtonIcon(buttonId string) string {
	result, err := utils.CallMethodValue(t.comObj, "GetButtonIcon", buttonId)
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(result)
}

// GetButtonId 获取指定位置的按钮ID
// 对应SAP GUI API: GetButtonId方法
// 参数: position - 按钮在工具栏中的位置
// 返回类型: string
// 功能说明: 获取指定位置的按钮的ID
// 错误处理: 如果COM对象为nil或调用失败，返回空字符串
func (t *GuiToolbarControl) GetButtonId(position int) string {
	result, err := utils.CallMethodValue(t.comObj, "GetButtonId", position)
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(result)
}

// GetButtonText 获取按钮文本
// 对应SAP GUI API: GetButtonText方法
// 参数: buttonId - 按钮ID
// 返回类型: string
// 功能说明: 获取指定按钮的显示文本
// 错误处理: 如果COM对象为nil或调用失败，返回空字符串
func (t *GuiToolbarControl) GetButtonText(buttonId string) string {
	result, err := utils.CallMethodValue(t.comObj, "GetButtonText", buttonId)
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(result)
}

// GetButtonTooltip 获取按钮提示文本
// 对应SAP GUI API: GetButtonTooltip方法
// 参数: buttonId - 按钮ID
// 返回类型: string
// 功能说明: 获取指定按钮的工具提示文本
// 错误处理: 如果COM对象为nil或调用失败，返回空字符串
func (t *GuiToolbarControl) GetButtonTooltip(buttonId string) string {
	result, err := utils.CallMethodValue(t.comObj, "GetButtonTooltip", buttonId)
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(result)
}

// GetButtonType 获取按钮类型
// 对应SAP GUI API: GetButtonType方法
// 参数: buttonId - 按钮ID
// 返回类型: int
// 功能说明: 获取指定按钮的类型代码
// 错误处理: 如果COM对象为nil或调用失败，返回0
func (t *GuiToolbarControl) GetButtonType(buttonId string) int {
	result, err := utils.CallMethodValue(t.comObj, "GetButtonType", buttonId)
	if err != nil {
		return 0
	}
	val, _ := utils.ToInt32(result)
	return int(val)
}

// GetMenuItemIdFromPosition 获取菜单项ID
// 对应SAP GUI API: GetMenuItemIdFromPosition方法
// 参数: position - 菜单项位置
// 返回类型: string
// 功能说明: 获取指定位置的菜单项ID
// 错误处理: 如果COM对象为nil或调用失败，返回空字符串
func (t *GuiToolbarControl) GetMenuItemIdFromPosition(position int) string {
	result, err := utils.CallMethodValue(t.comObj, "GetMenuItemIdFromPosition", position)
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(result)
}

// PressButton 点击按钮
// 对应SAP GUI API: PressButton方法
// 参数: buttonId - 按钮ID
// 返回类型: error
// 功能说明: 模拟点击指定ID的按钮
// 错误处理: 如果COM对象为nil或调用失败，返回详细错误信息
func (t *GuiToolbarControl) PressButton(buttonId string) error {
	err := utils.CallVoidMethod(t.comObj, "PressButton", buttonId)
	if err != nil {
		return fmt.Errorf("点击按钮失败: %w", err)
	}
	return nil
}

// PressContextButton 点击上下文按钮
// 对应SAP GUI API: PressContextButton方法
// 参数: buttonId - 按钮ID
// 返回类型: error
// 功能说明: 模拟点击指定ID的上下文按钮
// 错误处理: 如果COM对象为nil或调用失败，返回详细错误信息
func (t *GuiToolbarControl) PressContextButton(buttonId string) error {
	err := utils.CallVoidMethod(t.comObj, "PressContextButton", buttonId)
	if err != nil {
		return fmt.Errorf("点击上下文按钮失败: %w", err)
	}
	return nil
}

// SelectMenuItem 选择菜单项
// 对应SAP GUI API: SelectMenuItem方法
// 参数: menuItemId - 菜单项ID
// 返回类型: error
// 功能说明: 选择指定ID的菜单项
// 错误处理: 如果COM对象为nil或调用失败，返回详细错误信息
func (t *GuiToolbarControl) SelectMenuItem(menuItemId string) error {
	err := utils.CallVoidMethod(t.comObj, "SelectMenuItem", menuItemId)
	if err != nil {
		return fmt.Errorf("选择菜单项失败: %w", err)
	}
	return nil
}

// SelectMenuItemByText 通过文本选择菜单项
// 对应SAP GUI API: SelectMenuItemByText方法
// 参数: text - 菜单项文本
// 返回类型: error
// 功能说明: 选择显示指定文本的菜单项
// 错误处理: 如果COM对象为nil或调用失败，返回详细错误信息
func (t *GuiToolbarControl) SelectMenuItemByText(text string) error {
	err := utils.CallVoidMethod(t.comObj, "SelectMenuItemByText", text)
	if err != nil {
		return fmt.Errorf("通过文本选择菜单项失败: %w", err)
	}
	return nil
}

// ButtonCount 获取按钮数量
// 对应SAP GUI API: ButtonCount属性
// 返回类型: int
// 功能说明: 返回工具栏中按钮的总数
// 错误处理: 如果COM对象为nil或属性获取失败，返回0
func (t *GuiToolbarControl) ButtonCount() int {
	result, err := utils.GetPropertyValue(t.comObj, "ButtonCount")
	if err != nil {
		return 0
	}
	val, _ := utils.ToInt32(result)
	return int(val)
}

// FocusedButton 获取当前焦点按钮ID
// 对应SAP GUI API: FocusedButton属性
// 返回类型: string
// 功能说明: 返回当前拥有焦点的按钮的ID
// 错误处理: 如果COM对象为nil或属性获取失败，返回空字符串
func (t *GuiToolbarControl) FocusedButton() string {
	result, err := utils.GetPropertyValue(t.comObj, "FocusedButton")
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(result)
}
