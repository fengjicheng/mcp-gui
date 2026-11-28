package sapgui

import (
	"sap-gui-mcp/utils"
)

// GuiContainerShell 容器Shell
// GuiContainerShell extends GuiVContainer
// 类型前缀: shellcont
// 描述: GuiShell 对象的包装容器
type GuiContainerShell struct {
	GuiVContainer
}

// AccDescription 获取可访问性描述
// 此描述可用于没有标题元素的 shell
func (s *GuiContainerShell) AccDescription() string {
	desc, _ := utils.GetStringProperty(s.comObj, "AccDescription")
	return desc
}
