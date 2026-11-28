package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiTabStrip 表示 SAP GUI 中的选项卡控件
// 包含多个 GuiTab 选项卡
// GuiTabStrip extends GuiVContainer Object [page 286]
// 类型前缀: tabs，名称为数据字典字段名
// 参考 SAP GUI Scripting API 8.00 PL08 第 240 页
type GuiTabStrip struct {
	GuiVContainer
}

// NewGuiTabStripFromComponent 将 GuiComponent 转换为 GuiTabStrip
// 注意：调用者应确保组件确实是选项卡控件类型
func NewGuiTabStripFromComponent(comp *GuiComponent) *GuiTabStrip {
	return &GuiTabStrip{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *comp,
			},
		},
	}
}

// ============================================================
// 属性 - GuiTabStrip 特有
// ============================================================

// SelectedTab 获取当前选中的选项卡
// API: SelectedTab (Read-only) As GuiTab
func (t *GuiTabStrip) SelectedTab() (*GuiTab, error) {
	res, err := utils.GetPropertyValue(t.comObj, "SelectedTab")
	if err != nil {
		return nil, fmt.Errorf("get selected tab failed: %v", err)
	}

	dispatch, ok := res.(*utils.ComLocator)
	if !ok || dispatch == nil {
		return nil, fmt.Errorf("selected tab is nil")
	}

	return newGuitabFromCOMRef(dispatch), nil
}

// SetSelectedTab 设置当前选中的选项卡
// 注意：API 中 SelectedTab 是只读的，应使用 GuiTab.Select() 方法来选择选项卡
func (t *GuiTabStrip) SetSelectedTab(tab *GuiTab) error {
	err := utils.PutVoidProperty(t.comObj, "SelectedTab", tab.comObj)
	if err != nil {
		return fmt.Errorf("set selected tab failed: %v", err)
	}
	return nil
}

// LeftTab 获取最左侧可见的选项卡
// API: LeftTab (Read-only) As GuiTab
func (t *GuiTabStrip) LeftTab() (*GuiTab, error) {
	res, err := utils.GetPropertyValue(t.comObj, "LeftTab")
	if err != nil {
		return nil, fmt.Errorf("get left tab failed: %v", err)
	}

	dispatch, ok := res.(*utils.ComLocator)
	if !ok || dispatch == nil {
		return nil, nil
	}

	return newGuitabFromCOMRef(dispatch), nil
}

// CharHeight 获取字符高度
// API: CharHeight (Read-only) As Long
func (t *GuiTabStrip) CharHeight() (int32, error) {
	return utils.GetInt32Property(t.comObj, "CharHeight")
}

// CharLeft 获取字符左边位置
// API: CharLeft (Read-only) As Long
func (t *GuiTabStrip) CharLeft() (int32, error) {
	return utils.GetInt32Property(t.comObj, "CharLeft")
}

// CharTop 获取字符顶部位置
// API: CharTop (Read-only) As Long
func (t *GuiTabStrip) CharTop() (int32, error) {
	return utils.GetInt32Property(t.comObj, "CharTop")
}

// CharWidth 获取字符宽度
// API: CharWidth (Read-only) As Long
func (t *GuiTabStrip) CharWidth() (int32, error) {
	return utils.GetInt32Property(t.comObj, "CharWidth")
}

// ============================================================
// 方法 - GuiTabStrip 便捷方法
// ============================================================

// SelectTabByIndex 通过索引选择选项卡
func (t *GuiTabStrip) SelectTabByIndex(index int) error {
	tabs, err := t.Tabs()
	if err != nil {
		return err
	}

	if index < 0 || index >= len(tabs) {
		return fmt.Errorf("tab index %d out of range", index)
	}

	return tabs[index].Select()
}

// SelectTabByName 通过名称选择选项卡 (匹配 Name 或 Text)
func (t *GuiTabStrip) SelectTabByName(name string) error {
	tabs, err := t.Tabs()
	if err != nil {
		return err
	}

	for _, tab := range tabs {
		if tabName, err := tab.Name(); err == nil && tabName == name {
			return tab.Select()
		}
		if text, err := tab.Text(); err == nil && text == name {
			return tab.Select()
		}
	}

	available := make([]string, 0, len(tabs))
	for _, tab := range tabs {
		entry, _ := tab.Name()
		if text, err := tab.Text(); err == nil && text != "" {
			entry += " (" + text + ")"
		}
		available = append(available, entry)
	}
	return fmt.Errorf("tab '%s' not found. Available: %v", name, available)
}

// Tabs 获取所有选项卡
func (t *GuiTabStrip) Tabs() ([]*GuiTab, error) {
	children, err := t.Children()
	if err != nil {
		return nil, err
	}
	defer children.Release()

	count32, countErr := children.Count()
	if countErr != nil {
		return nil, fmt.Errorf("count tab strip children: %w", countErr)
	}
	count := int(count32)
	var tabs []*GuiTab

	for i := 0; i < count; i++ {
		child, err := children.ElementAt(i)
		if err != nil {
			continue
		}

		childType := child.Type()
		if childType == "GuiTab" || childType == "Tab" {
			tabs = append(tabs, NewGuiTabFromComponent(child))
		}
	}

	return tabs, nil
}

// TabCount 获取选项卡数量
func (t *GuiTabStrip) TabCount() (int, error) {
	children, err := t.Children()
	if err != nil {
		return 0, err
	}
	defer children.Release()

	count, countErr := children.Count()
	if countErr != nil {
		return 0, fmt.Errorf("count tab strip children: %w", countErr)
	}
	return int(count), nil
}

// GetTabByIndex 通过索引获取选项卡
func (t *GuiTabStrip) GetTabByIndex(index int) (*GuiTab, error) {
	children, err := t.Children()
	if err != nil {
		return nil, err
	}
	defer children.Release()

	count, countErr := children.Count()
	if countErr != nil {
		return nil, fmt.Errorf("count tab strip children: %w", countErr)
	}
	if index < 0 || index >= int(count) {
		return nil, fmt.Errorf("tab index %d out of range", index)
	}

	child, err := children.ElementAt(index)
	if err != nil {
		return nil, err
	}

	childType := child.Type()
	if childType != "GuiTab" && childType != "Tab" {
		return nil, fmt.Errorf("element at index %d is not a tab (type: %s)", index, childType)
	}

	return NewGuiTabFromComponent(child), nil
}

// IsTabStrip 检查是否为选项卡控件
func (t *GuiTabStrip) IsTabStrip() bool {
	return true
}

// ============================================================
// 继承自 GuiVContainer 的方法
// GuiTabStrip 继承 GuiVContainer，因此具有以下能力:
// - FindById, FindByName, FindByNameEx
// - FindAllByName, FindAllByNameEx
// - Children (获取子选项卡)
// - SetFocus, DumpState, Visualize (继承自 GuiVComponent)
// ============================================================
