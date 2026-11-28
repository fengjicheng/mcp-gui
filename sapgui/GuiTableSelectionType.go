package sapgui

import "fmt"

// GuiTableSelectionType 定义了表格控件的选择模式
type GuiTableSelectionType int

const (
	// TableNoSelection 不允许任何选择 (0)
	TableNoSelection GuiTableSelectionType = 0
	// TableSingleSelection 仅允许选择单行或单列 (1)
	TableSingleSelection GuiTableSelectionType = 1
	// TableMultipleIntervalSelection 允许通过 Ctrl/Shift 选择多个不连续或连续的区间 (2)
	TableMultipleIntervalSelection GuiTableSelectionType = 2
)

// String 返回选择模式的描述
func (t GuiTableSelectionType) String() string {
	switch t {
	case TableNoSelection:
		return "No Selection"
	case TableSingleSelection:
		return "Single Selection"
	case TableMultipleIntervalSelection:
		return "Multiple Interval Selection"
	default:
		return fmt.Sprintf("UnknownSelectionType(%d)", t)
	}
}
