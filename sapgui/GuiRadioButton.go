package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiRadioButton 表示 SAP GUI 中的单选按钮控件
// GuiRadioButton extends the GuiVComponent Object [page 281]
// 类型前缀: rad，名称为数据字典字段名
// 参考 SAP GUI Scripting API 8.00 PL08 第 180 页
type GuiRadioButton struct {
	GuiVComponent
}

// NewGuiRadioButtonFromComponent 将 GuiComponent 转换为 GuiRadioButton
func NewGuiRadioButtonFromComponent(comp *GuiComponent) *GuiRadioButton {
	return &GuiRadioButton{
		GuiVComponent: GuiVComponent{
			GuiComponent: *comp,
		},
	}
}

// ============================================================
// 方法 (Methods)
// ============================================================

// Select 选中单选按钮
// 选择单选按钮会自动取消同一组中其他按钮的选中状态
// 这可能会导致服务器往返，具体取决于 Screen Painter 中的按钮定义
// API: Select()
func (r *GuiRadioButton) Select() error {
	if err := utils.CallVoidMethod(r.comObj, "Select"); err != nil {
		return fmt.Errorf("select radio button failed: %v", err)
	}
	return nil
}

// SetFocus 将焦点设置到单选按钮。继承自 GuiVComponent。
// API: SetFocus()
func (r *GuiRadioButton) SetFocus() error {
	if err := utils.CallVoidMethod(r.comObj, "SetFocus"); err != nil {
		return fmt.Errorf("set focus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件（用于调试）。继承自 GuiVComponent。
// API: Visualize(On As Boolean, [InnerObject]) As Byte
func (r *GuiRadioButton) Visualize(on bool, innerObject ...string) error {
	args := []interface{}{on}
	if len(innerObject) > 0 {
		args = append(args, innerObject[0])
	}
	if err := utils.CallVoidMethod(r.comObj, "Visualize", args...); err != nil {
		return fmt.Errorf("visualize failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiRadioButton 特有 (Properties)
// ============================================================

// Text 获取单选按钮文本。继承自 GuiVComponent。
// API: Text (Read-write) As String
func (r *GuiRadioButton) Text() (string, error) {
	return utils.GetStringProperty(r.comObj, "Text")
}

// SetText 设置单选按钮文本。继承自 GuiVComponent。
// API: Text (Read-write) As String
func (r *GuiRadioButton) SetText(text string) error {
	if err := utils.PutVoidProperty(r.comObj, "Text", text); err != nil {
		return fmt.Errorf("set text failed: %v", err)
	}
	return nil
}

// Selected 检查单选按钮是否被选中
// 在一组单选按钮中，只能选中一个按钮
// 注意：此属性为只读，要选中单选按钮请使用 Select() 方法
// API: Selected (read-only) As Byte
func (r *GuiRadioButton) Selected() (bool, error) {
	return utils.GetBoolProperty(r.comObj, "Selected")
}

// CharHeight 获取单选按钮的字符高度
// API: CharHeight (Read-only) As Long
func (r *GuiRadioButton) CharHeight() (int32, error) {
	return utils.GetInt32Property(r.comObj, "CharHeight")
}

// CharLeft 获取单选按钮的字符左边位置
// API: CharLeft (Read-only) As Long
func (r *GuiRadioButton) CharLeft() (int32, error) {
	return utils.GetInt32Property(r.comObj, "CharLeft")
}

// CharTop 获取单选按钮的字符顶部位置
// API: CharTop (Read-only) As Long
func (r *GuiRadioButton) CharTop() (int32, error) {
	return utils.GetInt32Property(r.comObj, "CharTop")
}

// CharWidth 获取单选按钮的字符宽度
// API: CharWidth (Read-only) As Long
func (r *GuiRadioButton) CharWidth() (int32, error) {
	return utils.GetInt32Property(r.comObj, "CharWidth")
}

// Flushing 检查更改值时是否会导致服务器通信
// 某些组件（如单选按钮、复选框）在值更改时可能会导致往返
// API: Flushing (Read-only) As Byte
func (r *GuiRadioButton) Flushing() (bool, error) {
	return utils.GetBoolProperty(r.comObj, "Flushing")
}

// GroupCount 获取当前对象所属单选按钮组中的单选按钮数量
// API: GroupCount (Read-only) As Long
func (r *GuiRadioButton) GroupCount() (int, error) {
	res, err := utils.GetPropertyValue(r.comObj, "GroupCount")
	if err != nil {
		return 0, fmt.Errorf("get group count failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("group count type invalid: %T", res)
	}

	return int(val), nil
}

// GroupMembers 获取属于同一单选按钮组的 GuiRadioButton 对象集合
// API: GroupMembers (Read-only) As GuiComponentCollection
func (r *GuiRadioButton) GroupMembers() (*GuiComponentCollection, error) {
	res, err := utils.GetPropertyValue(r.comObj, "GroupMembers")
	if err != nil {
		return nil, fmt.Errorf("get group members failed: %v", err)
	}

	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, fmt.Errorf("group members is nil")
	}

	return newGuiComponentCollectionFromCOMRef(dispatch), nil
}

// GroupPos 获取单选按钮在其所属组中的位置（范围从 1 到 GroupCount）
// API: GroupPos (Read-only) As Long
func (r *GuiRadioButton) GroupPos() (int, error) {
	res, err := utils.GetPropertyValue(r.comObj, "GroupPos")
	if err != nil {
		return 0, fmt.Errorf("get group pos failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("group pos type invalid: %T", res)
	}

	return int(val), nil
}

// IsLeftLabel 检查组件是否具有 'assign left' 标志
// API: IsLeftLabel (Read-only) As Byte
func (r *GuiRadioButton) IsLeftLabel() (bool, error) {
	return utils.GetBoolProperty(r.comObj, "IsLeftLabel")
}

// IsRightLabel 检查组件是否具有 'assign right' 标志
// API: IsRightLabel (Read-only) As Byte
func (r *GuiRadioButton) IsRightLabel() (bool, error) {
	return utils.GetBoolProperty(r.comObj, "IsRightLabel")
}

// LeftLabel 获取单选按钮的左标签
// 标签在 Screen Painter 中使用 'assign left' 标志分配
// API: LeftLabel (Read-only) As GuiVComponent
func (r *GuiRadioButton) LeftLabel() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(r.comObj, "LeftLabel")
	if err != nil {
		return nil, fmt.Errorf("get left label failed: %v", err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// RightLabel 获取单选按钮的右标签
// 标签在 Screen Painter 中使用 'assign right' 标志分配
// API: RightLabel (Read-only) As GuiVComponent
func (r *GuiRadioButton) RightLabel() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(r.comObj, "RightLabel")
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
// 便捷方法 (Convenience Methods)
// ============================================================

// IsSelected 检查单选按钮是否被选中（Selected 的别名）
func (r *GuiRadioButton) IsSelected() (bool, error) {
	return r.Selected()
}

// IsEnabled 检查是否可更改
func (r *GuiRadioButton) IsEnabled() (bool, error) {
	return r.Changeable()
}

// IsReadOnly 检查单选按钮是否为只读
func (r *GuiRadioButton) IsReadOnly() (bool, error) {
	changeable, err := r.Changeable()
	if err != nil {
		return false, err
	}
	return !changeable, nil
}
