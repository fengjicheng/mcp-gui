package handle

import (
	"context"
	"fmt"
	"strings"

	"sap-gui-mcp/config"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// IsPasswordElementID recognizes SAP GUI password field IDs before a value is
// sent to a worker. The worker also validates the runtime component type; this
// coordinator check prevents secrets from entering tool arguments and logs.
func IsPasswordElementID(elementID string) bool {
	id := strings.ToLower(strings.TrimSpace(elementID))
	if id == "" {
		return false
	}
	for _, marker := range []string{"bcode", "password", "passwd", "/pwd", "txtpwd", "pwd"} {
		if strings.Contains(id, marker) {
			return true
		}
	}
	return false
}

// ReadOnlyToolMiddleware enforces the server-mode boundary at the MCP tool
// handler boundary. writeOpPolicy is intentionally not used as authorization;
// this allowlist is the enforcement point.
func ReadOnlyToolMiddleware() server.ToolHandlerMiddleware {
	return func(next server.ToolHandlerFunc) server.ToolHandlerFunc {
		return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			cfg, err := config.GetConfig()
			if err != nil {
				return ErrorResponse("read-only authorization unavailable: %v", err)
			}
			if cfg.IsReadOnly() && !isReadOnlyToolCallAllowed(request.Params.Name, request.GetArguments()) {
				return ErrorResponse("read-only mode rejected tool %q; configure serverMode=full only for an explicitly authorized write workflow", request.Params.Name)
			}
			return next(ctx, request)
		}
	}
}

func isReadOnlyToolCallAllowed(name string, arguments map[string]interface{}) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	action := strings.ToLower(fmt.Sprint(arguments["action"]))
	operation := strings.ToLower(fmt.Sprint(arguments["operation"]))
	switch name {
	case "open_sap_logon_pad", "login_to_sap", "get_system_search", "sap_gui_get_session_info",
		"inspect_sap_gui", "find_by_id", "check_gui_busy", "worker_diagnostics",
		"wait_for_processing", "table_read":
		return true
	case "session_manage":
		return action == "list"
	case "text":
		return action == "get"
	case "tree":
		return strings.HasPrefix(action, "read_")
	case "grid_view":
		if operation == "selection" {
			switch action {
			case "get_rows", "get_cell", "get_current_cell", "get_selected_rows":
				return true
			}
		}
		if operation == "toolbar" {
			switch action {
			case "list_buttons", "list_menu_items", "get_column_order", "get_selection_mode", "get_title", "get_sort_type":
				return true
			}
		}
	}
	return false
}

// dialogAutomationAction is intentionally constant. SAP GUI modal dialogs can
// represent security, overwrite, commit, delete, or business warnings; title
// heuristics are not sufficient authority to press a button.
func dialogAutomationAction(_ string) string {
	return "user_action_required"
}
