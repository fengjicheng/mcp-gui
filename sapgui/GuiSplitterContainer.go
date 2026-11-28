package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiSplitterContainer 表示 splitter 容器。
// GuiSplitterContainer extends GuiContainer.
// API: GuiSplitterContainer Object.
type GuiSplitterContainer struct {
	GuiContainer
}

// IsVertical 返回 splitter 容器是否垂直排列。
// API: Public Property IsVertical As Byte
func (c *GuiSplitterContainer) IsVertical() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsVertical")
}

// SashPosition 返回 splitter sash 的当前位置。
// API: Public Property SashPosition As Long
func (c *GuiSplitterContainer) SashPosition() (int32, error) {
	return utils.GetInt32Property(c.comObj, "SashPosition")
}

// SetSashPosition 设置 splitter sash 的当前位置。
// API: Public Property SashPosition As Long
func (c *GuiSplitterContainer) SetSashPosition(position int32) error {
	err := utils.PutVoidProperty(c.comObj, "SashPosition", position)
	if err != nil {
		return fmt.Errorf("set SashPosition failed: %w", err)
	}
	return nil
}
