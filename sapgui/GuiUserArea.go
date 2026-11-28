package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiUserArea 用户区域容器
// GuiUserArea extends GuiVContainer
// 类型前缀: usr
// 描述: 包含标准dynpro元素（按钮除外）的区域
// GuiUserArea comprises area between toolbar and statusbar for windows of GuiMainWindow type
// and area between titlebar and toolbar for modal windows, and may also be limited by docker controls.
// The standard dynpro elements can be found only in this area, with exception of buttons,
// which are also found in toolbars.
type GuiUserArea struct {
	GuiVContainer
}

// FindByLabel 通过标签文本和类型查找组件
// Text: 标签文本
// Type: 组件类型（如 "GuiButton", "GuiTextField" 等）
// 返回: 找到的 GuiComponent 对象
func (u *GuiUserArea) FindByLabel(text string, typ string) (*GuiComponent, error) {
	res, err := utils.CallMethodValue(u.GuiContainer.comObj, "FindByLabel", text, typ)
	if err != nil {
		return nil, fmt.Errorf("FindByLabel failed for text '%s' type '%s': %v", text, typ, err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindByLabel result is not a ComLocator")
	}
	return &GuiComponent{comObj: locator}, nil
}

// ListNavigate 在 ABAP 列表中导航
// NavType: 导航类型，可能的值（区分大小写）:
//   - TAB: 跳转到下一个制表符位置
//   - TAB_BACK: 跳转到上一个制表符位置
//   - JUMP_OVER: 跳过当前元素
//   - JUMP_OVER_BACK: 向后跳过当前元素
//   - JUMP_OUT: 跳出当前层级
//   - JUMP_OUT_BACK: 向后跳出当前层级
//   - JUMP_SECTION: 跳转到下一个节
//   - JUMP_SECTION_BACK: 跳转到上一个节
//
// 注意: 此方法仅在当前 ABAP 列表和当前焦点元素支持指定类型的导航时才有效
func (u *GuiUserArea) ListNavigate(navType string) error {
	err := utils.CallVoidMethod(u.GuiContainer.comObj, "ListNavigate", navType)
	if err != nil {
		return fmt.Errorf("ListNavigate failed for navType '%s': %v", navType, err)
	}
	return nil
}

// HorizontalScrollbar 获取水平滚动条
// 返回: GuiScrollbar 对象，如果不存在则返回 nil
func (u *GuiUserArea) HorizontalScrollbar() (*GuiScrollbar, error) {
	res, err := utils.GetPropertyValue(u.GuiContainer.comObj, "HorizontalScrollbar")
	if err != nil {
		return nil, fmt.Errorf("get HorizontalScrollbar failed: %v", err)
	}
	if res == nil {
		return nil, nil
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("HorizontalScrollbar result is not a ComLocator")
	}
	return newGuiscrollbarFromCOMRef(locator), nil
}

// VerticalScrollbar 获取垂直滚动条
// 返回: GuiScrollbar 对象，如果不存在则返回 nil
func (u *GuiUserArea) VerticalScrollbar() (*GuiScrollbar, error) {
	res, err := utils.GetPropertyValue(u.GuiContainer.comObj, "VerticalScrollbar")
	if err != nil {
		return nil, fmt.Errorf("get VerticalScrollbar failed: %v", err)
	}
	if res == nil {
		return nil, nil
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("VerticalScrollbar result is not a ComLocator")
	}
	return newGuiscrollbarFromCOMRef(locator), nil
}

// IsOTFPreview 获取是否为 OTF 预览模式
// OTF (Output Text Format) 是 SAP 的文本格式
// 返回: true 表示处于 OTF 预览模式，false 表示不处于
func (u *GuiUserArea) IsOTFPreview() (bool, error) {
	return utils.GetBoolProperty(u.GuiContainer.comObj, "IsOTFPreview")
}
