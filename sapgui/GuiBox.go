package sapgui

import (
	"sap-gui-mcp/utils"
)

// GuiBox 表示 SAP GUI 中的盒子/分组框控件。
// GuiBox extends GuiVComponent。
// 参考 SAP GUI Scripting API 8.00 PL08 第 53 页。
type GuiBox struct {
	GuiVComponent
}

// ============================================================
// 属性 - GuiBox 特有 (Properties - GuiBox Specific)
// ============================================================

// CharHeight 获取字符高度（只读）。
// API: CharHeight (Read-only) As Long
func (b *GuiBox) CharHeight() (int32, error) {
	return utils.GetInt32Property(b.comObj, "CharHeight")
}

// CharLeft 获取字符左边位置（只读）。
// API: CharLeft (Read-only) As Long
func (b *GuiBox) CharLeft() (int32, error) {
	return utils.GetInt32Property(b.comObj, "CharLeft")
}

// CharTop 获取字符顶边位置（只读）。
// API: CharTop (Read-only) As Long
func (b *GuiBox) CharTop() (int32, error) {
	return utils.GetInt32Property(b.comObj, "CharTop")
}

// CharWidth 获取字符宽度（只读）。
// API: CharWidth (Read-only) As Long
func (b *GuiBox) CharWidth() (int32, error) {
	return utils.GetInt32Property(b.comObj, "CharWidth")
}
