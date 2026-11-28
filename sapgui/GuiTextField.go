package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiTextField 表示 SAP GUI 中的文本字段控件
// GuiTextField extends GuiVComponent Object [page 281]
// 类型前缀: txt，名称为数据字典字段名
// 参考 SAP GUI Scripting API 8.00 PL08 第 250 页
type GuiTextField struct {
	GuiVComponent
}

// NewGuiTextFieldFromComponent 将 GuiComponent 转换为 GuiTextField
func NewGuiTextFieldFromComponent(comp *GuiComponent) *GuiTextField {
	return &GuiTextField{
		GuiVComponent: GuiVComponent{
			GuiComponent: *comp,
		},
	}
}

// ============================================================
// 方法 (Methods)
// ============================================================

// GetListProperty 返回在服务器端编译的、用于增强 ABAP 列表可访问性的信息
// API: GetListProperty(Property As String) As String
func (t *GuiTextField) GetListProperty(property string) (string, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetListProperty", property)
	if err != nil {
		return "", fmt.Errorf("get list property failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetListPropertyNonRec 仅返回当前元素设置的属性，不继承父元素的列表属性
// API: GetListPropertyNonRec(Property As String) As String
func (t *GuiTextField) GetListPropertyNonRec(property string) (string, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetListPropertyNonRec", property)
	if err != nil {
		return "", fmt.Errorf("get list property non rec failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// ============================================================
// 属性 - GuiTextField 特有 (Properties)
// ============================================================

// Text 获取文本字段的内容
// API: Text (Read-write) As String
func (t *GuiTextField) Text() (string, error) {
	res, err := utils.GetPropertyValue(t.comObj, "Text")
	if err != nil {
		return "", fmt.Errorf("get text failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// SetText 设置文本字段的内容
// API: Text (Read-write) As String
func (t *GuiTextField) SetText(text string) error {
	if err := utils.PutVoidProperty(t.comObj, "Text", text); err != nil {
		return fmt.Errorf("set text failed: %v", err)
	}
	return nil
}

// Clear 清空文本字段
func (t *GuiTextField) Clear() error {
	return t.SetText("")
}

// CaretPosition 获取光标位置
// 光标位置可用于确定光标所在的单词，用于上下文敏感帮助
// API: CaretPosition (Read-write) As Long
func (t *GuiTextField) CaretPosition() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "CaretPosition")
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
func (t *GuiTextField) SetCaretPosition(position int) error {
	if err := utils.PutVoidProperty(t.comObj, "CaretPosition", position); err != nil {
		return fmt.Errorf("set caret position failed: %v", err)
	}
	return nil
}

// DisplayedText 获取屏幕上显示的文本，包括前导和尾随空格
// 这些空格在 Text 属性中被去除
// API: DisplayedText (Read-only) As String
func (t *GuiTextField) DisplayedText() (string, error) {
	return utils.GetStringProperty(t.comObj, "DisplayedText")
}

// Highlighted 检查是否设置了高亮标志
// API: Highlighted (Read-only) As Byte
func (t *GuiTextField) Highlighted() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "Highlighted")
}

// MaxLength 获取文本字段的最大长度（以代码单元计）
// 在非 Unicode 客户端上，这等同于字节数
// API: MaxLength (Read-only) As Long
func (t *GuiTextField) MaxLength() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "MaxLength")
	if err != nil {
		return 0, fmt.Errorf("get max length failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("max length type invalid: %T", res)
	}

	return int(val), nil
}

// Numerical 检查是否只允许输入数字和特殊字符
// API: Numerical (Read-only) As Byte
func (t *GuiTextField) Numerical() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "Numerical")
}

// Required 检查是否为必填字段
// API: Required (Read-only) As Byte
func (t *GuiTextField) Required() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "Required")
}

// IsHotspot 检查是否为热点
// Dynpro 元素（如标签）可配置为在点击时触发往返，此时鼠标光标变为手形
// API: IsHotspot (Read-only) As Byte
func (t *GuiTextField) IsHotspot() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "IsHotspot")
}

// IsLeftLabel 检查是否设置了 'assign left' 标志
// API: IsLeftLabel (Read-only) As Byte
func (t *GuiTextField) IsLeftLabel() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "IsLeftLabel")
}

// IsRightLabel 检查是否设置了 'assign right' 标志
// API: IsRightLabel (Read-only) As Byte
func (t *GuiTextField) IsRightLabel() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "IsRightLabel")
}

// IsOField 检查是否为 OField（输出字段）
// OField 是特殊的 ABAP dynpro 元素，可在运行时以编程方式设置值
// 但不能用于输入数据，因此不是输入字段
// API: IsOField (Read-only) As Byte
func (t *GuiTextField) IsOField() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "IsOField")
}

// IsListElement 检查元素是否在 ABAP 列表上，而非 dynpro 屏幕
// API: IsListElement (Read-only) As Byte
func (t *GuiTextField) IsListElement() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "IsListElement")
}

// LeftLabel 获取在 ABAP Screen Painter 中定义的左侧标签
// API: LeftLabel (Read-only) As GuiVComponent
func (t *GuiTextField) LeftLabel() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(t.comObj, "LeftLabel")
	if err != nil {
		return nil, fmt.Errorf("get left label failed: %v", err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// RightLabel 获取在 ABAP Screen Painter 中定义的右侧标签
// API: RightLabel (Read-only) As GuiVComponent
func (t *GuiTextField) RightLabel() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(t.comObj, "RightLabel")
	if err != nil {
		return nil, fmt.Errorf("get right label failed: %v", err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// ============================================================
// 历史记录属性 (History Properties)
// ============================================================

// HistoryCurEntry 获取历史列表框中当前聚焦条目的文本
// API: HistoryCurEntry (Read-only) As String
func (t *GuiTextField) HistoryCurEntry() (string, error) {
	return utils.GetStringProperty(t.comObj, "HistoryCurEntry")
}

// HistoryCurIndex 获取历史下拉列表框中当前聚焦的索引
// API: HistoryCurIndex (Read-only) As Long
func (t *GuiTextField) HistoryCurIndex() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "HistoryCurIndex")
	if err != nil {
		return -1, fmt.Errorf("get history cur index failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return -1, fmt.Errorf("history cur index type invalid: %T", res)
	}

	return int(val), nil
}

// HistoryIsActive 检查本地输入字段历史下拉列表是否当前打开
// API: HistoryIsActive (Read-only) As Byte
func (t *GuiTextField) HistoryIsActive() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "HistoryIsActive")
}

// HistoryList 获取本地历史列表框中的条目列表
// API: HistoryList (Read-only) As GuiCollection
func (t *GuiTextField) HistoryList() (*GuiCollection, error) {
	res, err := utils.GetPropertyValue(t.comObj, "HistoryList")
	if err != nil {
		return nil, fmt.Errorf("get history list failed: %v", err)
	}

	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, fmt.Errorf("history list is nil")
	}

	return newGuiCollectionFromCOMRef(dispatch), nil
}

// ============================================================
// 便捷方法 (Convenience Methods)
// ============================================================

// IsReadOnly 检查文本字段是否为只读
// 这是 Changeable 属性的反向检查
func (t *GuiTextField) IsReadOnly() (bool, error) {
	changeable, err := t.Changeable()
	if err != nil {
		return false, err
	}
	return !changeable, nil
}

// IsPasswordField 检查是否为密码字段
func (t *GuiTextField) IsPasswordField() (bool, error) {
	typeStr := t.Type()
	return typeStr == "GuiPasswordField" || typeStr == "PasswordField", nil
}

// SetFocus 将焦点设置到文本字段。继承自 GuiVComponent。
// API: SetFocus()
func (t *GuiTextField) SetFocus() error {
	if err := utils.CallVoidMethod(t.comObj, "SetFocus"); err != nil {
		return fmt.Errorf("set focus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件（用于调试）。继承自 GuiVComponent。
// API: Visualize(On As Boolean, [InnerObject]) As Byte
func (t *GuiTextField) Visualize(on bool, innerObject ...string) error {
	args := []interface{}{on}
	if len(innerObject) > 0 {
		args = append(args, innerObject[0])
	}
	if err := utils.CallVoidMethod(t.comObj, "Visualize", args...); err != nil {
		return fmt.Errorf("visualize failed: %v", err)
	}
	return nil
}
