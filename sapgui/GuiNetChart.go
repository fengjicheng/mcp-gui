package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiNetChart 表示 SAP GUI 中的网络图表控件。
// GuiNetChart extends GuiShell。
// 参考 SAP GUI Scripting API 8.00 PL08 第 166 页。
type GuiNetChart struct {
	GuiShell
}

// ============================================================
// 方法 (Methods)
// ============================================================

// GetLinkContent 获取链接内容。
// API: GetLinkContent(linkId As Long, textId As Long) As String
func (n *GuiNetChart) GetLinkContent(linkId, textId int32) (string, error) {
	res, err := utils.CallMethodValue(n.comObj, "GetLinkContent", linkId, textId)
	if err != nil {
		return "", fmt.Errorf("GetLinkContent failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetNodeContent 获取节点内容。
// API: GetNodeContent(nodeId As Long, textId As Long) As String
func (n *GuiNetChart) GetNodeContent(nodeId, textId int32) (string, error) {
	res, err := utils.CallMethodValue(n.comObj, "GetNodeContent", nodeId, textId)
	if err != nil {
		return "", fmt.Errorf("GetNodeContent failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// SendData 发送数据到网络图表。
// API: SendData(Data As String)
func (n *GuiNetChart) SendData(data string) error {
	err := utils.CallVoidMethod(n.comObj, "SendData", data)
	if err != nil {
		return fmt.Errorf("SendData failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiNetChart 特有 (Properties - GuiNetChart Specific)
// ============================================================

// LinkCount 获取链接数量（只读）。
// API: LinkCount (Read-only) As Long
func (n *GuiNetChart) LinkCount() (int32, error) {
	return utils.GetInt32Property(n.comObj, "LinkCount")
}

// NodeCount 获取节点数量（只读）。
// API: NodeCount (Read-only) As Long
func (n *GuiNetChart) NodeCount() (int32, error) {
	return utils.GetInt32Property(n.comObj, "NodeCount")
}
