package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiDockShell 表示 SAP GUI 中的停靠 Shell 控件。
// GuiDockShell extends GuiVContainer。
// 参考 SAP GUI Scripting API 8.00 PL08 第 97 页。
type GuiDockShell struct {
	GuiVContainer
}

// ============================================================
// 属性 - GuiDockShell 特有 (Properties - GuiDockShell Specific)
// ============================================================

// AccDescription 获取可访问性描述（只读）。
// API: AccDescription (Read-only) As String
func (d *GuiDockShell) AccDescription() (string, error) {
	return utils.GetStringProperty(d.comObj, "AccDescription")
}

// DockerIsVertical 获取 Docker 是否垂直（只读）。
// API: DockerIsVertical (Read-only) As Byte
func (d *GuiDockShell) DockerIsVertical() (bool, error) {
	return utils.GetBoolProperty(d.comObj, "DockerIsVertical")
}

// DockerPixelSize 获取/设置 Docker 像素大小。
// API: DockerPixelSize (Read-write) As Long
func (d *GuiDockShell) DockerPixelSize() (int32, error) {
	return utils.GetInt32Property(d.comObj, "DockerPixelSize")
}

// SetDockerPixelSize 设置 Docker 像素大小。
func (d *GuiDockShell) SetDockerPixelSize(size int32) error {
	err := utils.PutVoidProperty(d.comObj, "DockerPixelSize", size)
	if err != nil {
		return fmt.Errorf("SetDockerPixelSize failed: %v", err)
	}
	return nil
}
