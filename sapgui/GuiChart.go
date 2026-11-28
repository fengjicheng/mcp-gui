package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiChart 表示 SAP GUI 中的图表控件。
// GuiChart extends GuiShell。
// 参考 SAP GUI Scripting API 8.00 PL08 第 63 页。
type GuiChart struct {
	GuiShell
}

// ============================================================
// 方法 (Methods)
// ============================================================

// ValueChange 处理值变化事件。
// API: ValueChange(Series As Long, Point As Long, XValue As String, YValue As String, DataChange As Byte, Id As String, ZValue As String, ChangeFlag As Long)
func (c *GuiChart) ValueChange(series, point int32, xValue, yValue string, dataChange byte, id, zValue string, changeFlag int32) error {
	err := utils.CallVoidMethod(c.comObj, "ValueChange", series, point, xValue, yValue, dataChange, id, zValue, changeFlag)
	if err != nil {
		return fmt.Errorf("ValueChange failed: %v", err)
	}
	return nil
}
