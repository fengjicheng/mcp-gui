package handle

import (
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestJSONResponseMarksBusinessFailuresAsToolErrors(t *testing.T) {
	tests := []struct {
		name    string
		data    map[string]interface{}
		wantErr bool
	}{
		{name: "success false", data: map[string]interface{}{"success": false}, wantErr: true},
		{name: "business success false", data: map[string]interface{}{"success": true, "business_success": false}, wantErr: true},
		{name: "overall business success false", data: map[string]interface{}{"success": true, "overall_business_success": false}, wantErr: true},
		{name: "success true", data: map[string]interface{}{"success": true}, wantErr: false},
		{name: "no verdict", data: map[string]interface{}{"message": "informational"}, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := JSONResponse(tt.data)
			if err != nil {
				t.Fatalf("JSONResponse returned error: %v", err)
			}
			if result.IsError != tt.wantErr {
				t.Fatalf("IsError = %t, want %t", result.IsError, tt.wantErr)
			}
		})
	}
}

func TestSanitizeMarksBusinessFailureAsToolError(t *testing.T) {
	result := &mcp.CallToolResult{StructuredContent: map[string]interface{}{"success": false}}
	SanitizeToolResultForClient(result)
	if !result.IsError {
		t.Fatal("sanitizer did not mark business failure as IsError")
	}
}

func TestPressButtonResponsePreservesRetrySafetyEvidence(t *testing.T) {
	result, err := PressButtonResponse(map[string]interface{}{
		"success": false,
		"worker_response": map[string]interface{}{
			"unsafe_until_verified": true,
			"retry_safe":            false,
		},
	})
	if err != nil {
		t.Fatalf("PressButtonResponse returned error: %v", err)
	}
	SanitizeToolResultForClient(result)
	structured := result.StructuredContent.(map[string]interface{})
	if structured["unsafe_until_verified"] != true {
		t.Errorf("unsafe_until_verified = %#v, want true", structured["unsafe_until_verified"])
	}
	if got, exists := structured["retry_safe"]; !exists || got != false {
		t.Errorf("retry_safe = %#v (exists=%t), want false", got, exists)
	}
	if !result.IsError {
		t.Error("failed button response is not marked IsError")
	}
}

func TestSanitizePreservesSessionSafetyEvidence(t *testing.T) {
	result, err := JSONResponse(map[string]interface{}{
		"success": false,
		"session_state": map[string]interface{}{
			"unsafe_until_verified": true,
		},
		"worker_response": map[string]interface{}{
			"retry_safe":            false,
			"action_result_unknown": true,
			"operation_state":       "dispatched_unknown",
		},
	})
	if err != nil {
		t.Fatalf("JSONResponse returned error: %v", err)
	}

	SanitizeToolResultForClient(result)

	structured, ok := result.StructuredContent.(map[string]interface{})
	if !ok {
		t.Fatalf("structured content has type %T", result.StructuredContent)
	}
	if got := structured["unsafe_until_verified"]; got != true {
		t.Errorf("unsafe_until_verified = %#v, want true", got)
	}
	if got, exists := structured["retry_safe"]; !exists || got != false {
		t.Errorf("retry_safe = %#v (exists=%t), want false", got, exists)
	}
	if got := structured["action_result_unknown"]; got != true {
		t.Errorf("action_result_unknown = %#v, want true", got)
	}
	if got := structured["operation_state"]; got != "dispatched_unknown" {
		t.Errorf("operation_state = %#v, want dispatched_unknown", got)
	}
	for _, hidden := range []string{"session_state", "worker_response"} {
		if _, exists := structured[hidden]; exists {
			t.Errorf("internal field %q was not sanitized", hidden)
		}
	}
	if !result.IsError {
		t.Error("business failure lost IsError during sanitization")
	}
	if len(result.Content) != 1 {
		t.Fatalf("content count = %d, want 1", len(result.Content))
	}
	text, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("content has type %T", result.Content[0])
	}
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(text.Text), &body); err != nil {
		t.Fatalf("decode refreshed text: %v", err)
	}
	if body["unsafe_until_verified"] != true {
		t.Errorf("text unsafe_until_verified = %#v, want true", body["unsafe_until_verified"])
	}
	if got, exists := body["retry_safe"]; !exists || got != false {
		t.Errorf("text retry_safe = %#v (exists=%t), want false", got, exists)
	}
}
