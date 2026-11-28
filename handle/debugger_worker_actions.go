//go:build windows

package handle

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"sap-gui-mcp/sapgui"
)

const (
	debuggerReadRowsLimit        = 200
	debuggerControlDispatchGuard = 250 * time.Millisecond
)

// debuggerWorkerResponse creates the common response envelope for debugger
// worker actions while preserving the routed session identifier.
func debuggerWorkerResponse(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	return pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data: map[string]interface{}{
			"session_id": req.SessionID,
		},
	}
}

// handleDebuggerInfo returns the compact, observable Standard debugger layout.
// Detailed scan diagnostics remain in the worker log.
func handleDebuggerInfo(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := debuggerWorkerResponse(req, info)
	if err := validateRequest(req).RequireSessionID().Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	defer requestCtx.Close()

	snapshot, sourceEditorID, snapshotErr := captureDebuggerRequestContext(req, requestCtx, debuggerLimitsFromPayload(req.Payload))
	data := map[string]interface{}{
		"session_id": requestCtx.SessionID,
	}
	if sourceEditorID != "" {
		data["source_editor_id"] = sourceEditorID
	}
	mergeDebuggerContextData(data, snapshot, true)
	if snapshotErr != nil {
		resp.Data = data
		slog.Warn("debugger info snapshot failed", "session_id", requestCtx.SessionID, "error", snapshotErr)
		return errorResponse(resp, "debugger_snapshot_incomplete", "debugger_snapshot_incomplete", snapshotErr.Error())
	}
	return successResponse(resp, "Standard ABAP debugger context resolved", data)
}

func handleDebuggerControl(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := debuggerWorkerResponse(req, info)
	if err := validateRequest(req).RequireSessionID().RequirePayload("control_action").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	action := strings.ToLower(stringPayload(req.Payload, "control_action"))
	spec, ok := debuggerControlForAction(action)
	if !ok {
		return errorResponse(resp, "invalid_request", "invalid_action", fmt.Sprintf("unsupported debugger control action %q", action))
	}

	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	defer requestCtx.Close()
	session := requestCtx.Session
	sessionID := requestCtx.SessionID
	resp.Data["session_id"] = requestCtx.SessionID
	resp.Data["control_action"] = action
	resp.Data["sap_action_dispatched"] = false
	windowID := requestCtx.WindowID
	resp.Data["window_id"] = windowID

	dispatchMethod := "vkey"
	component, findErr := session.FindById(spec.ButtonID)
	if findErr == nil && component != nil {
		dispatchMethod = "button"
		button := component.AsGuiButton()
		if button == nil {
			component.Release()
			return errorResponse(resp, "unsupported_layout", "unsupported_layout", fmt.Sprintf("debugger control %s is not a GuiButton", spec.ButtonID))
		}
		if debuggerControlDeadlineExpired(req) {
			button.Release()
			return errorResponse(resp, "worker_timeout", "action_not_dispatched", "debugger control request expired before the SAP action was dispatched")
		}
		if err := pushRequestNotification("sap_action_dispatched", sessionID, req.RequestID); err != nil {
			button.Release()
			return errorResponse(resp, "worker_dispatch_failed", "notification_failed", fmt.Sprintf("record debugger action dispatch: %v", err))
		}
		resp.Data["sap_action_dispatched"] = true
		pressErr := button.Press()
		button.Release()
		if pressErr != nil {
			return errorResponse(resp, "sap_com_error", "sap_com_error", fmt.Sprintf("press debugger control %s: %v", spec.ButtonID, pressErr))
		}
	} else {
		if component != nil {
			component.Release()
		}
		if debuggerControlDeadlineExpired(req) {
			return errorResponse(resp, "worker_timeout", "action_not_dispatched", "debugger control request expired before the SAP action was dispatched")
		}
		if err := pushRequestNotification("sap_action_dispatched", sessionID, req.RequestID); err != nil {
			return errorResponse(resp, "worker_dispatch_failed", "notification_failed", fmt.Sprintf("record debugger action dispatch: %v", err))
		}
		resp.Data["sap_action_dispatched"] = true
		if err := session.SendVKey(windowID, int(spec.VKey)); err != nil {
			return errorResponse(resp, "sap_com_error", "sap_com_error", fmt.Sprintf("send debugger %s key: %v", spec.VKey.String(), err))
		}
	}
	resp.Data["dispatch_method"] = dispatchMethod
	slog.Info("dispatched Standard ABAP debugger control",
		"session_id", sessionID,
		"control_action", action,
		"dispatch_method", dispatchMethod,
		"button_id", spec.ButtonID,
		"vkey", spec.VKey.String(),
	)

	waitErr := safeWaitForProcessing(session, 10)
	executionState, stateErr := observeDebuggerExecutionState(session)
	data := resp.Data
	switch {
	case executionState == "exited":
		data["execution_state"] = "exited"
	case waitErr == nil && stateErr == nil && executionState == "debugger_ready":
		data["execution_state"] = "debugger_ready"
	default:
		data["execution_state"] = "pending"
		data["observation_error"] = firstNonEmpty(debuggerErrorText(waitErr), debuggerErrorText(stateErr), "post-action debugger state is not observable")
	}

	slog.Info("completed Standard ABAP debugger control observation",
		"session_id", sessionID,
		"control_action", action,
		"execution_state", data["execution_state"],
		"wait_error", debuggerErrorText(waitErr),
		"state_error", debuggerErrorText(stateErr),
	)
	return successResponse(resp, "debugger control dispatched", data)
}

func debuggerControlDeadlineExpired(req pipeWorkerRequest) bool {
	deadline := time.Time{}
	if req.DeadlineUnixMS > 0 {
		deadline = time.UnixMilli(req.DeadlineUnixMS)
	} else if req.DeadlineMS > 0 && !req.StartedAt.IsZero() {
		deadline = req.StartedAt.Add(time.Duration(req.DeadlineMS) * time.Millisecond)
	}
	return !deadline.IsZero() && time.Until(deadline) <= debuggerControlDispatchGuard
}

func handleDebuggerReadRows(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := debuggerWorkerResponse(req, info)
	if err := validateRequest(req).RequireSessionID().RequirePayload("read_role").Check(); err != nil {
		return errorResponse(resp, "invalid_request", "missing_required", err.Error())
	}

	role := strings.ToLower(stringPayload(req.Payload, "read_role"))
	if role != debuggerRoleVariables && role != debuggerRoleCallStack && role != debuggerRoleBreakpoints {
		return errorResponse(resp, "invalid_request", "invalid_role", fmt.Sprintf("unsupported debugger row role %q", role))
	}
	startRow, _ := intPayload(req.Payload, "start_row")
	if startRow < 0 {
		return errorResponse(resp, "invalid_request", "invalid_start_row", "start_row must be non-negative")
	}
	maxRows, _ := intPayload(req.Payload, "max_rows")
	if maxRows <= 0 {
		maxRows = abapDebuggerDefaultMaxRows
	}
	if maxRows > debuggerReadRowsLimit {
		maxRows = debuggerReadRowsLimit
	}

	requestCtx, err := openDebuggerRequestContext(req)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	defer requestCtx.Close()
	candidate, err := newDebuggerLayoutLocator(requestCtx).locate(req, role)
	if err != nil {
		return debuggerContextErrorResponse(resp, err)
	}
	control, err := openDebuggerRowControl(requestCtx, candidate)
	if err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}
	defer control.Close()
	rows, err := control.Read(startRow, maxRows)
	if err != nil {
		return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
	}
	data := map[string]interface{}{
		"session_id": requestCtx.SessionID,
		"pagination": map[string]interface{}{
			"start_row":      rows.StartRow,
			"total_count":    rows.TotalCount,
			"truncated":      rows.Truncated,
			"next_start_row": rows.NextStartRow,
		},
	}
	switch role {
	case debuggerRoleVariables:
		if validateErr := validateDebuggerVariableListRows(rows); validateErr != nil {
			return errorResponse(resp, "variable_read_failed", "variable_read_failed", validateErr.Error())
		}
		variables := normalizeDebuggerVariableRows(rows)
		data["variables"] = variables
		data["pagination"] = map[string]interface{}{
			"start_row":      rows.StartRow,
			"total_count":    len(variables),
			"truncated":      false,
			"next_start_row": nil,
		}
	case debuggerRoleCallStack:
		data["stack"] = normalizeDebuggerStackRows(rows)
	case debuggerRoleBreakpoints:
		data["breakpoints"] = normalizeDebuggerBreakpointRows(rows)
	}
	return successResponse(resp, "debugger rows read", data)
}

type debuggerControlSpec struct {
	ButtonID string
	VKey     sapgui.SapVKey
}

func debuggerControlForAction(action string) (debuggerControlSpec, bool) {
	specs := map[string]debuggerControlSpec{
		"step_into": {ButtonID: debuggerStepIntoButtonID, VKey: sapgui.VKeyF5},
		"step_over": {ButtonID: debuggerStepOverButtonID, VKey: sapgui.VKeyF6},
		"step_out":  {ButtonID: debuggerStepOutButtonID, VKey: sapgui.VKeyF7},
		"continue":  {ButtonID: debuggerContinueButtonID, VKey: sapgui.VKeyF8},
		"stop":      {ButtonID: debuggerStopButtonID, VKey: sapgui.VKeyShiftF3},
	}
	spec, ok := specs[action]
	return spec, ok
}

func observeDebuggerExecutionState(session *sapgui.GuiSession) (string, error) {
	window, err := session.ActiveWindow()
	if err != nil || window == nil {
		if err == nil {
			err = errors.New("ActiveWindow returned nil")
		}
		return "unknown", err
	}
	defer window.Release()
	frameWindow := window.AsGuiFrameWindow()
	if frameWindow == nil {
		return "unknown", fmt.Errorf("active window %s is not a GuiFrameWindow", observableComponentID(window))
	}
	title, err := frameWindow.Text()
	if err != nil {
		return "unknown", err
	}
	if isDebuggerWindowTitle(title) {
		return "debugger_ready", nil
	}

	children, err := session.Children()
	if err != nil {
		return "unknown", fmt.Errorf("enumerate session windows: %w", err)
	}
	defer children.Release()
	childCount, countErr := children.Count()
	if countErr != nil {
		return "unknown", fmt.Errorf("count session windows: %w", countErr)
	}
	for index := 0; index < int(childCount); index++ {
		component, childErr := children.ElementAt(index)
		if childErr != nil {
			return "unknown", fmt.Errorf("read session window %d: %w", index, childErr)
		}
		componentType := component.Type()
		if componentType != "GuiMainWindow" && componentType != "GuiModalWindow" {
			component.Release()
			continue
		}
		frameWindow := component.AsGuiFrameWindow()
		if frameWindow == nil {
			componentID := observableComponentID(component)
			component.Release()
			return "unknown", fmt.Errorf("session window %s is not a GuiFrameWindow", componentID)
		}
		windowTitle, titleErr := frameWindow.Text()
		component.Release()
		if titleErr != nil {
			return "unknown", fmt.Errorf("read session window %d title: %w", index, titleErr)
		}
		if isDebuggerWindowTitle(windowTitle) {
			return "pending", nil
		}
	}
	return "exited", nil
}

func isDebuggerWindowTitle(title string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(title)), "abap debugger")
}

func debuggerColumnSummary(key, title string) map[string]interface{} {
	column := map[string]interface{}{"key": key}
	if title = strings.TrimSpace(title); title != "" {
		column["title"] = title
	}
	return column
}

func debuggerErrorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func debuggerContextErrorResponse(resp pipeWorkerResponse, err error) pipeWorkerResponse {
	var contextErr *debuggerContextError
	if errors.As(err, &contextErr) {
		for key, value := range contextErr.Data {
			resp.Data[key] = value
		}
		return errorResponse(resp, contextErr.WaitState, contextErr.Code, contextErr.Message)
	}
	return errorResponse(resp, "sap_com_error", "sap_com_error", err.Error())
}
