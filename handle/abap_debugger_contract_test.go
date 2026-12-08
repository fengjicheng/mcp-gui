package handle

import (
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestValidateAbapDebuggerPayloadRejectsFractionalNumbers(t *testing.T) {
	tests := []struct {
		name      string
		action    string
		arguments map[string]interface{}
	}{
		{name: "line", action: "set_breakpoint", arguments: map[string]interface{}{"element_id": "wnd[0]/usr/edt[1]", "line": 2.5}},
		{name: "frame", action: "select_stack_frame", arguments: map[string]interface{}{"frame": 1.5}},
		{name: "context lines", action: "info", arguments: map[string]interface{}{"context_lines": 1.5}},
		{name: "max stack frames", action: "info", arguments: map[string]interface{}{"max_stack_frames": 3.5}},
		{name: "max variables", action: "info", arguments: map[string]interface{}{"max_variables": 4.5}},
		{name: "max rows", action: "get_variables", arguments: map[string]interface{}{"max_rows": 5.5}},
		{name: "start row", action: "get_variables", arguments: map[string]interface{}{"start_row": 0.5}},
		{name: "numeric string", action: "select_stack_frame", arguments: map[string]interface{}{"frame": "1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: tt.arguments}}
			if _, err := validateAbapDebuggerPayload(request, tt.action); err == nil {
				t.Fatal("fractional or non-number argument was silently accepted")
			}
		})
	}
}

func TestDebuggerWriteVariableAcceptsEmptyStringValue(t *testing.T) {
	request := pipeWorkerRequest{
		SessionID: "con[0]/ses[1]",
		Payload: map[string]interface{}{
			"name":  "FLAG",
			"value": "",
		},
	}
	response := handleDebuggerWriteVariable(request, pipeWorkerInfo{})
	if response.ErrorCode == "missing_required" || strings.Contains(response.Message, "payload.value is required") {
		t.Fatalf("empty string value was rejected as missing: %#v", response)
	}
	if response.ErrorCode != "sap_com_error" {
		t.Fatalf("ErrorCode = %q, want sap_com_error from the deliberately absent COM context", response.ErrorCode)
	}
}

func TestDebuggerWriteVariableStillRejectsMissingOrInvalidValue(t *testing.T) {
	tests := []struct {
		value interface{}
		code  string
	}{
		{value: nil, code: "missing_required"},
		{value: 42, code: "invalid_value"},
	}
	for _, tt := range tests {
		request := pipeWorkerRequest{
			SessionID: "con[0]/ses[1]",
			Payload: map[string]interface{}{
				"name":  "FLAG",
				"value": tt.value,
			},
		}
		response := handleDebuggerWriteVariable(request, pipeWorkerInfo{})
		if response.Success || response.ErrorCode != tt.code {
			t.Errorf("value %#v: response = %#v, want error code %q", tt.value, response, tt.code)
		}
	}
}
