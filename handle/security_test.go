package handle

import (
	"context"
	"strings"
	"testing"

	"sap-gui-mcp/config"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestTextSetRejectsPasswordField(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	s := NewServer()
	result, err := s.TextHandler(ctx, mcp.CallToolRequest{Params: mcp.CallToolParams{
		Name: "text",
		Arguments: map[string]interface{}{
			"session_id": "con[0]/ses[0]",
			"element_id": "wnd[0]/usr/txtRSYST-BCODE",
			"action":     "set",
			"value":      "sentinel-password",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || !result.IsError {
		t.Fatalf("expected isError=true for password field write, got %#v", result)
	}
	text := result.Content[0].(mcp.TextContent).Text
	if !strings.Contains(strings.ToLower(text), "password") {
		t.Fatalf("error does not explain password-field rejection: %q", text)
	}
}

func TestReadOnlyToolPolicy(t *testing.T) {
	allowed := []struct {
		name string
		args map[string]interface{}
	}{
		{name: "inspect_sap_gui", args: map[string]interface{}{"session_id": "con[0]/ses[0]"}},
		{name: "table_read", args: map[string]interface{}{"session_id": "con[0]/ses[0]"}},
		{name: "session_manage", args: map[string]interface{}{"action": "list"}},
		{name: "text", args: map[string]interface{}{"action": "get"}},
		{name: "tree", args: map[string]interface{}{"action": "read_nodes"}},
		{name: "grid_view", args: map[string]interface{}{"operation": "selection", "action": "get_rows"}},
		{name: "login_to_sap", args: map[string]interface{}{"system": "R1E"}},
	}
	for _, tc := range allowed {
		if !isReadOnlyToolCallAllowed(tc.name, tc.args) {
			t.Errorf("read-only policy rejected %s %#v", tc.name, tc.args)
		}
	}

	denied := []struct {
		name string
		args map[string]interface{}
	}{
		{name: "send_command", args: map[string]interface{}{"command": "/nST03"}},
		{name: "press_button", args: map[string]interface{}{"element_id": "wnd[0]/tbar[0]/btn[8]"}},
		{name: "text", args: map[string]interface{}{"action": "set", "value": "x"}},
		{name: "table_write", args: map[string]interface{}{}},
		{name: "abap_editor", args: map[string]interface{}{"action": "activate"}},
		{name: "abap_debugger", args: map[string]interface{}{"action": "continue"}},
		{name: "session_manage", args: map[string]interface{}{"action": "create"}},
		{name: "grid_view", args: map[string]interface{}{"operation": "export"}},
	}
	for _, tc := range denied {
		if isReadOnlyToolCallAllowed(tc.name, tc.args) {
			t.Errorf("read-only policy allowed %s %#v", tc.name, tc.args)
		}
	}
}

func TestDialogsAlwaysRequireUserAction(t *testing.T) {
	for _, title := range []string{
		"SAP GUI Security",
		"Warning",
		"Confirm overwrite",
		"Information",
		"Multiple logon",
		"Unknown modal",
	} {
		if got := dialogAutomationAction(title); got != "user_action_required" {
			t.Errorf("dialog %q action = %q, want user_action_required", title, got)
		}
	}
}

func TestValidateConfiguredPipeLogin(t *testing.T) {
	system := &config.SapSystem{SID: "R1E", ConnName: "R1E", Mandt: "800", User: "basis"}
	payload := map[string]interface{}{
		"system":       "R1E",
		"conn_str":     "R1E",
		"client":       "800",
		"user":         "basis",
		"using_config": true,
	}
	if err := validateConfiguredPipeLogin(pipeWorkerRequest{Payload: payload}, system); err != nil {
		t.Fatalf("configured login rejected: %v", err)
	}
	for _, mutate := range []func(map[string]interface{}){
		func(m map[string]interface{}) { m["using_config"] = false },
		func(m map[string]interface{}) { m["conn_str"] = "S4H" },
		func(m map[string]interface{}) { m["client"] = "900" },
		func(m map[string]interface{}) { m["user"] = "other" },
	} {
		copyPayload := make(map[string]interface{}, len(payload))
		for key, value := range payload {
			copyPayload[key] = value
		}
		mutate(copyPayload)
		if err := validateConfiguredPipeLogin(pipeWorkerRequest{Payload: copyPayload}, system); err == nil {
			t.Errorf("configured login accepted mismatched payload: %#v", copyPayload)
		}
	}
}

func TestReadOnlyGridMenuListingIsNotAWrite(t *testing.T) {
	req := pipeWorkerRequest{Tool: "grid_view", Action: "dispatch", Payload: map[string]interface{}{"grid_action": "toolbar_list_menu_items"}}
	if writeOpPolicy("", req) {
		t.Fatal("toolbar_list_menu_items was classified as a worker write")
	}
	arguments := map[string]interface{}{"operation": "toolbar", "action": "list_menu_items"}
	if !isReadOnlyToolCallAllowed("grid_view", arguments) {
		t.Fatal("read-only middleware rejected toolbar list_menu_items")
	}
}
