package handle

import (
	"strings"

	"sap-gui-mcp/sapgui"
)

const loginRequiredMessage = "SAP session is not logged in; the requested business tool was not executed."

type loginState struct {
	LoggedIn    bool
	Reason      string
	User        string
	StatusText  string
	StatusType  string
	LoginScreen bool
	SessionID   string
}

func inspectLoginState(session *sapgui.GuiSession) loginState {
	state := loginState{LoggedIn: true}
	if info, err := session.Info(); err == nil {
		state.User = strings.TrimSpace(info.User())
		info.Release()
	}
	state.LoginScreen = isLoginScreen(session)
	state.StatusText, state.StatusType = readLoginGuardStatusbar(session)
	state.Reason = loginStateReason(state)
	state.LoggedIn = state.Reason == ""
	return state
}

func readLoginGuardStatusbar(session *sapgui.GuiSession) (string, string) {
	component, err := session.FindById("wnd[0]/sbar")
	if err != nil {
		return "", ""
	}
	defer component.Release()
	statusbar := component.AsGuiStatusbar()
	if statusbar == nil {
		return "", ""
	}
	text := ""
	if value, err := statusbar.Text(); err == nil {
		text = strings.TrimSpace(value)
	}
	messageType := ""
	if value, err := statusbar.MessageType(); err == nil {
		messageType = strings.TrimSpace(value)
	}
	return text, messageType
}

func loginStateReason(state loginState) string {
	if state.LoginScreen {
		return "login_screen"
	}
	if strings.TrimSpace(state.User) == "" {
		return "empty_user"
	}
	if isIncorrectPasswordStatus(state.StatusText) {
		return "invalid_credentials_statusbar"
	}
	return ""
}

func isIncorrectPasswordStatus(text string) bool {
	normalized := strings.ToLower(strings.TrimSpace(text))
	return normalized == "name or password is incorrect" ||
		strings.Contains(normalized, "name or password is incorrect")
}

func isLoginFieldElement(elementID string) bool {
	elementID = strings.ToUpper(strings.TrimSpace(elementID))
	return strings.Contains(elementID, "RSYST-")
}

func loginRequiredData(action, elementID string, state loginState) map[string]interface{} {
	result := map[string]interface{}{
		"success":               false,
		"business_success":      false,
		"verified":              true,
		"operation_state":       "blocked",
		"wait_state":            "login_required",
		"error_code":            "login_required",
		"action":                action,
		"session_id":            state.SessionID,
		"message":               loginRequiredMessage,
		"recovery_hint":         "Use open_sap_logon_pad with auto_login=true for Source='config' systems, or fill the RSYST-* login fields and send ENTER with sap_send_key.",
		"allowed_recovery":      []string{"text.set on RSYST-* login fields", "sap_send_key ENTER", "inspect_sap_gui view=statusbar", "sap_gui_get_session_info", "inspect_sap_gui view=tree"},
		"login_screen":          state.LoginScreen,
		"login_required_reason": state.Reason,
	}
	if strings.TrimSpace(elementID) != "" {
		result["element_id"] = responseElementID(elementID)
	}
	if state.User != "" {
		result["user"] = state.User
	}
	if state.StatusText != "" {
		result["statusbar_text"] = state.StatusText
	}
	if state.StatusType != "" {
		result["statusbar_message_type"] = state.StatusType
	}
	return result
}
