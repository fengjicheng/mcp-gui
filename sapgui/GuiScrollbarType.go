package sapgui

import "fmt"

// GuiScrollbarType 定义了滚动条的方向类型
type GuiScrollbarType int

const (
	// GuiScrollbarTypeUnknown 未知滚动条类型 (0)
	GuiScrollbarTypeUnknown GuiScrollbarType = 0
	// GuiScrollbarTypeVertical 垂直滚动条 (1)
	GuiScrollbarTypeVertical GuiScrollbarType = 1
	// GuiScrollbarTypeHorizontal 水平滚动条 (2)
	GuiScrollbarTypeHorizontal GuiScrollbarType = 2
)

// String 返回滚动条类型的可读名称
func (s GuiScrollbarType) String() string {
	switch s {
	case GuiScrollbarTypeVertical:
		return "Vertical"
	case GuiScrollbarTypeHorizontal:
		return "Horizontal"
	case GuiScrollbarTypeUnknown:
		return "Unknown"
	default:
		return fmt.Sprintf("UnknownScrollbarType(%d)", s)
	}
}
