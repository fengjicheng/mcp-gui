//go:build windows

package handle

import (
	"errors"
	"fmt"
	"strings"

	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

// HandlerFunc is the signature for all pipe worker request handlers.
// Each handler receives the request and worker info, and returns a response.
type HandlerFunc func(pipeWorkerRequest, pipeWorkerInfo) pipeWorkerResponse

type workerLoginPolicy uint8

const (
	workerLoginRequired workerLoginPolicy = iota
	workerLoginSkipped
	workerLoginFieldRecovery
	workerLoginEnterRecovery
)

type workerHandlerEntry struct {
	handler     HandlerFunc
	loginPolicy workerLoginPolicy
}

// handlerRegistry maps "tool/action" to the corresponding handler function.
// This replaces the giant switch statement in executePipeWorkerRequest.
var handlerRegistry = make(map[string]workerHandlerEntry)

// registerHandler adds a handler to the registry.
func registerHandler(tool, action string, handler HandlerFunc) {
	registerHandlerWithLoginPolicy(tool, action, workerLoginRequired, handler)
}

func registerHandlerWithLoginPolicy(tool, action string, policy workerLoginPolicy, handler HandlerFunc) {
	key := tool + "/" + action
	handlerRegistry[key] = workerHandlerEntry{handler: handler, loginPolicy: policy}
}

// init registers all handlers. This runs once when the package is loaded.
func init() {
	// Health and core session handlers.
	registerHandlerWithLoginPolicy("health", "ping", workerLoginSkipped, handleHealthPing)
	registerHandlerWithLoginPolicy("session", "info", workerLoginSkipped, handleSessionInfo)
	registerHandlerWithLoginPolicy("session", "busy", workerLoginSkipped, handleSessionBusy)
	registerHandlerWithLoginPolicy("session", "verify_debugger_session", workerLoginSkipped, handleVerifyDebuggerSession)
	registerHandler("component", "find_by_id", handleComponentFindByID)
	registerHandlerWithLoginPolicy("session", "list", workerLoginSkipped, handleSessionList)

	// Session lifecycle handlers.
	registerHandler("session", "wait_processing", handleSessionWaitProcessing)
	registerHandler("session", "list_windows", handleSessionListWindows)
	registerHandler("session", "create", handleSessionCreate)

	// Session info handlers
	registerHandlerWithLoginPolicy("session", "screen_probe", workerLoginSkipped, handleSessionScreenProbe)

	// Component handlers.
	registerHandler("component", "get_text", handleComponentGetText)
	registerHandlerWithLoginPolicy("component", "set_text", workerLoginFieldRecovery, handleComponentSetText)
	registerHandler("component", "set_focus", handleComponentSetFocus)
	registerHandler("component", "press_button", handleComponentPressButton)
	registerHandler("component", "select_tab", handleComponentSelectTab)
	registerHandler("component", "set_caret", handleComponentSetCaret)
	registerHandler("component", "get_caret", handleComponentGetCaret)
	registerHandler("component", "set_checkbox", handleComponentSetCheckbox)
	registerHandler("component", "get_checkbox", handleComponentGetCheckbox)
	registerHandler("component", "set_combo_box", handleComponentSetComboBox)
	registerHandler("component", "get_combo_box", handleComponentGetComboBox)
	registerHandler("component", "select_radio_button", handleComponentSelectRadioButton)

	// Component read handlers (delegated to workerComponentRead)
	registerHandler("component", "get_radio_button", handleComponentGetRadioButton)
	registerHandler("component", "tab_get_info", handleComponentTabGetInfo)
	registerHandler("component", "calendar_info", handleComponentCalendarInfo)
	registerHandler("component", "textedit_get", handleComponentTextEditGet)
	registerHandler("component", "textedit_get_line", handleComponentTextEditGetLine)
	registerHandler("component", "textedit_info", handleComponentTextEditInfo)

	// Component action handlers
	registerHandler("component", "press_f4_help", handleComponentPressF4Help)
	registerHandler("component", "scroll_tab_left", handleComponentScrollTabLeft)
	registerHandler("component", "select_context_menu", handleComponentSelectContextMenu)

	// Window operation handlers
	registerHandler("component", "window_close", windowMethodHandler("Close", "window closed"))
	registerHandler("component", "window_maximize", windowMethodHandler("Maximize", "window maximized"))
	registerHandler("component", "window_minimize", windowMethodHandler("Iconify", "window minimized"))
	registerHandler("component", "window_restore", windowMethodHandler("Restore", "window restored"))
	registerHandler("component", "window_resize", handleComponentWindowResize)
	registerHandler("component", "window_screenshot", handleComponentWindowScreenshot)

	// Calendar operation handlers
	registerHandler("component", "calendar_select_date", handleComponentCalendarSelectDate)
	registerHandler("component", "calendar_select_range", handleComponentCalendarSelectRange)
	registerHandler("component", "calendar_select_month", handleComponentCalendarSelectMonth)
	registerHandler("component", "calendar_select_week", handleComponentCalendarSelectWeek)

	// TextEdit operation handlers
	registerHandler("component", "textedit_set_part", handleComponentTextEditSetPart)
	registerHandler("component", "textedit_press_f4", handleComponentTextEditPressF4)

	// Dispatcher handlers
	registerHandler("component", "scrollbar_dispatch", handleComponentScrollbarDispatch)
	registerHandler("grid_view", "dispatch", handleGridViewDispatch)
	registerHandler("grid_view", "export", handleGridViewExport)
	registerHandler("tree", "dispatch", handleTreeDispatch)
	registerHandler("table", "dispatch", handleTableDispatch)
	registerHandler("abap_editor", "dispatch", handleAbapEditorDispatch)

	// Session action handlers.
	registerHandlerWithLoginPolicy("session", "send_vkey", workerLoginEnterRecovery, handleSessionSendVKey)
	registerHandler("session", "send_command", handleSessionSendCommand)
	registerHandler("session", "press_button", handleSessionPressButton)
	registerHandlerWithLoginPolicy("session", "submit_login", workerLoginSkipped, handleSessionSubmitLogin)

	// Menu and statusbar handlers.
	registerHandler("session", "select_menu", handleSessionSelectMenu)
	registerHandlerWithLoginPolicy("statusbar", "get_message", workerLoginSkipped, handleStatusbarGetMessage)
	registerHandlerWithLoginPolicy("session", "handle_post_login_popup", workerLoginSkipped, handleSessionInspectPopup)

	// Reader handlers using the pipeWorkerDataResponse pattern.
	registerHandlerWithLoginPolicy("session", "recover_existing", workerLoginSkipped, handleSessionRecoverExisting)
	registerHandlerWithLoginPolicy("session", "login", workerLoginSkipped, handleSessionLogin)
	registerHandlerWithLoginPolicy("gui_tree", "read", workerLoginSkipped, handleGuiTreeRead)
	registerHandlerWithLoginPolicy("inspect", "read", workerLoginSkipped, handleInspectRead)
	registerHandler("menu", "list", handleMenuList)
	registerHandlerWithLoginPolicy("statusbar", "get_pane", workerLoginSkipped, handleStatusbarGetPane)
	registerHandlerWithLoginPolicy("statusbar", "wait_message", workerLoginSkipped, handleStatusbarWaitMessage)
	registerHandler("window", "get_info", handleWindowGetInfo)
	registerHandler("scrollbar", "get_info", handleScrollbarGetInfo)

	// registry 迁移收尾：原 executePipeWorkerRequest fallback switch 的 3 个 case
	registerHandlerWithLoginPolicy("watcher", "list_seen_sessions", workerLoginSkipped, handleWatcherListSeenSessions)
	registerHandlerWithLoginPolicy("scanner", "detect_sessions", workerLoginSkipped, handleScannerDetectSessions)
	registerHandler("abap_editor", "check_breakpoints", handleAbapEditorCheckBreakpoints)

	// ABAP debugger worker actions are dispatched only to a verified debugger session.
	registerHandlerWithLoginPolicy("debug", "info", workerLoginRequired, handleDebuggerInfo)
	registerHandlerWithLoginPolicy("debug", "control", workerLoginRequired, handleDebuggerControl)
	registerHandlerWithLoginPolicy("debug", "read_rows", workerLoginRequired, handleDebuggerReadRows)
	registerHandlerWithLoginPolicy("debug", "read_variable", workerLoginRequired, handleDebuggerReadVariable)
	registerHandlerWithLoginPolicy("debug", "write_variable", workerLoginRequired, handleDebuggerWriteVariable)
	registerHandlerWithLoginPolicy("debug", "add_variable_watch", workerLoginRequired, handleDebuggerAddVariableWatch)
	registerHandlerWithLoginPolicy("debug", "select_stack_frame", workerLoginRequired, handleDebuggerSelectStackFrame)
	registerHandlerWithLoginPolicy("debug", "set_breakpoint", workerLoginRequired, handleDebuggerSetBreakpoint)
	registerHandlerWithLoginPolicy("debug", "delete_breakpoint", workerLoginRequired, handleDebuggerDeleteBreakpoint)
}

// ============================================================================
// Validation Helpers
// ============================================================================

// requestValidator provides fluent validation for pipe worker requests.
type requestValidator struct {
	req    pipeWorkerRequest
	errors []string
}

// validateRequest creates a new request validator.
func validateRequest(req pipeWorkerRequest) *requestValidator {
	return &requestValidator{req: req}
}

// RequireSessionID validates that session_id is present.
func (v *requestValidator) RequireSessionID() *requestValidator {
	if strings.TrimSpace(v.req.SessionID) == "" {
		v.errors = append(v.errors, "session_id is required")
	}
	return v
}

// RequirePayload validates that specified payload keys are present and non-empty.
func (v *requestValidator) RequirePayload(keys ...string) *requestValidator {
	for _, key := range keys {
		if stringPayload(v.req.Payload, key) == "" {
			v.errors = append(v.errors, fmt.Sprintf("payload.%s is required", key))
		}
	}
	return v
}

// RequirePayloadKey validates presence without rejecting valid empty values.
func (v *requestValidator) RequirePayloadKey(keys ...string) *requestValidator {
	for _, key := range keys {
		value, exists := v.req.Payload[key]
		if !exists || value == nil {
			v.errors = append(v.errors, fmt.Sprintf("payload.%s is required", key))
		}
	}
	return v
}

// Check returns an error if any validations failed.
func (v *requestValidator) Check() error {
	if len(v.errors) > 0 {
		return fmt.Errorf("%s", strings.Join(v.errors, "; "))
	}
	return nil
}

// ============================================================================
// Response Helpers
// ============================================================================

// errorResponse creates a standardized error response.
func errorResponse(base pipeWorkerResponse, waitState, errorCode, message string) pipeWorkerResponse {
	base.Success = false
	base.WaitState = waitState
	base.ErrorCode = errorCode
	base.Message = message
	if base.Data == nil {
		base.Data = map[string]interface{}{}
	}
	return base
}

// successResponse creates a standardized success response.
func successResponse(base pipeWorkerResponse, message string, data map[string]interface{}) pipeWorkerResponse {
	base.Success = true
	base.WaitState = "ok"
	base.Message = message
	if data != nil {
		base.Data = data
	} else {
		base.Data = map[string]interface{}{}
	}
	return base
}

// actionHandler wraps the standard write-action handler shape:
// resp construction → RequireSessionID + RequirePayload(keys) → fn → error/success tail.
// The success tail intentionally does NOT inject dispatch_method (unlike the
// reader helper pipeWorkerDataResponse), preserving write-action response parity.
func actionHandler(payloadKeys []string, fn func(pipeWorkerRequest) (map[string]interface{}, string, error)) HandlerFunc {
	return func(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
		resp := pipeWorkerResponse{Version: pipeWorkerVersion, RequestID: req.RequestID, Worker: info, Data: map[string]interface{}{}}
		if err := validateRequest(req).RequireSessionID().RequirePayload(payloadKeys...).Check(); err != nil {
			return errorResponse(resp, "invalid_request", "missing_required", err.Error())
		}
		data, message, err := fn(req)
		if err != nil {
			return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
		}
		resp.Success = true
		resp.WaitState = "ok"
		resp.Message = message
		for k, v := range data {
			resp.Data[k] = v
		}
		return resp
	}
}

// windowMethodHandler builds a HandlerFunc that invokes a parameterless window
// COM method (Close/Maximize/Iconify/Restore) on the target element and returns
// the element_id in the success Data with the given past-tense message.
func windowMethodHandler(comMethod, pastTense string) HandlerFunc {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		if err := windowMethodDirect(req, elementID, comMethod); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"element_id": elementID}, pastTense, nil
	})
}

func workerLoginGuard(req pipeWorkerRequest, info pipeWorkerInfo, policy workerLoginPolicy) *pipeWorkerResponse {
	if !workerRequestRequiresLogin(req, policy) {
		return nil
	}
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}
	session, sessionID, err := workerServerSession(req)
	if err != nil {
		guarded := errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
		return &guarded
	}
	defer session.Release()
	state := inspectLoginState(session)
	state.SessionID = sessionID
	if state.LoggedIn {
		return nil
	}
	resp.Data = loginRequiredData(workerLoginAction(req), stringPayload(req.Payload, "element_id"), state)
	guarded := errorResponse(resp, "login_required", "login_required", loginRequiredMessage)
	return &guarded
}

func workerRequestRequiresLogin(req pipeWorkerRequest, policy workerLoginPolicy) bool {
	switch policy {
	case workerLoginSkipped:
		return false
	case workerLoginFieldRecovery:
		return !isLoginFieldElement(stringPayload(req.Payload, "element_id"))
	case workerLoginEnterRecovery:
		vkey, ok := intPayload(req.Payload, "vkey")
		return !ok || vkey != int(sapgui.VKeyEnter)
	default:
		return true
	}
}

func workerLoginAction(req pipeWorkerRequest) string {
	if req.Tool == "component" {
		return strings.ReplaceAll(req.Action, "_", ".")
	}
	return req.Tool + "." + req.Action
}

// ============================================================================
// COM Helpers
// ============================================================================

// ============================================================================
// Handler implementations
// ============================================================================

// handleHealthPing handles health check requests.
func handleHealthPing(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}
	return successResponse(resp, "pong", nil)
}

// handleSessionInfo handles session/info requests.
func handleSessionInfo(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		data, err := workerSessionInfo(req)
		return data, "session snapshot read", err
	})(req, info)
}

// handleSessionBusy handles session/busy requests.
func handleSessionBusy(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}
	if err := validateRequest(req).RequireSessionID().Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	data, err := workerSessionBusy(req)
	if data != nil {
		resp.Data = data
	}
	if err != nil {
		var phaseErr *utils.SessionProbePhaseError
		if errors.As(err, &phaseErr) && phaseErr.Phase == utils.SessionProbePhaseResolveSession {
			return errorResponse(resp, "session_resolve_failed", "session_resolve_failed", err.Error())
		}
		return errorResponse(resp, "busy_probe_failed", "busy_probe_failed", err.Error())
	}

	busy, ok := boolFromMap(resp.Data, "busy")
	if !ok {
		return errorResponse(resp, "busy_probe_failed", "busy_probe_failed", "Busy probe returned no busy value")
	}
	resp.Success = true
	if busy {
		resp.WaitState = "busy_true"
		resp.Message = "session is busy"
		return resp
	}
	resp.WaitState = "busy_false"
	resp.Message = "session is not busy"
	return resp
}

func handleVerifyDebuggerSession(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}
	if err := validateRequest(req).RequireSessionID().Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	data, err := workerVerifyDebuggerSession(req)
	if data != nil {
		resp.Data = data
	}
	if err != nil {
		var phaseErr *utils.SessionProbePhaseError
		if errors.As(err, &phaseErr) {
			switch phaseErr.Phase {
			case utils.SessionProbePhaseResolveSession:
				resp.Data["verification_state"] = debuggerVerificationUnknown
				return errorResponse(resp, "session_resolve_failed", "session_resolve_failed", err.Error())
			case utils.SessionProbePhaseReadBusy:
				resp.Data["verification_state"] = debuggerVerificationUnknown
				return errorResponse(resp, "busy_probe_failed", "busy_probe_failed", err.Error())
			}
		}
		resp.Data["verification_state"] = debuggerVerificationUnknown
		return errorResponse(resp, "debugger_identity_failed", "debugger_identity_failed", err.Error())
	}

	busy, busyOK := boolFromMap(resp.Data, "busy")
	busyKnown, busyKnownOK := boolFromMap(resp.Data, "busy_known")
	if !busyKnownOK || !busyKnown || !busyOK {
		resp.Data["verification_state"] = debuggerVerificationUnknown
		return errorResponse(resp, "busy_probe_failed", "busy_probe_failed", "debugger verification returned no Busy evidence")
	}
	if busy {
		resp.Data["verification_state"] = debuggerVerificationPending
		return errorResponse(resp, "busy_true", "busy_true", "debugger candidate is busy")
	}
	windowAccessible, windowOK := boolFromMap(resp.Data, "window_accessible")
	if !windowOK || !windowAccessible {
		resp.Data["verification_state"] = debuggerVerificationUnknown
		return errorResponse(resp, "debugger_identity_failed", "debugger_identity_failed", "debugger candidate wnd[0] is not accessible")
	}
	verified, _ := boolFromMap(resp.Data, "verified")
	if !verified {
		resp.Success = true
		resp.WaitState = "not_debugger"
		resp.Message = "candidate identity does not match debugger signatures"
		resp.Data["verification_state"] = debuggerVerificationRejected
		return resp
	}
	resp.Success = true
	resp.WaitState = "debugger_verified"
	resp.Message = "debugger session verified"
	resp.Data["verification_state"] = debuggerVerificationVerified
	return resp
}

// handleComponentFindByID handles component/find_by_id requests.
func handleComponentFindByID(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		raiseError := boolPayloadDefault(req.Payload, "raise_error", true)
		data, err := workerFindByID(req, elementID, raiseError)
		return data, "component resolved", err
	})(req, info)
}

// handleSessionList handles session/list requests.
func handleSessionList(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerSessionList(req)
	if err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	return successResponse(resp, "sessions listed", data)
}

// handleSessionWaitProcessing handles session/wait_processing requests.
func handleSessionWaitProcessing(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	timeoutSec, _ := intPayload(req.Payload, "timeout")
	data, err := workerSessionWaitProcessing(req, timeoutSec)
	if err != nil {
		resp.WaitState = "sap_com_error"
		resp.ErrorCode = "sap_com_error"
		resp.Message = err.Error()
		if data != nil {
			resp.Data = data
		}
		return resp
	}

	resp.Success = boolPayloadDefault(data, "success", false)
	resp.WaitState = firstNonEmpty(stringPayload(data, "wait_state"), "ok")
	resp.Message = firstNonEmpty(stringPayload(data, "message"), "processing wait completed")
	resp.Data = data
	resp.Data["dispatch_method"] = "pipe_worker"
	return resp
}

// handleSessionListWindows handles session/list_windows requests.
func handleSessionListWindows(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		scope := stringPayload(req.Payload, "scope")
		data, err := workerListWindows(req, scope)
		return data, "windows listed", err
	})(req, info)
}

// handleSessionCreate handles session/create requests.
func handleSessionCreate(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		data, err := workerSessionCreate(req)
		return data, "session action dispatched", err
	})(req, info)
}

// ============================================================================
// Component Handlers
// ============================================================================

// handleComponentGetText handles component/get_text requests.
func handleComponentGetText(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		data, err := workerComponentRead(req, req.Action, req.Payload)
		return data, "component state read", err
	})(req, info)
}

// handleComponentSetText handles component/set_text requests.
func handleComponentSetText(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return contractActionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		value := rawStringPayload(req.Payload, "value")
		data, err := setComponentTextDirect(req, elementID, value)
		if err != nil {
			return data, "", err
		}
		return data, "text set and read back", nil
	})(req, info)
}

// handleComponentSetFocus handles component/set_focus requests.
func handleComponentSetFocus(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		if err := setFocusDirect(req, elementID); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"element_id": elementID}, "focus set", nil
	})(req, info)
}

// handleComponentPressButton handles component/press_button requests (via session/press_button).
func handleComponentPressButton(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return contractActionHandler([]string{"button_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		buttonID := stringPayload(req.Payload, "button_id")
		waitTime, _ := intPayload(req.Payload, "wait_time")
		data, err := pressButtonWithPostStateDirect(req, buttonID, waitTime)
		if err != nil {
			return nil, "", err
		}
		message := firstStringField(data, "message")
		if message == "" {
			message = "button pressed"
		}
		return data, message, nil
	})(req, info)
}

// handleComponentSelectTab handles component/select_tab requests.
func handleComponentSelectTab(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		tabName := stringPayload(req.Payload, "tab_name")
		var err error
		if tabName != "" {
			err = selectTabInStripDirect(req, elementID, tabName)
		} else {
			err = selectTabDirect(req, elementID)
		}
		if err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"element_id": elementID, "tab_name": tabName}, "tab selected", nil
	})(req, info)
}

// handleComponentSetCaret handles component/set_caret requests.
func handleComponentSetCaret(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	position, ok := intPayload(req.Payload, "position")
	if !ok {
		return errorResponse(resp, "invalid_request", "missing_required", "payload.position is required")
	}

	if err := setCaretPositionDirect(req, elementID, position); err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	resp.Data["element_id"] = elementID
	resp.Data["position"] = position
	return successResponse(resp, "caret set", resp.Data)
}

// handleComponentGetCaret handles component/get_caret requests.
func handleComponentGetCaret(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		data, err := workerComponentRead(req, req.Action, req.Payload)
		return data, "caret position read", err
	})(req, info)
}

// handleComponentSetCheckbox handles component/set_checkbox requests.
func handleComponentSetCheckbox(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	checked, ok := boolPayload(req.Payload, "checked")
	if !ok {
		return errorResponse(resp, "invalid_request", "missing_required", "payload.checked is required")
	}

	if err := setCheckboxDirect(req, elementID, checked); err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	resp.Data["element_id"] = elementID
	resp.Data["checked"] = checked
	return successResponse(resp, "checkbox set", resp.Data)
}

// handleComponentGetCheckbox handles component/get_checkbox requests.
func handleComponentGetCheckbox(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		data, err := workerComponentRead(req, req.Action, req.Payload)
		return data, "checkbox state read", err
	})(req, info)
}

// handleComponentSetComboBox handles component/set_combo_box requests.
func handleComponentSetComboBox(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		valueType := stringPayload(req.Payload, "value_type")
		value := rawStringPayload(req.Payload, "value")
		if err := setComboBoxDirect(req, elementID, valueType, value); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"element_id": elementID, "value": value, "value_type": valueType}, "combo box set", nil
	})(req, info)
}

// handleComponentGetComboBox handles component/get_combo_box requests.
func handleComponentGetComboBox(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		data, err := workerComponentRead(req, req.Action, req.Payload)
		return data, "combo box state read", err
	})(req, info)
}

// handleComponentSelectRadioButton handles component/select_radio_button requests.
func handleComponentSelectRadioButton(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		if err := selectRadioButtonDirect(req, elementID); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"element_id": elementID}, "radio button selected", nil
	})(req, info)
}

// handleComponentGetRadioButton handles component/get_radio_button requests.
func handleComponentGetRadioButton(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerComponentRead(req, req.Action, req.Payload)
	return pipeWorkerDataResponse(resp, data, "component state read", err)
}

// handleComponentTabGetInfo handles component/tab_get_info requests.
func handleComponentTabGetInfo(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerComponentRead(req, req.Action, req.Payload)
	return pipeWorkerDataResponse(resp, data, "component state read", err)
}

// handleComponentCalendarInfo handles component/calendar_info requests.
func handleComponentCalendarInfo(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerComponentRead(req, req.Action, req.Payload)
	return pipeWorkerDataResponse(resp, data, "component state read", err)
}

// handleComponentTextEditGet handles component/textedit_get requests.
func handleComponentTextEditGet(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerComponentRead(req, req.Action, req.Payload)
	return pipeWorkerDataResponse(resp, data, "component state read", err)
}

// handleComponentTextEditGetLine handles component/textedit_get_line requests.
func handleComponentTextEditGetLine(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerComponentRead(req, req.Action, req.Payload)
	return pipeWorkerDataResponse(resp, data, "component state read", err)
}

// handleComponentTextEditInfo handles component/textedit_info requests.
func handleComponentTextEditInfo(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerComponentRead(req, req.Action, req.Payload)
	return pipeWorkerDataResponse(resp, data, "component state read", err)
}

// handleComponentPressF4Help handles component/press_f4_help requests.
func handleComponentPressF4Help(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		if err := pressF4HelpDirect(req, elementID); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"element_id": elementID}, "F4 help pressed", nil
	})(req, info)
}

// handleComponentScrollTabLeft handles component/scroll_tab_left requests.
func handleComponentScrollTabLeft(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		if err := scrollTabLeftDirect(req, elementID); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"element_id": elementID}, "tab scrolled left", nil
	})(req, info)
}

// handleComponentSelectContextMenu handles component/select_context_menu requests.
func handleComponentSelectContextMenu(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id", "by"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		by := stringPayload(req.Payload, "by")
		value := rawStringPayload(req.Payload, "value")
		if err := selectContextMenuDirect(req, elementID, by, value); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"element_id": elementID, "by": by}, "context menu item selected", nil
	})(req, info)
}

// ============================================================================
// Session Action Handlers
// ============================================================================

// handleSessionSendVKey handles session/send_vkey requests.
func handleSessionSendVKey(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	vkeyCode, ok := intPayload(req.Payload, "vkey")
	if !ok {
		return errorResponse(resp, "invalid_request", "missing_required", "payload.vkey is required")
	}

	windowID := stringPayload(req.Payload, "window_id")
	waitTime, _ := intPayload(req.Payload, "wait_time")

	data, err := sendVKeyWithPostStateDirect(req, windowID, int32(vkeyCode), waitTime)
	if err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	message := firstStringField(data, "message")
	if message == "" {
		message = "vkey sent"
	}
	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = message
	resp.Data = data
	return resp
}

// handleSessionSendCommand handles session/send_command requests.
func handleSessionSendCommand(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"command"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		command := stringPayload(req.Payload, "command")
		confirmed := false
		if value, exists := req.Payload["confirm"]; exists {
			typed, ok := value.(bool)
			if !ok {
				return nil, "", fmt.Errorf("payload.confirm must be a boolean")
			}
			confirmed = typed
		}
		if err := sendCommandDirect(req, command, confirmed); err != nil {
			return nil, "", err
		}
		dispatch := normalizeCommandDispatch(command)
		return map[string]interface{}{
			"command":            command,
			"normalized_command": dispatch.NormalizedCommand,
			"dispatch_method":    dispatch.DispatchMethod,
			"transaction_code":   dispatch.TransactionCode,
		}, "command dispatched", nil
	})(req, info)
}

// handleSessionPressButton handles session/press_button requests.
func handleSessionPressButton(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return contractActionHandler([]string{"button_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		buttonID := stringPayload(req.Payload, "button_id")
		waitTime, _ := intPayload(req.Payload, "wait_time")
		data, err := pressButtonWithPostStateDirect(req, buttonID, waitTime)
		if err != nil {
			return nil, "", err
		}
		message := firstStringField(data, "message")
		if message == "" {
			message = "button pressed"
		}
		return data, message, nil
	})(req, info)
}

// handleSessionSubmitLogin handles session/submit_login requests.
func handleSessionSubmitLogin(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		client := rawStringPayload(req.Payload, "client")
		user := rawStringPayload(req.Payload, "user")
		password := rawStringPayload(req.Payload, "password")
		lang := rawStringPayload(req.Payload, "language")
		data, err := submitLoginWorker(req, client, user, password, lang)
		return data, "login screen submitted", err
	})(req, info)
}

// ============================================================================
// Menu and Statusbar Handlers
// ============================================================================

// handleSessionSelectMenu handles session/select_menu requests.
func handleSessionSelectMenu(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"menu_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		menuID := stringPayload(req.Payload, "menu_id")
		if err := selectMenuDirect(req, menuID); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{"menu_id": menuID}, "menu selected", nil
	})(req, info)
}

// handleStatusbarGetMessage handles statusbar/get_message requests.
func handleStatusbarGetMessage(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		data, err := workerStatusbarMessage(req)
		return data, "statusbar message read", err
	})(req, info)
}

// handleSessionInspectPopup handles session/handle_post_login_popup requests.
func handleSessionInspectPopup(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler(nil, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		data, err := handlePostLoginPopupWorker(req)
		return data, "post-login popup inspected", err
	})(req, info)
}

// ============================================================================
// Simple Reader Handlers (using pipeWorkerDataResponse pattern)
// ============================================================================

// handleSessionRecoverExisting handles session/recover_existing requests.
func handleSessionRecoverExisting(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	system := stringPayload(req.Payload, "system")
	data, err := workerRecoverExistingSession(req, system)
	return pipeWorkerDataResponse(resp, data, "existing session recovered", err)
}

// handleSessionLogin handles session/login requests.
func handleSessionLogin(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerLogin(req, req.Payload)
	return pipeWorkerDataResponse(resp, data, "login completed", err)
}

// handleGuiTreeRead handles gui_tree/read requests.
func handleGuiTreeRead(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerGuiTreeRead(req, req.Payload)
	return pipeWorkerDataResponse(resp, data, "GUI tree read", err)
}

// handleSessionScreenProbe handles session/screen_probe requests: the lightweight
// send_command read path that avoids the full DOM walk.
func handleSessionScreenProbe(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerScreenProbe(req, req.Payload)
	return pipeWorkerDataResponse(resp, data, "screen probe", err)
}

// handleInspectRead handles inspect/read requests.
func handleInspectRead(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerInspectSapGui(req, req.Payload)
	return pipeWorkerDataResponse(resp, data, "SAP GUI inspected", err)
}

// handleMenuList handles menu/list requests.
func handleMenuList(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	data, err := workerMenuList(req)
	return pipeWorkerDataResponse(resp, data, "menu list read", err)
}

// handleStatusbarGetPane handles statusbar/get_pane requests.
func handleStatusbarGetPane(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	paneIndex, _ := intPayload(req.Payload, "pane_index")
	data, err := workerStatusbarPane(req, paneIndex)
	return pipeWorkerDataResponse(resp, data, "statusbar pane read", err)
}

// handleStatusbarWaitMessage handles statusbar/wait_message requests.
func handleStatusbarWaitMessage(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	messageType := stringPayload(req.Payload, "message_type")
	timeoutSec, _ := intPayload(req.Payload, "timeout")
	data, err := workerStatusbarWaitMessage(req, messageType, timeoutSec)
	return pipeWorkerDataResponse(resp, data, "statusbar message wait completed", err)
}

// handleWindowGetInfo handles window/get_info requests.
func handleWindowGetInfo(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	elementID := stringPayload(req.Payload, "element_id")
	data, err := workerWindowInfo(req, elementID)
	return pipeWorkerDataResponse(resp, data, "window info read", err)
}

// handleScrollbarGetInfo handles scrollbar/get_info requests.
func handleScrollbarGetInfo(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	elementID := stringPayload(req.Payload, "element_id")
	scrollType := stringPayload(req.Payload, "scroll_type")
	data, err := workerScrollbarInfo(req, elementID, scrollType)
	return pipeWorkerDataResponse(resp, data, "scrollbar info read", err)
}

// ============================================================================
// Window Operation Handlers
// ============================================================================

// handleComponentWindowResize handles component/window_resize requests.
func handleComponentWindowResize(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	width, widthOK := intPayload(req.Payload, "width")
	height, heightOK := intPayload(req.Payload, "height")
	throwOnFail, _ := boolPayload(req.Payload, "throw_on_fail")

	if !widthOK || !heightOK {
		return errorResponse(resp, "invalid_request", "missing_required", "payload.width and payload.height are required")
	}

	if err := windowResizeDirect(req, elementID, width, height, throwOnFail); err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = "window resized"
	resp.Data["element_id"] = elementID
	resp.Data["width"] = width
	resp.Data["height"] = height
	resp.Data["throw_on_fail"] = throwOnFail
	return resp
}

// handleComponentWindowScreenshot handles component/window_screenshot requests.
func handleComponentWindowScreenshot(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id", "filename"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		filename := rawStringPayload(req.Payload, "filename")
		imageType, ok := intPayload(req.Payload, "image_type")
		if !ok {
			imageType = 2
		}
		savedPath, err := windowHardCopyDirect(req, elementID, filename, imageType)
		if err != nil {
			return nil, "", err
		}
		return map[string]interface{}{
			"element_id": elementID,
			"filename":   savedPath,
			"image_type": imageType,
		}, "window screenshot saved", nil
	})(req, info)
}

// ============================================================================
// Calendar Operation Handlers
// ============================================================================

// handleComponentCalendarSelectDate handles component/calendar_select_date requests.
func handleComponentCalendarSelectDate(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id", "date"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		date := rawStringPayload(req.Payload, "date")
		if err := calendarSelectDateDirect(req, elementID, date); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{
			"element_id": elementID,
			"date":       date,
		}, "calendar date selected", nil
	})(req, info)
}

// handleComponentCalendarSelectRange handles component/calendar_select_range requests.
func handleComponentCalendarSelectRange(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id", "from", "to"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		from := rawStringPayload(req.Payload, "from")
		to := rawStringPayload(req.Payload, "to")
		if err := calendarSelectRangeDirect(req, elementID, from, to); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{
			"element_id": elementID,
			"from":       from,
			"to":         to,
		}, "calendar range selected", nil
	})(req, info)
}

// handleComponentCalendarSelectMonth handles component/calendar_select_month requests.
func handleComponentCalendarSelectMonth(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	month, monthOK := intPayload(req.Payload, "month")
	year, yearOK := intPayload(req.Payload, "year")

	if !monthOK || !yearOK {
		return errorResponse(resp, "invalid_request", "missing_required", "payload.month and payload.year are required")
	}

	if err := calendarSelectMonthDirect(req, elementID, month, year); err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = "calendar month selected"
	resp.Data["element_id"] = elementID
	resp.Data["month"] = month
	resp.Data["year"] = year
	return resp
}

// handleComponentCalendarSelectWeek handles component/calendar_select_week requests.
func handleComponentCalendarSelectWeek(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	week, weekOK := intPayload(req.Payload, "week")
	year, yearOK := intPayload(req.Payload, "year")

	if !weekOK || !yearOK {
		return errorResponse(resp, "invalid_request", "missing_required", "payload.week and payload.year are required")
	}

	if err := calendarSelectWeekDirect(req, elementID, week, year); err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = "calendar week selected"
	resp.Data["element_id"] = elementID
	resp.Data["week"] = week
	resp.Data["year"] = year
	return resp
}

// ============================================================================
// TextEdit Operation Handlers
// ============================================================================

// handleComponentTextEditSetPart handles component/textedit_set_part requests.
func handleComponentTextEditSetPart(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	part, partOK := intPayload(req.Payload, "part")
	value := rawStringPayload(req.Payload, "value")

	if !partOK {
		return errorResponse(resp, "invalid_request", "missing_required", "payload.part is required")
	}

	if err := texteditSetPartDirect(req, elementID, part, value); err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = "textedit part set"
	resp.Data["element_id"] = elementID
	resp.Data["part"] = part
	return resp
}

// handleComponentTextEditPressF4 handles component/textedit_press_f4 requests.
func handleComponentTextEditPressF4(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		if err := texteditPressF4Direct(req, elementID); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{
			"element_id": elementID,
		}, "textedit F4 pressed", nil
	})(req, info)
}

// ============================================================================
// Dispatcher Handlers
// ============================================================================

// handleComponentScrollbarDispatch handles component/scrollbar_dispatch requests.
func handleComponentScrollbarDispatch(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id", "scroll_action"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		scrollAction := stringPayload(req.Payload, "scroll_action")
		scrollType := stringPayload(req.Payload, "scroll_type")
		position, hasPosition := intPayload(req.Payload, "position")
		data, err := scrollbarDispatchDirect(req, elementID, scrollType, scrollAction, position, hasPosition)
		if err != nil {
			return nil, "", err
		}
		return data, "scrollbar action dispatched", nil
	})(req, info)
}

// handleGridViewDispatch handles grid_view/dispatch requests.
func handleGridViewDispatch(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id", "grid_action"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		gridAction := stringPayload(req.Payload, "grid_action")
		data, err := gridViewDispatchDirect(req, elementID, gridAction, req.Payload)
		if err != nil {
			return nil, "", err
		}
		merged := map[string]interface{}{}
		for key, value := range data {
			merged[key] = value
		}
		merged["element_id"] = elementID
		merged["grid_action"] = gridAction
		return merged, "grid view action dispatched", nil
	})(req, info)
}

// handleGridViewExport handles grid_view/export requests.
func handleGridViewExport(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{Version: pipeWorkerVersion, RequestID: req.RequestID, Worker: info, Data: map[string]interface{}{}}
	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id", "directory", "filename").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	data, err := gridViewExportDirect(req, elementID, rawStringPayload(req.Payload, "directory"), rawStringPayload(req.Payload, "filename"), rawStringPayload(req.Payload, "encoding"))
	if data != nil {
		resp.Data = data
	}
	resp.Data["element_id"] = elementID
	if err != nil {
		return errorResponse(resp, firstNonEmpty(stringPayload(resp.Data, "wait_state"), "sap_com_error"), firstNonEmpty(stringPayload(resp.Data, "error_code"), "sap_com_error"), err.Error())
	}
	return successResponse(resp, "grid view export dispatched", resp.Data)
}

// handleTreeDispatch handles tree/dispatch requests.
func handleTreeDispatch(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return actionHandler([]string{"element_id", "tree_action"}, func(req pipeWorkerRequest) (map[string]interface{}, string, error) {
		elementID := stringPayload(req.Payload, "element_id")
		treeAction := stringPayload(req.Payload, "tree_action")
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(treeAction)), "read_") {
			data, err := treeReadDirect(req, elementID, treeAction, req.Payload)
			if err != nil {
				return nil, "", err
			}
			if data == nil {
				data = map[string]interface{}{}
			}
			data["element_id"] = elementID
			data["tree_action"] = treeAction
			return data, "tree state read", nil
		}
		if err := treeDispatchDirect(req, elementID, treeAction, req.Payload); err != nil {
			return nil, "", err
		}
		return map[string]interface{}{
			"element_id":  elementID,
			"tree_action": treeAction,
		}, "tree action dispatched", nil
	})(req, info)
}

// handleTableDispatch handles table/dispatch requests.
func handleTableDispatch(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{Version: pipeWorkerVersion, RequestID: req.RequestID, Worker: info, Data: map[string]interface{}{}}
	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id", "table_action").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	tableAction := stringPayload(req.Payload, "table_action")
	data, err := tableDispatchDirect(req, elementID, tableAction, req.Payload)
	if data != nil {
		resp.Data = data
	}
	resp.Data["element_id"] = elementID
	resp.Data["table_action"] = tableAction
	if err != nil {
		return errorResponse(resp, firstNonEmpty(stringPayload(resp.Data, "wait_state"), "sap_com_error"), firstNonEmpty(stringPayload(resp.Data, "error_code"), "sap_com_error"), err.Error())
	}
	return successResponse(resp, "table action dispatched", resp.Data)
}

// handleAbapEditorDispatch handles abap_editor/dispatch requests.
func handleAbapEditorDispatch(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}

	if err := validateRequest(req).RequireSessionID().RequirePayload("element_id").RequirePayload("editor_action").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	elementID := stringPayload(req.Payload, "element_id")
	editorAction := stringPayload(req.Payload, "editor_action")

	data, err := abapEditorDispatchDirect(req, elementID, editorAction, req.Payload)
	if err != nil {
		var dataErr *pipeWorkerDataError
		if errors.As(err, &dataErr) && dataErr.Data != nil {
			resp.Data = dataErr.Data
		}
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}

	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = "ABAP editor action dispatched"
	resp.Data["element_id"] = elementID
	resp.Data["editor_action"] = editorAction
	for key, value := range data {
		resp.Data[key] = value
	}
	return resp
}
