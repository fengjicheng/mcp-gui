package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiCheckBox 表示 SAP GUI 中的复选框控件
// GuiCheckBox extends the GuiVComponent Object [page 281]
// 类型前缀: chk，名称为数据字典字段名
// 参考 SAP GUI Scripting API 8.00 PL08 第 67 页
type GuiCheckBox struct {
	GuiVComponent
}

// ============================================================
// 方法 (Methods)
// ============================================================

// GetListProperty 返回在服务器端编译的、用于增强 ABAP 列表可访问性的信息
// 此方法仅在启用了辅助功能模式且 ABAP 列表已正确启用辅助功能时才能提供有用数据
// API: GetListProperty(Property As String) As String
func (c *GuiCheckBox) GetListProperty(property string) (string, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetListProperty", property)
	if err != nil {
		return "", fmt.Errorf("get list property failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetListPropertyNonRec 仅返回当前元素设置的属性，不继承父元素的列表属性
// API: GetListPropertyNonRec(Property As String) As String
func (c *GuiCheckBox) GetListPropertyNonRec(property string) (string, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetListPropertyNonRec", property)
	if err != nil {
		return "", fmt.Errorf("get list property non rec failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// SetFocus 将焦点设置到复选框。继承自 GuiVComponent。
// API: SetFocus()
func (c *GuiCheckBox) SetFocus() error {
	if err := utils.CallVoidMethod(c.comObj, "SetFocus"); err != nil {
		return fmt.Errorf("set focus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件（用于调试）。继承自 GuiVComponent。
// API: Visualize(On As Boolean, [InnerObject]) As Byte
func (c *GuiCheckBox) Visualize(on bool, innerObject ...string) error {
	args := []interface{}{on}
	if len(innerObject) > 0 {
		args = append(args, innerObject[0])
	}
	if err := utils.CallVoidMethod(c.comObj, "Visualize", args...); err != nil {
		return fmt.Errorf("visualize failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiCheckBox 特有 (Properties)
// ============================================================

// Text 获取复选框文本。继承自 GuiVComponent。
// API: Text (Read-write) As String
func (c *GuiCheckBox) Text() (string, error) {
	return utils.GetStringProperty(c.comObj, "Text")
}

// SetText 设置复选框文本。继承自 GuiVComponent。
// API: Text (Read-write) As String
func (c *GuiCheckBox) SetText(text string) error {
	if err := utils.PutVoidProperty(c.comObj, "Text", text); err != nil {
		return fmt.Errorf("set text failed: %v", err)
	}
	return nil
}

// Selected 检查复选框是否被选中
// 勾选可能触发服务器往返（取决于 Screen Painter 设置）
// API: Selected (Read-write) As Byte
func (c *GuiCheckBox) Selected() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "Selected")
}

// SetSelected 设置复选框选中状态
// API: Selected (Read-write) As Byte
func (c *GuiCheckBox) SetSelected(selected bool) error {
	if err := utils.PutVoidProperty(c.comObj, "Selected", selected); err != nil {
		return fmt.Errorf("set selected failed: %v", err)
	}
	return nil
}

// ColorIndex 获取此元素的列表颜色索引
// API: ColorIndex (Read-only) As Long
func (c *GuiCheckBox) ColorIndex() (int32, error) {
	return utils.GetInt32Property(c.comObj, "ColorIndex")
}

// ColorIntensified 检查是否在 Screen Painter 中为此 dynpro 元素设置了 Intensified 标志
// API: ColorIntensified (Read-only) As Byte
func (c *GuiCheckBox) ColorIntensified() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "ColorIntensified")
}

// ColorInverse 检查是否为此元素设置了反色样式
// API: ColorInverse (Read-only) As Byte
func (c *GuiCheckBox) ColorInverse() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "ColorInverse")
}

// Flushing 检查更改值时是否会导致服务器通信
// 某些组件（如单选按钮、复选框）在值更改时可能会导致往返
// API: Flushing (Read-only) As Byte
func (c *GuiCheckBox) Flushing() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "Flushing")
}

// IsLeftLabel 检查组件是否具有 'assign left' 标志
// API: IsLeftLabel (Read-only) As Byte
func (c *GuiCheckBox) IsLeftLabel() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsLeftLabel")
}

// IsListElement 检查元素是否在 ABAP 列表上，而非 dynpro 屏幕
// API: IsListElement (Read-only) As Byte
func (c *GuiCheckBox) IsListElement() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsListElement")
}

// IsRightLabel 检查组件是否具有 'assign right' 标志
// API: IsRightLabel (Read-only) As Byte
func (c *GuiCheckBox) IsRightLabel() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsRightLabel")
}

// LeftLabel 获取组件的左标签
// 标签在 Screen Painter 中使用 'assign left' 标志分配
// API: LeftLabel (Read-only) As GuiVComponent
func (c *GuiCheckBox) LeftLabel() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(c.comObj, "LeftLabel")
	if err != nil {
		return nil, fmt.Errorf("get left label failed: %v", err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// RightLabel 获取组件的右标签
// 标签在 Screen Painter 中使用 'assign right' 标志分配
// API: RightLabel (Read-only) As GuiVComponent
func (c *GuiCheckBox) RightLabel() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(c.comObj, "RightLabel")
	if err != nil {
		return nil, fmt.Errorf("get right label failed: %v", err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// RowText 获取包含当前组件的整行文本
// 此属性仅在 ABAP 列表屏幕中可用
// API: RowText (Read-only) As String
func (c *GuiCheckBox) RowText() (string, error) {
	return utils.GetStringProperty(c.comObj, "RowText")
}

// ============================================================
// 便捷方法 (Convenience Methods)
// ============================================================

// IsChecked 检查复选框是否被选中（Selected 的别名）
func (c *GuiCheckBox) IsChecked() (bool, error) {
	return c.Selected()
}

// SetChecked 设置复选框选中状态（SetSelected 的别名）
func (c *GuiCheckBox) SetChecked(checked bool) error {
	return c.SetSelected(checked)
}

// Check 选中复选框
func (c *GuiCheckBox) Check() error {
	return c.SetSelected(true)
}

// Uncheck 取消选中复选框
func (c *GuiCheckBox) Uncheck() error {
	return c.SetSelected(false)
}

// Toggle 切换复选框状态
func (c *GuiCheckBox) Toggle() error {
	checked, err := c.Selected()
	if err != nil {
		return err
	}
	return c.SetSelected(!checked)
}

// IsEnabled 检查是否可更改
func (c *GuiCheckBox) IsEnabled() (bool, error) {
	return c.Changeable()
}

// IsReadOnly 检查复选框是否为只读
func (c *GuiCheckBox) IsReadOnly() (bool, error) {
	changeable, err := c.Changeable()
	if err != nil {
		return false, err
	}
	return !changeable, nil
}
