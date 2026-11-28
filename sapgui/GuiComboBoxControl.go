package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiComboBoxControl 组合框控件
// GuiComboBoxControl extends GuiShell
// 描述: 一个包含下拉列表的控件，用于选择单个条目
type GuiComboBoxControl struct {
	GuiShell
}

// FireSelected 发送"selected"事件到应用程序
func (c *GuiComboBoxControl) FireSelected() error {
	err := utils.CallVoidMethod(c.comObj, "FireSelected")
	return err
}

// CurListBoxEntry 获取当前聚焦的下拉列表条目
// 返回类型为 GuiComboBoxEntry，具有 key、value 和 pos 三个属性
func (c *GuiComboBoxControl) CurListBoxEntry() (*GuiComboBoxEntry, error) {
	res, err := utils.GetPropertyValue(c.comObj, "CurListBoxEntry")
	if err != nil {
		return nil, fmt.Errorf("Get CurListBoxEntry failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("CurListBoxEntry is not a COM object")
	}
	return &GuiComboBoxEntry{GuiComponent: GuiComponent{comObj: newComLocatorFromCOMRef(locator)}}, nil
}

// Entries 获取组合框控件的条目集合
// 集合中的成员都是 GuiComboBoxEntry 类型
func (c *GuiComboBoxControl) Entries() (*GuiCollection, error) {
	return NewGuiCollectionFromRef(utils.NewComLocatorProperty(c.comObj, "Entries")), nil
}

// IsListBoxActive 检查下拉列表是否当前打开
func (c *GuiComboBoxControl) IsListBoxActive() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsListBoxActive")
}

// LabelText 获取组合框控件的标签文本
func (c *GuiComboBoxControl) LabelText() (string, error) {
	return utils.GetStringProperty(c.comObj, "LabelText")
}

// Selected 获取/设置当前选中条目的 key
func (c *GuiComboBoxControl) Selected() (string, error) {
	return utils.GetStringProperty(c.comObj, "Selected")
}

// SetSelected 设置当前选中的条目
func (c *GuiComboBoxControl) SetSelected(key string) error {
	err := utils.PutVoidProperty(c.comObj, "Selected", key)
	return err
}

// Text 获取组合框的当前文本
func (c *GuiComboBoxControl) Text() (string, error) {
	return utils.GetStringProperty(c.comObj, "Text")
}
