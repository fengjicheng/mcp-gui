package main

import (
	"slices"
	"testing"

	"sap-gui-mcp/handle"

	"github.com/mark3labs/mcp-go/server"
)

func TestOpenSapLogonPadSchemaExposesForce(t *testing.T) {
	s := server.NewMCPServer("test", "1.0.0")
	registerTools(s, handle.NewServer())

	tool := s.ListTools()["open_sap_logon_pad"]
	if tool == nil {
		t.Fatal("open_sap_logon_pad is not registered")
	}
	force, ok := tool.Tool.InputSchema.Properties["force"].(map[string]any)
	if !ok {
		t.Fatal("open_sap_logon_pad schema does not expose force")
	}
	if force["type"] != "boolean" {
		t.Errorf("force type = %v, want boolean", force["type"])
	}
	if force["default"] != false {
		t.Errorf("force default = %v, want false", force["default"])
	}
}

func TestToolRegistryContract(t *testing.T) {
	s := server.NewMCPServer("test", "1.0.0")
	registerTools(s, handle.NewServer())
	tools := s.ListTools()

	wantNames := []string{
		"open_sap_logon_pad",
		"login_to_sap",
		"sap_gui_get_session_info",
		"get_system_search",
		"send_command",
		"sap_send_key",
		"inspect_sap_gui",
		"find_by_id",
		"check_gui_busy",
		"text",
		"element_cursor",
		"checkbox",
		"combo_box",
		"radio_button",
		"press_button",
		"select_menu",
		"tab",
		"wait_for_processing",
		"scrollbar",
		"window",
		"table_read",
		"table_select",
		"table_write",
		"table_scroll",
		"grid_view",
		"tree",
		"context_menu_select",
		"textedit",
		"calendar",
		"abap_editor",
		"session_manage",
		"abap_debugger",
		"worker_diagnostics",
	}
	slices.Sort(wantNames)
	gotNames := make([]string, 0, len(tools))
	for name := range tools {
		gotNames = append(gotNames, name)
	}
	slices.Sort(gotNames)
	if !slices.Equal(gotNames, wantNames) {
		t.Fatalf("registered tools = %v, want %v", gotNames, wantNames)
	}

	withoutSessionID := map[string]bool{
		"open_sap_logon_pad": true,
		"login_to_sap":       true,
		"get_system_search":  true,
		"worker_diagnostics": true,
	}
	conditionalSessionID := map[string]bool{
		"check_gui_busy": true,
		"session_manage": true,
	}
	for name, registered := range tools {
		_, hasSessionID := registered.Tool.InputSchema.Properties["session_id"]
		required := slices.Contains(registered.Tool.InputSchema.Required, "session_id")
		switch {
		case withoutSessionID[name]:
			if hasSessionID || required {
				t.Errorf("%s must not declare session_id", name)
			}
		case conditionalSessionID[name]:
			if !hasSessionID || required {
				t.Errorf("%s must declare session_id as optional/conditional", name)
			}
		default:
			if !hasSessionID || !required {
				t.Errorf("%s must require session_id", name)
			}
		}
	}
}
