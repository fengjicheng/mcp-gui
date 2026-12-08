package handle

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

const (
	actionConfirmationTTL         = 2 * time.Minute
	maxPendingActionConfirmations = 128
	actionConfirmationTokenBytes  = 32
)

type actionConfirmationTarget struct {
	Tool            string
	Action          string
	SessionID       string
	System          string
	SystemSessionID string
	ElementID       string
}

type actionConfirmation struct {
	Target      actionConfirmationTarget
	Fingerprint string
	ExpiresAt   time.Time
}

// requireActionConfirmation enforces a server-issued, single-use challenge for
// dangerous actions. The challenge is bound to the current SAP identity and
// the exact action target, not merely to a client-supplied confirm boolean.
func (s *Server) requireActionConfirmation(request mcp.CallToolRequest, tool, action, sessionID, elementID string, payload map[string]interface{}) (*mcp.CallToolResult, bool) {
	sessionID = canonicalSessionIDInput(sessionID)
	info, found := s.confirmationSession(sessionID)
	if !found || strings.TrimSpace(info.System) == "" {
		return actionConfirmationError(sessionID, "confirmation_target_unverified", "Dangerous action was not confirmed because the SAP system identity is not verified. Observe the session before retrying."), false
	}
	target := actionConfirmationTarget{
		Tool:            strings.TrimSpace(tool),
		Action:          strings.TrimSpace(action),
		SessionID:       sessionID,
		System:          strings.ToUpper(strings.TrimSpace(info.System)),
		SystemSessionID: strings.TrimSpace(info.SystemSessionID),
		ElementID:       strings.TrimSpace(elementID),
	}
	fingerprint, err := actionConfirmationFingerprint(request, payload)
	if err != nil {
		return actionConfirmationError("", "invalid_request", fmt.Sprintf("Cannot confirm dangerous action: %v", err)), false
	}

	confirm, err := actionConfirmationBool(request)
	if err != nil {
		return actionConfirmationError("", "invalid_request", err.Error()), false
	}
	token, err := actionConfirmationToken(request)
	if err != nil {
		return actionConfirmationError("", "invalid_request", err.Error()), false
	}
	if token == "" {
		token, expiresAt, issueErr := s.issueActionConfirmation(target, fingerprint)
		if issueErr != nil {
			return actionConfirmationError(sessionID, "confirmation_unavailable", issueErr.Error()), false
		}
		return actionConfirmationChallenge(target, token, expiresAt), false
	}
	if !confirm {
		return actionConfirmationError(sessionID, "confirmation_not_confirmed", "A confirmation token was supplied, but confirm=true is required."), false
	}
	if err := s.consumeActionConfirmation(token, target, fingerprint, time.Now()); err != nil {
		return actionConfirmationError(sessionID, "confirmation_invalid", err.Error()), false
	}
	return nil, true
}

func (s *Server) confirmationSession(sessionID string) (KnownSessionInfo, bool) {
	if s == nil || s.sessionManager == nil || sessionID == "" {
		return KnownSessionInfo{}, false
	}
	for _, info := range s.sessionManager.listKnownSessions() {
		if info.SessionID == sessionID {
			return info, true
		}
	}
	return KnownSessionInfo{}, false
}

func actionConfirmationBool(request mcp.CallToolRequest) (bool, error) {
	value, exists := request.GetArguments()["confirm"]
	if !exists {
		return false, nil
	}
	confirm, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("confirm must be a boolean")
	}
	return confirm, nil
}

func actionConfirmationToken(request mcp.CallToolRequest) (string, error) {
	value, exists := request.GetArguments()["confirmation_token"]
	if !exists {
		return "", nil
	}
	token, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("confirmation_token must be a string")
	}
	return strings.TrimSpace(token), nil
}

func actionConfirmationFingerprint(request mcp.CallToolRequest, payload map[string]interface{}) (string, error) {
	parameters := cloneMap(payload)
	if parameters == nil {
		parameters = cloneMap(request.GetArguments())
	}
	if parameters == nil {
		parameters = map[string]interface{}{}
	}
	for _, key := range []string{"confirm", "confirmation_token", "session_id", "element_id", "action"} {
		delete(parameters, key)
	}
	encoded, err := json.Marshal(parameters)
	if err != nil {
		return "", fmt.Errorf("encode confirmation target: %w", err)
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

func actionConfirmationError(sessionID, code, message string) *mcp.CallToolResult {
	data := map[string]interface{}{
		"success":               false,
		"error_code":            code,
		"wait_state":            code,
		"requires_confirmation": true,
		"message":               message,
	}
	if sessionID != "" {
		data["session_id"] = sessionID
	}
	result, _ := JSONResponse(data)
	return result
}

func actionConfirmationChallenge(target actionConfirmationTarget, token string, expiresAt time.Time) *mcp.CallToolResult {
	confirmation := map[string]interface{}{
		"tool":       target.Tool,
		"action":     target.Action,
		"session_id": target.SessionID,
		"system":     target.System,
		"element_id": target.ElementID,
	}
	// SystemSessionID participates in the server-side binding but remains a
	// diagnostic identifier and is not exposed in the public challenge.
	result, _ := JSONResponse(map[string]interface{}{
		"success":                 false,
		"error_code":              "confirmation_required",
		"wait_state":              "confirmation_required",
		"requires_confirmation":   true,
		"confirmation_token":      token,
		"confirmation":            confirmation,
		"confirmation_expires_at": expiresAt.UTC().Format(time.RFC3339),
		"session_id":              target.SessionID,
		"message":                 "Dangerous action requires confirmation. Review the bound session/system/element/action, then repeat the same call with confirm=true and confirmation_token.",
	})
	return result
}

func (s *Server) issueActionConfirmation(target actionConfirmationTarget, fingerprint string) (string, time.Time, error) {
	random := make([]byte, actionConfirmationTokenBytes)
	if _, err := io.ReadFull(rand.Reader, random); err != nil {
		return "", time.Time{}, fmt.Errorf("create confirmation token: %w", err)
	}
	token := hex.EncodeToString(random)
	now := time.Now()
	expiresAt := now.Add(actionConfirmationTTL)

	s.confirmationMu.Lock()
	defer s.confirmationMu.Unlock()
	if s.actionConfirmations == nil {
		s.actionConfirmations = make(map[string]actionConfirmation)
	}
	for existingToken, existing := range s.actionConfirmations {
		if !now.Before(existing.ExpiresAt) {
			delete(s.actionConfirmations, existingToken)
		}
	}
	if len(s.actionConfirmations) >= maxPendingActionConfirmations {
		oldestToken := ""
		var oldestExpiry time.Time
		for existingToken, existing := range s.actionConfirmations {
			if oldestToken == "" || existing.ExpiresAt.Before(oldestExpiry) {
				oldestToken = existingToken
				oldestExpiry = existing.ExpiresAt
			}
		}
		delete(s.actionConfirmations, oldestToken)
	}
	s.actionConfirmations[token] = actionConfirmation{Target: target, Fingerprint: fingerprint, ExpiresAt: expiresAt}
	return token, expiresAt, nil
}

func (s *Server) consumeActionConfirmation(token string, target actionConfirmationTarget, fingerprint string, now time.Time) error {
	s.confirmationMu.Lock()
	defer s.confirmationMu.Unlock()
	confirmation, exists := s.actionConfirmations[token]
	delete(s.actionConfirmations, token)
	if !exists {
		return fmt.Errorf("confirmation token is unknown or has already been used")
	}
	if !now.Before(confirmation.ExpiresAt) {
		return fmt.Errorf("confirmation token has expired")
	}
	if confirmation.Target != target || confirmation.Fingerprint != fingerprint {
		return fmt.Errorf("confirmation token does not match the current session/system/element/action")
	}
	return nil
}

func debuggerConfirmationElementID(action string, payload map[string]interface{}) string {
	elementID, _ := payload["element_id"].(string)
	if elementID = strings.TrimSpace(elementID); elementID != "" {
		return elementID
	}
	switch action {
	case "step_into":
		return debuggerStepIntoButtonID
	case "step_over":
		return debuggerStepOverButtonID
	case "step_out":
		return debuggerStepOutButtonID
	case "continue":
		return debuggerContinueButtonID
	case "stop":
		return debuggerStopButtonID
	case "set_variable", "add_variable_watch":
		return "debugger/variables"
	case "select_stack_frame":
		return "debugger/call_stack"
	default:
		return ""
	}
}
