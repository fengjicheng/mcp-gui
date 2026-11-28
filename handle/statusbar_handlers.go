package handle

import (
	"context"
	"fmt"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

func messageTypeDescription(messageType string) string {
	switch messageType {
	case "S":
		return "Success"
	case "E":
		return "Error"
	case "W":
		return "Warning"
	case "I":
		return "Information"
	case "A":
		return "Abort"
	case "":
		return "No message"
	default:
		return "Unknown"
	}
}

// WaitForProcessingHandler reports coordinator-owned execution transitions
// without issuing COM, then falls back to SAP-level busy polling.
func (s *Server) WaitForProcessingHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sessionID, err := requireExplicitSessionID(request)
	if err != nil {
		return ErrorResponse("%s", err)
	}
	if snapshot, ok := s.sessionManager.executionWaitSnapshot(sessionID); ok {
		if state, stateOK := snapshot["session_state"].(map[string]interface{}); stateOK {
			enrichSessionStateFields(snapshot, state)
		}
		return JSONResponse(snapshot)
	}
	timeoutSec := request.GetFloat("timeout", 30.0)
	return s.callReadWorker(ctx, request, "session-wait-processing", "session", "wait_processing", map[string]interface{}{
		"timeout": int(timeoutSec),
	})
}

func safeWaitForProcessing(session *sapgui.GuiSession, timeoutSec int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("COM panic during WaitForProcessing: %v", r)
		}
	}()
	return session.WaitForProcessing(timeoutSec)
}
