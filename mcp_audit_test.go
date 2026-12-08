package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"sap-gui-mcp/config"

	"github.com/mark3labs/mcp-go/mcp"
)

func assertAuditPayloadRedacted(t *testing.T, payload any, secret string) {
	t.Helper()
	data, err := json.Marshal(redactPayloadForAudit(payload))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), secret) {
		t.Fatalf("audit payload contains secret %q: %s", secret, data)
	}
	if !strings.Contains(string(data), "REDACTED") {
		t.Fatalf("audit payload does not contain redaction marker: %s", data)
	}
}

func TestRedactPayloadForAuditPromptPassword(t *testing.T) {
	assertAuditPayloadRedacted(t, &mcp.GetPromptRequest{Params: mcp.GetPromptParams{
		Name:      "login_guide",
		Arguments: map[string]string{"password": "prompt-secret"},
	}}, "prompt-secret")
}

func TestRedactPayloadForAuditTextPasswordValue(t *testing.T) {
	assertAuditPayloadRedacted(t, &mcp.CallToolRequest{Params: mcp.CallToolParams{
		Name: "text",
		Arguments: map[string]interface{}{
			"action":     "set",
			"element_id": "wnd[0]/usr/txtRSYST-BCODE",
			"value":      "text-secret",
		},
	}}, "text-secret")
}

func TestRedactPayloadForAuditNestedSecrets(t *testing.T) {
	assertAuditPayloadRedacted(t, map[string]interface{}{
		"nested": map[string]interface{}{
			"password": "nested-secret",
			"token":    "nested-token",
		},
	}, "nested-secret")
}

func TestAuditContentOmittedByDefault(t *testing.T) {
	logger := &auditLogger{includeContent: false}
	attrs := logger.compactResultAttrs(auditSpan{}, "inspect_sap_gui", &mcp.CallToolResult{
		StructuredContent: map[string]interface{}{"text": "sap-business-secret"},
		Content:           []mcp.Content{mcp.NewTextContent("sap-business-secret")},
	})
	for _, attr := range attrs {
		data, _ := json.Marshal(attr.Value.Any())
		if strings.Contains(string(data), "sap-business-secret") {
			t.Fatalf("default audit attrs contain tool content: %s", data)
		}
	}
}

func TestAuditFullResultKeepsContent(t *testing.T) {
	dir := t.TempDir()
	logger := &auditLogger{includeContent: true, resultDir: dir, maxResultFiles: 10, maxResultAge: 24 * time.Hour}
	path, err := logger.writeFullResult(auditSpan{RequestID: "req", StartedAt: time.Now()}, "tool", &mcp.CallToolResult{
		Content: []mcp.Content{mcp.NewTextContent("sap-business-secret")},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "sap-business-secret") {
		t.Fatalf("external audit result lost Content: %s", data)
	}
}

func TestNewAuditLoggerRejectsUnwritableFile(t *testing.T) {
	cfg := &config.Config{AuditLogEnabled: true, AuditLogFile: t.TempDir(), AuditLogLevel: "info"}
	if _, err := newAuditLogger(cfg); err == nil {
		t.Fatal("newAuditLogger accepted a directory as the audit log file")
	}
}

func TestAuditRedactsConfirmationToken(t *testing.T) {
	request := &mcp.CallToolRequest{Params: mcp.CallToolParams{
		Name: "press_button",
		Arguments: map[string]interface{}{
			"confirmation_token": "confirmation-sentinel",
		},
	}}
	data, err := json.Marshal(redactPayloadForAudit(request))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "confirmation-sentinel") {
		t.Fatalf("confirmation token leaked into audit request: %s", data)
	}
}

func TestAuditOmitsNonToolResultContentByDefault(t *testing.T) {
	logger := &auditLogger{includeContent: false}
	attrs := logger.compactResultAttrs(auditSpan{}, "prompt", map[string]interface{}{"text": "sap-business-secret"})
	for _, attr := range attrs {
		data, _ := json.Marshal(attr.Value.Any())
		if strings.Contains(string(data), "sap-business-secret") {
			t.Fatalf("default audit attrs contain non-tool content: %s", data)
		}
	}
}

func TestAuditExternalResultRedactsConfirmationToken(t *testing.T) {
	dir := t.TempDir()
	logger := &auditLogger{includeContent: true, resultDir: dir, maxResultFiles: 10, maxResultAge: 24 * time.Hour}
	token := strings.Repeat("a", 64)
	path, err := logger.writeFullResult(auditSpan{RequestID: "req", StartedAt: time.Now()}, "press_button", &mcp.CallToolResult{
		StructuredContent: map[string]interface{}{"confirmation_token": token},
		Content:           []mcp.Content{mcp.NewTextContent("confirmation_token=" + token)},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), token) {
		t.Fatalf("confirmation token leaked into external audit result: %s", data)
	}
	if !strings.Contains(string(data), "content") {
		t.Fatalf("external audit result lost Content: %s", data)
	}
}
