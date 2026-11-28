package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiLabel 表示 SAP GUI 中的标签控件
// GuiLabel extends the GuiVComponent Object [page 281]
// 类型前缀: lbl，名称为数据字典字段名
// 参考 SAP GUI Scripting API 8.00 PL08 第 140 页
type GuiLabel struct {
	GuiVComponent
}

// ============================================================
// 方法 (Methods)
// ============================================================

// GetListProperty 返回在服务器端编译的、用于增强 ABAP 列表可访问性的信息
// 此方法仅在启用了辅助功能模式且 ABAP 列表已正确启用辅助功能时才能提供有用数据
// API: GetListProperty(Property As String) As String
func (l *GuiLabel) GetListProperty(property string) (string, error) {
	res, err := utils.CallMethodValue(l.comObj, "GetListProperty", property)
	if err != nil {
		return "", fmt.Errorf("get list property failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetListPropertyNonRec 仅返回当前元素设置的属性，不继承父元素的列表属性
// API: GetListPropertyNonRec(Property As String) As String
func (l *GuiLabel) GetListPropertyNonRec(property string) (string, error) {
	res, err := utils.CallMethodValue(l.comObj, "GetListPropertyNonRec", property)
	if err != nil {
		return "", fmt.Errorf("get list property non rec failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// SetFocus 将焦点设置到标签。继承自 GuiVComponent。
// API: SetFocus()
func (l *GuiLabel) SetFocus() error {
	err := utils.CallVoidMethod(l.comObj, "SetFocus")
	if err != nil {
		return fmt.Errorf("set focus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件（用于调试）。继承自 GuiVComponent。
// API: Visualize(On As Boolean, [InnerObject]) As Byte
func (l *GuiLabel) Visualize(on bool, innerObject ...string) error {
	args := []interface{}{on}
	if len(innerObject) > 0 {
		args = append(args, innerObject[0])
	}
	err := utils.CallVoidMethod(l.comObj, "Visualize", args...)
	if err != nil {
		return fmt.Errorf("visualize failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiLabel 特有 (Properties)
// ============================================================

// Text 获取标签的文本内容
// API: Text (Read-write) As String
func (l *GuiLabel) Text() (string, error) {
	return utils.GetStringProperty(l.comObj, "Text")
}

// SetText 设置标签的文本内容
// API: Text (Read-write) As String
func (l *GuiLabel) SetText(text string) error {
	err := utils.PutVoidProperty(l.comObj, "Text", text)
	if err != nil {
		return fmt.Errorf("set text failed: %v", err)
	}
	return nil
}

// CaretPosition 获取光标位置
// 即使 SAP GUI 不会将光标可视化，也可以设置标签内的光标位置
// 但该位置会传输到服务器，因此 ABAP 应用程序逻辑可能依赖此位置
// API: CaretPosition (Read-write) As Long
func (l *GuiLabel) CaretPosition() (int, error) {
	res, err := utils.GetPropertyValue(l.comObj, "CaretPosition")
	if err != nil {
		return 0, fmt.Errorf("get caret position failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("caret position type invalid: %T", res)
	}

	return int(val), nil
}

// SetCaretPosition 设置光标位置
// API: CaretPosition (Read-write) As Long
func (l *GuiLabel) SetCaretPosition(position int) error {
	err := utils.PutVoidProperty(l.comObj, "CaretPosition", position)
	if err != nil {
		return fmt.Errorf("set caret position failed: %v", err)
	}
	return nil
}

// CharHeight 获取标签的字符高度
// API: CharHeight (Read-only) As Long
func (l *GuiLabel) CharHeight() (int32, error) {
	return utils.GetInt32Property(l.comObj, "CharHeight")
}

// CharLeft 获取标签的字符左边位置
// API: CharLeft (Read-only) As Long
func (l *GuiLabel) CharLeft() (int32, error) {
	return utils.GetInt32Property(l.comObj, "CharLeft")
}

// CharTop 获取标签的字符顶部位置
// API: CharTop (Read-only) As Long
func (l *GuiLabel) CharTop() (int32, error) {
	return utils.GetInt32Property(l.comObj, "CharTop")
}

// CharWidth 获取标签的字符宽度
// API: CharWidth (Read-only) As Long
func (l *GuiLabel) CharWidth() (int32, error) {
	return utils.GetInt32Property(l.comObj, "CharWidth")
}

// ColorIndex 获取此元素的列表颜色索引
// API: ColorIndex (Read-only) As Long
func (l *GuiLabel) ColorIndex() (int32, error) {
	return utils.GetInt32Property(l.comObj, "ColorIndex")
}

// ColorIntensified 检查是否在 Screen Painter 中为此 dynpro 元素设置了 Intensified 标志
// API: ColorIntensified (Read-only) As Byte
func (l *GuiLabel) ColorIntensified() (bool, error) {
	return utils.GetBoolProperty(l.comObj, "ColorIntensified")
}

// ColorInverse 检查是否为此元素设置了反色样式
// API: ColorInverse (Read-only) As Byte
func (l *GuiLabel) ColorInverse() (bool, error) {
	return utils.GetBoolProperty(l.comObj, "ColorInverse")
}

// DisplayedText 获取屏幕上显示的文本，包括前导和尾随空格
// 这些空格在 Text 属性中被去除
// API: DisplayedText (Read-only) As String
func (l *GuiLabel) DisplayedText() (string, error) {
	return utils.GetStringProperty(l.comObj, "DisplayedText")
}

// Highlighted 检查是否在 Screen Painter 中为 dynpro 元素设置了 Highlighted 标志
// API: Highlighted (Read-only) As Byte
func (l *GuiLabel) Highlighted() (bool, error) {
	return utils.GetBoolProperty(l.comObj, "Highlighted")
}

// IsHotspot 检查是否为热点
// Dynpro 元素（如标签）可配置为在点击时触发往返，此时鼠标光标变为手形
// API: IsHotspot (Read-only) As Byte
func (l *GuiLabel) IsHotspot() (bool, error) {
	return utils.GetBoolProperty(l.comObj, "IsHotspot")
}

// IsLeftLabel 检查此标签是否已分配为另一个控件的左标签
// API: IsLeftLabel (Read-only) As Byte
func (l *GuiLabel) IsLeftLabel() (bool, error) {
	return utils.GetBoolProperty(l.comObj, "IsLeftLabel")
}

// IsListElement 检查元素是否在 ABAP 列表上，而非 dynpro 屏幕
// API: IsListElement (Read-only) As Byte
func (l *GuiLabel) IsListElement() (bool, error) {
	return utils.GetBoolProperty(l.comObj, "IsListElement")
}

// IsRightLabel 检查此标签是否已分配为另一个控件的右标签
// API: IsRightLabel (Read-only) As Byte
func (l *GuiLabel) IsRightLabel() (bool, error) {
	return utils.GetBoolProperty(l.comObj, "IsRightLabel")
}

// MaxLength 获取标签的最大文本长度（以代码单元计）
// 在非 Unicode 客户端上，这等同于字节数
// API: MaxLength (Read-only) As Long
func (l *GuiLabel) MaxLength() (int, error) {
	res, err := utils.GetPropertyValue(l.comObj, "MaxLength")
	if err != nil {
		return 0, fmt.Errorf("get max length failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("max length type invalid: %T", res)
	}

	return int(val), nil
}

// Numerical 检查标签是否只能包含数字
// API: Numerical (Read-only) As Byte
func (l *GuiLabel) Numerical() (bool, error) {
	return utils.GetBoolProperty(l.comObj, "Numerical")
}

// RowText 获取包含当前组件的整行文本
// 此属性仅在 ABAP 列表屏幕中可用
// 此方法仅在启用了辅助功能模式且 ABAP 列表已正确启用辅助功能时才能提供有用数据
// API: RowText (Read-only) As String
func (l *GuiLabel) RowText() (string, error) {
	return utils.GetStringProperty(l.comObj, "RowText")
}

// ============================================================
// 便捷方法 (Convenience Methods)
// ============================================================

// IsReadOnly 检查标签是否为只读
// 这是 Changeable 属性的反向检查
func (l *GuiLabel) IsReadOnly() (bool, error) {
	changeable, err := l.Changeable()
	if err != nil {
		return false, err
	}
	return !changeable, nil
}
