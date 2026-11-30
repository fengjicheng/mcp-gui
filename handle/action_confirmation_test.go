package handle

import (
	"context"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

func newActionConfirmationTestServer(t *testing.T) *Server {
	t.Helper()
	s := &Server{sessionManager: newSessionManager()}
	s.sessionManager.registerSession("con[0]/ses[1]", "test", map[string]interface{}{
		"system":            "DEV",
		"system_session_id": "SYSTEM-SESSION-1",
	})
	s.sessionManager.registerSession("con[0]/ses[2]", "test", map[string]interface{}{
		"system":            "DEV",
		"system_session_id": "SYSTEM-SESSION-2",
	})
	return s
}

func confirmationRequest(sessionID, elementID string) mcp.CallToolRequest {
	return mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: map[string]interface{}{
		"session_id": sessionID,
		"element_id": elementID,
		"wait_time":  1000,
	}}}
}

func requireConfirmationChallenge(t *testing.T, result *mcp.CallToolResult) (string, map[string]interface{}) {
	t.Helper()
	if result == nil || !result.IsError {
		t.Fatalf("confirmation challenge = %#v, want IsError result", result)
	}
	structured, ok := result.StructuredContent.(map[string]interface{})
	if !ok {
		t.Fatalf("structured content has type %T", result.StructuredContent)
	}
	if structured["error_code"] != "confirmation_required" || structured["requires_confirmation"] != true {
		t.Fatalf("challenge = %#v, want confirmation_required", structured)
	}
	token, ok := structured["confirmation_token"].(string)
	if !ok || token == "" {
		t.Fatalf("confirmation_token = %#v, want non-empty string", structured["confirmation_token"])
	}
	confirmation, ok := structured["confirmation"].(map[string]interface{})
	if !ok {
		t.Fatalf("confirmation has type %T", structured["confirmation"])
	}
	return token, confirmation
}

func TestConfirmBooleanAloneDoesNotAuthorizeDangerousAction(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	request := confirmationRequest("con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]")
	request.GetArguments()["confirm"] = true
	result, allowed := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	if allowed {
		t.Fatal("confirm=true without a server-issued token authorized the action")
	}
	requireConfirmationChallenge(t, result)
}

func TestActionConfirmationFailsClosedWithoutVerifiedSystem(t *testing.T) {
	s := &Server{sessionManager: newSessionManager()}
	s.sessionManager.registerSession("con[0]/ses[1]", "test", map[string]interface{}{})
	request := confirmationRequest("con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]")
	result, allowed := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	if allowed || result == nil {
		t.Fatalf("unverified system authorized action: result=%#v allowed=%t", result, allowed)
	}
	structured := result.StructuredContent.(map[string]interface{})
	if structured["error_code"] != "confirmation_target_unverified" {
		t.Fatalf("error_code = %#v, want confirmation_target_unverified", structured["error_code"])
	}
}

func TestActionConfirmationBindsTargetAndIsSingleUse(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	request := confirmationRequest("0:1", "wnd[0]/tbar[1]/btn[8]")
	challenge, allowed := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	if allowed {
		t.Fatal("dangerous action was allowed without confirmation")
	}
	token, confirmation := requireConfirmationChallenge(t, challenge)
	for key, want := range map[string]interface{}{
		"tool":       "press_button",
		"action":     "press_button",
		"session_id": "con[0]/ses[1]",
		"system":     "DEV",
		"element_id": "wnd[0]/tbar[1]/btn[8]",
	} {
		if got := confirmation[key]; got != want {
			t.Errorf("confirmation[%q] = %#v, want %#v", key, got, want)
		}
	}

	tests := []struct {
		name      string
		tool      string
		action    string
		sessionID string
		elementID string
	}{
		{name: "different session", tool: "press_button", action: "press_button", sessionID: "con[0]/ses[2]", elementID: "wnd[0]/tbar[1]/btn[8]"},
		{name: "different element", tool: "press_button", action: "press_button", sessionID: "con[0]/ses[1]", elementID: "wnd[0]/tbar[1]/btn[7]"},
		{name: "different action", tool: "abap_debugger", action: "stop", sessionID: "con[0]/ses[1]", elementID: debuggerStopButtonID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fresh, _ := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
			freshToken, _ := requireConfirmationChallenge(t, fresh)
			args := confirmationRequest("0:1", "wnd[0]/tbar[1]/btn[8]").GetArguments()
			args["confirmation_token"] = freshToken
			args["confirm"] = true
			mismatchRequest := mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: args}}
			result, allowed := s.requireActionConfirmation(mismatchRequest, tt.tool, tt.action, tt.sessionID, tt.elementID, nil)
			if allowed || result == nil || result.StructuredContent.(map[string]interface{})["error_code"] != "confirmation_invalid" {
				t.Fatalf("mismatched confirmation allowed: result=%#v allowed=%t", result, allowed)
			}
		})
	}

	args := request.GetArguments()
	args["confirmation_token"] = token
	args["confirm"] = true
	result, allowed := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	if !allowed || result != nil {
		t.Fatalf("matching confirmation rejected: result=%#v allowed=%t", result, allowed)
	}
	result, allowed = s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	if allowed || result == nil || result.StructuredContent.(map[string]interface{})["error_code"] != "confirmation_invalid" {
		t.Fatalf("confirmation token was reusable: result=%#v allowed=%t", result, allowed)
	}
}

func TestActionConfirmationRejectsChangedSystem(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	request := confirmationRequest("con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]")
	challenge, _ := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	token, _ := requireConfirmationChallenge(t, challenge)

	s.sessionManager.mu.Lock()
	s.sessionManager.sessionStates["con[0]/ses[1]"].System = "QAS"
	s.sessionManager.mu.Unlock()

	args := request.GetArguments()
	args["confirmation_token"] = token
	args["confirm"] = true
	result, allowed := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	if allowed || result == nil || result.StructuredContent.(map[string]interface{})["error_code"] != "confirmation_invalid" {
		t.Fatalf("system change invalidated binding: result=%#v allowed=%t", result, allowed)
	}
}

func TestActionConfirmationConcurrentReplayAllowsOneDispatch(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	request := confirmationRequest("con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]")
	challenge, _ := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	token, _ := requireConfirmationChallenge(t, challenge)
	request.GetArguments()["confirmation_token"] = token
	request.GetArguments()["confirm"] = true

	const attempts = 8
	results := make(chan bool, attempts)
	for i := 0; i < attempts; i++ {
		go func() {
			_, allowed := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
			results <- allowed
		}()
	}
	allowedCount := 0
	for i := 0; i < attempts; i++ {
		if <-results {
			allowedCount++
		}
	}
	if allowedCount != 1 {
		t.Fatalf("allowed confirmations = %d, want 1", allowedCount)
	}
}

func TestPressButtonHandlerRequiresServerConfirmation(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	request := confirmationRequest("0:1", "wnd[0]/tbar[1]/btn[8]")
	result, err := s.PressButtonHandler(context.Background(), request)
	if err != nil {
		t.Fatalf("PressButtonHandler returned error: %v", err)
	}
	_, confirmation := requireConfirmationChallenge(t, result)
	if confirmation["session_id"] != "con[0]/ses[1]" || confirmation["system"] != "DEV" || confirmation["element_id"] != "wnd[0]/tbar[1]/btn[8]" || confirmation["action"] != "press_button" {
		t.Fatalf("press_button confirmation target = %#v", confirmation)
	}
}

func TestAbapDebuggerHandlerRequiresServerConfirmationForMutation(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	s.sessionManager.mu.Lock()
	state := s.sessionManager.sessionStates["con[0]/ses[1]"]
	state.DebuggerVerified = true
	state.DebuggerVerification = debuggerVerificationVerified
	s.sessionManager.mu.Unlock()

	request := mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: map[string]interface{}{
		"action":     "set_variable",
		"session_id": "0:1",
		"name":       "FLAG",
		"value":      "",
	}}}
	result, err := s.AbapDebuggerHandler(context.Background(), request)
	if err != nil {
		t.Fatalf("AbapDebuggerHandler returned error: %v", err)
	}
	_, confirmation := requireConfirmationChallenge(t, result)
	if confirmation["session_id"] != "con[0]/ses[1]" || confirmation["system"] != "DEV" || confirmation["action"] != "set_variable" || confirmation["element_id"] != "debugger/variables" {
		t.Fatalf("debugger confirmation target = %#v", confirmation)
	}
}

func TestAbapDebuggerMutationActionsRequireConfirmation(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	s.sessionManager.mu.Lock()
	state := s.sessionManager.sessionStates["con[0]/ses[1]"]
	state.DebuggerVerified = true
	state.DebuggerVerification = debuggerVerificationVerified
	s.sessionManager.mu.Unlock()

	for action, spec := range abapDebuggerActions {
		if !spec.mutates {
			continue
		}
		t.Run(action, func(t *testing.T) {
			arguments := map[string]interface{}{
				"action":     action,
				"session_id": "con[0]/ses[1]",
			}
			switch action {
			case "set_variable":
				arguments["name"] = "FLAG"
				arguments["value"] = ""
			case "add_variable_watch":
				arguments["name"] = "FLAG"
			case "select_stack_frame":
				arguments["frame"] = 0
			case "set_breakpoint", "delete_breakpoint":
				arguments["element_id"] = "wnd[0]/usr/edt[1]"
				arguments["line"] = 10
			}
			request := mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: arguments}}
			result, err := s.AbapDebuggerHandler(context.Background(), request)
			if err != nil {
				t.Fatalf("AbapDebuggerHandler returned error: %v", err)
			}
			_, confirmation := requireConfirmationChallenge(t, result)
			if confirmation["action"] != action {
				t.Fatalf("confirmation action = %#v, want %q", confirmation["action"], action)
			}
		})
	}
}

func TestDebuggerConfirmationElementBinding(t *testing.T) {
	tests := []struct {
		action  string
		payload map[string]interface{}
		want    string
	}{
		{action: "stop", payload: map[string]interface{}{}, want: debuggerStopButtonID},
		{action: "set_variable", payload: map[string]interface{}{"name": "FLAG"}, want: "debugger/variables"},
		{action: "select_stack_frame", payload: map[string]interface{}{"frame": 1}, want: "debugger/call_stack"},
		{action: "set_breakpoint", payload: map[string]interface{}{"element_id": "wnd[0]/usr/edt[1]", "line": 10}, want: "wnd[0]/usr/edt[1]"},
	}
	for _, tt := range tests {
		if got := debuggerConfirmationElementID(tt.action, tt.payload); got != tt.want {
			t.Errorf("debuggerConfirmationElementID(%q) = %q, want %q", tt.action, got, tt.want)
		}
	}
}

func TestActionConfirmationChallengeExpiryMetadata(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	request := confirmationRequest("con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]")
	result, _ := s.requireActionConfirmation(request, "press_button", "press_button", "con[0]/ses[1]", "wnd[0]/tbar[1]/btn[8]", nil)
	structured := result.StructuredContent.(map[string]interface{})
	expires, ok := structured["confirmation_expires_at"].(string)
	if !ok {
		t.Fatalf("confirmation_expires_at = %#v", structured["confirmation_expires_at"])
	}
	if _, err := time.Parse(time.RFC3339, expires); err != nil {
		t.Fatalf("confirmation_expires_at %q is not RFC3339: %v", expires, err)
	}
}

func TestEquivalentWritePathsRequireConfirmation(t *testing.T) {
	s := newActionConfirmationTestServer(t)
	base := map[string]interface{}{
		"session_id": "con[0]/ses[1]",
		"element_id": "wnd[0]/usr/grid[0]",
	}
	tests := []struct {
		name    string
		args    map[string]interface{}
		handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
	}{
		{
			name:    "grid row press",
			args:    map[string]interface{}{"action": "press_button", "row_index": 0, "column": "MATNR"},
			handler: s.GridViewActionHandler,
		},
		{
			name:    "grid toolbar press",
			args:    map[string]interface{}{"action": "press", "button_id": "wnd[0]/tbar[1]/btn[8]"},
			handler: s.GridViewToolbarHandler,
		},
		{
			name:    "F8 key",
			args:    map[string]interface{}{"key": "F8", "window_id": "wnd[0]"},
			handler: s.SendKeyHandler,
		},
		{
			name:    "tree item press",
			args:    map[string]interface{}{"operation": "item", "action": "press_button", "node_key": "000001", "item_name": "1"},
			handler: s.handleTreeItem,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := make(map[string]interface{}, len(base)+len(tt.args))
			for key, value := range base {
				args[key] = value
			}
			for key, value := range tt.args {
				args[key] = value
			}
			result, err := tt.handler(context.Background(), mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: args}})
			if err != nil {
				t.Fatal(err)
			}
			requireConfirmationChallenge(t, result)
		})
	}
}
