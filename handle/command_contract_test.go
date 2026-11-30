package handle

import (
	"context"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestValidateCommandConfirmation(t *testing.T) {
	tests := []struct {
		name      string
		command   string
		confirmed bool
		wantErr   bool
	}{
		{name: "new session command", command: "/n", wantErr: true},
		{name: "new transaction command", command: "/nVA01", wantErr: true},
		{name: "case insensitive logoff", command: " /NeNd ", wantErr: true},
		{name: "logoff without confirmation", command: "/nex", wantErr: true},
		{name: "delete session", command: "/i", wantErr: true},
		{name: "buffer reset", command: "/$sync", wantErr: true},
		{name: "bare transaction normalizes to new session", command: "ST03", wantErr: true},
		{name: "confirmed dangerous command", command: "/nend", confirmed: true},
		{name: "open new session is not destructive", command: "/oVA01"},
		{name: "debugger command is not destructive", command: "/h"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCommandConfirmation(tt.command, tt.confirmed)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateCommandConfirmation(%q, %v) error = %v, wantErr %v", tt.command, tt.confirmed, err, tt.wantErr)
			}
			if tt.wantErr && err != nil && !strings.Contains(err.Error(), "confirm=true") {
				t.Fatalf("error %q does not explain explicit confirmation", err)
			}
		})
	}
}

func TestSendCommandHandlerRejectsDangerousCommandWithoutConfirm(t *testing.T) {
	server := &Server{}
	result, err := server.SendCommandHandler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Name: "send_command", Arguments: map[string]interface{}{
			"session_id": "con[0]/ses[1]",
			"command":    "/nEND",
		}},
	})
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if result == nil {
		t.Fatal("nil result")
	}
	structured, ok := result.StructuredContent.(map[string]interface{})
	if !ok {
		t.Fatalf("structured content type = %T", result.StructuredContent)
	}
	assertResultBool(t, structured, "success", false)
	assertResultBool(t, structured, "dispatch_accepted", false)
	assertResultBool(t, structured, "requires_confirmation", true)
}
