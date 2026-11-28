package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiApoGrid APO 网格控件
// GuiApoGrid extends GuiShell
// 类型前缀: apo
// 描述: 为 SAP SCM 应用程序专门创建的控件，实现规划板，类似于 GuiGridView 控件
type GuiApoGrid struct {
	GuiShell
}

// CancelCut 取消剪切模式。
// API: Public Sub CancelCut()
func (g *GuiApoGrid) CancelCut() error {
	err := utils.CallVoidMethod(g.comObj, "CancelCut")
	return err
}

// ClearSelection 清除 APO 网格中的当前选择。
// API: Public Sub ClearSelection()
func (g *GuiApoGrid) ClearSelection() error {
	err := utils.CallVoidMethod(g.comObj, "ClearSelection")
	return err
}

// ContextMenu 请求指定单元格的上下文菜单。
// API: Public Sub ContextMenu(Column As Long, Row As Long)
func (g *GuiApoGrid) ContextMenu(column, row int32) error {
	err := utils.CallVoidMethod(g.comObj, "ContextMenu", column, row)
	return err
}

// Cut 剪切当前选择。
// API: Public Sub Cut()
func (g *GuiApoGrid) Cut() error {
	err := utils.CallVoidMethod(g.comObj, "Cut")
	return err
}

// DeselectCell 从选定单元格集合中移除指定单元格。
// API: Public Sub DeselectCell(Column As Long, Row As Long)
func (g *GuiApoGrid) DeselectCell(column, row int32) error {
	err := utils.CallVoidMethod(g.comObj, "DeselectCell", column, row)
	return err
}

// DeselectColumn 从选定列集合中移除指定列。
// API: Public Sub DeselectColumn(Column As Long)
func (g *GuiApoGrid) DeselectColumn(column int32) error {
	err := utils.CallVoidMethod(g.comObj, "DeselectColumn", column)
	return err
}

// DeselectRow 从选定行集合中移除指定行。
// API: Public Sub DeselectRow(Row As Long)
func (g *GuiApoGrid) DeselectRow(row int32) error {
	err := utils.CallVoidMethod(g.comObj, "DeselectRow", row)
	return err
}

// DoubleClickCell 模拟双击指定单元格。
// API: Public Sub DoubleClickCell(Column As Long, Row As Long)
func (g *GuiApoGrid) DoubleClickCell(column, row int32) error {
	err := utils.CallVoidMethod(g.comObj, "DoubleClickCell", column, row)
	return err
}

// GetBgdColorInfo 返回指定单元格的背景颜色信息。
// API: Public Function GetBgdColorInfo(Row As Long, Column As Long) As String
func (g *GuiApoGrid) GetBgdColorInfo(row, column int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetBgdColorInfo", row, column)
	if err != nil {
		return "", fmt.Errorf("GetBgdColorInfo failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetCellFormat 返回指定单元格的格式信息。
// API: Public Function GetCellFormat(Column As Long, Row As Long) As String
func (g *GuiApoGrid) GetCellFormat(column, row int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellFormat", column, row)
	if err != nil {
		return "", fmt.Errorf("GetCellFormat failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetFgdColorInfo 返回指定单元格的前景颜色信息。
// API: Public Function GetFgdColorInfo(Row As Long, Column As Long) As String
func (g *GuiApoGrid) GetFgdColorInfo(row, column int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetFgdColorInfo", row, column)
	if err != nil {
		return "", fmt.Errorf("GetFgdColorInfo failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetIconInfo 返回指定单元格的图标信息。
// API: Public Function GetIconInfo(Row As Long, Column As Long) As String
func (g *GuiApoGrid) GetIconInfo(row, column int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetIconInfo", row, column)
	if err != nil {
		return "", fmt.Errorf("GetIconInfo failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// IsCellSelected 返回指定单元格是否已选中。
// API: Public Function IsCellSelected(Column As Long, Row As Long) As Byte
func (g *GuiApoGrid) IsCellSelected(column, row int32) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsCellSelected", column, row)
	if err != nil {
		return false, fmt.Errorf("IsCellSelected failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsColSelected 返回指定列是否已选中。
// API: Public Function IsColSelected(col As Long) As Byte
func (g *GuiApoGrid) IsColSelected(column int32) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsColSelected", column)
	if err != nil {
		return false, fmt.Errorf("IsColSelected failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsRowSelected 返回指定行是否已选中。
// API: Public Function IsRowSelected(Row As Long) As Byte
func (g *GuiApoGrid) IsRowSelected(row int32) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "IsRowSelected", row)
	if err != nil {
		return false, fmt.Errorf("IsRowSelected failed: %v", err)
	}
	return utils.ToBool(res)
}

// Paste 将集合中的值粘贴到 APO 网格。
// API: Public Function Paste(CellValues As Object, ColumnCount As Long) As Long
func (g *GuiApoGrid) Paste(cellValues *GuiCollection, columnCount int32) (int32, error) {
	if cellValues == nil || cellValues.comObj == nil {
		return 0, fmt.Errorf("CellValues collection is nil")
	}
	res, err := utils.CallMethodValue(g.comObj, "Paste", cellValues.comObj, columnCount)
	if err != nil {
		return 0, fmt.Errorf("Paste failed: %v", err)
	}
	return utils.ToInt32(res)
}

// PressEnter 模拟按下 Enter 键。
// API: Public Sub PressEnter()
func (g *GuiApoGrid) PressEnter() error {
	err := utils.CallVoidMethod(g.comObj, "PressEnter")
	return err
}

// SelectCell 选择指定单元格。
// API: Public Sub SelectCell(Column As Long, Row As Long)
func (g *GuiApoGrid) SelectCell(column, row int32) error {
	err := utils.CallVoidMethod(g.comObj, "SelectCell", column, row)
	return err
}

// SelectColumn 选择指定列。
// API: Public Sub SelectColumn(Column As Long)
func (g *GuiApoGrid) SelectColumn(column int32) error {
	err := utils.CallVoidMethod(g.comObj, "SelectColumn", column)
	return err
}

// SelectRow 选择指定行。
// API: Public Sub SelectRow(Row As Long)
func (g *GuiApoGrid) SelectRow(row int32) error {
	err := utils.CallVoidMethod(g.comObj, "SelectRow", row)
	return err
}

// SetCellValue 设置指定单元格的值并返回 SAP GUI 返回文本。
// API: Public Function SetCellValue(Column As Long, Row As Long, Value As String) As String
func (g *GuiApoGrid) SetCellValue(column, row int32, value string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "SetCellValue", column, row, value)
	if err != nil {
		return "", fmt.Errorf("SetCellValue failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// ModifyCell 修改单元格
// row: 行号
// col: 列号
// value: 新值
func (g *GuiApoGrid) ModifyCell(row, col int32, value string) error {
	err := utils.CallVoidMethod(g.comObj, "ModifyCell", row, col, value)
	return err
}

// GetCell 获取单元格
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCell(row, col int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCell", row, col)
	if err != nil {
		return "", fmt.Errorf("GetCell failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetCellValue 获取单元格值
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellValue(row, col int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellValue", row, col)
	if err != nil {
		return "", fmt.Errorf("GetCellValue failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetCellChangeable 检查单元格是否可修改
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellChangeable(row, col int32) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellChangeable", row, col)
	if err != nil {
		return false, fmt.Errorf("GetCellChangeable failed: %v", err)
	}
	return utils.ToBool(res)
}

// GetCellCheckBoxChecked 检查单元格复选框是否选中
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellCheckBoxChecked(row, col int32) (bool, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellCheckBoxChecked", row, col)
	if err != nil {
		return false, fmt.Errorf("GetCellCheckBoxChecked failed: %v", err)
	}
	return utils.ToBool(res)
}

// GetCellColor 获取单元格颜色
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellColor(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellColor", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellColor failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellHeight 获取单元格高度（像素）
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellHeight(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellHeight", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellHeight failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellHotspotType 获取单元格热点类型
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellHotspotType(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellHotspotType", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellHotspotType failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellIcon 获取单元格图标
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellIcon(row, col int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellIcon", row, col)
	if err != nil {
		return "", fmt.Errorf("GetCellIcon failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetCellLeft 获取单元格左侧位置（客户区坐标）
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellLeft(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellLeft", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellLeft failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellListBoxCount 获取单元格列表框条目数
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellListBoxCount(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellListBoxCount", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellListBoxCount failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellListBoxCurIndex 获取单元格列表框当前索引（从 0 开始）
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellListBoxCurIndex(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellListBoxCurIndex", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellListBoxCurIndex failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellMaxLength 获取单元格最大长度
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellMaxLength(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellMaxLength", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellMaxLength failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellState 获取单元格状态
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellState(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellState", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellState failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellTooltip 获取单元格工具提示
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellTooltip(row, col int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellTooltip", row, col)
	if err != nil {
		return "", fmt.Errorf("GetCellTooltip failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetCellTop 获取单元格顶部位置（客户区坐标）
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellTop(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellTop", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellTop failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetCellType 获取单元格类型
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellType(row, col int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellType", row, col)
	if err != nil {
		return "", fmt.Errorf("GetCellType failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetCellWidth 获取单元格宽度（像素）
// row: 行号
// col: 列号
func (g *GuiApoGrid) GetCellWidth(row, col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetCellWidth", row, col)
	if err != nil {
		return 0, fmt.Errorf("GetCellWidth failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetColumnDataType 获取列数据类型
// col: 列号
func (g *GuiApoGrid) GetColumnDataType(col int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnDataType", col)
	if err != nil {
		return "", fmt.Errorf("GetColumnDataType failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetColumnOperationType 获取列操作类型
// col: 列号
func (g *GuiApoGrid) GetColumnOperationType(col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnOperationType", col)
	if err != nil {
		return 0, fmt.Errorf("GetColumnOperationType failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetColumnPosition 获取列在屏幕上的位置
// col: 列号
func (g *GuiApoGrid) GetColumnPosition(col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnPosition", col)
	if err != nil {
		return 0, fmt.Errorf("GetColumnPosition failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetColumnSortType 获取列排序类型
// col: 列号
func (g *GuiApoGrid) GetColumnSortType(col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnSortType", col)
	if err != nil {
		return 0, fmt.Errorf("GetColumnSortType failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetColumnTitles 获取列标题集合
func (g *GuiApoGrid) ColumnTitles() (*GuiCollection, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnTitles")
	if err != nil {
		return nil, fmt.Errorf("GetColumnTitles failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("GetColumnTitles result is not a ComLocator")
	}
	return NewGuiCollectionFromRef(locator), nil
}

// GetColumnTooltip 获取列工具提示
// col: 列号
func (g *GuiApoGrid) GetColumnTooltip(col int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnTooltip", col)
	if err != nil {
		return "", fmt.Errorf("GetColumnTooltip failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetColumnTotalType 获取列汇总类型
// col: 列号
func (g *GuiApoGrid) GetColumnTotalType(col int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnTotalType", col)
	if err != nil {
		return 0, fmt.Errorf("GetColumnTotalType failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetDisplayedColumnTitle 获取显示的列标题
// col: 列号
func (g *GuiApoGrid) GetDisplayedColumnTitle(col int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetDisplayedColumnTitle", col)
	if err != nil {
		return "", fmt.Errorf("GetDisplayedColumnTitle failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetRowTotalLevel 获取行汇总级别
// row: 行号
func (g *GuiApoGrid) GetRowTotalLevel(row int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetRowTotalLevel", row)
	if err != nil {
		return 0, fmt.Errorf("GetRowTotalLevel failed: %v", err)
	}
	return utils.ToInt32(res)
}

// InsertRows 插入行
// rows: 要插入的行索引，逗号分隔
func (g *GuiApoGrid) InsertRows(rows string) error {
	err := utils.CallVoidMethod(g.comObj, "InsertRows", rows)
	return err
}

// DeleteRows 删除行
// rows: 要删除的行索引，逗号分隔
func (g *GuiApoGrid) DeleteRows(rows string) error {
	err := utils.CallVoidMethod(g.comObj, "DeleteRows", rows)
	return err
}

// SelectAll 选择所有内容
func (g *GuiApoGrid) SelectAll() error {
	err := utils.CallVoidMethod(g.comObj, "SelectAll")
	return err
}

// UnselectAll 取消选择所有内容
func (g *GuiApoGrid) UnselectAll() error {
	err := utils.CallVoidMethod(g.comObj, "UnselectAll")
	return err
}

// SelectAllColumns 选择所有列
func (g *GuiApoGrid) SelectAllColumns() error {
	err := utils.CallVoidMethod(g.comObj, "SelectAllColumns")
	return err
}

// DeselectAllColumns 取消选择所有列
func (g *GuiApoGrid) DeselectAllColumns() error {
	err := utils.CallVoidMethod(g.comObj, "DeselectAllColumns")
	return err
}

// GetRowSize 获取行大小
// row: 行号
func (g *GuiApoGrid) GetRowSize(row int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetRowSize", row)
	if err != nil {
		return 0, fmt.Errorf("GetRowSize failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetColumnCol 获取列集合
// col: 列号
func (g *GuiApoGrid) GetColumnCol(col int32) (*GuiCollection, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnCol", col)
	if err != nil {
		return nil, fmt.Errorf("GetColumnCol failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("GetColumnCol result is not a ComLocator")
	}
	return NewGuiCollectionFromRef(locator), nil
}

// GetColumnHeaders 获取列标题集合
func (g *GuiApoGrid) ColumnHeaders() (*GuiCollection, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnHeaders")
	if err != nil {
		return nil, fmt.Errorf("GetColumnHeaders failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("GetColumnHeaders result is not a ComLocator")
	}
	return NewGuiCollectionFromRef(locator), nil
}

// GetColumnIndexFromName 从列名获取列索引
// name: 列名
func (g *GuiApoGrid) GetColumnIndexFromName(name string) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnIndexFromName", name)
	if err != nil {
		return 0, fmt.Errorf("GetColumnIndexFromName failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetColumnNames 获取列名集合
func (g *GuiApoGrid) ColumnNames() (*GuiCollection, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnNames")
	if err != nil {
		return nil, fmt.Errorf("GetColumnNames failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("GetColumnNames result is not a ComLocator")
	}
	return NewGuiCollectionFromRef(locator), nil
}

// GetColumnTitleFromName 从列名获取列标题
// name: 列名
func (g *GuiApoGrid) GetColumnTitleFromName(name string) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetColumnTitleFromName", name)
	if err != nil {
		return "", fmt.Errorf("GetColumnTitleFromName failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetHierarchyLevel 获取层级级别
// row: 行号
func (g *GuiApoGrid) GetHierarchyLevel(row int32) (int32, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetHierarchyLevel", row)
	if err != nil {
		return 0, fmt.Errorf("GetHierarchyLevel failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetHierarchyTitle 获取层级标题
// row: 行号
func (g *GuiApoGrid) GetHierarchyTitle(row int32) (string, error) {
	res, err := utils.CallMethodValue(g.comObj, "GetHierarchyTitle", row)
	if err != nil {
		return "", fmt.Errorf("GetHierarchyTitle failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// ColumnCount 返回 APO 网格中的列数。
// API: Public Property ColumnCount As Long
func (g *GuiApoGrid) ColumnCount() (int32, error) {
	return utils.GetInt32Property(g.comObj, "ColumnCount")
}

// CurrentCellColumn 返回当前单元格所在列索引。
// API: Public Property CurrentCellColumn As Long
func (g *GuiApoGrid) CurrentCellColumn() (int32, error) {
	return utils.GetInt32Property(g.comObj, "CurrentCellColumn")
}

// CurrentCellRow 返回当前单元格所在行索引。
// API: Public Property CurrentCellRow As Long
func (g *GuiApoGrid) CurrentCellRow() (int32, error) {
	return utils.GetInt32Property(g.comObj, "CurrentCellRow")
}

// FirstVisibleColumn 返回可滚动区域中的第一个可见列。
// API: Public Property FirstVisibleColumn As Long
func (g *GuiApoGrid) FirstVisibleColumn() (int32, error) {
	return utils.GetInt32Property(g.comObj, "FirstVisibleColumn")
}

// FirstVisibleRow 返回第一个可见行。
// API: Public Property FirstVisibleRow As Long
func (g *GuiApoGrid) FirstVisibleRow() (int32, error) {
	return utils.GetInt32Property(g.comObj, "FirstVisibleRow")
}

// FixedColumnsLeft 返回左侧固定列数。
// API: Public Property FixedColumnsLeft As Long
func (g *GuiApoGrid) FixedColumnsLeft() (int32, error) {
	return utils.GetInt32Property(g.comObj, "FixedColumnsLeft")
}

// FixedColumnsRight 返回右侧固定列数。
// API: Public Property FixedColumnsRight As Long
func (g *GuiApoGrid) FixedColumnsRight() (int32, error) {
	return utils.GetInt32Property(g.comObj, "FixedColumnsRight")
}

// FixedRowsBottom 返回底部固定行数。
// API: Public Property FixedRowsBottom As Long
func (g *GuiApoGrid) FixedRowsBottom() (int32, error) {
	return utils.GetInt32Property(g.comObj, "FixedRowsBottom")
}

// FixedRowsTop 返回顶部固定行数。
// API: Public Property FixedRowsTop As Long
func (g *GuiApoGrid) FixedRowsTop() (int32, error) {
	return utils.GetInt32Property(g.comObj, "FixedRowsTop")
}

// RowCount 返回 APO 网格中的行数。
// API: Public Property RowCount As Long
func (g *GuiApoGrid) RowCount() (int32, error) {
	return utils.GetInt32Property(g.comObj, "RowCount")
}

// SelectedCells 返回选定单元格集合。
// API: Public Property SelectedCells As GuiCollection
func (g *GuiApoGrid) SelectedCells() (*GuiCollection, error) {
	ref, err := utils.GetLocatorProperty(g.comObj, "SelectedCells")
	if err != nil {
		return nil, fmt.Errorf("get SelectedCells failed: %w", err)
	}
	if ref == nil {
		return nil, fmt.Errorf("SelectedCells is nil")
	}
	return NewGuiCollectionFromRef(ref), nil
}

// SelectedColumns 返回选定列字符串。
// API: Public Property SelectedColumns As String
func (g *GuiApoGrid) SelectedColumns() (string, error) {
	return utils.GetStringProperty(g.comObj, "SelectedColumns")
}

// SelectedColumnsObject 返回选定列集合。
// API: Public Property SelectedColumnsObject As Object
func (g *GuiApoGrid) SelectedColumnsObject() (*GuiCollection, error) {
	ref, err := utils.GetLocatorProperty(g.comObj, "SelectedColumnsObject")
	if err != nil {
		return nil, fmt.Errorf("get SelectedColumnsObject failed: %w", err)
	}
	if ref == nil {
		return nil, fmt.Errorf("SelectedColumnsObject is nil")
	}
	return NewGuiCollectionFromRef(ref), nil
}

// SelectedRows 返回选定行字符串。
// API: Public Property SelectedRows As String
func (g *GuiApoGrid) SelectedRows() (string, error) {
	return utils.GetStringProperty(g.comObj, "SelectedRows")
}

// SelectedRowsObject 返回选定行集合。
// API: Public Property SelectedRowsObject As Object
func (g *GuiApoGrid) SelectedRowsObject() (*GuiCollection, error) {
	ref, err := utils.GetLocatorProperty(g.comObj, "SelectedRowsObject")
	if err != nil {
		return nil, fmt.Errorf("get SelectedRowsObject failed: %w", err)
	}
	if ref == nil {
		return nil, fmt.Errorf("SelectedRowsObject is nil")
	}
	return NewGuiCollectionFromRef(ref), nil
}

// VisibleColumnCount 返回可见列数。
// API: Public Property VisibleColumnCount As Long
func (g *GuiApoGrid) VisibleColumnCount() (int32, error) {
	return utils.GetInt32Property(g.comObj, "VisibleColumnCount")
}

// VisibleRowCount 返回可见行数。
// API: Public Property VisibleRowCount As Long
func (g *GuiApoGrid) VisibleRowCount() (int32, error) {
	return utils.GetInt32Property(g.comObj, "VisibleRowCount")
}
