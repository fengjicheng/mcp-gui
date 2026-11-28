package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiModalWindow 表示 SAP GUI 中的模态对话框窗口
// GuiModalWindow extends GuiFrameWindow
// 类型前缀: wnd
type GuiModalWindow struct {
	GuiFrameWindow
}

// NewGuiModalWindowFromComponent 将 GuiComponent 转换为 GuiModalWindow
func NewGuiModalWindowFromComponent(comp *GuiComponent) *GuiModalWindow {
	return &GuiModalWindow{
		GuiFrameWindow: GuiFrameWindow{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *comp,
				},
			},
		},
	}
}

// --- 模态窗口特定方法 ---

// GetTitle 获取对话框标题
func (w *GuiModalWindow) Title() (string, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Text")
	if err != nil {
		return "", fmt.Errorf("获取对话框标题失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// Close 关闭对话框
func (w *GuiModalWindow) Close() error {

	err := utils.CallVoidMethod(w.comObj, "Close")
	if err != nil {
		return fmt.Errorf("关闭对话框失败: %v", err)
	}
	return nil
}

// Accept 接受对话框（相当于点击确定按钮）
func (w *GuiModalWindow) Accept() error {

	err := utils.CallVoidMethod(w.comObj, "Accept")
	if err != nil {
		return fmt.Errorf("接受对话框失败: %v", err)
	}
	return nil
}

// Reject 拒绝对话框（相当于点击取消按钮）
func (w *GuiModalWindow) Reject() error {

	err := utils.CallVoidMethod(w.comObj, "Reject")
	if err != nil {
		return fmt.Errorf("拒绝对话框失败: %v", err)
	}
	return nil
}

// IsModal 检查是否为模态窗口（总是返回 true）
func (w *GuiModalWindow) IsModal() bool {
	return true
}

// IsVisible 检查对话框是否可见
func (w *GuiModalWindow) IsVisible() (bool, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Visible")
	if err != nil {
		return false, fmt.Errorf("获取对话框可见性失败: %v", err)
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

// SetVisible 设置对话框可见性
func (w *GuiModalWindow) SetVisible(visible bool) error {

	err := utils.PutVoidProperty(w.comObj, "Visible", visible)
	if err != nil {
		return fmt.Errorf("设置对话框可见性失败: %v", err)
	}
	return nil
}

// IsEnabled 检查对话框是否启用
func (w *GuiModalWindow) IsEnabled() (bool, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Enabled")
	if err != nil {
		return false, fmt.Errorf("获取对话框启用状态失败: %v", err)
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

// SetEnabled 设置对话框启用状态
func (w *GuiModalWindow) SetEnabled(enabled bool) error {

	err := utils.PutVoidProperty(w.comObj, "Enabled", enabled)
	if err != nil {
		return fmt.Errorf("设置对话框启用状态失败: %v", err)
	}
	return nil
}

// GetWidth 获取对话框宽度
func (w *GuiModalWindow) Width() (int, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Width")
	if err != nil {
		return 0, fmt.Errorf("获取对话框宽度失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("宽度类型无效: %T", res)
	}

	return int(val), nil
}

// SetWidth 设置对话框宽度
func (w *GuiModalWindow) SetWidth(width int) error {

	err := utils.PutVoidProperty(w.comObj, "Width", width)
	if err != nil {
		return fmt.Errorf("设置对话框宽度失败: %v", err)
	}
	return nil
}

// GetHeight 获取对话框高度
func (w *GuiModalWindow) Height() (int, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Height")
	if err != nil {
		return 0, fmt.Errorf("获取对话框高度失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("高度类型无效: %T", res)
	}

	return int(val), nil
}

// SetHeight 设置对话框高度
func (w *GuiModalWindow) SetHeight(height int) error {

	err := utils.PutVoidProperty(w.comObj, "Height", height)
	if err != nil {
		return fmt.Errorf("设置对话框高度失败: %v", err)
	}
	return nil
}

// GetLeft 获取对话框左边距
func (w *GuiModalWindow) Left() (int, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Left")
	if err != nil {
		return 0, fmt.Errorf("获取对话框左边距失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("左边距类型无效: %T", res)
	}

	return int(val), nil
}

// SetLeft 设置对话框左边距
func (w *GuiModalWindow) SetLeft(left int) error {

	err := utils.PutVoidProperty(w.comObj, "Left", left)
	if err != nil {
		return fmt.Errorf("设置对话框左边距失败: %v", err)
	}
	return nil
}

// GetTop 获取对话框顶边距
func (w *GuiModalWindow) Top() (int, error) {

	res, err := utils.GetPropertyValue(w.comObj, "Top")
	if err != nil {
		return 0, fmt.Errorf("获取对话框顶边距失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("顶边距类型无效: %T", res)
	}

	return int(val), nil
}

// SetTop 设置对话框顶边距
func (w *GuiModalWindow) SetTop(top int) error {

	err := utils.PutVoidProperty(w.comObj, "Top", top)
	if err != nil {
		return fmt.Errorf("设置对话框顶边距失败: %v", err)
	}
	return nil
}

// Resize 调整对话框大小
func (w *GuiModalWindow) Resize(width, height int) error {
	if err := w.SetWidth(width); err != nil {
		return err
	}
	return w.SetHeight(height)
}

// Move 移动对话框位置
func (w *GuiModalWindow) Move(left, top int) error {
	if err := w.SetLeft(left); err != nil {
		return err
	}
	return w.SetTop(top)
}

// IsPopupDialog reports whether the modal window is a popup dialog.
func (w *GuiModalWindow) IsPopupDialog() (bool, error) {
	return utils.GetBoolProperty(w.comObj, "IsPopupDialog")
}

// PopupDialogText returns the concatenated input text of a popup dialog.
func (w *GuiModalWindow) PopupDialogText() (string, error) {
	return utils.GetStringProperty(w.comObj, "PopupDialogText")
}

// HasTitleBar 检查对话框是否有标题栏
func (w *GuiModalWindow) HasTitleBar() (bool, error) {

	res, err := utils.GetPropertyValue(w.comObj, "HasTitleBar")
	if err != nil {
		// 某些旧版本可能不支持此属性
		return true, nil // 默认返回 true
	}

	val, ok := utils.VariantAs[bool](res)
	if !ok {
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return true, nil // 默认返回 true
	}

	return val, nil
}

// HasCloseButton 检查对话框是否有关闭按钮
func (w *GuiModalWindow) HasCloseButton() (bool, error) {

	res, err := utils.GetPropertyValue(w.comObj, "HasCloseButton")
	if err != nil {
		// 某些旧版本可能不支持此属性
		return true, nil // 默认返回 true
	}

	val, ok := utils.VariantAs[bool](res)
	if !ok {
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return true, nil // 默认返回 true
	}

	return val, nil
}

// --- 从 GuiContainer 继承的方法 ---
// 可以使用 FindById(), FindByName(), Children() 等方法
