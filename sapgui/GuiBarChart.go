package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiBarChart 表示 SAP GUI 中的条形图控件。
// GuiBarChart extends GuiShell。
// 参考 SAP GUI Scripting API 8.00 PL08 第 48 页。
type GuiBarChart struct {
	GuiShell
}

// ============================================================
// 方法 (Methods)
// ============================================================

// BarCount 返回指定图表中的条形数量。
// API: BarCount(chartId As Long) As Long
func (b *GuiBarChart) BarCount(chartId int32) (int32, error) {
	res, err := utils.CallMethodValue(b.comObj, "BarCount", chartId)
	if err != nil {
		return 0, fmt.Errorf("BarCount failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetBarContent 获取条形内容。
// API: GetBarContent(chartId As Long, barId As Long, textId As Long) As String
func (b *GuiBarChart) GetBarContent(chartId, barId, textId int32) (string, error) {
	res, err := utils.CallMethodValue(b.comObj, "GetBarContent", chartId, barId, textId)
	if err != nil {
		return "", fmt.Errorf("GetBarContent failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetGridLineContent 获取网格线内容。
// API: GetGridLineContent(chartId As Long, gridlineId As Long, textId As Long) As String
func (b *GuiBarChart) GetGridLineContent(chartId, gridlineId, textId int32) (string, error) {
	res, err := utils.CallMethodValue(b.comObj, "GetGridLineContent", chartId, gridlineId, textId)
	if err != nil {
		return "", fmt.Errorf("GetGridLineContent failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GridCount 获取网格数量。
// API: GridCount(chartId As Long) As Long
func (b *GuiBarChart) GridCount(chartId int32) (int32, error) {
	res, err := utils.CallMethodValue(b.comObj, "GridCount", chartId)
	if err != nil {
		return 0, fmt.Errorf("GridCount failed: %v", err)
	}
	return utils.ToInt32(res)
}

// LinkCount 获取链接数量。
// API: LinkCount(chartId As Long) As Long
func (b *GuiBarChart) LinkCount(chartId int32) (int32, error) {
	res, err := utils.CallMethodValue(b.comObj, "LinkCount", chartId)
	if err != nil {
		return 0, fmt.Errorf("LinkCount failed: %v", err)
	}
	return utils.ToInt32(res)
}

// SendData 发送数据到条形图。
// API: SendData(Data As String)
func (b *GuiBarChart) SendData(data string) error {
	err := utils.CallVoidMethod(b.comObj, "SendData", data)
	if err != nil {
		return fmt.Errorf("SendData failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiBarChart 特有 (Properties - GuiBarChart Specific)
// ============================================================

// ChartCount 获取图表数量（只读）。
// API: ChartCount (Read-only) As Long
func (b *GuiBarChart) ChartCount() (int32, error) {
	return utils.GetInt32Property(b.comObj, "ChartCount")
}
