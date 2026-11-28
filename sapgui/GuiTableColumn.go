package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiTableColumn 表格列集合
// GuiTableColumn extends GuiComponentCollection
// 描述: 表示表格中的一列
type GuiTableColumn struct {
	GuiComponentCollection
}

func NewGuiTableColumnFromRef(ref *utils.ComLocator) *GuiTableColumn {
	if ref == nil {
		return nil
	}
	return &GuiTableColumn{
		GuiComponentCollection: GuiComponentCollection{
			GuiComponent: GuiComponent{
				comObj: ref,
			},
		},
	}
}

// Count 获取列中的单元格数量
func (c *GuiTableColumn) Count() int32 {
	count, _ := utils.GetInt32Property(c.comObj, "Count")
	return count
}

// DefaultTooltip 获取默认工具提示
// 从数据字典中定义的短文本生成的工具提示
func (c *GuiTableColumn) DefaultTooltip() string {
	tooltip, _ := utils.GetStringProperty(c.comObj, "DefaultTooltip")
	return tooltip
}

// Fixed 检查列是否固定
// 固定列不会随其余列一起滚动
func (c *GuiTableColumn) Fixed() bool {
	fixed, _ := utils.GetBoolProperty(c.comObj, "Fixed")
	return fixed
}

// IconName 获取图标名称
// 如果列有图标则返回图标名，否则返回空字符串
func (c *GuiTableColumn) IconName() string {
	iconName, _ := utils.GetStringProperty(c.comObj, "IconName")
	return iconName
}

// Length 获取列长度
// VB集合处理的属性
func (c *GuiTableColumn) Length() int32 {
	length, _ := utils.GetInt32Property(c.comObj, "Length")
	return length
}

// Selected 获取/设置列是否被选中
func (c *GuiTableColumn) Selected() bool {
	selected, _ := utils.GetBoolProperty(c.comObj, "Selected")
	return selected
}

// SetSelected 设置列的选中状态
func (c *GuiTableColumn) SetSelected(selected bool) error {
	return utils.PutVoidProperty(c.comObj, "Selected", selected)
}

// Title 获取列标题
func (c *GuiTableColumn) Title() string {
	title, _ := utils.GetStringProperty(c.comObj, "Title")
	return title
}

// Tooltip 获取列的工具提示
func (c *GuiTableColumn) Tooltip() string {
	tooltip, _ := utils.GetStringProperty(c.comObj, "Tooltip")
	return tooltip
}

// Type 获取类型名称
func (c *GuiTableColumn) Type() string {
	typ, _ := utils.GetStringProperty(c.comObj, "Type")
	return typ
}

// TypeAsNumber 获取类型编号
func (c *GuiTableColumn) TypeAsNumber() int32 {
	typNum, _ := utils.GetInt32Property(c.comObj, "TypeAsNumber")
	return typNum
}

// ElementAt 获取指定索引处的成员
// index: 索引 (0 到 Count-1)
func (c *GuiTableColumn) ElementAt(index int32) (*GuiComponent, error) {
	res, err := utils.CallMethodValue(c.comObj, "ElementAt", index)
	if err != nil {
		return nil, fmt.Errorf("ElementAt failed: %v", err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// Item 获取指定索引处的成员 (VB兼容性)
// index: 索引
func (c *GuiTableColumn) Item(index interface{}) (*GuiComponent, error) {
	res, err := utils.CallMethodValue(c.comObj, "Item", index)
	if err != nil {
		return nil, fmt.Errorf("Item failed: %v", err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}
