package sapgui

// GuiMenubar 菜单栏
// GuiMenubar extends GuiVContainer
// 类型前缀: mbar
// 只有主窗口有菜单栏
type GuiMenubar struct {
	GuiVContainer
}

// GuiMenubar 继承自 GuiVContainer
// 子元素是 GuiMenu 对象
// 使用 FindByName 或 GetChildren 访问菜单项
