package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiContextMenu wraps the transient SAP GUI context menu object exposed by
// CurrentContextMenu.
type GuiContextMenu struct {
	GuiComponent
}

func newGuicontextMenuFromCOMRef(dispatch *utils.ComLocator) *GuiContextMenu {
	if dispatch == nil {
		return nil
	}
	return &GuiContextMenu{
		GuiComponent: GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)},
	}
}

func (m *GuiContextMenu) Children() (*GuiComponentCollection, error) {
	res, err := utils.GetPropertyValue(m.comObj, "Children")
	if err != nil {
		return nil, fmt.Errorf("get context menu children failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("property Children is not ComLocator")
	}
	return newGuiComponentCollectionFromCOMRef(locator), nil
}
