package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiButton 表示 SAP GUI 中的按钮控件。
// GuiButton extends GuiVComponent Object [page 281]。类型前缀: btn，名称为数据字典字段名。
// 对于 tabstrip 按钮，名称为 Screen Painter 中设置的按钮 ID。
// 参考 SAP GUI Scripting API 8.00 PL08 第 54 页。
type GuiButton struct {
	GuiVComponent
}

// NewGuiButtonFromComponent 将 GuiComponent 转换为 GuiButton
func NewGuiButtonFromComponent(comp *GuiComponent) *GuiButton {
	return &GuiButton{
		GuiVComponent: GuiVComponent{
			GuiComponent: *comp,
		},
	}
}

// ============================================================
// 方法 (Methods)
// ============================================================

// Press 模拟按下按钮。
// 按下按钮将始终导致服务器通信，使窗口级别以下的所有元素引用失效。
// API: Press。
func (b *GuiButton) Press() error {
	if err := utils.CallVoidMethod(b.comObj, "Press"); err != nil {
		return fmt.Errorf("press button failed: %v", err)
	}
	return nil
}

// Click 模拟点击按钮（Press 的别名）。
func (b *GuiButton) Click() error {
	return b.Press()
}

// SetFocus 将焦点设置到按钮。继承自 GuiVComponent。
// API: SetFocus()。
func (b *GuiButton) SetFocus() error {
	if err := utils.CallVoidMethod(b.comObj, "SetFocus"); err != nil {
		return fmt.Errorf("set focus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件（用于调试）。继承自 GuiVComponent。
// API: Visualize(On As Boolean, [InnerObject]) As Byte。
func (b *GuiButton) Visualize(on bool, innerObject ...string) error {
	args := []interface{}{on}
	if len(innerObject) > 0 {
		args = append(args, innerObject[0])
	}
	if err := utils.CallVoidMethod(b.comObj, "Visualize", args...); err != nil {
		return fmt.Errorf("visualize failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiButton 特有 (Properties - GuiButton Specific)
// ============================================================

// Emphasized 检查按钮是否被强调显示。
// 在 Fiori 视觉主题中：页脚最左侧的按钮和配置为 "Fiori Usage D Display->Change" 的按钮。
// 注意：如果 SAP GUI 未运行 Fiori 视觉主题（如 Belize），此属性始终为 False。
// 此属性自 SAP GUI for Windows 7.60 起可用。
// API: Emphasized (Read-only) As Byte。
func (b *GuiButton) Emphasized() (bool, error) {
	res, err := utils.GetPropertyValue(b.comObj, "Emphasized")
	if err != nil {
		return false, fmt.Errorf("get emphasized failed: %v", err)
	}
	return utils.ToBool(res)
}

// LeftLabel 获取按钮左侧标签。
// 标签在 Screen Painter 中使用 'assign left' 标志分配。
// API: LeftLabel (Read-only) As GuiVComponent。
func (b *GuiButton) LeftLabel() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(b.comObj, "LeftLabel")
	if err != nil {
		return nil, nil // 某些按钮可能没有左侧标签
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// RightLabel 获取按钮右侧标签。
// 标签在 Screen Painter 中使用 'assign right' 标志分配。
// API: RightLabel (Read-only) As GuiVComponent。
func (b *GuiButton) RightLabel() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(b.comObj, "RightLabel")
	if err != nil {
		return nil, nil // 某些按钮可能没有右侧标签
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// ============================================================
// 属性 - 继承自 GuiVComponent (Properties - Inherited from GuiVComponent)
// ============================================================

// Text 获取按钮文本。继承自 GuiVComponent。
// API: Text (Read-write) As String。
func (b *GuiButton) Text() (string, error) {
	return utils.GetStringProperty(b.comObj, "Text")
}

// SetText 设置按钮文本。继承自 GuiVComponent。
// API: Text (Read-write) As String。
func (b *GuiButton) SetText(text string) error {
	if err := utils.PutVoidProperty(b.comObj, "Text", text); err != nil {
		return fmt.Errorf("set text failed: %v", err)
	}
	return nil
}

// Tooltip 获取按钮工具提示。继承自 GuiVComponent。
// API: Tooltip (Read-only) As String。
func (b *GuiButton) Tooltip() (string, error) {
	return utils.GetStringProperty(b.comObj, "Tooltip")
}

// DefaultTooltip 获取按钮默认工具提示。继承自 GuiVComponent。
// 从数据字典中为给定屏幕元素类型定义的短文本生成的工具提示文本。
// API: DefaultTooltip (Read-only) As String。
func (b *GuiButton) DefaultTooltip() (string, error) {
	return utils.GetStringProperty(b.comObj, "DefaultTooltip")
}

// Height 获取按钮高度（像素）。继承自 GuiVComponent。
// API: Height (Read-only) As Long。
func (b *GuiButton) Height() (int32, error) {
	return utils.GetInt32Property(b.comObj, "Height")
}

// Width 获取按钮宽度（像素）。继承自 GuiVComponent。
// API: Width (Read-only) As Long。
func (b *GuiButton) Width() (int32, error) {
	return utils.GetInt32Property(b.comObj, "Width")
}

// Left 获取按钮左边位置（像素）。继承自 GuiVComponent。
// API: Left (Read-only) As Long。
func (b *GuiButton) Left() (int32, error) {
	return utils.GetInt32Property(b.comObj, "Left")
}

// Top 获取按钮顶边位置（像素）。继承自 GuiVComponent。
// API: Top (Read-only) As Long。
func (b *GuiButton) Top() (int32, error) {
	return utils.GetInt32Property(b.comObj, "Top")
}

// ScreenLeft 获取按钮屏幕左边位置。继承自 GuiVComponent。
// API: ScreenLeft (Read-only) As Long。
func (b *GuiButton) ScreenLeft() (int32, error) {
	return utils.GetInt32Property(b.comObj, "ScreenLeft")
}

// ScreenTop 获取按钮屏幕顶边位置。继承自 GuiVComponent。
// API: ScreenTop (Read-only) As Long。
func (b *GuiButton) ScreenTop() (int32, error) {
	return utils.GetInt32Property(b.comObj, "ScreenTop")
}

// IconName 获取按钮图标名称。继承自 GuiVComponent。
// 如果对象被分配了图标，则此属性是图标名称，否则为空字符串。
// API: IconName (Read-only) As String。
func (b *GuiButton) IconName() (string, error) {
	return utils.GetStringProperty(b.comObj, "IconName")
}

// IsSymbolFont 检查按钮是否使用符号字体。继承自 GuiVComponent。
// API: IsSymbolFont (Read-only) As Byte。
func (b *GuiButton) IsSymbolFont() (bool, error) {
	res, err := utils.GetPropertyValue(b.comObj, "IsSymbolFont")
	if err != nil {
		return false, fmt.Errorf("get is symbol font failed: %v", err)
	}
	return utils.ToBool(res)
}

// Modified 检查按钮是否被修改。继承自 GuiVComponent。
// 如果用户更改了对象状态且尚未发送到 SAP 系统，则对象被修改。
// API: Modified (Read-only) As Byte。
func (b *GuiButton) Modified() (bool, error) {
	res, err := utils.GetPropertyValue(b.comObj, "Modified")
	if err != nil {
		return false, fmt.Errorf("get modified failed: %v", err)
	}
	return utils.ToBool(res)
}

// Changeable 检查按钮是否可更改。继承自 GuiVComponent。
// 如果对象既未禁用也未只读，则可更改。
// API: Changeable (Read-only) As Byte。
func (b *GuiButton) Changeable() (bool, error) {
	res, err := utils.GetPropertyValue(b.comObj, "Changeable")
	if err != nil {
		return false, fmt.Errorf("get changeable failed: %v", err)
	}
	return utils.ToBool(res)
}

// ParentFrame 获取父框架对象。继承自 GuiVComponent。
// 如果控件由 Frame 对象托管，则此属性的值是该框架,否则为 NULL。
// API: ParentFrame (Read-only) As GuiComponent。
func (b *GuiButton) ParentFrame() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(b.comObj, "ParentFrame")
	if err != nil {
		return nil, fmt.Errorf("get parent frame failed: %v", err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// ============================================================
// 属性 - 可访问性 (Properties - Accessibility)
// ============================================================

// AccLabelCollection 获取分配给此控件的可访问性标签集合。继承自 GuiVComponent。
// 集合包含在 ABAP Screen Painter 中分配给此控件的 GuiLabel 类型对象。
// API: AccLabelCollection (Read-only) As GuiComponentCollection。
func (b *GuiButton) AccLabelCollection() (string, error) {
	res, err := utils.GetPropertyValue(b.comObj, "AccLabelCollection")
	if err != nil {
		return "", fmt.Errorf("get acc label collection failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// AccText 获取可访问性支持文本。继承自 GuiVComponent。
// API: AccText (Read-only) As String。
func (b *GuiButton) AccText() (string, error) {
	return utils.GetStringProperty(b.comObj, "AccText")
}

// AccTextOnRequest 获取按需可访问性文本。继承自 GuiVComponent。
// API: AccTextOnRequest (Read-only) As String。
func (b *GuiButton) AccTextOnRequest() (string, error) {
	return utils.GetStringProperty(b.comObj, "AccTextOnRequest")
}

// AccTooltip 获取可访问性提示文本。继承自 GuiVComponent。
// API: AccTooltip (Read-only) As String。
func (b *GuiButton) AccTooltip() (string, error) {
	return utils.GetStringProperty(b.comObj, "AccTooltip")
}
