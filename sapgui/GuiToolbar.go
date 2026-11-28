package sapgui

// GuiToolbar 工具栏控件
// GuiToolbar extends GuiVContainer
// 类型前缀: tbar
// tbar[0] 是系统工具栏, tbar[1] 是应用工具栏
type GuiToolbar struct {
	GuiVContainer
}

// GuiToolbar 继承自 GuiVContainer, 提供以下方法:
// - FindById
// - FindByName, FindByNameEx
// - FindAllByName, FindAllByNameEx
// - GetChildren
// 这些都已经在 GuiContainer 中实现

// 工具栏的子元素是按钮(GuiButton),可以通过 Children 或 FindByName 访问
