package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiMenu 菜单项
// GuiMenu extends GuiVContainer Object [page 286]
// 类型前缀: menu
// 菜单项可以包含其他GuiMenu作为子项
// 参考 SAP GUI Scripting API 8.00 PL08 第 157 页
type GuiMenu struct {
	GuiVContainer
}

// NewGuiMenuFromComponent 从 GuiComponent 创建 GuiMenu
func NewGuiMenuFromComponent(comp *GuiComponent) *GuiMenu {
	return &GuiMenu{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *comp,
			},
		},
	}
}

// ============================================================
// 方法 - GuiMenu 特有
// ============================================================

// Select 选择菜单项
// API: Select
func (m *GuiMenu) Select() error {
	err := utils.CallVoidMethod(m.comObj, "Select")
	if err != nil {
		return fmt.Errorf("select menu failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiMenu 特有
// ============================================================

// Checked 获取菜单项是否被勾选
// API: Checked (Read-write) As Byte
func (m *GuiMenu) Checked() (bool, error) {
	return utils.GetBoolProperty(m.comObj, "Checked")
}

// SetChecked 设置菜单项勾选状态
// API: Checked (Read-write) As Byte
func (m *GuiMenu) SetChecked(checked bool) error {
	err := utils.PutVoidProperty(m.comObj, "Checked", checked)
	return err
}

// Disabled 获取菜单项是否禁用
// API: Disabled (Read-only) As Byte
func (m *GuiMenu) Disabled() (bool, error) {
	return utils.GetBoolProperty(m.comObj, "Disabled")
}

// Enabled 获取菜单项是否启用
// API: Enabled (Read-only) As Byte
func (m *GuiMenu) Enabled() (bool, error) {
	return utils.GetBoolProperty(m.comObj, "Enabled")
}

// Accelerator 获取菜单项快捷键
// API: Accelerator (Read-only) As String
func (m *GuiMenu) Accelerator() (string, error) {
	return utils.GetStringProperty(m.comObj, "Accelerator")
}

// AltAccelerator 获取备用快捷键
// API: AltAccelerator (Read-only) As String
func (m *GuiMenu) AltAccelerator() (string, error) {
	return utils.GetStringProperty(m.comObj, "AltAccelerator")
}

// Submenu 检查是否有子菜单
// API: Submenu (Read-only) As Byte
func (m *GuiMenu) Submenu() (bool, error) {
	return utils.GetBoolProperty(m.comObj, "Submenu")
}

// ============================================================
// 继承自 GuiVContainer 的方法
// GuiMenu 继承 GuiVContainer，因此具有以下能力:
// - FindById, FindByName, FindByNameEx
// - FindAllByName, FindAllByNameEx
// - Children (获取子菜单项)
// - SetFocus, DumpState, Visualize (继承自 GuiVComponent)
// ============================================================

// GetChildren 获取子菜单项集合
// 这是 Children() 方法的便捷包装，返回 GuiMenu 类型的切片
func (m *GuiMenu) GetChildren() ([]*GuiMenu, error) {
	children, err := m.Children()
	if err != nil {
		return nil, fmt.Errorf("get children failed: %v", err)
	}
	defer children.Release()

	count, countErr := children.Count()
	if countErr != nil {
		return nil, fmt.Errorf("get children failed: %v", countErr)
	}
	menus := make([]*GuiMenu, 0, count)

	for i := 0; i < int(count); i++ {
		child, err := children.ElementAt(i)
		if err != nil {
			continue
		}
		menus = append(menus, NewGuiMenuFromComponent(child))
	}

	return menus, nil
}
