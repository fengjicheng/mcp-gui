package main

import (
	"encoding/json"
	"strings"
	"testing"

	"sap-gui-mcp/handle"

	"github.com/mark3labs/mcp-go/server"
)

func TestLoginSchemasDoNotExposePassword(t *testing.T) {
	s := server.NewMCPServer("test", "0.0.0")
	h := handle.NewServer()
	registerTools(s, h)
	registerPrompts(s, h)

	tool := s.GetTool("login_to_sap")
	if tool == nil {
		t.Fatal("login_to_sap is not registered")
	}
	toolJSON, err := json.Marshal(tool.Tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(toolJSON)), "password") {
		t.Fatalf("login_to_sap input schema exposes password: %s", toolJSON)
	}

	prompt := s.ListPrompts()["login_guide"]
	if prompt == nil {
		t.Fatal("login_guide is not registered")
	}
	promptJSON, err := json.Marshal(prompt.Prompt)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(promptJSON)), "password") {
		t.Fatalf("login_guide schema exposes password: %s", promptJSON)
	}
}
