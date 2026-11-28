package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiMainWindow 表示 SAP GUI 会话的主窗口
// GuiMainWindow extends GuiFrameWindow
// 类型前缀: wnd
type GuiMainWindow struct {
	GuiFrameWindow
}

// NewGuiMainWindowFromComponent 将 GuiComponent 转换为 GuiMainWindow
func NewGuiMainWindowFromComponent(comp *GuiComponent) *GuiMainWindow {
	return &GuiMainWindow{
		GuiFrameWindow: GuiFrameWindow{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *comp,
				},
			},
		},
	}
}

// --- 主窗口特定方法 ---

// GetTitle 获取窗口标题
func (w *GuiMainWindow) Title() (string, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Text")
	if err != nil {
		return "", fmt.Errorf("获取窗口标题失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// Maximize 最大化窗口
func (w *GuiMainWindow) Maximize() error {

	err := utils.CallVoidMethod(w.comObj, "Maximize")
	if err != nil {
		return fmt.Errorf("最大化窗口失败: %v", err)
	}
	return nil
}

// Minimize 最小化窗口
func (w *GuiMainWindow) Minimize() error {

	err := utils.CallVoidMethod(w.comObj, "Minimize")
	if err != nil {
		return fmt.Errorf("最小化窗口失败: %v", err)
	}
	return nil
}

// Restore 恢复窗口大小（从最大化或最小化状态恢复）
func (w *GuiMainWindow) Restore() error {

	err := utils.CallVoidMethod(w.comObj, "Restore")
	if err != nil {
		return fmt.Errorf("恢复窗口失败: %v", err)
	}
	return nil
}

// Close 关闭窗口
func (w *GuiMainWindow) Close() error {

	err := utils.CallVoidMethod(w.comObj, "Close")
	if err != nil {
		return fmt.Errorf("关闭窗口失败: %v", err)
	}
	return nil
}

// IsMaximized 检查窗口是否最大化
func (w *GuiMainWindow) IsMaximized() (bool, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Maximized")
	if err != nil {
		return false, fmt.Errorf("获取窗口最大化状态失败: %v", err)
	}

	val, ok := utils.VariantAs[bool](res)
	if !ok {
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("最大化状态类型无效: %T", res)
	}

	return val, nil
}

// IsMinimized 检查窗口是否最小化
func (w *GuiMainWindow) IsMinimized() (bool, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Minimized")
	if err != nil {
		return false, fmt.Errorf("获取窗口最小化状态失败: %v", err)
	}

	val, ok := utils.VariantAs[bool](res)
	if !ok {
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("最小化状态类型无效: %T", res)
	}

	return val, nil
}

// IsVisible 检查窗口是否可见
func (w *GuiMainWindow) IsVisible() (bool, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Visible")
	if err != nil {
		return false, fmt.Errorf("获取窗口可见性失败: %v", err)
	}

	val, ok := utils.VariantAs[bool](res)
	if !ok {
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("可见性类型无效: %T", res)
	}

	return val, nil
}

// SetVisible 设置窗口可见性
func (w *GuiMainWindow) SetVisible(visible bool) error {

	err := utils.PutVoidProperty(w.comObj, "Visible", visible)
	if err != nil {
		return fmt.Errorf("设置窗口可见性失败: %v", err)
	}
	return nil
}

// IsEnabled 检查窗口是否启用
func (w *GuiMainWindow) IsEnabled() (bool, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Enabled")
	if err != nil {
		return false, fmt.Errorf("获取窗口启用状态失败: %v", err)
	}

	val, ok := utils.VariantAs[bool](res)
	if !ok {
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("启用状态类型无效: %T", res)
	}

	return val, nil
}

// SetEnabled 设置窗口启用状态
func (w *GuiMainWindow) SetEnabled(enabled bool) error {

	err := utils.PutVoidProperty(w.comObj, "Enabled", enabled)
	if err != nil {
		return fmt.Errorf("设置窗口启用状态失败: %v", err)
	}
	return nil
}

// GetWidth 获取窗口宽度
func (w *GuiMainWindow) Width() (int, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Width")
	if err != nil {
		return 0, fmt.Errorf("获取窗口宽度失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("宽度类型无效: %T", res)
	}

	return int(val), nil
}

// SetWidth 设置窗口宽度
func (w *GuiMainWindow) SetWidth(width int) error {

	err := utils.PutVoidProperty(w.comObj, "Width", width)
	if err != nil {
		return fmt.Errorf("设置窗口宽度失败: %v", err)
	}
	return nil
}

// GetHeight 获取窗口高度
func (w *GuiMainWindow) Height() (int, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Height")
	if err != nil {
		return 0, fmt.Errorf("获取窗口高度失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("高度类型无效: %T", res)
	}

	return int(val), nil
}

// SetHeight 设置窗口高度
func (w *GuiMainWindow) SetHeight(height int) error {

	err := utils.PutVoidProperty(w.comObj, "Height", height)
	if err != nil {
		return fmt.Errorf("设置窗口高度失败: %v", err)
	}
	return nil
}

// GetLeft 获取窗口左边距
func (w *GuiMainWindow) Left() (int, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Left")
	if err != nil {
		return 0, fmt.Errorf("获取窗口左边距失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("左边距类型无效: %T", res)
	}

	return int(val), nil
}

// SetLeft 设置窗口左边距
func (w *GuiMainWindow) SetLeft(left int) error {

	err := utils.PutVoidProperty(w.comObj, "Left", left)
	if err != nil {
		return fmt.Errorf("设置窗口左边距失败: %v", err)
	}
	return nil
}

// GetTop 获取窗口顶边距
func (w *GuiMainWindow) Top() (int, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Top")
	if err != nil {
		return 0, fmt.Errorf("获取窗口顶边距失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("顶边距类型无效: %T", res)
	}

	return int(val), nil
}

// SetTop 设置窗口顶边距
func (w *GuiMainWindow) SetTop(top int) error {

	err := utils.PutVoidProperty(w.comObj, "Top", top)
	if err != nil {
		return fmt.Errorf("设置窗口顶边距失败: %v", err)
	}
	return nil
}

// Resize 调整窗口大小
func (w *GuiMainWindow) Resize(width, height int) error {
	if err := w.SetWidth(width); err != nil {
		return err
	}
	return w.SetHeight(height)
}

// Move 移动窗口位置
func (w *GuiMainWindow) Move(left, top int) error {
	if err := w.SetLeft(left); err != nil {
		return err
	}
	return w.SetTop(top)
}

// ResizeWorkingPane 调整工作区大小
// width: 工作区宽度（字符单位）
// height: 工作区高度（字符单位）
// heightAsPercentage: 高度是否为百分比（true=百分比，false=字符单位）
func (w *GuiMainWindow) ResizeWorkingPane(width, height int, heightAsPercentage bool) error {
	err := utils.CallVoidMethod(w.comObj, "ResizeWorkingPane", width, height, heightAsPercentage)
	return err
}

// --- 从 GuiContainer 继承的方法 ---
// 可以使用 FindById(), FindByName(), Children() 等方法
