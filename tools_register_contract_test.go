package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"sap-gui-mcp/handle"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func TestRegisteredNumericArgumentsUseIntegerSchema(t *testing.T) {
	srv := server.NewMCPServer("contract-test", "1", server.WithToolCapabilities(true))
	registerTools(srv, handle.NewServer())

	for toolName, entry := range srv.ListTools() {
		assertNoNumberSchemas(t, toolName, entry.Tool.InputSchema.Properties)
	}

	for _, tc := range []struct {
		tool     string
		property string
	}{
		{tool: "abap_debugger", property: "line"},
		{tool: "abap_debugger", property: "frame"},
		{tool: "table_read", property: "row_index"},
		{tool: "grid_view", property: "row_index"},
		{tool: "abap_editor", property: "line"},
		{tool: "press_button", property: "wait_time"},
	} {
		entry := srv.GetTool(tc.tool)
		if entry == nil {
			t.Fatalf("tool %q is not registered", tc.tool)
		}
		property, ok := entry.Tool.InputSchema.Properties[tc.property].(map[string]any)
		if !ok || property["type"] != "integer" {
			t.Errorf("%s.%s schema = %#v, want integer", tc.tool, tc.property, property)
		}
	}
}

func TestDangerousActionConfirmationSchema(t *testing.T) {
	srv := server.NewMCPServer("contract-test", "1", server.WithToolCapabilities(true))
	registerTools(srv, handle.NewServer())
	for _, toolName := range []string{"press_button", "abap_debugger"} {
		entry := srv.GetTool(toolName)
		if entry == nil {
			t.Fatalf("tool %q is not registered", toolName)
		}
		for propertyName, wantType := range map[string]string{"confirm": "boolean", "confirmation_token": "string"} {
			property, ok := entry.Tool.InputSchema.Properties[propertyName].(map[string]any)
			if !ok || property["type"] != wantType {
				t.Errorf("%s.%s schema = %#v, want %s", toolName, propertyName, property, wantType)
			}
		}
	}
}

func assertNoNumberSchemas(t *testing.T, path string, value interface{}) {
	t.Helper()
	switch typed := value.(type) {
	case map[string]any:
		if typed["type"] == "number" {
			t.Errorf("%s uses number schema; numeric tool arguments must not be silently truncated", path)
		}
		for key, child := range typed {
			assertNoNumberSchemas(t, path+"."+key, child)
		}
	case []any:
		for _, child := range typed {
			assertNoNumberSchemas(t, path, child)
		}
	}
}

func TestMCPServerRejectsFractionalIntegerArguments(t *testing.T) {
	srv := newMCPServer(nil)
	registerTools(srv, handle.NewServer())

	tests := []struct {
		name      string
		tool      string
		arguments map[string]interface{}
	}{
		{
			name: "debugger frame",
			tool: "abap_debugger",
			arguments: map[string]interface{}{
				"action":     "select_stack_frame",
				"session_id": "0:1",
				"frame":      1.5,
			},
		},
		{
			name: "table row index",
			tool: "table_read",
			arguments: map[string]interface{}{
				"action":     "cell",
				"session_id": "0:1",
				"element_id": "wnd[0]/usr/tbl[1]",
				"row_index":  2.5,
				"column":     "MATNR",
			},
		},
		{
			name: "nested editor line",
			tool: "abap_editor",
			arguments: map[string]interface{}{
				"action":     "apply_edits",
				"session_id": "0:1",
				"element_id": "wnd[0]/usr/edt[1]",
				"edits": []map[string]interface{}{
					{"op": "replace_range", "line": 1.5, "end_line": 2, "value": "X"},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, err := json.Marshal(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      1,
				"method":  "tools/call",
				"params": map[string]interface{}{
					"name":      tt.tool,
					"arguments": tt.arguments,
				},
			})
			if err != nil {
				t.Fatalf("marshal request: %v", err)
			}
			response := srv.HandleMessage(context.Background(), message)
			rpc, ok := response.(mcp.JSONRPCResponse)
			if !ok {
				t.Fatalf("response has type %T", response)
			}
			result, ok := rpc.Result.(*mcp.CallToolResult)
			if !ok {
				t.Fatalf("result has type %T", rpc.Result)
			}
			if !result.IsError {
				t.Fatalf("fractional integer argument reached handler: %#v", result)
			}
			if len(result.Content) != 1 {
				t.Fatalf("content count = %d, want 1", len(result.Content))
			}
			text, ok := result.Content[0].(mcp.TextContent)
			if !ok || !strings.Contains(strings.ToLower(text.Text), "integer") {
				t.Fatalf("validation message = %#v, want integer type error", result.Content[0])
			}
		})
	}
}
