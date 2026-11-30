package handle

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
)

// CommandInfo 表示 SAP 命令信息
type CommandInfo struct {
	Command     string   `json:"command"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Aliases     []string `json:"aliases,omitempty"`
	Warning     string   `json:"warning,omitempty"`
}

// CommandResource SAP 命令资源 URI
const CommandResourceURI = "sap-gui-mcp://resources/commands"

// GetCommandResourceDescription 返回 SAP 命令资源描述
func GetCommandResourceDescription() mcp.Resource {
	return mcp.NewResource(
		CommandResourceURI,
		"SAP GUI Commands",
		mcp.WithResourceDescription("SAP GUI 命令完整列表，可用于 send_command 工具。包括事务代码、会话管理、调试和缓冲区重置命令。"),
		mcp.WithMIMEType("application/json"),
	)
}

// GetAllCommands 返回所有可用的 SAP 命令
func GetAllCommands() []CommandInfo {
	return []CommandInfo{
		{
			Command:     "/n",
			Name:        "New Transaction",
			Description: "End current transaction and call a new transaction in the same session",
			Category:    "Transaction",
			Warning:     "Any changes not saved will be lost without warning",
		},
		{
			Command:     "/*",
			Name:        "Skip Initial Screen",
			Description: "Call a transaction in the same session and skip the initial screen",
			Category:    "Transaction",
			Aliases:     []string{"/*sick"},
		},
		{
			Command:     "/o",
			Name:        "Open Transaction in New Session",
			Description: "Open a transaction in a new session (e.g., /ova01). Without transaction code, opens session list",
			Category:    "Session",
			Aliases:     []string{"/osick"},
		},
		{
			Command:     "/i",
			Name:        "Delete Session",
			Description: "Delete the current session",
			Category:    "Session",
		},
		{
			Command:     "/ns000",
			Name:        "Return to Start Menu",
			Description: "End the current transaction and return to the start menu",
			Category:    "Session",
		},
		{
			Command:     "/nend",
			Name:        "Log Off",
			Description: "Logs off SAP system",
			Category:    "Session",
		},
		{
			Command:     "/nex",
			Name:        "Log Off Without Confirmation",
			Description: "Log off SAP system without a confirmation prompt",
			Category:    "Session",
			Warning:     "Any changes not saved will be lost",
		},
		{
			Command:     "/h",
			Name:        "Start Debugger",
			Description: "Start the Debugger",
			Category:    "Debugging",
		},
		{
			Command:     "/hs",
			Name:        "Start System Debugging",
			Description: "Start System Debugging",
			Category:    "Debugging",
		},
		{
			Command:     "/ha",
			Name:        "Start Debugging Without Screen Handling",
			Description: "Start Debugging but without screen handling",
			Category:    "Debugging",
		},
		{
			Command:     "/$SYNC",
			Name:        "Reset Buffers",
			Description: "Resets the buffers of the application server",
			Category:    "Buffer Reset",
		},
		{
			Command:     "/$CUA",
			Name:        "Reset CUA Buffer",
			Description: "Resets the CUA buffer of the application server",
			Category:    "Buffer Reset",
		},
		{
			Command:     "/$TAB",
			Name:        "Reset Table Buffers",
			Description: "Resets the TABLE buffers of the application server",
			Category:    "Buffer Reset",
		},
		{
			Command:     "/$NAM",
			Name:        "Reset Nametab Buffer",
			Description: "Resets the nametab buffer of the application server",
			Category:    "Buffer Reset",
		},
		{
			Command:     "/$DYN",
			Name:        "Reset Screen Buffer",
			Description: "Resets the screen buffer of the application server",
			Category:    "Buffer Reset",
		},
		{
			Command:     "/$ESM",
			Name:        "Reset Shared Memory Buffer",
			Description: "Resets the Exp./ Imp. Shared Memory Buffer of the application server",
			Category:    "Buffer Reset",
		},
		{
			Command:     "/$PXA",
			Name:        "Reset Program Buffer",
			Description: "Resets the Program (PXA) Buffer of the application server",
			Category:    "Buffer Reset",
		},
		{
			Command:     "/$OBJ",
			Name:        "Reset Shared Buffer",
			Description: "Resets the Shared Buffer of the application server",
			Category:    "Buffer Reset",
		},
	}
}

// CommandResourceHandler 处理 SAP 命令资源请求
func CommandResourceHandler(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	commands := GetAllCommands()

	categories := make(map[string][]CommandInfo)
	for _, cmd := range commands {
		categories[cmd.Category] = append(categories[cmd.Category], cmd)
	}

	data := map[string]interface{}{
		"description":    "SAP GUI 命令 - 将这些命令与 send_command 工具一起使用",
		"usage":          "调用 send_command 并将 'command' 参数设置为此列表中的任何 'Command' 值。对于事务，追加事务代码（例如 '/nva01', '/ose16n'）。/n...、/i、/$... 会丢弃未保存数据或重置共享状态，必须显式传 confirm=true，否则默认拒绝。",
		"total_commands": len(commands),
		"categories":     categories,
		"commands":       commands,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal commands: %w", err)
	}

	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			URI:      CommandResourceURI,
			MIMEType: "application/json",
			Text:     string(jsonData),
		},
	}, nil
}
