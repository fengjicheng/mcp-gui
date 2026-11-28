package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiPicture 表示 SAP GUI 中的图片控件
// 注意：根据 API 文档，GuiPicture extends GuiVComponent
// 但在当前实现中继承 GuiShell，以获得 Shell 相关功能
// 类型前缀: pic
type GuiPicture struct {
	GuiShell
}

// --- GuiPicture 特定方法（根据 SAP GUI Scripting API 文档）---

// Click 模拟鼠标单击图片
func (p *GuiPicture) Click() error {
	err := utils.CallVoidMethod(p.comObj, "Click")
	if err != nil {
		return fmt.Errorf("单击图片失败: %v", err)
	}
	return nil
}

// ClickControlArea 在控制区域指定位置模拟鼠标单击
// x, y: 相对于屏幕上图片控件显示的像素坐标
func (p *GuiPicture) ClickControlArea(x, y int) error {
	err := utils.CallVoidMethod(p.comObj, "ClickControlArea", x, y)
	if err != nil {
		return fmt.Errorf("在控制区域单击图片失败 [x:%d, y:%d]: %v", x, y, err)
	}
	return nil
}

// ClickPictureArea 在图片区域指定位置模拟鼠标单击
// x, y: 相对于原始图片文件的像素坐标（可能因缩放而不同于显示坐标）
func (p *GuiPicture) ClickPictureArea(x, y int) error {
	err := utils.CallVoidMethod(p.comObj, "ClickPictureArea", x, y)
	if err != nil {
		return fmt.Errorf("在图片区域单击失败 [x:%d, y:%d]: %v", x, y, err)
	}
	return nil
}

// ContextMenu 在指定位置打开上下文菜单
// x, y: 相对于屏幕上图片控件显示的像素坐标
func (p *GuiPicture) ContextMenu(x, y int) error {
	err := utils.CallVoidMethod(p.comObj, "ContextMenu", x, y)
	if err != nil {
		return fmt.Errorf("打开上下文菜单失败 [x:%d, y:%d]: %v", x, y, err)
	}
	return nil
}

// DoubleClick 模拟鼠标双击图片
func (p *GuiPicture) DoubleClick() error {
	err := utils.CallVoidMethod(p.comObj, "DoubleClick")
	if err != nil {
		return fmt.Errorf("双击图片失败: %v", err)
	}
	return nil
}

// DoubleClickControlArea 在控制区域指定位置模拟鼠标双击
// x, y: 相对于屏幕上图片控件显示的像素坐标
func (p *GuiPicture) DoubleClickControlArea(x, y int) error {
	err := utils.CallVoidMethod(p.comObj, "DoubleClickControlArea", x, y)
	if err != nil {
		return fmt.Errorf("在控制区域双击图片失败 [x:%d, y:%d]: %v", x, y, err)
	}
	return nil
}

// DoubleClickPictureArea 在图片区域指定位置模拟鼠标双击
// x, y: 相对于原始图片文件的像素坐标（可能因缩放而不同于显示坐标）
func (p *GuiPicture) DoubleClickPictureArea(x, y int) error {
	err := utils.CallVoidMethod(p.comObj, "DoubleClickPictureArea", x, y)
	if err != nil {
		return fmt.Errorf("在图片区域双击失败 [x:%d, y:%d]: %v", x, y, err)
	}
	return nil
}

// --- 从 GuiShell 继承的方法 ---
// 可以使用 Close(), Maximize(), Minimize(), Restore(), Title(), SetTitle(), 等方法
// --- 从 GuiComponent 继承的方法 ---
// 可以使用 Id(), Name(), Type(), 等方法
