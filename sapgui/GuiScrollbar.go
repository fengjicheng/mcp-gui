package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiScrollbar 表示 SAP GUI 中的滚动条控件
// 用于 GuiScrollContainer 或 GuiTableControl 等控件中
// 注意：API 文档中 GuiScrollbar 是独立工具类（无继承），实现中继承 GuiVComponent 以提供视觉属性
// 类型前缀: scr
type GuiScrollbar struct {
	GuiVComponent
}

// newGuiscrollbarFromCOMRef 从底层的 IDispatch 创建 GuiScrollbar
func newGuiscrollbarFromCOMRef(dispatch *utils.ComLocator) *GuiScrollbar {
	return &GuiScrollbar{
		GuiVComponent: GuiVComponent{
			GuiComponent: GuiComponent{
				comObj: newComLocatorFromCOMRef(dispatch),
			},
		},
	}
}

// --- 滚动条属性访问方法（根据 SAP GUI Scripting API 8.00 PL08 文档）---

// Maximum 获取滚动条最大位置（像素）
func (s *GuiScrollbar) Maximum() (int, error) {
	res, err := utils.GetPropertyValue(s.comObj, "Maximum")
	if err != nil {
		return 0, fmt.Errorf("获取滚动条最大位置失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("滚动条最大位置类型无效: %T", res)
	}

	return int(val), nil
}

// Minimum 获取滚动条最小位置（像素）
func (s *GuiScrollbar) Minimum() (int, error) {
	res, err := utils.GetPropertyValue(s.comObj, "Minimum")
	if err != nil {
		return 0, fmt.Errorf("获取滚动条最小位置失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("滚动条最小位置类型无效: %T", res)
	}

	return int(val), nil
}

// PageSize 获取滚动条页面大小
func (s *GuiScrollbar) PageSize() (int, error) {
	res, err := utils.GetPropertyValue(s.comObj, "PageSize")
	if err != nil {
		return 0, fmt.Errorf("获取滚动条页面大小失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("滚动条页面大小类型无效: %T", res)
	}

	return int(val), nil
}

// Position 获取或设置滚动条当前位置
func (s *GuiScrollbar) Position() (int, error) {
	res, err := utils.GetPropertyValue(s.comObj, "Position")
	if err != nil {
		return 0, fmt.Errorf("获取滚动条位置失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("滚动条位置类型无效: %T", res)
	}

	return int(val), nil
}

// SetPosition 设置滚动条当前位置
func (s *GuiScrollbar) SetPosition(position int) error {
	err := utils.PutVoidProperty(s.comObj, "Position", position)
	if err != nil {
		return fmt.Errorf("设置滚动条位置失败: %v", err)
	}
	return nil
}

// Range 获取滚动条范围
// 值取决于滚动条所属的元素，例如在表格控件中，它指定可滚动的列数或行数
func (s *GuiScrollbar) Range() (int, error) {
	res, err := utils.GetPropertyValue(s.comObj, "Range")
	if err != nil {
		return 0, fmt.Errorf("获取滚动条范围失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("滚动条范围类型无效: %T", res)
	}

	return int(val), nil
}

// GetScrollbarType 获取滚动条类型（垂直或水平）
func (s *GuiScrollbar) ScrollbarType() (GuiScrollbarType, error) {

	// 检查组件名称或类型来确定滚动条方向
	typeStr := s.Type()
	if typeStr == "GuiVerticalScrollbar" {
		return GuiScrollbarTypeVertical, nil
	} else if typeStr == "GuiHorizontalScrollbar" {
		return GuiScrollbarTypeHorizontal, nil
	}

	// 尝试通过其他属性判断
	// 在某些情况下，可能需要根据父控件或上下文判断
	return GuiScrollbarTypeUnknown, nil
}

// IsVertical 检查是否为垂直滚动条
func (s *GuiScrollbar) IsVertical() (bool, error) {
	scrollbarType, err := s.ScrollbarType()
	if err != nil {
		return false, err
	}
	return scrollbarType == GuiScrollbarTypeVertical, nil
}

// IsHorizontal 检查是否为水平滚动条
func (s *GuiScrollbar) IsHorizontal() (bool, error) {
	scrollbarType, err := s.ScrollbarType()
	if err != nil {
		return false, err
	}
	return scrollbarType == GuiScrollbarTypeHorizontal, nil
}

// ScrollUp 向上滚动（垂直滚动条）或向左滚动（水平滚动条）
func (s *GuiScrollbar) ScrollUp() error {
	currentPos, err := s.Position()
	if err != nil {
		return err
	}

	pageSize, err := s.PageSize()
	if err != nil {
		return err
	}

	newPos := currentPos - pageSize
	minPos, err := s.Minimum()
	if err != nil {
		return err
	}

	if newPos < minPos {
		newPos = minPos
	}

	return s.SetPosition(newPos)
}

// ScrollDown 向下滚动（垂直滚动条）或向右滚动（水平滚动条）
func (s *GuiScrollbar) ScrollDown() error {
	currentPos, err := s.Position()
	if err != nil {
		return err
	}

	pageSize, err := s.PageSize()
	if err != nil {
		return err
	}

	newPos := currentPos + pageSize
	maxPos, err := s.Maximum()
	if err != nil {
		return err
	}

	if newPos > maxPos {
		newPos = maxPos
	}

	return s.SetPosition(newPos)
}

// ScrollToTop 滚动到顶部（垂直滚动条）或最左侧（水平滚动条）
func (s *GuiScrollbar) ScrollToTop() error {
	minPos, err := s.Minimum()
	if err != nil {
		return err
	}
	return s.SetPosition(minPos)
}

// ScrollToBottom 滚动到底部（垂直滚动条）或最右侧（水平滚动条）
func (s *GuiScrollbar) ScrollToBottom() error {
	maxPos, err := s.Maximum()
	if err != nil {
		return err
	}
	return s.SetPosition(maxPos)
}

// --- 从 GuiComponent 继承的方法 ---
// 可以使用 Id(), Name(), Type() 等方法
