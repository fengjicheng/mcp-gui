package handle

import (
	"context"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// inferAbapEditorTokenAtColumn extracts the ABAP token at the given column position.
// Used by open_reference action to determine which symbol to navigate to.
func inferAbapEditorTokenAtColumn(lineText string, col int32) string {
	if lineText == "" {
		return ""
	}
	runes := []rune(lineText)
	if len(runes) == 0 {
		return ""
	}

	idx := int(col)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(runes) {
		idx = len(runes) - 1
	}
	if !isAbapReferenceTokenRune(runes[idx]) && idx > 0 && isAbapReferenceTokenRune(runes[idx-1]) {
		idx--
	}
	if !isAbapReferenceTokenRune(runes[idx]) {
		return ""
	}

	start := idx
	for start > 0 && isAbapReferenceTokenRune(runes[start-1]) {
		start--
	}
	end := idx + 1
	for end < len(runes) && isAbapReferenceTokenRune(runes[end]) {
		end++
	}
	return strings.TrimSpace(string(runes[start:end]))
}

func isAbapReferenceTokenRune(r rune) bool {
	return r == '_' || r == '-' || r == '~' || r == '/' ||
		(r >= '0' && r <= '9') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= 'a' && r <= 'z')
}

// runAbapEditorExecuteByPipe dispatches a plain (non-debug) execute OKCode
// through a pipe worker so the coordinator never touches SAP GUI COM.
func (s *Server) runAbapEditorExecuteByPipe(ctx context.Context, request mcp.CallToolRequest, elementID string) (*mcp.CallToolResult, error) {
	sessionID := canonicalSessionIDInput(requestSessionID(request))
	if sessionID == "" {
		return ErrorResponse("session_id is required for abap_editor execute; call session_manage action=list first")
	}
	executeOKCode := strings.TrimSpace(request.GetString("execute_okcode", "=ONLI"))
	if executeOKCode == "" {
		executeOKCode = "=ONLI"
	}
	dispatch := normalizeCommandDispatch(executeOKCode)
	if dispatch.SessionEffect == sessionEffectCreatesSession {
		return ErrorResponse("execute_okcode must not create a session; use send_command for %s", dispatch.NormalizedCommand)
	}
	call, err := s.callPipeWorker(ctx, "abap-editor-execute", sessionID, pipeWorkerRequest{
		Tool:   "session",
		Action: "send_command",
		Payload: map[string]interface{}{
			"command": executeOKCode,
		},
	}, pipeWorkerRequestTimeout())
	worker := pipeWorkerResultMap(call, "abap-editor-execute", sessionID)
	if err != nil {
		return ErrorResponse("Failed to dispatch ABAP editor execute with OKCode %s through pipe worker: %v", executeOKCode, err)
	}
	if !call.Response.Success {
		return ErrorResponse("Pipe worker failed to dispatch ABAP editor execution: %s", firstNonEmpty(call.Response.Message, "unknown error"))
	}
	return SuccessResponse(map[string]interface{}{
		"success":           true,
		"element_id":        elementID,
		"session_id":        sessionID,
		"action":            "execute",
		"dispatch_method":   "pipe_worker",
		"dispatch_accepted": true,
		"execute_okcode":    executeOKCode,
		"worker":            worker,
		"worker_response":   call.Response.Data,
		"message":           "ABAP editor execute was dispatched through pipe worker. Use inspect_sap_gui view=screen or views=[\"statusbar\"] to observe the execution result.",
	})
}
