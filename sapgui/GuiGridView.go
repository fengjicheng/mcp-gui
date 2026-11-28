package sapgui

import (
	"fmt"
	"sap-gui-mcp/utils"
)

// GuiGridView 表示 SAP GUI 中的网格视图控件（类似表格控件但功能更强大）
// 嵌入 GuiShell 以复用窗口功能
type GuiGridView struct {
	GuiShell
}

// --- GuiGridView 特定方法（根据 SAP GUI Scripting API 文档）---

// ClearSelection 清除所有行、列和单元格选择
func (g *GuiGridView) ClearSelection() error {
	err := utils.CallVoidMethod(g.comObj, "ClearSelection")
	if err != nil {
		return fmt.Errorf("清除选择失败: %v", err)
	}
	return nil
}

// Click 模拟鼠标点击指定单元格
// row: 行索引（从0开始）
// column: 列名（字符串）
func (g *GuiGridView) Click(row int, column string) error {
	err := utils.CallVoidMethod(g.comObj, "Click", row, column)
	if err != nil {
		return fmt.Errorf("点击单元格失败 [行:%d, 列:%s]: %v", row, column, err)
	}
	return nil
}

// ClickCurrentCell 模拟鼠标点击当前单元格
func (g *GuiGridView) ClickCurrentCell() error {
	err := utils.CallVoidMethod(g.comObj, "ClickCurrentCell")
	if err != nil {
		return fmt.Errorf("点击当前单元格失败: %v", err)
	}
	return nil
}

// ContextMenu 模拟上下文菜单请求
func (g *GuiGridView) ContextMenu() error {
	err := utils.CallVoidMethod(g.comObj, "ContextMenu")
	if err != nil {
		return fmt.Errorf("打开上下文菜单失败: %v", err)
	}
	return nil
}

// CurrentCellMoved 通知服务器当前单元格已更改
// 必须在当前单元格更改时调用
func (g *GuiGridView) CurrentCellMoved() error {
	err := utils.CallVoidMethod(g.comObj, "CurrentCellMoved")
	if err != nil {
		return fmt.Errorf("通知单元格移动失败: %v", err)
	}
	return nil
}

// DeleteRows 删除指定的行
// rows: 逗号分隔的行索引字符串，例如 "3,5-8,14,15"
// 条目必须有序且不重叠
func (g *GuiGridView) DeleteRows(rows string) error {
	err := utils.CallVoidMethod(g.comObj, "DeleteRows", rows)
	if err != nil {
		return fmt.Errorf("删除行失败 [%s]: %v", rows, err)
	}
	return nil
}

// DeselectColumn 从选定的列集合中移除指定列
func (g *GuiGridView) DeselectColumn(column string) error {
	err := utils.CallVoidMethod(g.comObj, "DeselectColumn", column)
	if err != nil {
		return fmt.Errorf("取消选择列失败 [%s]: %v", column, err)
	}
	return nil
}

// DoubleClick 模拟鼠标双击指定单元格
func (g *GuiGridView) DoubleClick(row int, column string) error {
	err := utils.CallVoidMethod(g.comObj, "DoubleClick", row, column)
	if err != nil {
		return fmt.Errorf("双击单元格失败 [行:%d, 列:%s]: %v", row, column, err)
	}
	return nil
}

// DoubleClickCurrentCell 模拟鼠标双击当前单元格
func (g *GuiGridView) DoubleClickCurrentCell() error {
	err := utils.CallVoidMethod(g.comObj, "DoubleClickCurrentCell")
	if err != nil {
		return fmt.Errorf("双击当前单元格失败: %v", err)
	}
	return nil
}

// DuplicateRows 复制指定的行
// rows: 逗号分隔的行索引字符串，例如 "3,5-8,14,15"
// 对于单个索引，将在该索引处插入行的副本
// 如果复制索引范围，则所有新行作为一个块插入，位于旧行之前
func (g *GuiGridView) DuplicateRows(rows string) error {
	err := utils.CallVoidMethod(g.comObj, "DuplicateRows", rows)
	if err != nil {
		return fmt.Errorf("复制行失败 [%s]: %v", rows, err)
	}
	return nil
}

// GetCellChangeable 检查指定单元格是否可更改
func (g *GuiGridView) CellChangeable(row int, column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellChangeable", row, column)
	if err != nil {
		return false, fmt.Errorf("获取单元格可更改状态失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	// 文档中是 Byte 类型（uint8）
	val, err := utils.ToBool(res)
	if err != nil {
		return false, fmt.Errorf("单元格可更改状态类型无效: %T", res)
	}
	return val, nil
}

// GetCellChangeable 返回指定单元格是否可更改。
// API: Public Function GetCellChangeable(Row As Long, Column As String) As Byte
func (g *GuiGridView) GetCellChangeable(row int, column string) (bool, error) {
	return g.CellChangeable(row, column)
}

// GetCellCheckBoxChecked 检查指定单元格中的复选框是否被选中
func (g *GuiGridView) CellCheckBoxChecked(row int, column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellCheckBoxChecked", row, column)
	if err != nil {
		return false, fmt.Errorf("获取复选框状态失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, err := utils.ToBool(res)
	if err != nil {
		return false, fmt.Errorf("复选框状态类型无效: %T", res)
	}
	return val, nil
}

// GetCellCheckBoxChecked 返回指定单元格中的复选框是否被选中。
// API: Public Function GetCellCheckBoxChecked(Row As Long, Column As String) As Byte
func (g *GuiGridView) GetCellCheckBoxChecked(row int, column string) (bool, error) {
	return g.CellCheckBoxChecked(row, column)
}

// GetCellColor 获取单元格的颜色标识符
// 可用于通过 GetColorInfo 检索颜色信息
func (g *GuiGridView) CellColor(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellColor", row, column)
	if err != nil {
		return 0, fmt.Errorf("获取单元格颜色失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, err := utils.ToInt32(res)
	if err != nil {
		return 0, fmt.Errorf("单元格颜色类型无效: %T", res)
	}

	return int(val), nil
}

// GetCellColor 返回指定单元格的颜色标识符。
// API: Public Function GetCellColor(Row As Long, Column As String) As Long
func (g *GuiGridView) GetCellColor(row int, column string) (int, error) {
	return g.CellColor(row, column)
}

// GetCellHeight 获取单元格高度（像素）
func (g *GuiGridView) CellHeight(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellHeight", row, column)
	if err != nil {
		return 0, fmt.Errorf("获取单元格高度失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, err := utils.ToInt32(res)
	if err != nil {
		return 0, fmt.Errorf("单元格高度类型无效: %T", res)
	}

	return int(val), nil
}

// GetCellHeight 返回指定单元格的像素高度。
// API: Public Function GetCellHeight(Row As Long, Column As String) As Long
func (g *GuiGridView) GetCellHeight(row int, column string) (int, error) {
	return g.CellHeight(row, column)
}

// GetCellHotspotType 获取单元格热点类型
// 返回值: None（无热点或链接）、Hotspot（热点）、Link（链接）
func (g *GuiGridView) CellHotspotType(row int, column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellHotspotType", row, column)
	if err != nil {
		return "", fmt.Errorf("获取单元格热点类型失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetCellHotspotType 返回指定单元格的热点类型。
// API: Public Function GetCellHotspotType(Row As Long, Column As String) As String
func (g *GuiGridView) GetCellHotspotType(row int, column string) (string, error) {
	return g.CellHotspotType(row, column)
}

// GetCellIcon 获取单元格图标字符串（ABAP 图标格式 '@xy@'）
func (g *GuiGridView) CellIcon(row int, column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellIcon", row, column)
	if err != nil {
		return "", fmt.Errorf("获取单元格图标失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetCellIcon 返回指定单元格的 ABAP 图标字符串。
// API: Public Function GetCellIcon(Row As Long, Column As String) As String
func (g *GuiGridView) GetCellIcon(row int, column string) (string, error) {
	return g.CellIcon(row, column)
}

// GetCellLeft 获取单元格左侧位置（客户端坐标）
func (g *GuiGridView) CellLeft(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellLeft", row, column)
	if err != nil {
		return 0, fmt.Errorf("获取单元格左侧位置失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("单元格左侧位置类型无效: %T", res)
	}

	return int(val), nil
}

// GetCellLeft 返回指定单元格的左侧客户端坐标。
// API: Public Function GetCellLeft(Row As Long, Column As String) As Long
func (g *GuiGridView) GetCellLeft(row int, column string) (int, error) {
	return g.CellLeft(row, column)
}

// GetCellListBoxCount 获取单元格列表框中的条目数
// 如果指定单元格中没有列表框（值列表/下拉列表），则抛出异常
func (g *GuiGridView) CellListBoxCount(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellListBoxCount", row, column)
	if err != nil {
		return 0, fmt.Errorf("获取单元格列表框数量失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("单元格列表框数量类型无效: %T", res)
	}

	return int(val), nil
}

// GetCellListBoxCount 返回指定单元格列表框中的条目数。
// API: Public Function GetCellListBoxCount(Row As Long, Column As String) As Long
func (g *GuiGridView) GetCellListBoxCount(row int, column string) (int, error) {
	return g.CellListBoxCount(row, column)
}

// GetCellListBoxCurIndex 获取当前选定的列表框条目的索引（0-based）
// 默认值（无选择）为 -1
func (g *GuiGridView) CellListBoxCurIndex(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellListBoxCurIndex", row, column)
	if err != nil {
		return -1, fmt.Errorf("获取单元格列表框当前索引失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	// 文档返回 String 类型，但应该是数字索引
	strVal := utils.VariantValueToString(res)
	if strVal == "" {
		return -1, nil
	}

	// 尝试解析为整数
	var intVal int
	_, err = fmt.Sscanf(strVal, "%d", &intVal)
	if err != nil {
		return -1, fmt.Errorf("解析列表框索引失败: %v", err)
	}

	return intVal, nil
}

// GetCellListBoxCurIndex 返回当前选定列表框条目的索引。
// API: Public Function GetCellListBoxCurIndex(Row As Long, Column As String) As Long
func (g *GuiGridView) GetCellListBoxCurIndex(row int, column string) (int, error) {
	return g.CellListBoxCurIndex(row, column)
}

// GetCellMaxLength 获取单元格的最大长度（字节数）
func (g *GuiGridView) CellMaxLength(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellMaxLength", row, column)
	if err != nil {
		return 0, fmt.Errorf("获取单元格最大长度失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("单元格最大长度类型无效: %T", res)
	}

	return int(val), nil
}

// GetCellMaxLength 返回指定单元格的最大长度。
// API: Public Function GetCellMaxLength(Row As Long, Column As String) As Long
func (g *GuiGridView) GetCellMaxLength(row int, column string) (int, error) {
	return g.CellMaxLength(row, column)
}

// GetCellState 获取单元格状态
// 可能值: Normal、Error、Warning、Info
func (g *GuiGridView) CellState(row int, column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellState", row, column)
	if err != nil {
		return "", fmt.Errorf("获取单元格状态失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetCellState 返回指定单元格的状态。
// API: Public Function GetCellState(Row As Long, Column As String) As String
func (g *GuiGridView) GetCellState(row int, column string) (string, error) {
	return g.CellState(row, column)
}

// GetCellTooltip 获取单元格的工具提示
func (g *GuiGridView) CellTooltip(row int, column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellTooltip", row, column)
	if err != nil {
		return "", fmt.Errorf("获取单元格工具提示失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetCellTooltip 返回指定单元格的工具提示。
// API: Public Function GetCellTooltip(Row As Long, Column As String) As String
func (g *GuiGridView) GetCellTooltip(row int, column string) (string, error) {
	return g.CellTooltip(row, column)
}

// GetCellTop 获取单元格顶部位置（客户端坐标）
func (g *GuiGridView) CellTop(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellTop", row, column)
	if err != nil {
		return 0, fmt.Errorf("获取单元格顶部位置失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("单元格顶部位置类型无效: %T", res)
	}

	return int(val), nil
}

// GetCellTop 返回指定单元格的顶部客户端坐标。
// API: Public Function GetCellTop(Row As Long, Column As String) As Long
func (g *GuiGridView) GetCellTop(row int, column string) (int, error) {
	return g.CellTop(row, column)
}

// GetCellType 获取单元格类型
// 可能值: Normal、Button、Checkbox、ValueList、RadioButton
func (g *GuiGridView) CellType(row int, column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellType", row, column)
	if err != nil {
		return "", fmt.Errorf("获取单元格类型失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetCellType 返回指定单元格的类型。
// API: Public Function GetCellType(Row As Long, Column As String) As String
func (g *GuiGridView) GetCellType(row int, column string) (string, error) {
	return g.CellType(row, column)
}

// GetCellValue 获取单元格值（字符串）
func (g *GuiGridView) CellValue(row int, column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellValue", row, column)
	if err != nil {
		return "", fmt.Errorf("获取单元格值失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetCellValue 返回指定单元格的值。
// API: Public Function GetCellValue(Row As Long, Column As String) As String
func (g *GuiGridView) GetCellValue(row int, column string) (string, error) {
	return g.CellValue(row, column)
}

// GetCellWidth 获取单元格宽度（像素）
func (g *GuiGridView) CellWidth(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellWidth", row, column)
	if err != nil {
		return 0, fmt.Errorf("获取单元格宽度失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("单元格宽度类型无效: %T", res)
	}

	return int(val), nil
}

// GetCellWidth 返回指定单元格的像素宽度。
// API: Public Function GetCellWidth(Row As Long, Column As String) As Long
func (g *GuiGridView) GetCellWidth(row int, column string) (int, error) {
	return g.CellWidth(row, column)
}

// GetColorInfo 获取颜色的描述信息
// color: 颜色标识符（从 GetCellColor 获取）
func (g *GuiGridView) ColorInfo(color int) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColorInfo", color)
	if err != nil {
		return "", fmt.Errorf("获取颜色信息失败 [颜色:%d]: %v", color, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetColorInfo 返回颜色标识符的描述信息。
// API: Public Function GetColorInfo(Color As Long) As String
func (g *GuiGridView) GetColorInfo(color int) (string, error) {
	return g.ColorInfo(color)
}

// GetColumnDataType 获取列的数据类型（根据 XML Schema 标准的内置数据类型）
func (g *GuiGridView) ColumnDataType(column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnDataType", column)
	if err != nil {
		return "", fmt.Errorf("获取列数据类型失败 [列:%s]: %v", column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetColumnDataType 返回列的数据类型。
// API: Public Function GetColumnDataType(Column As String) As String
func (g *GuiGridView) GetColumnDataType(column string) (string, error) {
	return g.ColumnDataType(column)
}

// GetColumnOperationType 获取列应用的数学操作类型
// 可能值: None、Mean、Minimum、Maximum
func (g *GuiGridView) ColumnOperationType(column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnOperationType", column)
	if err != nil {
		return "", fmt.Errorf("获取列操作类型失败 [列:%s]: %v", column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetColumnOperationType 返回列应用的数学操作类型。
// API: Public Function GetColumnOperationType(Column As String) As String
func (g *GuiGridView) GetColumnOperationType(column string) (string, error) {
	return g.ColumnOperationType(column)
}

// GetColumnPosition 获取列在屏幕上显示的位置（从1开始）
func (g *GuiGridView) ColumnPosition(column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnPosition", column)
	if err != nil {
		return 0, fmt.Errorf("获取列位置失败 [列:%s]: %v", column, err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("列位置类型无效: %T", res)
	}

	return int(val), nil
}

// GetColumnPosition 返回列在屏幕上显示的位置。
// API: Public Function GetColumnPosition(Column As String) As Long
func (g *GuiGridView) GetColumnPosition(column string) (int, error) {
	return g.ColumnPosition(column)
}

// GetColumnSortType 获取列的排序类型
// 可能值: None、Ascending、Descending
func (g *GuiGridView) ColumnSortType(column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnSortType", column)
	if err != nil {
		return "", fmt.Errorf("获取列排序类型失败 [列:%s]: %v", column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetColumnSortType 返回列的排序类型。
// API: Public Function GetColumnSortType(Column As String) As String
func (g *GuiGridView) GetColumnSortType(column string) (string, error) {
	return g.ColumnSortType(column)
}

// GetColumnTitles 获取列标题的字符串集合
// 控件根据列宽选择合适的标题
func (g *GuiGridView) ColumnTitles(column string) (*GuiCollection, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnTitles", column)
	if err != nil {
		return nil, fmt.Errorf("获取列标题失败 [列:%s]: %v", column, err)
	}

	locator, ok := res.(*utils.ComLocator)
	if !ok || locator == nil {
		return nil, fmt.Errorf("列标题集合对象为空")
	}

	return newGuiCollectionFromCOMRef(locator), nil
}

// GetColumnTitles 返回列标题集合。
// API: Public Function GetColumnTitles(Column As String) As GuiCollection
func (g *GuiGridView) GetColumnTitles(column string) (*GuiCollection, error) {
	return g.ColumnTitles(column)
}

// GetColumnTooltip 获取列的工具提示
func (g *GuiGridView) ColumnTooltip(column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnTooltip", column)
	if err != nil {
		return "", fmt.Errorf("获取列工具提示失败 [列:%s]: %v", column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetColumnTooltip 返回列的工具提示。
// API: Public Function GetColumnTooltip(Column As String) As String
func (g *GuiGridView) GetColumnTooltip(column string) (string, error) {
	return g.ColumnTooltip(column)
}

// GetColumnTotalType 获取列的总计类型
// 可能值: None、Total、Subtotal
func (g *GuiGridView) ColumnTotalType(column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnTotalType", column)
	if err != nil {
		return "", fmt.Errorf("获取列总计类型失败 [列:%s]: %v", column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetColumnTotalType 返回列的总计类型。
// API: Public Function GetColumnTotalType(Column As String) As String
func (g *GuiGridView) GetColumnTotalType(column string) (string, error) {
	return g.ColumnTotalType(column)
}

// GetDisplayedColumnTitle 获取当前显示的列标题
// 此文本是 GetColumnTitles 返回的集合中的一个值
func (g *GuiGridView) DisplayedColumnTitle(column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetDisplayedColumnTitle", column)
	if err != nil {
		return "", fmt.Errorf("获取显示列标题失败 [列:%s]: %v", column, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetDisplayedColumnTitle 返回当前显示的列标题。
// API: Public Function GetDisplayedColumnTitle(Column As String) As String
func (g *GuiGridView) GetDisplayedColumnTitle(column string) (string, error) {
	return g.DisplayedColumnTitle(column)
}

// GetRowTotalLevel 获取行的级别
func (g *GuiGridView) RowTotalLevel(row int) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetRowTotalLevel", row)
	if err != nil {
		return 0, fmt.Errorf("获取行级别失败 [行:%d]: %v", row, err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("行级别类型无效: %T", res)
	}

	return int(val), nil
}

// GetRowTotalLevel 返回指定行的总计层级。
// API: Public Function GetRowTotalLevel(Row As Long) As Long
func (g *GuiGridView) GetRowTotalLevel(row int) (int, error) {
	return g.RowTotalLevel(row)
}

// GetSymbolInfo 获取单元格中符号的描述信息
func (g *GuiGridView) SymbolInfo(symbol string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetSymbolInfo", symbol)
	if err != nil {
		return "", fmt.Errorf("获取符号信息失败 [符号:%s]: %v", symbol, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetSymbolInfo 返回符号的描述信息。
// API: Public Function GetSymbolInfo(Symbol As String) As String
func (g *GuiGridView) GetSymbolInfo(symbol string) (string, error) {
	return g.SymbolInfo(symbol)
}

// GetToolbarButtonChecked 检查工具栏按钮是否被选中（按下）
func (g *GuiGridView) ToolbarButtonChecked(buttonPos int) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetToolbarButtonChecked", buttonPos)
	if err != nil {
		return false, fmt.Errorf("获取工具栏按钮选中状态失败 [位置:%d]: %v", buttonPos, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("工具栏按钮选中状态类型无效: %T", res)
	}

	return val != 0, nil
}

// GetToolbarButtonChecked 返回工具栏按钮是否被选中。
// API: Public Function GetToolbarButtonChecked(ButtonPos As Long) As Byte
func (g *GuiGridView) GetToolbarButtonChecked(buttonPos int) (bool, error) {
	return g.ToolbarButtonChecked(buttonPos)
}

// GetToolbarButtonEnabled 检查工具栏按钮是否可以按下
func (g *GuiGridView) ToolbarButtonEnabled(buttonPos int) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetToolbarButtonEnabled", buttonPos)
	if err != nil {
		return false, fmt.Errorf("获取工具栏按钮启用状态失败 [位置:%d]: %v", buttonPos, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("工具栏按钮启用状态类型无效: %T", res)
	}

	return val != 0, nil
}

// GetToolbarButtonEnabled 返回工具栏按钮是否启用。
// API: Public Function GetToolbarButtonEnabled(ButtonPos As Long) As Byte
func (g *GuiGridView) GetToolbarButtonEnabled(buttonPos int) (bool, error) {
	return g.ToolbarButtonEnabled(buttonPos)
}

// GetToolbarButtonIcon 获取指定工具栏按钮的图标名称
func (g *GuiGridView) ToolbarButtonIcon(buttonPos int) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetToolbarButtonIcon", buttonPos)
	if err != nil {
		return "", fmt.Errorf("获取工具栏按钮图标失败 [位置:%d]: %v", buttonPos, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetToolbarButtonIcon 返回工具栏按钮图标名称。
// API: Public Function GetToolbarButtonIcon(ButtonPos As Long) As String
func (g *GuiGridView) GetToolbarButtonIcon(buttonPos int) (string, error) {
	return g.ToolbarButtonIcon(buttonPos)
}

// GetToolbarButtonId 获取指定工具栏按钮的ID（ABAP数据字典中定义）
func (g *GuiGridView) ToolbarButtonId(buttonPos int) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetToolbarButtonId", buttonPos)
	if err != nil {
		return "", fmt.Errorf("获取工具栏按钮ID失败 [位置:%d]: %v", buttonPos, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetToolbarButtonId 返回工具栏按钮 ID。
// API: Public Function GetToolbarButtonId(ButtonPos As Long) As String
func (g *GuiGridView) GetToolbarButtonId(buttonPos int) (string, error) {
	return g.ToolbarButtonId(buttonPos)
}

// GetToolbarButtonText 获取指定工具栏按钮的文本
func (g *GuiGridView) ToolbarButtonText(buttonPos int) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetToolbarButtonText", buttonPos)
	if err != nil {
		return "", fmt.Errorf("获取工具栏按钮文本失败 [位置:%d]: %v", buttonPos, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetToolbarButtonText 返回工具栏按钮文本。
// API: Public Function GetToolbarButtonText(ButtonPos As Long) As String
func (g *GuiGridView) GetToolbarButtonText(buttonPos int) (string, error) {
	return g.ToolbarButtonText(buttonPos)
}

// GetToolbarButtonTooltip 获取指定工具栏按钮的工具提示
func (g *GuiGridView) ToolbarButtonTooltip(buttonPos int) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetToolbarButtonTooltip", buttonPos)
	if err != nil {
		return "", fmt.Errorf("获取工具栏按钮工具提示失败 [位置:%d]: %v", buttonPos, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetToolbarButtonTooltip 返回工具栏按钮工具提示。
// API: Public Function GetToolbarButtonTooltip(ButtonPos As Long) As String
func (g *GuiGridView) GetToolbarButtonTooltip(buttonPos int) (string, error) {
	return g.ToolbarButtonTooltip(buttonPos)
}

// GetToolbarButtonType 获取指定工具栏按钮的类型
// 可能值: Button、ButtonAndMenu、Menu、Separator、Group、CheckBox
func (g *GuiGridView) ToolbarButtonType(buttonPos int) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetToolbarButtonType", buttonPos)
	if err != nil {
		return "", fmt.Errorf("获取工具栏按钮类型失败 [位置:%d]: %v", buttonPos, err)
	}

	return utils.VariantValueToString(res), nil
}

// GetToolbarButtonType 返回工具栏按钮类型。
// API: Public Function GetToolbarButtonType(ButtonPos As Long) As String
func (g *GuiGridView) GetToolbarButtonType(buttonPos int) (string, error) {
	return g.ToolbarButtonType(buttonPos)
}

// ToolbarButtonCount returns the number of toolbar buttons including separators.
func (g *GuiGridView) ToolbarButtonCount() (int, error) {
	res, err := utils.GetPropertyValue(g.comObj, "ToolbarButtonCount")
	if err != nil {
		return 0, fmt.Errorf("get ToolbarButtonCount failed: %v", err)
	}
	count, err := utils.ToInt32(res)
	if err != nil {
		return 0, fmt.Errorf("ToolbarButtonCount type invalid: %w", err)
	}
	return int(count), nil
}

// CurrentContextMenu returns the currently open context menu for this grid.
func (g *GuiGridView) CurrentContextMenu() (*GuiContextMenu, error) {
	res, err := utils.GetPropertyValue(g.comObj, "CurrentContextMenu")
	if err != nil {
		return nil, fmt.Errorf("get CurrentContextMenu failed: %v", err)
	}
	if res == nil {
		return nil, nil
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("CurrentContextMenu is not a COM object")
	}
	return newGuicontextMenuFromCOMRef(locator), nil
}

// GetToolbarFocusButton 获取具有焦点的工具栏按钮位置
// 如果工具栏中没有按钮具有焦点，返回 -1
func (g *GuiGridView) ToolbarFocusButton() (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetToolbarFocusButton")
	if err != nil {
		return -1, fmt.Errorf("获取工具栏焦点按钮失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return -1, fmt.Errorf("工具栏焦点按钮类型无效: %T", res)
	}

	return int(val), nil
}

// HasCellF4Help 检查单元格是否有F4帮助
func (g *GuiGridView) HasCellF4Help(row int, column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "HasCellF4Help", row, column)
	if err != nil {
		return false, fmt.Errorf("检查单元格F4帮助失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("单元格F4帮助状态类型无效: %T", res)
	}

	return val != 0, nil
}

// HistoryCurEntry 获取指定单元格中当前选定的历史列表条目的文本
// 注意：只能从外部程序（如JAWS）使用此方法，因为脚本访问SAP GUI时历史列表会折叠
func (g *GuiGridView) HistoryCurEntry(row int, column string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "HistoryCurEntry", row, column)
	if err != nil {
		return "", fmt.Errorf("获取历史列表当前条目失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	return utils.VariantValueToString(res), nil
}

// HistoryCurIndex 获取指定单元格中当前选定的历史列表条目的索引（0-based）
// 默认值（无选择）为 -1
func (g *GuiGridView) HistoryCurIndex(row int, column string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "HistoryCurIndex", row, column)
	if err != nil {
		return -1, fmt.Errorf("获取历史列表当前索引失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return -1, fmt.Errorf("历史列表当前索引类型无效: %T", res)
	}

	return int(val), nil
}

// HistoryIsActive 检查指定单元格的输入历史列表是否打开
// 注意：只能从外部程序（如JAWS）使用此方法，因为脚本访问SAP GUI时历史列表会折叠
func (g *GuiGridView) HistoryIsActive(row int, column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "HistoryIsActive", row, column)
	if err != nil {
		return false, fmt.Errorf("检查历史列表活动状态失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("历史列表活动状态类型无效: %T", res)
	}

	return val != 0, nil
}

// HistoryList 获取指定单元格的输入历史条目列表作为 GuiCollection
// 注意：历史列表的值取决于单元格中的当前值
func (g *GuiGridView) HistoryList(row int, column string) (*GuiCollection, error) {
	res, err := utils.CallMethodValue(g.comObj, "HistoryList", row, column)
	if err != nil {
		return nil, fmt.Errorf("获取历史列表失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	locator, ok := res.(*utils.ComLocator)
	if !ok || locator == nil {
		return nil, fmt.Errorf("历史列表集合对象为空")
	}

	return newGuiCollectionFromCOMRef(locator), nil
}

// InsertRows 插入新行
// rows: 逗号分隔的行索引字符串，例如 "3,5-8,14,15"
// 对于单个索引，将在该索引处插入新行，旧行下移一行
// 如果插入索引范围，则所有新行作为一个块插入，位于任何旧行之前
func (g *GuiGridView) InsertRows(rows string) error {
	err := utils.CallVoidMethod(g.comObj, "InsertRows", rows)
	if err != nil {
		return fmt.Errorf("插入行失败 [%s]: %v", rows, err)
	}
	return nil
}

// IsCellHotspot 检查单元格是否为链接
func (g *GuiGridView) IsCellHotspot(row int, column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsCellHotspot", row, column)
	if err != nil {
		return false, fmt.Errorf("检查单元格热点失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("单元格热点状态类型无效: %T", res)
	}

	return val != 0, nil
}

// IsCellSymbol 检查单元格中的文本是否以 SAP 符号字体显示
func (g *GuiGridView) IsCellSymbol(row int, column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsCellSymbol", row, column)
	if err != nil {
		return false, fmt.Errorf("检查单元格符号字体失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("单元格符号字体状态类型无效: %T", res)
	}

	return val != 0, nil
}

// IsCellTotalExpander 检查单元格是否包含总计展开按钮
func (g *GuiGridView) IsCellTotalExpander(row int, column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsCellTotalExpander", row, column)
	if err != nil {
		return false, fmt.Errorf("检查单元格总计展开按钮失败 [行:%d, 列:%s]: %v", row, column, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("单元格总计展开按钮状态类型无效: %T", res)
	}

	return val != 0, nil
}

// IsColumnFiltered 检查列是否应用了筛选器
func (g *GuiGridView) IsColumnFiltered(column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsColumnFiltered", column)
	if err != nil {
		return false, fmt.Errorf("检查列筛选状态失败 [列:%s]: %v", column, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("列筛选状态类型无效: %T", res)
	}

	return val != 0, nil
}

// IsColumnKey 检查列是否标记为关键列
func (g *GuiGridView) IsColumnKey(column string) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsColumnKey", column)
	if err != nil {
		return false, fmt.Errorf("检查列关键状态失败 [列:%s]: %v", column, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("列关键状态类型无效: %T", res)
	}

	return val != 0, nil
}

// IsTotalRowExpanded 检查包含展开按钮的行当前是否已展开
func (g *GuiGridView) IsTotalRowExpanded(row int) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsTotalRowExpanded", row)
	if err != nil {
		return false, fmt.Errorf("检查总计行展开状态失败 [行:%d]: %v", row, err)
	}

	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		if boolVal, ok := utils.VariantAs[bool](res); ok {
			return boolVal, nil
		}
		if intVal, ok := utils.VariantAs[int32](res); ok {
			return intVal != 0, nil
		}
		return false, fmt.Errorf("总计行展开状态类型无效: %T", res)
	}

	return val != 0, nil
}

// ModifyCell 修改单元格的值
// 如果行和列标识一个有效的可编辑单元格，并且值对该单元格具有有效类型，则更改单元格的值
func (g *GuiGridView) ModifyCell(row int, column, value string) error {
	err := utils.CallVoidMethod(g.comObj, "ModifyCell", row, column, value)
	if err != nil {
		return fmt.Errorf("修改单元格值失败 [行:%d, 列:%s, 值:%s]: %v", row, column, value, err)
	}
	return nil
}

// ModifyCheckBox 修改单元格中复选框的状态
// 如果行和列标识一个包含复选框的有效可编辑单元格，则更改单元格的值
func (g *GuiGridView) ModifyCheckBox(row int, column string, checked bool) error {
	err := utils.CallVoidMethod(g.comObj, "ModifyCheckBox", row, column, checked)
	if err != nil {
		return fmt.Errorf("修改复选框状态失败 [行:%d, 列:%s, 选中:%v]: %v", row, column, checked, err)
	}
	return nil
}

// MoveRows 移动行
// 将索引大于等于 fromRow 到索引小于等于 toRow 的行移动到 destRow 的位置
func (g *GuiGridView) MoveRows(fromRow, toRow, destRow int) error {
	err := utils.CallVoidMethod(g.comObj, "MoveRows", fromRow, toRow, destRow)
	if err != nil {
		return fmt.Errorf("移动行失败 [从:%d, 到:%d, 目标:%d]: %v", fromRow, toRow, destRow, err)
	}
	return nil
}

// PressButton 模拟按下指定单元格中的按钮
// 如果单元格不包含按钮或不存在，将引发异常
func (g *GuiGridView) PressButton(row int, column string) error {
	err := utils.CallVoidMethod(g.comObj, "PressButton", row, column)
	if err != nil {
		return fmt.Errorf("按下按钮失败 [行:%d, 列:%s]: %v", row, column, err)
	}
	return nil
}

// PressButtonCurrentCell 模拟按下当前单元格中的按钮
// 如果单元格不包含按钮，将引发异常
func (g *GuiGridView) PressButtonCurrentCell() error {
	err := utils.CallVoidMethod(g.comObj, "PressButtonCurrentCell")
	if err != nil {
		return fmt.Errorf("按下当前单元格按钮失败: %v", err)
	}
	return nil
}

// PressColumnHeader 模拟单击列标题
// 如果参数标识有效的列，则模拟鼠标单击列标题，否则引发异常
func (g *GuiGridView) PressColumnHeader(column string) error {
	err := utils.CallVoidMethod(g.comObj, "PressColumnHeader", column)
	if err != nil {
		return fmt.Errorf("按下列标题失败 [列:%s]: %v", column, err)
	}
	return nil
}

// PressEnter 模拟按下 Enter 键
func (g *GuiGridView) PressEnter() error {
	err := utils.CallVoidMethod(g.comObj, "PressEnter")
	if err != nil {
		return fmt.Errorf("按下Enter键失败: %v", err)
	}
	return nil
}

// PressF1 模拟按下 F1 键（焦点在网格视图上时）
func (g *GuiGridView) PressF1() error {
	err := utils.CallVoidMethod(g.comObj, "PressF1")
	if err != nil {
		return fmt.Errorf("按下F1键失败: %v", err)
	}
	return nil
}

// PressF4 模拟按下 F4 键
func (g *GuiGridView) PressF4() error {
	err := utils.CallVoidMethod(g.comObj, "PressF4")
	if err != nil {
		return fmt.Errorf("按下F4键失败: %v", err)
	}
	return nil
}

// PressToolbarButton 模拟单击网格视图工具栏中的按钮
func (g *GuiGridView) PressToolbarButton(id string) error {
	err := utils.CallVoidMethod(g.comObj, "PressToolbarButton", id)
	if err != nil {
		return fmt.Errorf("按下工具栏按钮失败 [ID:%s]: %v", id, err)
	}
	return nil
}

// PressToolbarContextButton 模拟打开网格视图工具栏的上下文菜单
func (g *GuiGridView) PressToolbarContextButton(id string) error {
	err := utils.CallVoidMethod(g.comObj, "PressToolbarContextButton", id)
	if err != nil {
		return fmt.Errorf("按下工具栏上下文按钮失败 [ID:%s]: %v", id, err)
	}
	return nil
}

// PressTotalRow 按下总计行按钮（展开或折叠分组行）
// 如果选定的单元格不是总计行单元格，将引发异常
func (g *GuiGridView) PressTotalRow(row int, column string) error {
	err := utils.CallVoidMethod(g.comObj, "PressTotalRow", row, column)
	if err != nil {
		return fmt.Errorf("按下总计行按钮失败 [行:%d, 列:%s]: %v", row, column, err)
	}
	return nil
}

// PressTotalRowCurrentCell 按下当前单元格的总计行按钮
func (g *GuiGridView) PressTotalRowCurrentCell() error {
	err := utils.CallVoidMethod(g.comObj, "PressTotalRowCurrentCell")
	if err != nil {
		return fmt.Errorf("按下当前单元格总计行按钮失败: %v", err)
	}
	return nil
}

// SelectAll 选择整个网格内容（即所有行和所有列）
func (g *GuiGridView) SelectAll() error {
	err := utils.CallVoidMethod(g.comObj, "SelectAll")
	if err != nil {
		return fmt.Errorf("全选失败: %v", err)
	}
	return nil
}

// SelectColumn 将指定列添加到选定列的集合中
func (g *GuiGridView) SelectColumn(column string) error {
	err := utils.CallVoidMethod(g.comObj, "SelectColumn", column)
	if err != nil {
		return fmt.Errorf("选择列失败 [列:%s]: %v", column, err)
	}
	return nil
}

// SelectionChanged 通知服务器选择已更改
func (g *GuiGridView) SelectionChanged() error {
	err := utils.CallVoidMethod(g.comObj, "SelectionChanged")
	if err != nil {
		return fmt.Errorf("通知选择更改失败: %v", err)
	}
	return nil
}

// SelectToolbarMenuItem 模拟从网格视图工具栏的上下文菜单中选择项目
// 参数应为项目的功能代码
func (g *GuiGridView) SelectToolbarMenuItem(id string) error {
	err := utils.CallVoidMethod(g.comObj, "SelectToolbarMenuItem", id)
	if err != nil {
		return fmt.Errorf("选择工具栏菜单项失败 [ID:%s]: %v", id, err)
	}
	return nil
}

// SetColumnWidth 设置列的宽度（以字符为单位）
// 对于比例字体，这指的是平均字符的宽度
func (g *GuiGridView) SetColumnWidth(column string, width int) error {
	err := utils.CallVoidMethod(g.comObj, "SetColumnWidth", column, width)
	if err != nil {
		return fmt.Errorf("设置列宽失败 [列:%s, 宽度:%d]: %v", column, width, err)
	}
	return nil
}

// SetCurrentCell 将指定单元格设置为当前单元格
// 如果行和列标识一个有效的单元格，则该单元格成为当前单元格
func (g *GuiGridView) SetCurrentCell(row int, column string) error {
	err := utils.CallVoidMethod(g.comObj, "SetCurrentCell", row, column)
	if err != nil {
		return fmt.Errorf("设置当前单元格失败 [行:%d, 列:%s]: %v", row, column, err)
	}
	return nil
}

// TriggerModified 通知服务器单元格有多个更改
// 通常在多次调用 ModifyCell 后调用此方法
func (g *GuiGridView) TriggerModified() error {
	err := utils.CallVoidMethod(g.comObj, "TriggerModified")
	if err != nil {
		return fmt.Errorf("触发修改通知失败: %v", err)
	}
	return nil
}

// --- GuiGridView 属性访问方法 ---

// ColumnCount 获取控件中的列数（只读属性）
func (g *GuiGridView) ColumnCount() (int, error) {
	res, err := utils.GetPropertyValue(g.comObj, "ColumnCount")
	if err != nil {
		return 0, fmt.Errorf("获取列数失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("列数类型无效: %T", res)
	}

	return int(val), nil
}

// ColumnOrder 获取当前显示顺序的列标识符集合（读写属性）
func (g *GuiGridView) ColumnOrder() (*GuiCollection, error) {
	res, err := utils.GetPropertyValue(g.comObj, "ColumnOrder")
	if err != nil {
		return nil, fmt.Errorf("获取列顺序失败: %v", err)
	}

	locator, ok := res.(*utils.ComLocator)
	if !ok || locator == nil {
		return nil, fmt.Errorf("列顺序集合对象为空")
	}

	return newGuiCollectionFromCOMRef(locator), nil
}

// SetColumnOrder 设置列顺序
func (g *GuiGridView) SetColumnOrder(collection *GuiCollection) error {
	err := utils.PutVoidProperty(g.comObj, "ColumnOrder", collection.comObj)
	if err != nil {
		return fmt.Errorf("设置列顺序失败: %v", err)
	}
	return nil
}

// CurrentCellColumn 获取或设置当前单元格的列标识符（读写属性）
func (g *GuiGridView) CurrentCellColumn() (string, error) {
	res, err := utils.GetPropertyValue(g.comObj, "CurrentCellColumn")
	if err != nil {
		return "", fmt.Errorf("获取当前单元格列失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// SetCurrentCellColumn 设置当前单元格的列标识符
func (g *GuiGridView) SetCurrentCellColumn(column string) error {
	err := utils.PutVoidProperty(g.comObj, "CurrentCellColumn", column)
	if err != nil {
		return fmt.Errorf("设置当前单元格列失败 [列:%s]: %v", column, err)
	}
	return nil
}

// CurrentCellRow 获取或设置当前单元格的行索引（读写属性）
// 行索引范围从0到行数减1，-1表示标题行
func (g *GuiGridView) CurrentCellRow() (int, error) {
	res, err := utils.GetPropertyValue(g.comObj, "CurrentCellRow")
	if err != nil {
		return -1, fmt.Errorf("获取当前单元格行失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return -1, fmt.Errorf("当前单元格行类型无效: %T", res)
	}

	return int(val), nil
}

// SetCurrentCellRow 设置当前单元格的行索引
func (g *GuiGridView) SetCurrentCellRow(row int) error {
	err := utils.PutVoidProperty(g.comObj, "CurrentCellRow", row)
	if err != nil {
		return fmt.Errorf("设置当前单元格行失败 [行:%d]: %v", row, err)
	}
	return nil
}

// FirstVisibleColumn 获取或设置滚动区域中第一个可见列（读写属性）
// 忽略固定列
func (g *GuiGridView) FirstVisibleColumn() (string, error) {
	res, err := utils.GetPropertyValue(g.comObj, "FirstVisibleColumn")
	if err != nil {
		return "", fmt.Errorf("获取第一个可见列失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// SetFirstVisibleColumn 设置第一个可见列
func (g *GuiGridView) SetFirstVisibleColumn(column string) error {
	err := utils.PutVoidProperty(g.comObj, "FirstVisibleColumn", column)
	if err != nil {
		return fmt.Errorf("设置第一个可见列失败 [列:%s]: %v", column, err)
	}
	return nil
}

// FirstVisibleRow 获取或设置网格中第一个可见行的索引（读写属性）
func (g *GuiGridView) FirstVisibleRow() (int, error) {
	res, err := utils.GetPropertyValue(g.comObj, "FirstVisibleRow")
	if err != nil {
		return 0, fmt.Errorf("获取第一个可见行失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("第一个可见行类型无效: %T", res)
	}

	return int(val), nil
}

// SetFirstVisibleRow 设置第一个可见行
func (g *GuiGridView) SetFirstVisibleRow(row int) error {
	err := utils.PutVoidProperty(g.comObj, "FirstVisibleRow", row)
	if err != nil {
		return fmt.Errorf("设置第一个可见行失败 [行:%d]: %v", row, err)
	}
	return nil
}

// FrozenColumnCount 获取排除在水平滚动之外的列数（只读属性）
func (g *GuiGridView) FrozenColumnCount() (int, error) {
	res, err := utils.GetPropertyValue(g.comObj, "FrozenColumnCount")
	if err != nil {
		return 0, fmt.Errorf("获取冻结列数失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("冻结列数类型无效: %T", res)
	}

	return int(val), nil
}

// RowCount 获取控件中的行数（只读属性）
func (g *GuiGridView) RowCount() (int, error) {
	res, err := utils.GetPropertyValue(g.comObj, "RowCount")
	if err != nil {
		return 0, fmt.Errorf("获取行数失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("行数类型无效: %T", res)
	}

	return int(val), nil
}

// VisibleRowCount 获取网格中可见行数（只读属性）
func (g *GuiGridView) VisibleRowCount() (int, error) {
	res, err := utils.GetPropertyValue(g.comObj, "VisibleRowCount")
	if err != nil {
		return 0, fmt.Errorf("获取可见行数失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("可见行数类型无效: %T", res)
	}

	return int(val), nil
}

// SelectedCells 获取或设置选定单元格的集合（读写属性）
// 集合包含格式为"<行索引>,<列标识符>"的字符串，例如 "0,CARRID"
func (g *GuiGridView) SelectedCells() (*GuiCollection, error) {
	res, err := utils.GetPropertyValue(g.comObj, "SelectedCells")
	if err != nil {
		return nil, fmt.Errorf("获取选定单元格失败: %v", err)
	}

	locator, ok := res.(*utils.ComLocator)
	if !ok || locator == nil {
		return nil, fmt.Errorf("选定单元格集合对象为空")
	}

	return newGuiCollectionFromCOMRef(locator), nil
}

// SetSelectedCells 设置选定单元格的集合
func (g *GuiGridView) SetSelectedCells(collection *GuiCollection) error {
	err := utils.PutVoidProperty(g.comObj, "SelectedCells", collection.comObj)
	if err != nil {
		return fmt.Errorf("设置选定单元格失败: %v", err)
	}
	return nil
}

// SelectedColumns 获取或设置选定列的集合（读写属性）
func (g *GuiGridView) SelectedColumns() (*GuiCollection, error) {
	res, err := utils.GetPropertyValue(g.comObj, "SelectedColumns")
	if err != nil {
		return nil, fmt.Errorf("获取选定列失败: %v", err)
	}

	locator, ok := res.(*utils.ComLocator)
	if !ok || locator == nil {
		return nil, fmt.Errorf("选定列集合对象为空")
	}

	return newGuiCollectionFromCOMRef(locator), nil
}

// SetSelectedColumns 设置选定列的集合
func (g *GuiGridView) SetSelectedColumns(collection *GuiCollection) error {
	err := utils.PutVoidProperty(g.comObj, "SelectedColumns", collection.comObj)
	if err != nil {
		return fmt.Errorf("设置选定列失败: %v", err)
	}
	return nil
}

// SelectedRows 获取或设置选定行的字符串（读写属性）
// 字符串是逗号分隔的行索引数字或索引范围，例如 "1,2,4-8,10"
func (g *GuiGridView) SelectedRows() (string, error) {
	res, err := utils.GetPropertyValue(g.comObj, "SelectedRows")
	if err != nil {
		return "", fmt.Errorf("获取选定行失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// SetSelectedRows 设置选定行
func (g *GuiGridView) SetSelectedRows(rows string) error {
	err := utils.PutVoidProperty(g.comObj, "SelectedRows", rows)
	if err != nil {
		return fmt.Errorf("设置选定行失败 [%s]: %v", rows, err)
	}
	return nil
}

// SelectionMode 获取选择模式（只读属性）
// 可能值: RowsAndColumns, ListboxSingle, ListboxMultiple, Free
func (g *GuiGridView) SelectionMode() (string, error) {
	res, err := utils.GetPropertyValue(g.comObj, "SelectionMode")
	if err != nil {
		return "", fmt.Errorf("获取选择模式失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// Title 获取网格标题（只读属性）
func (g *GuiGridView) Title() (string, error) {
	res, err := utils.GetPropertyValue(g.comObj, "Title")
	if err != nil {
		return "", fmt.Errorf("获取标题失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}
