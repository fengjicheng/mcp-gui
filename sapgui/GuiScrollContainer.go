package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiScrollContainer 表示可滚动子屏幕容器。
// GuiScrollContainer extends GuiVContainer.
// API: GuiScrollContainer Object.
type GuiScrollContainer struct {
	GuiVContainer
}

// HorizontalScrollbar 返回可滚动容器的水平滚动条。
// API: Public Property HorizontalScrollbar As GuiScrollbar
func (c *GuiScrollContainer) HorizontalScrollbar() (*GuiScrollbar, error) {
	ref, err := utils.GetLocatorProperty(c.comObj, "HorizontalScrollbar")
	if err != nil {
		return nil, fmt.Errorf("get HorizontalScrollbar failed: %w", err)
	}
	if ref == nil {
		return nil, fmt.Errorf("HorizontalScrollbar is nil")
	}
	return &GuiScrollbar{
		GuiVComponent: GuiVComponent{
			GuiComponent: *newGuiComponentFromCOMRef(ref),
		},
	}, nil
}

// VerticalScrollbar 返回可滚动容器的垂直滚动条。
// API: Public Property VerticalScrollbar As GuiScrollbar
func (c *GuiScrollContainer) VerticalScrollbar() (*GuiScrollbar, error) {
	ref, err := utils.GetLocatorProperty(c.comObj, "VerticalScrollbar")
	if err != nil {
		return nil, fmt.Errorf("get VerticalScrollbar failed: %w", err)
	}
	if ref == nil {
		return nil, fmt.Errorf("VerticalScrollbar is nil")
	}
	return &GuiScrollbar{
		GuiVComponent: GuiVComponent{
			GuiComponent: *newGuiComponentFromCOMRef(ref),
		},
	}, nil
}
