package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiCalendar 日历控件
// GuiCalendar extends GuiShell
// 描述: 用于选择单个日期或时间段的日历控件
type GuiCalendar struct {
	GuiShell
}

// NewGuiCalendarFromComponent 将 GuiComponent 转换为 GuiCalendar
func NewGuiCalendarFromComponent(comp *GuiComponent) *GuiCalendar {
	return &GuiCalendar{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *comp,
				},
			},
		},
	}
}

// ContextMenu 打开上下文菜单
// ctxMenuId: 单元格类型 (0=日期, 1=星期, 2=周)
// ctxMenuCellRow/Col: 单元格行列
// dateBegin/End: 日期范围 (格式: YYYYMMDD)
func (c *GuiCalendar) ContextMenu(ctxMenuId, ctxMenuCellRow, ctxMenuCellCol int32, dateBegin, dateEnd string) error {
	err := utils.CallVoidMethod(c.comObj, "ContextMenu", ctxMenuId, ctxMenuCellRow, ctxMenuCellCol, dateBegin, dateEnd)
	return err
}

// CreateDate 创建日期字符串
// day: 日 (1-31)
// month: 月 (1-12)
// year: 年
// 返回: 格式为 "YYYYMMDD" 的日期字符串
func (c *GuiCalendar) CreateDate(day, month, year int32) (string, error) {
	res, err := utils.CallMethodValue(c.comObj, "CreateDate", day, month, year)
	if err != nil {
		return "", fmt.Errorf("CreateDate failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetColor 获取日期单元格的颜色代码
// date: 日期 (格式: YYYYMMDD)
// 返回: 颜色代码 (0-9)，如果没有使用语义颜色则返回 0
func (c *GuiCalendar) GetColor(date string) (int32, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetColor", date)
	if err != nil {
		return 0, fmt.Errorf("GetColor failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetColorInfo 获取语义颜色的解释说明
// color: 颜色索引 (0-9)
func (c *GuiCalendar) GetColorInfo(color int32) (string, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetColorInfo", color)
	if err != nil {
		return "", fmt.Errorf("GetColorInfo failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetDateTooltip 获取指定日期的工具提示文本
// date: 日期 (格式: YYYYMMDD)
func (c *GuiCalendar) GetDateTooltip(date string) (string, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetDateTooltip", date)
	if err != nil {
		return "", fmt.Errorf("GetDateTooltip failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetDay 获取指定日期的日
// date: 日期 (格式: YYYYMMDD)
func (c *GuiCalendar) GetDay(date string) (int32, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetDay", date)
	if err != nil {
		return 0, fmt.Errorf("GetDay failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetMonth 获取指定日期的月
// date: 日期 (格式: YYYYMMDD)
func (c *GuiCalendar) GetMonth(date string) (int32, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetMonth", date)
	if err != nil {
		return 0, fmt.Errorf("GetMonth failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetWeekday 获取指定日期的星期几
// date: 日期 (格式: YYYYMMDD)
func (c *GuiCalendar) GetWeekday(date string) (string, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetWeekday", date)
	if err != nil {
		return "", fmt.Errorf("GetWeekday failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetWeekNumber 获取指定日期的周数
// date: 日期 (格式: YYYYMMDD)
func (c *GuiCalendar) GetWeekNumber(date string) (int32, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetWeekNumber", date)
	if err != nil {
		return 0, fmt.Errorf("GetWeekNumber failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetYear 获取指定日期的年
// date: 日期 (格式: YYYYMMDD)
func (c *GuiCalendar) GetYear(date string) (int32, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetYear", date)
	if err != nil {
		return 0, fmt.Errorf("GetYear failed: %v", err)
	}
	return utils.ToInt32(res)
}

// IsWeekend 检查指定日期是否为周末
// date: 日期 (格式: YYYYMMDD)
func (c *GuiCalendar) IsWeekend(date string) (bool, error) {
	res, err := utils.CallMethodValue(c.comObj, "IsWeekend", date)
	if err != nil {
		return false, fmt.Errorf("IsWeekend failed: %v", err)
	}
	return utils.ToBool(res)
}

// SelectMonth 选择指定的月份
// month: 月 (1-12)
// year: 年
func (c *GuiCalendar) SelectMonth(month, year int32) error {
	err := utils.CallVoidMethod(c.comObj, "SelectMonth", month, year)
	return err
}

// SelectRange 选择日期范围
// from: 开始日期 (格式: YYYYMMDD)
// to: 结束日期 (格式: YYYYMMDD)
func (c *GuiCalendar) SelectRange(from, to string) error {
	err := utils.CallVoidMethod(c.comObj, "SelectRange", from, to)
	return err
}

// SelectWeek 选择指定的周
// week: 周数 (从0开始)
// year: 年
func (c *GuiCalendar) SelectWeek(week, year int32) error {
	err := utils.CallVoidMethod(c.comObj, "SelectWeek", week, year)
	return err
}

// --- GuiCalendar 特定属性 ---

// EndSelection 获取所选日期范围的最后一天
// 返回: 格式为 "YYYYMMDD" 的日期字符串
func (c *GuiCalendar) EndSelection() (string, error) {
	return utils.GetStringProperty(c.comObj, "endSelection")
}

// FirstVisibleDate 获取/设置日历控件中可见的最早日期
// 返回: 格式为 "YYYYMMDD" 的日期字符串
func (c *GuiCalendar) FirstVisibleDate() (string, error) {
	return utils.GetStringProperty(c.comObj, "FirstVisibleDate")
}

// SetFirstVisibleDate 设置日历控件中可见的最早日期
func (c *GuiCalendar) SetFirstVisibleDate(date string) error {
	err := utils.PutVoidProperty(c.comObj, "FirstVisibleDate", date)
	return err
}

// FocusDate 获取/设置当前聚焦的日期
// 返回: 格式为 "YYYYMMDD" 的日期字符串
func (c *GuiCalendar) FocusDate() (string, error) {
	return utils.GetStringProperty(c.comObj, "FocusDate")
}

// SetFocusDate 设置当前聚焦的日期
func (c *GuiCalendar) SetFocusDate(date string) error {
	err := utils.PutVoidProperty(c.comObj, "FocusDate", date)
	return err
}

// FocusedElement 获取当前聚焦的元素类型
// 返回值:
//
//	0 - "InputField": 输入框当前有焦点
//	1 - "Button": 打开导航面板的按钮当前有焦点
//	2 - "Navigator": 弹出导航面板当前有焦点
func (c *GuiCalendar) FocusedElement() (int32, error) {
	return utils.GetInt32Property(c.comObj, "FocusedElement")
}

// Horizontal 检查日历控件是否为水平方向
// 返回: true 表示水平方向，false 表示垂直方向
func (c *GuiCalendar) Horizontal() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "horizontal")
}

// LastVisibleDate 获取/设置日历控件中显示的最后日期
// 返回: 格式为 "YYYYMMDD" 的日期字符串
func (c *GuiCalendar) LastVisibleDate() (string, error) {
	return utils.GetStringProperty(c.comObj, "LastVisibleDate")
}

// SetLastVisibleDate 设置日历控件中显示的最后日期
func (c *GuiCalendar) SetLastVisibleDate(date string) error {
	err := utils.PutVoidProperty(c.comObj, "LastVisibleDate", date)
	return err
}

// SelectionInterval 获取/设置选择区间
// 返回: 由两个日期字符串连接而成，用逗号分隔 (如 "20240101,20240131")
func (c *GuiCalendar) SelectionInterval() (string, error) {
	return utils.GetStringProperty(c.comObj, "SelectionInterval")
}

// SetSelectionInterval 设置选择区间
// interval: 由两个日期字符串连接而成，用逗号分隔 (如 "20240101,20240131")
func (c *GuiCalendar) SetSelectionInterval(interval string) error {
	err := utils.PutVoidProperty(c.comObj, "SelectionInterval", interval)
	return err
}

// StartSelection 获取所选日期范围的开始日期
// 返回: 格式为 "YYYYMMDD" 的日期字符串
func (c *GuiCalendar) StartSelection() (string, error) {
	return utils.GetStringProperty(c.comObj, "startSelection")
}

// Today 获取当前日期
// 返回: 格式为 "YYYYMMDD" 的日期字符串
func (c *GuiCalendar) Today() (string, error) {
	return utils.GetStringProperty(c.comObj, "Today")
}
