package handle

import (
	"context"
	"encoding/json"
	"fmt"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

// VKeyInfo 表示虚拟按键信息
type VKeyInfo struct {
	Code        int      `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Aliases     []string `json:"aliases,omitempty"`
}

// VKeyResource 虚拟按键资源 URI
const VKeyResourceURI = "sap-gui-mcp://resources/vkeys"

// GetVKeyResourceDescription 返回虚拟按键资源描述
func GetVKeyResourceDescription() mcp.Resource {
	return mcp.NewResource(
		VKeyResourceURI,
		"SAP GUI Virtual Keys",
		mcp.WithResourceDescription("SAP GUI 虚拟按键完整列表，可用于 sap_send_key 工具。包括功能键、控制键组合和导航键。"),
		mcp.WithMIMEType("application/json"),
	)
}

// GetAllVKeys 返回所有可用的虚拟按键
func GetAllVKeys() []VKeyInfo {
	return []VKeyInfo{
		{Code: int(sapgui.VKeyEnter), Name: "ENTER", Description: "Enter/Return key", Aliases: []string{"RETURN", "CR"}},
		{Code: int(sapgui.VKeyF1), Name: "F1", Description: "F1 - Help"},
		{Code: int(sapgui.VKeyF2), Name: "F2", Description: "F2"},
		{Code: int(sapgui.VKeyF3), Name: "F3", Description: "F3 - Back/Exit"},
		{Code: int(sapgui.VKeyF4), Name: "F4", Description: "F4 - Prompt/Selection list"},
		{Code: int(sapgui.VKeyF5), Name: "F5", Description: "F5 - Refresh"},
		{Code: int(sapgui.VKeyF6), Name: "F6", Description: "F6"},
		{Code: int(sapgui.VKeyF7), Name: "F7", Description: "F7"},
		{Code: int(sapgui.VKeyF8), Name: "F8", Description: "F8 - Execute/Continue"},
		{Code: int(sapgui.VKeyF9), Name: "F9", Description: "F9"},
		{Code: int(sapgui.VKeyF10), Name: "F10", Description: "F10 - Command field"},
		{Code: int(sapgui.VKeyCtrlS), Name: "CTRL+S", Description: "Ctrl+S - Save", Aliases: []string{"SAVE"}},
		{Code: int(sapgui.VKeyF12), Name: "F12", Description: "F12 - Cancel"},
		{Code: int(sapgui.VKeyShiftF1), Name: "SHIFT+F1", Description: "Shift+F1"},
		{Code: int(sapgui.VKeyShiftF2), Name: "SHIFT+F2", Description: "Shift+F2"},
		{Code: int(sapgui.VKeyShiftF3), Name: "SHIFT+F3", Description: "Shift+F3"},
		{Code: int(sapgui.VKeyShiftF4), Name: "SHIFT+F4", Description: "Shift+F4"},
		{Code: int(sapgui.VKeyShiftF5), Name: "SHIFT+F5", Description: "Shift+F5"},
		{Code: int(sapgui.VKeyShiftF6), Name: "SHIFT+F6", Description: "Shift+F6"},
		{Code: int(sapgui.VKeyShiftF7), Name: "SHIFT+F7", Description: "Shift+F7"},
		{Code: int(sapgui.VKeyShiftF8), Name: "SHIFT+F8", Description: "Shift+F8"},
		{Code: int(sapgui.VKeyShiftF9), Name: "SHIFT+F9", Description: "Shift+F9"},
		{Code: int(sapgui.VKeyShiftF11), Name: "SHIFT+F11", Description: "Shift+F11"},
		{Code: int(sapgui.VKeyShiftF12), Name: "SHIFT+F12", Description: "Shift+F12"},
		{Code: int(sapgui.VKeyCtrlF1), Name: "CTRL+F1", Description: "Ctrl+F1"},
		{Code: int(sapgui.VKeyCtrlF2), Name: "CTRL+F2", Description: "Ctrl+F2"},
		{Code: int(sapgui.VKeyCtrlF3), Name: "CTRL+F3", Description: "Ctrl+F3"},
		{Code: int(sapgui.VKeyCtrlF4), Name: "CTRL+F4", Description: "Ctrl+F4"},
		{Code: int(sapgui.VKeyCtrlF5), Name: "CTRL+F5", Description: "Ctrl+F5"},
		{Code: int(sapgui.VKeyCtrlF6), Name: "CTRL+F6", Description: "Ctrl+F6"},
		{Code: int(sapgui.VKeyCtrlF7), Name: "CTRL+F7", Description: "Ctrl+F7"},
		{Code: int(sapgui.VKeyCtrlF8), Name: "CTRL+F8", Description: "Ctrl+F8"},
		{Code: int(sapgui.VKeyCtrlF9), Name: "CTRL+F9", Description: "Ctrl+F9"},
		{Code: int(sapgui.VKeyCtrlF10), Name: "CTRL+F10", Description: "Ctrl+F10"},
		{Code: int(sapgui.VKeyCtrlF11), Name: "CTRL+F11", Description: "Ctrl+F11"},
		{Code: int(sapgui.VKeyCtrlF12), Name: "CTRL+F12", Description: "Ctrl+F12"},
		{Code: int(sapgui.VKeyCtrlShiftF1), Name: "CTRL+SHIFT+F1", Description: "Ctrl+Shift+F1"},
		{Code: int(sapgui.VKeyCtrlShiftF2), Name: "CTRL+SHIFT+F2", Description: "Ctrl+Shift+F2"},
		{Code: int(sapgui.VKeyCtrlShiftF3), Name: "CTRL+SHIFT+F3", Description: "Ctrl+Shift+F3"},
		{Code: int(sapgui.VKeyCtrlShiftF4), Name: "CTRL+SHIFT+F4", Description: "Ctrl+Shift+F4"},
		{Code: int(sapgui.VKeyCtrlShiftF5), Name: "CTRL+SHIFT+F5", Description: "Ctrl+Shift+F5"},
		{Code: int(sapgui.VKeyCtrlShiftF6), Name: "CTRL+SHIFT+F6", Description: "Ctrl+Shift+F6"},
		{Code: int(sapgui.VKeyCtrlShiftF7), Name: "CTRL+SHIFT+F7", Description: "Ctrl+Shift+F7"},
		{Code: int(sapgui.VKeyCtrlShiftF8), Name: "CTRL+SHIFT+F8", Description: "Ctrl+Shift+F8"},
		{Code: int(sapgui.VKeyCtrlShiftF9), Name: "CTRL+SHIFT+F9", Description: "Ctrl+Shift+F9"},
		{Code: int(sapgui.VKeyCtrlShiftF10), Name: "CTRL+SHIFT+F10", Description: "Ctrl+Shift+F10"},
		{Code: int(sapgui.VKeyCtrlShiftF11), Name: "CTRL+SHIFT+F11", Description: "Ctrl+Shift+F11"},
		{Code: int(sapgui.VKeyCtrlShiftF12), Name: "CTRL+SHIFT+F12", Description: "Ctrl+Shift+F12"},
		{Code: int(sapgui.VKeyCtrlE), Name: "CTRL+E", Description: "Ctrl+E"},
		{Code: int(sapgui.VKeyCtrlF), Name: "CTRL+F", Description: "Ctrl+F - Find"},
		{Code: int(sapgui.VKeyCtrlN), Name: "CTRL+N", Description: "Ctrl+N - New"},
		{Code: int(sapgui.VKeyCtrlO), Name: "CTRL+O", Description: "Ctrl+O - Open"},
		{Code: int(sapgui.VKeyCtrlX), Name: "CTRL+X", Description: "Ctrl+X - Cut", Aliases: []string{"CUT"}},
		{Code: int(sapgui.VKeyCtrlC), Name: "CTRL+C", Description: "Ctrl+C - Copy", Aliases: []string{"COPY"}},
		{Code: int(sapgui.VKeyCtrlV), Name: "CTRL+V", Description: "Ctrl+V - Paste", Aliases: []string{"PASTE"}},
		{Code: int(sapgui.VKeyCtrlZ), Name: "CTRL+Z", Description: "Ctrl+Z - Undo", Aliases: []string{"UNDO"}},
		{Code: int(sapgui.VKeyCtrlPageUp), Name: "CTRL+PAGEUP", Description: "Ctrl+PageUp", Aliases: []string{"CTRL+PAGE_UP"}},
		{Code: int(sapgui.VKeyPageUp), Name: "PAGEUP", Description: "PageUp", Aliases: []string{"PAGE_UP", "PGUP"}},
		{Code: int(sapgui.VKeyPageDown), Name: "PAGEDOWN", Description: "PageDown", Aliases: []string{"PAGE_DOWN", "PGDN"}},
		{Code: int(sapgui.VKeyCtrlPageDown), Name: "CTRL+PAGEDOWN", Description: "Ctrl+PageDown", Aliases: []string{"CTRL+PAGE_DOWN"}},
		{Code: int(sapgui.VKeyCtrlG), Name: "CTRL+G", Description: "Ctrl+G"},
		{Code: int(sapgui.VKeyCtrlR), Name: "CTRL+R", Description: "Ctrl+R"},
		{Code: int(sapgui.VKeyCtrlP), Name: "CTRL+P", Description: "Ctrl+P - Print"},
	}
}

// VKeyResourceHandler 处理虚拟按键资源请求
func VKeyResourceHandler(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	vkeys := GetAllVKeys()

	data := map[string]interface{}{
		"description": "SAP GUI 虚拟按键 - 将这些按键名称与 sap_send_key 工具一起使用",
		"usage":       "调用 sap_send_key 并将 'key' 参数设置为此列表中的任何 'Name' 或 'Aliases' 值",
		"total_keys":  len(vkeys),
		"keys":        vkeys,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal vkeys: %w", err)
	}

	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			URI:      VKeyResourceURI,
			MIMEType: "application/json",
			Text:     string(jsonData),
		},
	}, nil
}
