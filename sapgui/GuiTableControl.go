package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiTableControl 表示 SAP GUI 中的表格控件（标准 Dynpro 元素）
// 参考 SAP GUI Scripting API 8.00 PL08 文档第 234 页
// GuiTableControl extends GuiVContainer
// 类型前缀: tbl
// 描述: 表格控件是标准 dynpro 元素，与 GuiCtrlGridView 外观相似但不同
type GuiTableControl struct {
	GuiVContainer
}

// NewGuiTableControlFromComponent 将 GuiComponent 转换为 GuiTableControl
func NewGuiTableControlFromComponent(comp *GuiComponent) *GuiTableControl {
	return &GuiTableControl{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *comp,
			},
		},
	}
}

// --- 表格控件特定方法（根据 SAP GUI Scripting API 8.00 PL08 文档）---

// ConfigureLayout 打开表格布局配置对话框
// 这会打开一个 GuiModalWindow 对话框来更改表格布局
func (t *GuiTableControl) ConfigureLayout() error {
	if err := utils.CallVoidMethod(t.comObj, "ConfigureLayout"); err != nil {
		return fmt.Errorf("配置表格布局失败: %v", err)
	}
	return nil
}

// DeselectAllColumns 取消选择所有列
// 仅适用于支持批量取消选择的表格控件
func (t *GuiTableControl) DeselectAllColumns() error {
	if err := utils.CallVoidMethod(t.comObj, "DeselectAllColumns"); err != nil {
		return fmt.Errorf("取消选择所有列失败: %v", err)
	}
	return nil
}

// SelectAbsoluteRow 通过绝对行索引选择行（考虑滚动位置）
// 对应 SAP Scripting 的 getAbsoluteRow(N).selected = True/False 操作
func (t *GuiTableControl) SelectAbsoluteRow(index int, selected bool) error {
	row, err := t.GetAbsoluteRow(index)
	if err != nil {
		return fmt.Errorf("获取绝对行失败：%v", err)
	}
	defer row.Release()

	err = utils.PutVoidProperty(row.comObj, "Selected", selected)
	if err != nil {
		return fmt.Errorf("设置行选中状态失败：%v", err)
	}
	return nil
}

// IsAbsoluteRowSelected returns whether the absolute table row is selected.
func (t *GuiTableControl) IsAbsoluteRowSelected(index int) (bool, error) {
	row, err := t.GetAbsoluteRow(index)
	if err != nil {
		return false, fmt.Errorf("获取绝对行失败：%v", err)
	}
	defer row.Release()

	selected, err := utils.GetBoolProperty(row.comObj, "Selected")
	if err != nil {
		return false, fmt.Errorf("读取行选择状态失败：%v", err)
	}
	return selected, nil
}

// VisibleRow returns a row from the visible Rows collection.
func (t *GuiTableControl) VisibleRow(index int) (*GuiTableRow, error) {
	rows, err := t.Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Release()

	count, err := rows.Count()
	if err != nil {
		return nil, err
	}
	if index < 0 || index >= count {
		return nil, fmt.Errorf("visible row index %d is outside rows collection range 0..%d", index, count-1)
	}

	res, err := utils.CallMethodValue(rows.comObj, "Item", index)
	if err != nil {
		return nil, fmt.Errorf("get visible row %d failed: %v", index, err)
	}
	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, fmt.Errorf("visible row %d is empty", index)
	}

	return &GuiTableRow{
		GuiComponentCollection: GuiComponentCollection{
			GuiComponent: GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)},
		},
	}, nil
}

// SelectVisibleRow selects a row from the visible Rows collection.
func (t *GuiTableControl) SelectVisibleRow(index int, selected bool) error {
	row, err := t.VisibleRow(index)
	if err != nil {
		return err
	}
	defer row.Release()

	if err := utils.PutVoidProperty(row.comObj, "Selected", selected); err != nil {
		return fmt.Errorf("set visible row %d selected=%t failed: %v", index, selected, err)
	}
	return nil
}

// IsVisibleRowSelected returns whether a row from the visible Rows collection is selected.
func (t *GuiTableControl) IsVisibleRowSelected(index int) (bool, error) {
	row, err := t.VisibleRow(index)
	if err != nil {
		return false, err
	}
	defer row.Release()

	selected, err := utils.GetBoolProperty(row.comObj, "Selected")
	if err != nil {
		return false, fmt.Errorf("read visible row %d selected state failed: %v", index, err)
	}
	return selected, nil
}

// GetAbsoluteRow 获取绝对行（考虑滚动位置）
// 与 Rows 集合不同，此方法不会在滚动后重置索引
func (t *GuiTableControl) GetAbsoluteRow(index int) (*GuiTableRow, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetAbsoluteRow", index)
	if err != nil {
		return nil, fmt.Errorf("获取绝对行失败: %v", err)
	}

	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, fmt.Errorf("获取的行对象为空")
	}

	return &GuiTableRow{
		GuiComponentCollection: GuiComponentCollection{
			GuiComponent: GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)},
		},
	}, nil
}

// GetCell 获取指定单元格
// 比通过行或列集合访问单个单元格更高效
func (t *GuiTableControl) GetCell(row, column int) (*GuiVComponent, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetCell", row, column)
	if err != nil {
		return nil, fmt.Errorf("获取单元格失败: %v", err)
	}

	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, fmt.Errorf("获取的单元格对象为空")
	}

	return &GuiVComponent{
		GuiComponent: GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)},
	}, nil
}

// ReorderTable 重新排列表格列
// permutation 参数描述新的列顺序，例如 "0 2 1" 将第三列移到第二位置
func (t *GuiTableControl) ReorderTable(permutation string) error {
	if err := utils.CallVoidMethod(t.comObj, "ReorderTable", permutation); err != nil {
		return fmt.Errorf("重新排列表格失败: %v", err)
	}
	return nil
}

// SelectAllColumns 选择所有列
// 仅适用于支持批量选择的表格控件
func (t *GuiTableControl) SelectAllColumns() error {
	if err := utils.CallVoidMethod(t.comObj, "SelectAllColumns"); err != nil {
		return fmt.Errorf("选择所有列失败: %v", err)
	}
	return nil
}

// SelectRow 选择指定行
// 通过 Rows 集合获取行并设置选中状态
func (t *GuiTableControl) SelectRow(rowIndex int) error {
	rows, err := utils.GetPropertyValue(t.comObj, "Rows")
	if err != nil {
		return fmt.Errorf("获取行集合失败: %v", err)
	}

	rowsDispatch, _ := rows.(*utils.ComLocator)
	rowRes, err := utils.CallMethodValue(rowsDispatch, "Item", rowIndex)
	if err != nil {
		return fmt.Errorf("获取行 %d 失败: %v", rowIndex, err)
	}

	rowDispatch, _ := rowRes.(*utils.ComLocator)
	err = utils.PutVoidProperty(rowDispatch, "Selected", true)
	if err != nil {
		return fmt.Errorf("选择行 %d 失败: %v", rowIndex, err)
	}
	return nil
}

// --- 表格控件属性访问方法 ---

// RowCount 获取表格总行数（包括不可见行）
func (t *GuiTableControl) RowCount() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "RowCount")
	if err != nil {
		return 0, fmt.Errorf("获取表格行数失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("表格行数类型无效: %T", res)
	}

	return int(val), nil
}

// VisibleRowCount 获取表格可见行数
func (t *GuiTableControl) VisibleRowCount() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "VisibleRowCount")
	if err != nil {
		return 0, fmt.Errorf("获取表格可见行数失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("表格可见行数类型无效: %T", res)
	}

	return int(val), nil
}

// CurrentRow 获取当前行索引（从0开始）
func (t *GuiTableControl) CurrentRow() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "CurrentRow")
	if err != nil {
		return 0, fmt.Errorf("获取当前行索引失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("当前行索引类型无效: %T", res)
	}

	return int(val), nil
}

// CurrentCol 获取当前列索引（从0开始）
func (t *GuiTableControl) CurrentCol() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "CurrentCol")
	if err != nil {
		return 0, fmt.Errorf("获取当前列索引失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("当前列索引类型无效: %T", res)
	}

	return int(val), nil
}

// Columns 获取列集合
func (t *GuiTableControl) Columns() (*GuiCollection, error) {
	return NewGuiCollectionFromRef(utils.NewComLocatorProperty(t.comObj, "Columns")), nil
}

// ColumnAt returns the table column metadata object at a zero-based index.
func (t *GuiTableControl) ColumnAt(index int) (*GuiTableColumn, error) {
	cols, err := t.Columns()
	if err != nil {
		return nil, err
	}
	defer cols.Release()

	item, err := cols.ElementAt(index)
	if err != nil {
		return nil, err
	}
	locator, ok := item.(*utils.ComLocator)
	if !ok || locator == nil {
		return nil, fmt.Errorf("table column %d is empty", index)
	}
	return NewGuiTableColumnFromRef(locator), nil
}

// Rows 获取行集合
func (t *GuiTableControl) Rows() (*GuiCollection, error) {
	return NewGuiCollectionFromRef(utils.NewComLocatorProperty(t.comObj, "Rows")), nil
}

// TableFieldName 获取表格字段名（不包含ABAP程序名的纯字段名）
func (t *GuiTableControl) TableFieldName() (string, error) {
	res, err := utils.GetPropertyValue(t.comObj, "TableFieldName")
	if err != nil {
		return "", fmt.Errorf("获取表格字段名失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// RowSelectMode 获取行选择模式
func (t *GuiTableControl) RowSelectMode() (GuiTableSelectionType, error) {
	res, err := utils.GetPropertyValue(t.comObj, "RowSelectMode")
	if err != nil {
		return 0, fmt.Errorf("获取行选择模式失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("行选择模式类型无效: %T", res)
	}

	return GuiTableSelectionType(val), nil
}

// ColSelectMode 获取列选择模式
func (t *GuiTableControl) ColSelectMode() (GuiTableSelectionType, error) {
	res, err := utils.GetPropertyValue(t.comObj, "ColSelectMode")
	if err != nil {
		return 0, fmt.Errorf("获取列选择模式失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("列选择模式类型无效: %T", res)
	}

	return GuiTableSelectionType(val), nil
}

// HorizontalScrollbar 获取水平滚动条
func (t *GuiTableControl) HorizontalScrollbar() (*GuiScrollbar, error) {
	res, err := utils.GetPropertyValue(t.comObj, "HorizontalScrollbar")
	if err != nil {
		return nil, fmt.Errorf("获取水平滚动条失败: %v", err)
	}

	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, fmt.Errorf("水平滚动条对象为空")
	}

	return &GuiScrollbar{
		GuiVComponent: GuiVComponent{
			GuiComponent: GuiComponent{
				comObj: newComLocatorFromCOMRef(dispatch),
			},
		},
	}, nil
}

// VerticalScrollbar 获取垂直滚动条
func (t *GuiTableControl) VerticalScrollbar() (*GuiScrollbar, error) {
	res, err := utils.GetPropertyValue(t.comObj, "VerticalScrollbar")
	if err != nil {
		return nil, fmt.Errorf("获取垂直滚动条失败: %v", err)
	}

	dispatch, _ := res.(*utils.ComLocator)
	if dispatch == nil {
		return nil, fmt.Errorf("垂直滚动条对象为空")
	}

	return &GuiScrollbar{
		GuiVComponent: GuiVComponent{
			GuiComponent: GuiComponent{
				comObj: newComLocatorFromCOMRef(dispatch),
			},
		},
	}, nil
}

// CharHeight 获取字符高度（只读）
func (t *GuiTableControl) CharHeight() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "CharHeight")
	if err != nil {
		return 0, fmt.Errorf("获取字符高度失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("字符高度类型无效: %T", res)
	}

	return int(val), nil
}

// CharWidth 获取字符宽度（只读）
func (t *GuiTableControl) CharWidth() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "CharWidth")
	if err != nil {
		return 0, fmt.Errorf("获取字符宽度失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("字符宽度类型无效: %T", res)
	}

	return int(val), nil
}

// CharLeft 获取字符左边距（只读）
func (t *GuiTableControl) CharLeft() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "CharLeft")
	if err != nil {
		return 0, fmt.Errorf("获取字符左边距失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("字符左边距类型无效: %T", res)
	}

	return int(val), nil
}

// CharTop 获取字符顶边距（只读）
func (t *GuiTableControl) CharTop() (int, error) {
	res, err := utils.GetPropertyValue(t.comObj, "CharTop")
	if err != nil {
		return 0, fmt.Errorf("获取字符顶边距失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("字符顶边距类型无效: %T", res)
	}

	return int(val), nil
}

// GetCellValue 获取单元格的值
func (t *GuiTableControl) GetCellValue(row, col int) (string, error) {
	// 使用 GetCell 方法获取单元格组件
	cell, err := t.GetCell(row, col)
	if err != nil {
		return "", fmt.Errorf("获取单元格失败: %v", err)
	}
	defer cell.Release()

	// 尝试获取单元格的文本值
	res, err := utils.GetPropertyValue(cell.comObj, "Text")
	if err != nil {
		return "", fmt.Errorf("获取单元格值失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// SetCellValue 设置单元格的值
func (t *GuiTableControl) SetCellValue(row, col int, value string) error {
	// 使用 GetCell 方法获取单元格组件
	cell, err := t.GetCell(row, col)
	if err != nil {
		return fmt.Errorf("获取单元格失败: %v", err)
	}
	defer cell.Release()

	// 尝试设置单元格的文本值
	err = utils.PutVoidProperty(cell.comObj, "Text", value)
	if err != nil {
		return fmt.Errorf("设置单元格值失败: %v", err)
	}

	return nil
}

// --- 从 GuiContainer 继承的方法 ---
// 可以使用 FindById(), FindByName(), Children() 等方法
