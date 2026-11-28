package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiStatusPane 表示 SAP GUI 中的状态栏面板控件。
// GuiStatusPane extends GuiVComponent。
// 参考 SAP GUI Scripting API 8.00 PL08 第 228 页。
type GuiStatusPane struct {
	GuiVComponent
}

// ============================================================
// 属性 - GuiStatusPane 特有 (Properties - GuiStatusPane Specific)
// ============================================================

// Children 获取子元素集合（只读）。
// API: Children (Read-only) As GuiComponentCollection
func (p *GuiStatusPane) Children() (*GuiComponentCollection, error) {
	res, err := utils.GetPropertyValue(p.comObj, "Children")
	if err != nil {
		return nil, fmt.Errorf("get Children failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("Children is not a COM object")
	}
	return newGuiComponentCollectionFromCOMRef(locator), nil
}
