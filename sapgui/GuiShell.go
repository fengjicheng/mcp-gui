package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiShell 是所有 SAP GUI 控件的抽象基类
// 参考 SAP GUI Scripting API 8.00 PL08 文档第 207 页
// GuiShell extends GuiVContainer
type GuiShell struct {
	GuiVContainer
}

// SelectContextMenuItem 通过功能代码选择上下文菜单项
// 参考 SAP GUI Scripting API - Shell Object Methods
func (s *GuiShell) SelectContextMenuItem(funcCode string) error {
	err := utils.CallVoidMethod(s.comObj, "SelectContextMenuItem", funcCode)
	if err != nil {
		return fmt.Errorf("选择上下文菜单项失败: %v", err)
	}
	return nil
}

// SelectContextMenuItemByPosition 通过位置选择上下文菜单项
func (s *GuiShell) SelectContextMenuItemByPosition(position int32) error {
	err := utils.CallVoidMethod(s.comObj, "SelectContextMenuItemByPosition", position)
	if err != nil {
		return fmt.Errorf("通过位置选择上下文菜单项失败: %v", err)
	}
	return nil
}

// SelectContextMenuItemByText 通过文本选择上下文菜单项
func (s *GuiShell) SelectContextMenuItemByText(text string) error {
	err := utils.CallVoidMethod(s.comObj, "SelectContextMenuItemByText", text)
	if err != nil {
		return fmt.Errorf("通过文本选择上下文菜单项失败: %v", err)
	}
	return nil
}

// AccDescription 获取可访问性描述
// 参考 SAP GUI Scripting API - Shell Object Properties
func (s *GuiShell) AccDescription() (string, error) {
	res, err := utils.GetPropertyValue(s.comObj, "AccDescription")
	if err != nil {
		return "", fmt.Errorf("获取可访问性描述失败: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// DragDropSupported 获取是否支持拖放操作
func (s *GuiShell) DragDropSupported() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "DragDropSupported")
	if err != nil {
		return false, fmt.Errorf("获取拖放支持状态失败: %v", err)
	}
	return utils.ToBool(res)
}

// Handle 获取窗口句柄
func (s *GuiShell) Handle() (int32, error) {
	res, err := utils.GetPropertyValue(s.comObj, "Handle")
	if err != nil {
		return 0, fmt.Errorf("获取窗口句柄失败: %v", err)
	}
	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("窗口句柄类型无效: %T", res)
	}
	return val, nil
}

// OcxEvents 获取 OCX 事件
func (s *GuiShell) OcxEvents() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "OcxEvents")
	if err != nil {
		return false, fmt.Errorf("获取 OCX 事件失败: %v", err)
	}
	return utils.ToBool(res)
}

// SubType 获取子类型
func (s *GuiShell) SubType() (string, error) {
	res, err := utils.GetPropertyValue(s.comObj, "SubType")
	if err != nil {
		return "", fmt.Errorf("获取子类型失败: %v", err)
	}
	return utils.VariantValueToString(res), nil
}
