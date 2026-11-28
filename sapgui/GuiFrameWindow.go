package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiFrameWindow 框架窗口基类
// 根据 API 文档，GuiFrameWindow extends GuiVContainer
// 类型前缀: wnd
// 描述: 主窗口和模态弹出窗口的抽象接口， GuiMainWindow 和 GuiModalWindow 的基类
type GuiFrameWindow struct {
	GuiVContainer
}

// NewGuiFrameWindowFromComponent 将 GuiComponent 转换为 GuiFrameWindow
func NewGuiFrameWindowFromComponent(comp *GuiComponent) *GuiFrameWindow {
	return &GuiFrameWindow{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *comp,
			},
		},
	}
}

// Close 关闭窗口
// 注意：尝试关闭会话的最后一个主窗口不会立即成功，会首先显示"确定要注销吗？"对话框
func (w *GuiFrameWindow) Close() error {
	err := utils.CallVoidMethod(w.comObj, "Close")
	return err
}

// CompBitmap 比较两个位图文件
// 返回值:
//   - 0: 文件没有差异
//   - 1: 文件大小不同
//   - 2: 文件内容不同
//   - 3: 发生错误
func (w *GuiFrameWindow) CompBitmap(filename1, filename2 string) (int32, error) {
	res, err := utils.CallMethodValue(w.comObj, "CompBitmap", filename1, filename2)
	if err != nil {
		return 3, fmt.Errorf("CompBitmap failed: %v", err)
	}
	return utils.ToInt32(res)
}

// HardCopy 将窗口截图保存为位图文件
// filename: 文件名（如果不包含路径，将保存到SAP GUI文档文件夹）
// imageType: 可选，图像类型 (0=BMP, 1=JPG, 2=PNG, 3=GIF, 4=TIFF)
// 返回: 文件的完整路径
func (w *GuiFrameWindow) HardCopy(filename string, imageType ...int32) (string, error) {

	args := []interface{}{filename}
	if len(imageType) > 0 {
		args = append(args, imageType[0])
	}

	res, err := utils.CallMethodValue(w.comObj, "HardCopy", args...)
	if err != nil {
		return "", fmt.Errorf("HardCopy failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// HardCopyToMemory 将窗口截图作为字节数组返回
// imageType: 可选，图像类型 (0=BMP, 1=JPG, 2=PNG, 3=GIF, 4=TIFF)
func (w *GuiFrameWindow) HardCopyToMemory(imageType ...int32) (interface{}, error) {

	var args []interface{}
	if len(imageType) > 0 {
		args = append(args, imageType[0])
	}

	res, err := utils.CallMethodValue(w.comObj, "HardCopyToMemory", args...)
	if err != nil {
		return nil, fmt.Errorf("HardCopyToMemory failed: %v", err)
	}
	return res, nil
}

// Iconify 将窗口最小化到任务栏
// 注意：无法最小化特定窗口，主窗口和所有现有模态窗口都将被最小化
func (w *GuiFrameWindow) Iconify() error {
	err := utils.CallVoidMethod(w.comObj, "Iconify")
	return err
}

// IsVKeyAllowed 检查虚拟键是否当前可用
// VKeys 在菜单绘制器中定义
func (w *GuiFrameWindow) IsVKeyAllowed(vKey int32) (bool, error) {
	res, err := utils.CallMethodValue(w.comObj, "IsVKeyAllowed", vKey)
	if err != nil {
		return false, fmt.Errorf("IsVKeyAllowed failed: %v", err)
	}
	return utils.ToBool(res)
}

// JumpBackward 执行 Ctrl+Shift+Tab 跳转到上一个块
func (w *GuiFrameWindow) JumpBackward() error {
	err := utils.CallVoidMethod(w.comObj, "JumpBackward")
	return err
}

// JumpForward 执行 Ctrl+Tab 跳转到下一个块
func (w *GuiFrameWindow) JumpForward() error {
	err := utils.CallVoidMethod(w.comObj, "JumpForward")
	return err
}

// Maximize 最大化窗口
// 注意：无法最大化模态窗口，始终是主窗口被最大化
func (w *GuiFrameWindow) Maximize() error {
	err := utils.CallVoidMethod(w.comObj, "Maximize")
	return err
}

// Restore 从最小化状态恢复窗口
// 注意：无法恢复特定窗口，主窗口和所有现有模态窗口都将被恢复
func (w *GuiFrameWindow) Restore() error {
	err := utils.CallVoidMethod(w.comObj, "Restore")
	return err
}

// SendVKey 在窗口上执行虚拟键
// VKeys 在菜单绘制器中定义
func (w *GuiFrameWindow) SendVKey(vKey int32) error {
	err := utils.CallVoidMethod(w.comObj, "SendVKey", vKey)
	return err
}

// ShowMessageBox 显示消息框
// title: 标题
// text: 文本
// msgIcon: 图标类型 (MESSAGE_TYPE_* 常量)
// msgType: 按钮类型 (MESSAGE_OPTION_* 常量)
// 返回: 用户选择的结果 (MESSAGE_RESULT_* 值)
func (w *GuiFrameWindow) ShowMessageBox(title, text string, msgIcon, msgType int32) (int32, error) {
	res, err := utils.CallMethodValue(w.comObj, "ShowMessageBox", title, text, msgIcon, msgType)
	if err != nil {
		return 0, fmt.Errorf("ShowMessageBox failed: %v", err)
	}
	return utils.ToInt32(res)
}

// TabBackward 执行 Shift+Tab 跳转到上一个元素
func (w *GuiFrameWindow) TabBackward() error {
	err := utils.CallVoidMethod(w.comObj, "TabBackward")
	return err
}

// TabForward 执行 Tab 跳转到下一个元素
func (w *GuiFrameWindow) TabForward() error {
	err := utils.CallVoidMethod(w.comObj, "TabForward")
	return err
}

// --- 属性 ---

// Text 获取窗口标题。
// GuiFrameWindow 通过 GuiVComponent 继承 Text 属性。
func (w *GuiFrameWindow) Text() (string, error) {
	return utils.GetStringProperty(w.comObj, "Text")
}

// ElementVisualizationMode 获取/设置元素可视化模式
// 当启用时，可以通过移动光标在SAP GUI上执行命中测试
func (w *GuiFrameWindow) ElementVisualizationMode() (bool, error) {
	return utils.GetBoolProperty(w.comObj, "ElementVisualizationMode")
}

// SetElementVisualizationMode 设置元素可视化模式
func (w *GuiFrameWindow) SetElementVisualizationMode(enabled bool) error {
	err := utils.PutVoidProperty(w.comObj, "ElementVisualizationMode", enabled)
	return err
}

// GuiFocus 获取当前具有焦点的ActiveX控件
func (w *GuiFrameWindow) GuiFocus() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(w.comObj, "GuiFocus")
	if err != nil {
		return nil, fmt.Errorf("Get GuiFocus failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("GuiFocus type assertion failed: expected *ComLocator, got %T", res)
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(locator)}, nil
}

// Handle 获取窗口句柄
func (w *GuiFrameWindow) Handle() (int32, error) {
	return utils.GetInt32Property(w.comObj, "Handle")
}

// Iconic 检查窗口是否已最小化
func (w *GuiFrameWindow) Iconic() (bool, error) {
	return utils.GetBoolProperty(w.comObj, "Iconic")
}

// SystemFocus 获取系统当前聚焦的组件
// 注意：此值仅对dynpro元素有效，可能与前端看到的焦点不同
func (w *GuiFrameWindow) SystemFocus() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(w.comObj, "SystemFocus")
	if err != nil {
		return nil, fmt.Errorf("Get SystemFocus failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("SystemFocus type assertion failed: expected *ComLocator, got %T", res)
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(locator)}, nil
}

// WorkingPaneHeight 获取工作区高度（字符单位）
// 工作区是窗口上部工具栏和底部状态栏之间的区域
func (w *GuiFrameWindow) WorkingPaneHeight() (int32, error) {
	return utils.GetInt32Property(w.comObj, "WorkingPaneHeight")
}

// WorkingPaneWidth 获取工作区宽度（字符单位）
func (w *GuiFrameWindow) WorkingPaneWidth() (int32, error) {
	return utils.GetInt32Property(w.comObj, "WorkingPaneWidth")
}
