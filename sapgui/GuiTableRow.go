package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiTableRow 表格行集合
// 表示表格中的一行，包含单元格集合
// 对应SAP GUI脚本API中的GuiTableRow接口
// 继承链: GuiTableRow → GuiComponentCollection → GuiComponent
// 文件位置: sapgui/GuiTableRow.go
type GuiTableRow struct {
	GuiComponentCollection
}

func NewGuiTableRowFromComponent(component *GuiComponent) *GuiTableRow {
	if component == nil {
		return nil
	}
	return &GuiTableRow{
		GuiComponentCollection: GuiComponentCollection{GuiComponent: *component},
	}
}

// Count 获取行中单元格的数量
// 对应SAP GUI API: Count属性
// 返回类型: int, error
// 功能说明: 返回当前行包含的单元格数量
// 错误处理: COM属性读取或类型转换失败时返回错误
func (r *GuiTableRow) Count() (int, error) {
	count, err := utils.GetInt32Property(r.comObj, "Count")
	if err != nil {
		return 0, fmt.Errorf("获取表格行单元格数量失败: %w", err)
	}
	return int(count), nil
}

// Length 获取行的长度（与Count相同）
// 对应SAP GUI API: Length属性
// 返回类型: int
// 功能说明: 返回当前行的长度，通常与Count相同
// 错误处理: 如果COM对象为nil或属性获取失败，返回0
func (r *GuiTableRow) Length() int {
	result, err := utils.GetPropertyValue(r.comObj, "Length")
	if err != nil {
		return 0
	}
	val, _ := utils.ToInt32(result)
	return int(val)
}

// Selectable 检查行是否可选中
// 对应SAP GUI API: Selectable属性
// 返回类型: bool
// 功能说明: 返回当前行是否可以被选中
// 错误处理: 如果COM对象为nil或属性获取失败，返回false
func (r *GuiTableRow) Selectable() bool {
	result, err := utils.GetPropertyValue(r.comObj, "Selectable")
	if err != nil {
		return false
	}
	v, _ := utils.ToBool(result)
	return v
}

// Selected 检查行是否被选中
// 对应SAP GUI API: Selected属性
// 返回类型: bool
// 功能说明: 返回当前行是否已被选中
// 错误处理: 如果COM对象为nil或属性获取失败，返回false
func (r *GuiTableRow) Selected() bool {
	result, err := utils.GetPropertyValue(r.comObj, "Selected")
	if err != nil {
		return false
	}
	v, _ := utils.ToBool(result)
	return v
}

// SetSelected 设置行的选中状态
// 对应SAP GUI API: Selected属性 (Read-write)
// 参数: selected - 是否选中
// 返回类型: error
// 功能说明: 设置当前行的选中状态
func (r *GuiTableRow) SetSelected(selected bool) error {
	return utils.PutVoidProperty(r.comObj, "Selected", selected)
}

// ElementAt 获取指定索引位置的单元格元素
// 对应SAP GUI API: ElementAt方法
// 参数: index - 单元格索引（从0开始）
// 返回类型: *GuiComponent - 单元格组件
// 错误处理: 如果COM对象为nil或调用失败，返回nil和错误
func (r *GuiTableRow) ElementAt(index int) (*GuiComponent, error) {
	result, err := utils.CallMethodValue(r.comObj, "ElementAt", index)
	if err != nil {
		return nil, fmt.Errorf("获取单元格元素失败: %w", err)
	}
	if result == nil {
		return nil, nil
	}
	dispatch, _ := result.(*utils.ComLocator)
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// Item 获取指定索引位置的单元格（与ElementAt相同）
// 对应SAP GUI API: Item方法
// 参数: index - 单元格索引（从0开始）
// 返回类型: *GuiComponent - 单元格组件
// 错误处理: 如果COM对象为nil或调用失败，返回nil和错误
func (r *GuiTableRow) Item(index int) (*GuiComponent, error) {
	result, err := utils.CallMethodValue(r.comObj, "Item", index)
	if err != nil {
		return nil, fmt.Errorf("获取单元格失败: %w", err)
	}
	if result == nil {
		return nil, nil
	}
	dispatch, _ := result.(*utils.ComLocator)
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// Type 获取类型名称
// 对应SAP GUI API: Type属性
// 返回类型: string
// 功能说明: 返回对象的类型名称
func (r *GuiTableRow) Type() (string, error) {
	return utils.GetStringProperty(r.comObj, "Type")
}

// TypeAsNumber 获取类型编号
// 对应SAP GUI API: TypeAsNumber属性
// 返回类型: int32
// 功能说明: 返回对象的类型编号，用于高性能类型识别
func (r *GuiTableRow) TypeAsNumber() (int32, error) {
	return utils.GetInt32Property(r.comObj, "TypeAsNumber")
}
