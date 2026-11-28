package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiComboBox 表示 SAP GUI 中的组合框控件；选项在初始化时从服务器获取，选择仅在客户端完成。
// GuiComboBox extends GuiVComponent Object [page 281]。类型前缀: cmb。
// 参考 SAP GUI Scripting API 8.00 PL08 第 75 页。
type GuiComboBox struct {
	GuiVComponent
}

// ============================================================
// 方法 (Methods)
// ============================================================

// SetKeySpace 将 Key 属性设为空格字符，用于 eCATT。
// API: SetKeySpace()
func (c *GuiComboBox) SetKeySpace() error {
	if err := utils.CallVoidMethod(c.comObj, "SetKeySpace"); err != nil {
		return fmt.Errorf("set key space failed: %v", err)
	}
	return nil
}

// SetFocus 将焦点设置到组合框。继承自 GuiVComponent。
// API: SetFocus()
func (c *GuiComboBox) SetFocus() error {
	if err := utils.CallVoidMethod(c.comObj, "SetFocus"); err != nil {
		return fmt.Errorf("set focus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件（用于调试）。继承自 GuiVComponent。
// API: Visualize(On As Boolean, [InnerObject]) As Byte
func (c *GuiComboBox) Visualize(on bool, innerObject ...string) error {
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
// 属性 - GuiComboBox 特有 (Properties)
// ============================================================

// Key 获取当前选中项的键。
// API: Key (Read-write) As String
func (c *GuiComboBox) Key() (string, error) {
	return utils.GetStringProperty(c.comObj, "Key")
}

// SetKey 通过键选择项。
// API: Key (Read-write) As String
func (c *GuiComboBox) SetKey(key string) error {
	if err := utils.PutVoidProperty(c.comObj, "Key", key); err != nil {
		return fmt.Errorf("set key failed: %v", err)
	}
	return nil
}

// SelectedKey 获取当前选中项的键（便捷方法）。
func (c *GuiComboBox) SelectedKey() (string, error) {
	return c.Key()
}

// SetSelectedKey 通过键选择项（便捷方法）。
func (c *GuiComboBox) SetSelectedKey(key string) error {
	return c.SetKey(key)
}

// Value 获取当前选中项的值。
// API: Value (Read-write) As String
func (c *GuiComboBox) Value() (string, error) {
	return utils.GetStringProperty(c.comObj, "Value")
}

// SetValue 通过值选择项。
// API: Value (Read-write) As String
func (c *GuiComboBox) SetValue(value string) error {
	if err := utils.PutVoidProperty(c.comObj, "Value", value); err != nil {
		return fmt.Errorf("set value failed: %v", err)
	}
	return nil
}

// Text 获取组合框的当前文本。
// API: Text (Read-only) As String
// 注意：与其他 UI 元素不同，此属性不可写，因为下拉列表中的文本通常与语言相关。
// 要更改选中项，需使用 Key 属性。
func (c *GuiComboBox) Text() (string, error) {
	return utils.GetStringProperty(c.comObj, "Text")
}

// SelectedText 获取当前选中项的显示文本（便捷方法）。
func (c *GuiComboBox) SelectedText() (string, error) {
	return c.Text()
}

// SetSelectedText 通过显示文本选择项（使用 Value 属性）。
func (c *GuiComboBox) SetSelectedText(text string) error {
	return c.SetValue(text)
}

// Entries 获取组合框中所有条目的集合。
// 所有成员都是 GuiComboBoxEntry 类型，具有 key、value（String 类型）和 pos（Long 类型）属性。
// API: Entries (Read-only) As GuiCollection
func (c *GuiComboBox) Entries() (*GuiCollection, error) {
	return NewGuiCollectionFromRef(utils.NewComLocatorProperty(c.comObj, "Entries")), nil
}

// ItemCount 获取项数量。
func (c *GuiComboBox) ItemCount() (int, error) {
	entries, err := c.Entries()
	if err != nil {
		return 0, err
	}
	defer entries.Release()

	count, err := entries.Count()
	if err != nil {
		return 0, fmt.Errorf("get entries count failed: %v", err)
	}

	return int(count), nil
}

// GetItem 获取指定索引的项；返回 Key 与 Value。
// API: Entries.Item(index) 返回 GuiComboBoxEntry
func (c *GuiComboBox) GetItem(index int) (key, text string, err error) {
	entries, err := c.Entries()
	if err != nil {
		return "", "", err
	}
	defer entries.Release()

	item, err := entries.ElementAt(index)
	if err != nil {
		return "", "", fmt.Errorf("get item at index %d failed: %v", index, err)
	}

	dispatch, ok := item.(*utils.ComLocator)
	if !ok {
		return "", "", fmt.Errorf("item is not an IDispatch: %T", item)
	}
	keyRes, err := utils.GetPropertyValue(dispatch, "Key")
	if err != nil {
		return "", "", fmt.Errorf("get item key failed: %v", err)
	}
	key = utils.VariantValueToString(keyRes)

	valueRes, err := utils.GetPropertyValue(dispatch, "Value")
	if err != nil {
		return key, "", fmt.Errorf("get item value failed: %v", err)
	}
	text = utils.VariantValueToString(valueRes)

	return key, text, nil
}

// GetAllItems 获取所有项
func (c *GuiComboBox) AllItems() ([]struct{ Key, Text string }, error) {
	count, err := c.ItemCount()
	if err != nil {
		return nil, err
	}

	var items []struct{ Key, Text string }
	for i := 0; i < count; i++ {
		key, text, err := c.GetItem(i)
		if err != nil {
			continue
		}
		items = append(items, struct{ Key, Text string }{Key: key, Text: text})
	}

	return items, nil
}

// CharHeight 获取组合框的字符高度。
// API: CharHeight (Read-only) As Long
func (c *GuiComboBox) CharHeight() (int32, error) {
	return utils.GetInt32Property(c.comObj, "CharHeight")
}

// CharLeft 获取组合框的字符左边位置。
// API: CharLeft (Read-only) As Long
func (c *GuiComboBox) CharLeft() (int32, error) {
	return utils.GetInt32Property(c.comObj, "CharLeft")
}

// CharTop 获取组合框的字符顶部位置。
// API: CharTop (Read-only) As Long
func (c *GuiComboBox) CharTop() (int32, error) {
	return utils.GetInt32Property(c.comObj, "CharTop")
}

// CharWidth 获取组合框的字符宽度。
// API: CharWidth (Read-only) As Long
func (c *GuiComboBox) CharWidth() (int32, error) {
	return utils.GetInt32Property(c.comObj, "CharWidth")
}

// CurListBoxEntry 获取下拉列表中当前聚焦的条目。
// API: CurListBoxEntry (Read-only) As GuiComboBoxEntry
func (c *GuiComboBox) CurListBoxEntry() (key, value string, err error) {
	res, err := utils.GetPropertyValue(c.comObj, "CurListBoxEntry")
	if err != nil {
		return "", "", fmt.Errorf("get cur list box entry failed: %v", err)
	}

	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return "", "", nil
	}
	keyRes, err := utils.GetPropertyValue(dispatch, "Key")
	if err != nil {
		return "", "", fmt.Errorf("get entry key failed: %v", err)
	}
	key = utils.VariantValueToString(keyRes)

	valueRes, err := utils.GetPropertyValue(dispatch, "Value")
	if err != nil {
		return key, "", fmt.Errorf("get entry value failed: %v", err)
	}
	value = utils.VariantValueToString(valueRes)

	return key, value, nil
}

// Flushing 检查更改值时是否会导致服务器通信。
// 某些组件（如单选按钮、复选框或组合框）在值更改时可能会导致往返。
// API: Flushing (Read-only) As Byte
func (c *GuiComboBox) Flushing() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "Flushing")
}

// Highlighted 检查是否在 Screen Painter 中为组合框设置了高亮标志。
// API: Highlighted (Read-only) As Byte
func (c *GuiComboBox) Highlighted() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "Highlighted")
}

// IsLeftLabel 检查组合框是否具有 'assign left' 标志。
// API: IsLeftLabel (Read-only) As Byte
func (c *GuiComboBox) IsLeftLabel() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsLeftLabel")
}

// IsRightLabel 检查组合框是否具有 'assign right' 标志。
// API: IsRightLabel (Read-only) As Byte
func (c *GuiComboBox) IsRightLabel() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsRightLabel")
}

// IsListBoxActive 检查组合框的下拉列表是否当前打开。
// API: IsListBoxActive (Read-only) As Byte
func (c *GuiComboBox) IsListBoxActive() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsListBoxActive")
}

// LeftLabel 获取在 ABAP Screen Painter 中定义为组合框左侧标签的组件。
// API: LeftLabel (Read-only) As GuiVComponent
func (c *GuiComboBox) LeftLabel() (*GuiComponent, error) {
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

// RightLabel 获取在 ABAP Screen Painter 中定义为组合框右侧标签的组件。
// API: RightLabel (Read-only) As GuiVComponent
func (c *GuiComboBox) RightLabel() (*GuiComponent, error) {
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

// Required 检查是否为组合框设置了必填标志。
// 如果设置了必填标志，则无法从列表中选择空条目。
// API: Required (Read-only) As Byte
func (c *GuiComboBox) Required() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "Required")
}

// ShowKey 检查 ABAP 应用程序是否配置组合框始终显示键和值。
// 这是通过在 Screen Painter 中将 Dropdown 属性设置为 "Listbox with key" 来实现的。
// 这与 SAP GUI 选项对话框中的 "Show keys..." 设置无关。
// API: ShowKey (Read-only) As Byte
func (c *GuiComboBox) ShowKey() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "ShowKey")
}

// ============================================================
// 便捷方法 (Convenience Methods)
// ============================================================

// IsEnabled 检查是否可更改。
func (c *GuiComboBox) IsEnabled() (bool, error) {
	return c.Changeable()
}

// IsReadOnly 检查组合框是否为只读。
func (c *GuiComboBox) IsReadOnly() (bool, error) {
	changeable, err := c.Changeable()
	if err != nil {
		return false, err
	}
	return !changeable, nil
}

// Clear 清空选择（设置为空键）。
func (c *GuiComboBox) Clear() error {
	return c.SetKey("")
}

// SelectByKey 通过键选择项。
func (c *GuiComboBox) SelectByKey(key string) error {
	return c.SetKey(key)
}

// SelectByValue 通过值选择项。
func (c *GuiComboBox) SelectByValue(value string) error {
	return c.SetValue(value)
}

// SelectByIndex 通过索引选择项。
func (c *GuiComboBox) SelectByIndex(index int) error {
	key, _, err := c.GetItem(index)
	if err != nil {
		return fmt.Errorf("get item at index %d failed: %v", index, err)
	}
	return c.SetKey(key)
}
