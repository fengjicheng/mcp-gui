package sapgui

import (
	"sap-gui-mcp/utils"
)

// GuiCustomControl 自定义控件
// GuiCustomControl extends GuiVContainer
// 类型前缀: cntl
// 描述: 用于在 dynpro 屏幕上放置 ActiveX 控件的包装对象
// 注意: GuiCustomControl 本身是 dynpro 元素，其子元素是 GuiContainerShell 类型
type GuiCustomControl struct {
	GuiVContainer
}

// CharHeight 获取字符高度
func (c *GuiCustomControl) CharHeight() int32 {
	h, _ := utils.GetInt32Property(c.comObj, "CharHeight")
	return h
}

// CharLeft 获取字符左侧坐标
func (c *GuiCustomControl) CharLeft() int32 {
	l, _ := utils.GetInt32Property(c.comObj, "CharLeft")
	return l
}

// CharTop 获取字符顶部坐标
func (c *GuiCustomControl) CharTop() int32 {
	t, _ := utils.GetInt32Property(c.comObj, "CharTop")
	return t
}

// CharWidth 获取字符宽度
func (c *GuiCustomControl) CharWidth() int32 {
	w, _ := utils.GetInt32Property(c.comObj, "CharWidth")
	return w
}
