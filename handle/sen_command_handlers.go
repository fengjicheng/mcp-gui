package handle

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

type ActionBar struct {
	Description string                   `json:"description"`
	Items       []map[string]interface{} `json:"items"`
}

func (s *Server) SendCommandHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sessionID, err := requireExplicitSessionID(request)
	if err != nil {
		return ErrorResponse("%s", err)
	}
	command, err := request.RequireString("command")
	if err != nil {
		return ErrorResponse("command parameter is required: %v", err)
	}
	confirmed := false
	if value, exists := request.GetArguments()["confirm"]; exists {
		var ok bool
		confirmed, ok = value.(bool)
		if !ok {
			return ErrorResponse("confirm parameter must be a boolean")
		}
	}
	if err := validateCommandConfirmation(command, confirmed); err != nil {
		return sendCommandRejectedResponse(command, normalizeCommandDispatch(command), sessionID, err)
	}

	dispatch := normalizeCommandDispatch(command)
	waitTime := max(request.GetInt("wait_time", 1000), 500)
	busyTimeout, err := busyTimeoutSeconds(request.GetArguments())
	if err != nil {
		return ErrorResponse("%s", err)
	}
	includeDom := request.GetBool("get_gui_dom_tree", false)
	if sessionID == "" {
		return sendCommandStaticFailure(command, dispatch, "", "session_not_resolved", "session_id did not resolve to a canonical session reference")
	}
	return s.sendCommandPipeFastResult(ctx, sessionID, command, waitTime, busyTimeout, includeDom, confirmed)
}

func (s *Server) sendCommandPipeFastResult(ctx context.Context, sessionID, command string, waitTime, busyTimeout int, includeDom bool, confirmed bool) (*mcp.CallToolResult, error) {
	dispatch := normalizeCommandDispatch(command)
	mainRef := canonicalSessionIDInput(sessionID)
	if mainRef == "" {
		return sendCommandStaticFailure(command, dispatch, "", "session_not_resolved", "session_id did not resolve to a canonical session reference")
	}

	// Use pipe worker
	req := pipeWorkerRequest{
		Tool:       "session",
		Action:     "send_command",
		RequestID:  newPipeRequestID(),
		DeadlineMS: int(pipeWorkerRequestTimeout().Milliseconds()),
		Payload: map[string]interface{}{
			"command": command,
			"confirm": confirmed,
		},
	}
	dispatchCtx := ctx
	cancelDispatch := func() {}
	if dispatch.SessionEffect == sessionEffectCreatesSession {
		dispatchCtx, cancelDispatch = context.WithTimeout(ctx, pipeWorkerRequestTimeout())
	}
	defer cancelDispatch()
	call, err := s.callPipeWorker(dispatchCtx, "session", mainRef, req, pipeWorkerRequestTimeout())
	var outcome sessionTransitionOutcome
	transitionKnown := false
	if dispatch.SessionEffect == sessionEffectCreatesSession {
		outcome, transitionKnown = s.sessionManager.waitTransitionOutcome(dispatchCtx, req.RequestID)
		if transitionKnown {
			switch outcome.State {
			case transitionStateResolved:
				resultSessionID := canonicalSessionIDInput(outcome.ResultSessionID)
				if resultSessionID == "" {
					return sendCommandResolvedSessionUnavailable(command, dispatch, mainRef, outcome)
				}
				result, resultErr := s.buildSendCommandPipeResponse(ctx, command, dispatch, resultSessionID, waitTime, busyTimeout, includeDom, nil)
				if resultErr != nil {
					return result, resultErr
				}
				if structured, structuredOK := result.StructuredContent.(map[string]interface{}); structuredOK {
					structured["source_session_id"] = mainRef
					structured["session_transition"] = transitionOutcomeMap(outcome)
					refreshResultText(result)
				}
				return result, nil
			case transitionStateUnresolved:
				return sendCommandTransitionUnresolved(command, dispatch, mainRef, outcome)
			case transitionStateDispatchFailed:
				return sendCommandTransitionDispatchFailed(command, dispatch, mainRef, outcome, nil)
			}
		}
	}

	if err != nil {
		if dispatch.SessionEffect == sessionEffectCreatesSession {
			return sendCommandTransitionDispatchFailed(command, dispatch, mainRef, sessionTransitionOutcome{}, err)
		}
		return s.buildSendCommandPipeDispatchResponse(command, dispatch, mainRef, nil, nil, fmt.Errorf("command dispatch failed: %w", err))
	}

	result, err := s.convertPipeWorkerCallToToolResult(call, "session", mainRef)
	if err != nil {
		return s.buildSendCommandPipeDispatchResponse(command, dispatch, mainRef, nil, nil, fmt.Errorf("worker response conversion failed: %w", err))
	}

	// Check if the operation was successful
	if result != nil {
		if structured, ok := result.StructuredContent.(map[string]interface{}); ok {
			if success, _ := structured["success"].(bool); !success {
				worker, _ := structured["worker"].(map[string]interface{})
				return s.buildSendCommandPipeDispatchResponse(command, dispatch, mainRef, worker, structured,
					fmt.Errorf("%s", firstNonEmpty(fmt.Sprint(structured["message"]), "command dispatch failed")))
			}
		}
	}

	return s.buildSendCommandPipeResponse(ctx, command, dispatch, mainRef, waitTime, busyTimeout, includeDom, nil)
}

func sendCommandResolvedSessionUnavailable(command string, dispatch commandDispatch, sourceSessionID string, outcome sessionTransitionOutcome) (*mcp.CallToolResult, error) {
	return JSONResponse(map[string]interface{}{
		"success":            false,
		"command":            command,
		"normalized_command": dispatch.NormalizedCommand,
		"operation_state":    "unavailable",
		"dispatch_accepted":  true,
		"business_success":   false,
		"pending":            false,
		"retry_safe":         false,
		"source_session_id":  canonicalSessionIDInput(sourceSessionID),
		"session_transition": transitionOutcomeMap(outcome),
		"error_code":         "resolved_session_missing",
		"message":            "The watcher resolved the transition without a usable result session_id.",
	})
}

func sendCommandTransitionDispatchFailed(command string, dispatch commandDispatch, sourceSessionID string, outcome sessionTransitionOutcome, dispatchErr error) (*mcp.CallToolResult, error) {
	errorCode := "dispatch_failed"
	message := "SAP command could not be dispatched"
	if dispatchErr != nil {
		message = dispatchErr.Error()
	}
	result := map[string]interface{}{
		"success":            false,
		"command":            command,
		"normalized_command": dispatch.NormalizedCommand,
		"operation_state":    transitionStateDispatchFailed,
		"dispatch_accepted":  false,
		"business_success":   false,
		"pending":            false,
		"retry_safe":         true,
		"source_session_id":  canonicalSessionIDInput(sourceSessionID),
		"error_code":         errorCode,
		"message":            message,
	}
	if strings.TrimSpace(outcome.TransitionID) != "" {
		result["session_transition"] = transitionOutcomeMap(outcome)
	}
	return JSONResponse(result)
}

func sendCommandTransitionUnresolved(command string, dispatch commandDispatch, sourceSessionID string, outcome sessionTransitionOutcome) (*mcp.CallToolResult, error) {
	result := map[string]interface{}{
		"success":               false,
		"command":               command,
		"normalized_command":    dispatch.NormalizedCommand,
		"operation_state":       transitionStateUnresolved,
		"dispatch_accepted":     true,
		"business_success":      false,
		"pending":               true,
		"retry_safe":            false,
		"action_result_unknown": true,
		"source_session_id":     sourceSessionID,
		"session_transition":    transitionOutcomeMap(outcome),
		"error_code":            "session_transition_unresolved",
		"message":               "SAP command dispatch was accepted, but the watcher has not resolved the result session.",
	}
	return JSONResponse(result)
}

func transitionOutcomeMap(outcome sessionTransitionOutcome) map[string]interface{} {
	result := map[string]interface{}{
		"type":              outcome.TransitionType,
		"transition_id":     outcome.TransitionID,
		"transition_result": outcome.Result,
		"execution_intent":  outcome.ExecutionIntent,
		"expectation_kind":  outcome.ExpectationKind,
		"request_id":        outcome.RequestID,
		"source_session_id": outcome.SourceSessionID,
		"state":             outcome.State,
	}
	if outcome.ResultSessionID != "" {
		result["result_session_id"] = outcome.ResultSessionID
	}
	return result
}

func sendCommandRejectedResponse(command string, dispatch commandDispatch, sessionID string, err error) (*mcp.CallToolResult, error) {
	return JSONResponse(map[string]interface{}{
		"success":               false,
		"command":               command,
		"normalized_command":    dispatch.NormalizedCommand,
		"session_id":            canonicalSessionIDInput(sessionID),
		"operation_state":       "rejected",
		"dispatch_accepted":     false,
		"business_success":      false,
		"pending":               false,
		"retry_safe":            true,
		"requires_confirmation": true,
		"error_code":            "dangerous_command_confirmation_required",
		"message":               err.Error(),
	})
}

func sendCommandStaticFailure(command string, dispatch commandDispatch, sessionID, reason, text string) (*mcp.CallToolResult, error) {
	return JSONResponse(map[string]interface{}{
		"success":            false,
		"command":            command,
		"normalized_command": dispatch.NormalizedCommand,
		"session_id":         canonicalSessionIDInput(sessionID),
		"operation_state":    "dispatch_failed",
		"dispatch_accepted":  false,
		"business_success":   false,
		"pending":            false,
		"retry_safe":         true,
		"error_code":         reason,
		"message":            "SAP command could not be dispatched",
		"failure": map[string]interface{}{
			"type":   "dispatch_error",
			"reason": reason,
			"source": "dispatch",
			"text":   text,
		},
		"screen":              emptySendCommandScreen(),
		"application_toolbar": emptySendCommandToolbar(),
		"user_area":           emptySendCommandUserArea(),
	})
}

func (s *Server) buildSendCommandPipeResponse(ctx context.Context, command string, dispatch commandDispatch, sessionID string, waitTime, busyTimeout int, includeDom bool, dispatchErr error) (*mcp.CallToolResult, error) {
	if waitTime > 0 {
		time.Sleep(time.Duration(min(waitTime, 3000)) * time.Millisecond)
	}
	result := map[string]interface{}{
		"success":             false,
		"command":             command,
		"normalized_command":  dispatch.NormalizedCommand,
		"session_id":          canonicalSessionIDInput(sessionID),
		"busy_timeout":        busyTimeout,
		"screen":              emptySendCommandScreen(),
		"application_toolbar": emptySendCommandToolbar(),
		"user_area":           emptySendCommandUserArea(),
		"post_action_state":   "available",
	}
	postActionErrors := make([]map[string]interface{}, 0, 1)
	if dispatchErr == nil {
		waitData, waitErr := s.waitSendCommandIdle(ctx, sessionID, busyTimeout)
		if len(waitData) > 0 {
			result["processing_wait"] = waitData
		}
		if waitErr != nil {
			postActionErrors = append(postActionErrors, sendCommandPostActionError("processing_wait_failed", waitErr))
		}
	}
	if len(postActionErrors) == 0 {
		screen := s.collectSendCommandPipeScreen(ctx, sessionID, includeDom)
		for key, value := range screen {
			result[key] = value
		}
	}
	if len(postActionErrors) > 0 {
		result["post_action_state"] = "unavailable"
		result["post_action_error_code"] = postActionErrors[0]["error_code"]
		result["post_action_errors"] = postActionErrors
	}
	finalizeSendCommandResult(result, dispatchErr)
	return JSONResponse(result)
}

func (s *Server) waitSendCommandIdle(ctx context.Context, sessionID string, timeoutSec int) (map[string]interface{}, error) {
	waitDeadline := time.Duration(timeoutSec) * time.Second
	requestTimeout := pipeWorkerRequestTimeout()
	if waitDeadline+5*time.Second > requestTimeout {
		requestTimeout = waitDeadline + 5*time.Second
	}
	call, err := s.callPipeWorker(ctx, "session-wait-processing", sessionID, pipeWorkerRequest{
		Tool:       "session",
		Action:     "wait_processing",
		RequestID:  newPipeRequestID(),
		DeadlineMS: int(requestTimeout.Milliseconds()),
		Payload:    map[string]interface{}{"timeout": timeoutSec},
	}, requestTimeout)
	data := call.Response.Data
	if err != nil {
		return data, fmt.Errorf("wait for GUI idle failed: %w", err)
	}
	if !call.Response.Success {
		return data, fmt.Errorf("%s", firstNonEmpty(call.Response.Message, call.Response.ErrorCode, "SAP GUI did not become idle"))
	}
	if success, ok := data["success"].(bool); ok && !success {
		return data, fmt.Errorf("%s", firstNonEmpty(stringFromMap(data, "message"), "SAP GUI did not become idle"))
	}
	return data, nil
}

func (s *Server) buildSendCommandPipeDispatchResponse(command string, dispatch commandDispatch, sessionID string, worker map[string]interface{}, workerData map[string]interface{}, dispatchErr error) (*mcp.CallToolResult, error) {
	result := map[string]interface{}{
		"success":             false,
		"command":             command,
		"normalized_command":  dispatch.NormalizedCommand,
		"session_id":          canonicalSessionIDInput(sessionID),
		"dispatch_method":     "pipe_worker",
		"debug_safe_dispatch": true,
		"dispatch_accepted":   false,
		"business_success":    false,
		"pending":             false,
		"retry_safe":          true,
		"operation_state":     "dispatch_failed",
		"worker":              worker,
		"worker_response":     workerData,
		"message":             "SAP command could not be dispatched",
		"next_step_hint":      "Call wait_for_processing, inspect_sap_gui view=statusbar, check_gui_busy, or inspect_sap_gui view=tree if the next SAP GUI state is needed.",
	}
	if dispatchErr != nil {
		result["failure"] = map[string]interface{}{
			"type":   "dispatch_error",
			"reason": "pipe_worker_failed",
			"source": "dispatch",
			"text":   dispatchErr.Error(),
		}
	}
	promotePipeWorkerStableResultFields(result, workerData)
	if pipeWorkerBoolField(result, "action_result_unknown") {
		result["pending"] = true
		result["retry_safe"] = false
		result["business_success"] = false
		result["operation_state"] = "pending"
	}
	return JSONResponse(result)
}

func (s *Server) collectSendCommandPipeScreen(ctx context.Context, sessionID string, includeDom bool) map[string]interface{} {
	result := map[string]interface{}{
		"screen":              emptySendCommandScreen(),
		"application_toolbar": emptySendCommandToolbar(),
		"user_area":           emptySendCommandUserArea(),
		"post_action_state":   "available",
	}
	postActionErrors := make([]map[string]interface{}, 0, 4)
	snapshot, snapshotErr := s.readSendCommandPipeSnapshot(ctx, sessionID)
	if snapshotErr == nil && snapshot != nil {
		result["screen"] = sendCommandScreenFromSnapshot(snapshot)
	} else if snapshotErr != nil {
		postActionErrors = append(postActionErrors, sendCommandPostActionError("snapshot_unavailable", snapshotErr))
	}
	// Default path uses the lightweight screen probe (wnd[0]/tbar[1] buttons +
	// wnd[0]/usr direct fields, no descent into ALV/tree/table subtrees). The
	// probe emits the same gui_dom_tree structure as the full read, so the
	// screen/toolbar/user_area extractors below consume it unchanged.
	guiTree, guiTreeErr := s.readSendCommandPipeScreenProbe(ctx, sessionID)
	if guiTreeErr == nil && guiTree != nil {
		result["screen"] = sendCommandScreenFromGuiTree(guiTree, snapshot)
		if toolbar := sendCommandToolbarFromGuiTree(guiTree); toolbar != nil {
			result["application_toolbar"] = toolbar
		}
		if userArea := sendCommandUserAreaFromGuiTree(guiTree); userArea != nil {
			result["user_area"] = userArea
		}
		if modals := mapFromAny(guiTree["modals"]); modals != nil {
			if count, _ := modals["count"].(float64); count > 0 {
				result["modals"] = modals
			} else if count, _ := modals["count"].(int); count > 0 {
				result["modals"] = modals
			} else if hasModal, _ := modals["has_modal_window"].(bool); hasModal {
				result["modals"] = modals
			}
		}
	} else if guiTreeErr != nil {
		postActionErrors = append(postActionErrors, sendCommandPostActionError("screen_probe_unavailable", guiTreeErr))
	}
	windows, windowsErr := s.readSendCommandPipeWindows(ctx, sessionID)
	if windowsErr == nil && len(windows) > 0 {
		modals := buildModalSummary(windows)
		if count, _ := modals["count"].(int); count > 0 {
			result["modals"] = modals
		}
	} else if windowsErr != nil {
		postActionErrors = append(postActionErrors, sendCommandPostActionError("windows_unavailable", windowsErr))
	}
	// Only when the caller explicitly requests the full post-dispatch DOM do we
	// pay for the deep gui_tree walk.
	if includeDom {
		if fullTree, err := s.readSendCommandPipeGuiTree(ctx, sessionID); err == nil && fullTree != nil {
			if dom := mapFromAny(fullTree["gui_dom_tree"]); dom != nil {
				result["gui_dom_tree"] = dom
			}
		} else if err != nil {
			postActionErrors = append(postActionErrors, sendCommandPostActionError("gui_dom_unavailable", err))
		}
	}
	if len(postActionErrors) > 0 {
		result["post_action_state"] = "unavailable"
		result["post_action_error_code"] = postActionErrors[0]["error_code"]
		result["post_action_errors"] = postActionErrors
	}
	return result
}

func sendCommandPostActionError(errorCode string, err error) map[string]interface{} {
	return map[string]interface{}{
		"error_code": errorCode,
		"message":    err.Error(),
	}
}

func (s *Server) readSendCommandPipeScreenProbe(ctx context.Context, sessionID string) (map[string]interface{}, error) {
	call, err := s.callPipeWorker(ctx, "session-screen-probe", sessionID, pipeWorkerRequest{
		Tool:      "session",
		Action:    "screen_probe",
		SessionID: sessionID,
		Payload: map[string]interface{}{
			"window_id": "",
			"root":      "",
		},
	}, pipeWorkerRequestTimeout())
	if err != nil {
		return nil, err
	}
	if !call.Response.Success {
		return call.Response.Data, fmt.Errorf("%s", firstNonEmpty(call.Response.Message, call.Response.ErrorCode, "screen probe failed"))
	}
	return call.Response.Data, nil
}

func (s *Server) readSendCommandPipeGuiTree(ctx context.Context, sessionID string) (map[string]interface{}, error) {
	call, err := s.callPipeWorker(ctx, "gui-tree-read", sessionID, pipeWorkerRequest{
		Tool:      "gui_tree",
		Action:    "read",
		SessionID: sessionID,
		Payload: map[string]interface{}{
			"depth":           20,
			"filter":          "all",
			"window_id":       "",
			"root":            "",
			"force_full_tree": false,
		},
	}, pipeWorkerRequestTimeout())
	if err != nil {
		return nil, err
	}
	if !call.Response.Success {
		return call.Response.Data, fmt.Errorf("%s", firstNonEmpty(call.Response.Message, call.Response.ErrorCode, "GUI tree read failed"))
	}
	return call.Response.Data, nil
}

func (s *Server) readSendCommandPipeSnapshot(ctx context.Context, sessionID string) (map[string]interface{}, error) {
	call, err := s.callPipeWorker(ctx, "session-info", sessionID, pipeWorkerRequest{
		Tool:      "session",
		Action:    "info",
		SessionID: sessionID,
	}, pipeWorkerRequestTimeout())
	if err != nil {
		return nil, err
	}
	if !call.Response.Success {
		return call.Response.Data, fmt.Errorf("%s", firstNonEmpty(call.Response.Message, call.Response.ErrorCode, "session snapshot read failed"))
	}
	return call.Response.Data, nil
}

func (s *Server) readSendCommandPipeWindows(ctx context.Context, sessionID string) ([]map[string]interface{}, error) {
	call, err := s.callPipeWorker(ctx, "session-list-windows", sessionID, pipeWorkerRequest{
		Tool:      "session",
		Action:    "list_windows",
		SessionID: sessionID,
	}, pipeWorkerRequestTimeout())
	if err != nil {
		return nil, err
	}
	if !call.Response.Success {
		return nil, fmt.Errorf("%s", firstNonEmpty(call.Response.Message, call.Response.ErrorCode, "window list read failed"))
	}
	return mapsFromAny(call.Response.Data["windows"]), nil
}

func sendCommandScreenFromGuiTree(guiTree map[string]interface{}, snapshot map[string]interface{}) map[string]interface{} {
	screen := emptySendCommandScreen()
	if snapshot != nil {
		screen = sendCommandScreenFromSnapshot(snapshot)
	}

	summary := mapFromAny(guiTree["screen"])
	dom := mapFromAny(guiTree["gui_dom_tree"])
	domScreen := mapFromAny(dom["screen"])
	window := mapFromAny(summary["window"])

	windowID := firstNonEmpty(
		firstStringField(window, "id", "window_id"),
		firstStringField(summary, "window_id"),
		firstStringField(domScreen, "window_id"),
		stringFromMap(screen, "window_id"),
		"wnd[0]",
	)
	screen["window_id"] = responseElementID(windowID)

	transaction := firstNonEmpty(
		firstStringField(summary, "transaction"),
		firstStringField(domScreen, "transaction"),
		firstStringField(snapshot, "transaction"),
		stringFromMap(screen, "transaction"),
	)
	screen["transaction"] = transaction

	title := firstNonEmpty(
		firstStringField(window, "title", "text"),
		firstStringField(summary, "title"),
		firstStringField(domScreen, "title"),
		sendCommandTitleFromSnapshot(snapshot),
	)
	screen["titlebar"] = map[string]interface{}{
		"id":   responseElementID(windowID) + "/titl",
		"text": title,
	}

	statusbar := emptySendCommandScreen()["statusbar"].(map[string]interface{})
	if existing, ok := screen["statusbar"].(map[string]interface{}); ok {
		statusbar = existing
	}
	if summaryStatus := mapFromAny(summary["statusbar"]); summaryStatus != nil {
		if text := firstStringField(summaryStatus, "text", "message_text"); text != "" {
			statusbar["text"] = text
		}
		if messageType := firstStringField(summaryStatus, "message_type", "type"); messageType != "" {
			statusbar["message_type"] = messageType
		}
		if value, ok := summaryStatus["message_as_popup"]; ok {
			statusbar["message_as_popup"] = boolFromInterface(value)
		}
	}
	if text := firstStringField(domScreen, "statusbar_text"); text != "" {
		statusbar["text"] = text
	}
	if messageType := firstStringField(domScreen, "statusbar_message_type", "message_type"); messageType != "" {
		statusbar["message_type"] = messageType
	}
	if value, ok := domScreen["statusbar_message_as_popup"]; ok {
		statusbar["message_as_popup"] = boolFromInterface(value)
	}
	screen["statusbar"] = statusbar

	return screen
}

func sendCommandScreenFromSnapshot(snapshot map[string]interface{}) map[string]interface{} {
	screen := emptySendCommandScreen()
	screen["transaction"] = firstStringField(snapshot, "transaction")
	if title := firstStringField(snapshot, "title"); title != "" {
		screen["titlebar"] = map[string]interface{}{
			"id":   "wnd[0]/titl",
			"text": title,
		}
	}
	if titlebar, ok := snapshot["titlebar"].(map[string]interface{}); ok {
		if title := firstStringField(titlebar, "text", "title"); title != "" {
			screen["titlebar"] = map[string]interface{}{
				"id":   "wnd[0]/titl",
				"text": title,
			}
		}
	}
	if statusbar, ok := snapshot["statusbar"].(map[string]interface{}); ok {
		screen["statusbar"] = map[string]interface{}{
			"text":             firstStringField(statusbar, "text", "message_text"),
			"message_type":     firstStringField(statusbar, "message_type", "type"),
			"message_as_popup": boolFromInterface(statusbar["message_as_popup"]),
		}
	}
	return screen
}

func sendCommandTitleFromSnapshot(snapshot map[string]interface{}) string {
	if snapshot == nil {
		return ""
	}
	if title := firstStringField(snapshot, "title"); title != "" {
		return title
	}
	if titlebar := mapFromAny(snapshot["titlebar"]); titlebar != nil {
		if title := firstStringField(titlebar, "text", "title"); title != "" {
			return title
		}
	}
	if diagnostics := mapFromAny(snapshot["diagnostics"]); diagnostics != nil {
		if titlebar := mapFromAny(diagnostics["titlebar"]); titlebar != nil {
			return firstStringField(titlebar, "text", "title")
		}
	}
	return ""
}

func sendCommandToolbarFromGuiTree(guiTree map[string]interface{}) map[string]interface{} {
	toolbar := emptySendCommandToolbar()
	dom := mapFromAny(guiTree["gui_dom_tree"])
	actions := mapsFromAny(dom["actions"])
	buttons := make([]map[string]interface{}, 0, len(actions))
	for _, action := range actions {
		id := responseElementID(firstStringField(action, "id"))
		if id == "" || !strings.Contains(id, "/tbar[1]/") {
			continue
		}
		button := map[string]interface{}{
			"id": id,
		}
		for _, key := range []string{"name", "text", "tooltip", "changeable"} {
			if value, ok := action[key]; ok {
				button[key] = value
			}
		}
		buttons = append(buttons, button)
	}
	if len(buttons) == 0 {
		for _, id := range stringsFromAny(mapFromAny(dom["areas"])["toolbar"]) {
			node := mapFromAny(mapFromAny(dom["nodes"])[responseElementID(id)])
			if sendCommandToolbarNodeID(node) == "" {
				continue
			}
			buttons = append(buttons, sendCommandToolbarButtonFromNode(node))
		}
	}
	toolbar["buttons"] = buttons
	return toolbar
}

func sendCommandToolbarNodeID(node map[string]interface{}) string {
	if node == nil || firstStringField(node, "type") != "GuiButton" {
		return ""
	}
	id := responseElementID(firstStringField(node, "id"))
	if !strings.Contains(id, "/tbar[1]/") {
		return ""
	}
	return id
}

func sendCommandToolbarButtonFromNode(node map[string]interface{}) map[string]interface{} {
	button := map[string]interface{}{
		"id": sendCommandToolbarNodeID(node),
	}
	for _, key := range []string{"name", "text", "tooltip", "changeable"} {
		if value, ok := node[key]; ok {
			button[key] = value
		}
	}
	return button
}

func sendCommandUserAreaFromGuiTree(guiTree map[string]interface{}) map[string]interface{} {
	userArea := emptySendCommandUserArea()
	dom := mapFromAny(guiTree["gui_dom_tree"])
	nodes := mapFromAny(dom["nodes"])
	if len(nodes) == 0 {
		return userArea
	}

	fields := map[string]interface{}{}
	order := []string{}
	for _, field := range mapsFromAny(dom["important_fields"]) {
		id := firstStringField(field, "id")
		if sendCommandAddFieldFromNode(nodes, id, fields, &order) {
			continue
		}
		sendCommandAddFieldFromNode(map[string]interface{}{id: field}, id, fields, &order)
	}

	areaIDs := stringsFromAny(mapFromAny(dom["areas"])["user_area"])
	if len(areaIDs) == 0 {
		areaIDs = stringsFromAny(dom["node_order"])
	}
	elements := map[string]interface{}{}
	elementOrder := []string{}
	for _, id := range areaIDs {
		sendCommandAddUserAreaElement(nodes, id, elements, &elementOrder)
		sendCommandAddFieldFromNode(nodes, id, fields, &order)
	}

	userArea["element_order"] = elementOrder
	userArea["elements"] = elements
	userArea["field_order"] = order
	userArea["fields"] = fields
	return userArea
}

func sendCommandAddUserAreaElement(nodes map[string]interface{}, id string, elements map[string]interface{}, order *[]string) bool {
	id = responseElementID(strings.TrimSpace(id))
	if id == "" {
		return false
	}
	node := mapFromAny(nodes[id])
	if node == nil {
		return false
	}
	element := sendCommandUserAreaElementFromNode(node)
	if element == nil {
		return false
	}
	if _, exists := elements[id]; !exists {
		*order = append(*order, id)
	}
	elements[id] = element
	return true
}

func sendCommandUserAreaElementFromNode(node map[string]interface{}) map[string]interface{} {
	id := responseElementID(firstStringField(node, "id"))
	if id == "" || !strings.Contains(id, "/usr") {
		return nil
	}
	element := map[string]interface{}{
		"id":   id,
		"type": firstStringField(node, "type"),
	}
	for _, key := range []string{
		"name",
		"effective_type",
		"shell_sub_type",
		"text",
		"value",
		"key",
		"changeable",
		"required",
		"read_only",
		"selected",
		"has_default_value",
		"max_length",
		"entry_count",
		"entries_preview",
		"inner_shell_id",
		"inner_shell_type",
		"inner_shell_sub_type",
	} {
		if value, ok := node[key]; ok {
			element[key] = value
		}
	}
	return element
}

func sendCommandAddFieldFromNode(nodes map[string]interface{}, id string, fields map[string]interface{}, order *[]string) bool {
	id = responseElementID(strings.TrimSpace(id))
	if id == "" {
		return false
	}
	node := mapFromAny(nodes[id])
	if node == nil {
		return false
	}
	field := sendCommandFieldFromNode(node)
	if field == nil {
		return false
	}
	key := sendCommandFieldKey(id)
	if key == "" {
		return false
	}
	if _, exists := fields[key]; !exists {
		*order = append(*order, key)
	}
	fields[key] = field
	return true
}

func sendCommandFieldFromNode(node map[string]interface{}) map[string]interface{} {
	fieldType := firstStringField(node, "type")
	switch fieldType {
	case "GuiTextField", "GuiCTextField", "GuiComboBox", "GuiCheckBox", "GuiRadioButton":
	default:
		return nil
	}

	field := map[string]interface{}{
		"id":   responseElementID(firstStringField(node, "id")),
		"name": firstStringField(node, "name"),
		"type": fieldType,
	}
	switch fieldType {
	case "GuiTextField", "GuiCTextField":
		value := firstStringField(node, "value", "text")
		field["value"] = value
		field["displayed_value"] = firstNonEmpty(firstStringField(node, "displayed_value", "displayed_text"), value)
		field["required"] = boolFromInterface(node["required"])
		field["changeable"] = boolFromInterface(node["changeable"])
		field["label"] = firstStringField(node, "label")
	case "GuiComboBox":
		field["key"] = firstStringField(node, "key", "current_key")
		field["text"] = firstStringField(node, "text", "current_text")
		field["value"] = firstNonEmpty(firstStringField(node, "value"), firstStringField(node, "text"), firstStringField(node, "key"))
		field["required"] = boolFromInterface(node["required"])
		field["changeable"] = boolFromInterface(node["changeable"])
		field["label"] = firstStringField(node, "label")
	case "GuiCheckBox":
		checked := boolFromInterface(firstNonNil(node["checked"], node["selected"], node["value"]))
		field["checked"] = checked
		field["selected"] = checked
		field["text"] = firstStringField(node, "text")
		field["changeable"] = boolFromInterface(node["changeable"])
		field["label"] = firstStringField(node, "label")
	case "GuiRadioButton":
		field["selected"] = boolFromInterface(firstNonNil(node["selected"], node["checked"], node["value"]))
		field["text"] = firstStringField(node, "text")
		field["changeable"] = boolFromInterface(node["changeable"])
		field["label"] = firstStringField(node, "label")
	}
	return field
}

func emptySendCommandScreen() map[string]interface{} {
	return map[string]interface{}{
		"window_id":   "wnd[0]",
		"transaction": "",
		"titlebar": map[string]interface{}{
			"id":   "wnd[0]/titl",
			"text": "",
		},
		"statusbar": map[string]interface{}{
			"text":             "",
			"message_type":     "",
			"message_as_popup": false,
		},
	}
}

func emptySendCommandToolbar() map[string]interface{} {
	return map[string]interface{}{
		"id":      "wnd[0]/tbar[1]",
		"buttons": []map[string]interface{}{},
	}
}

func emptySendCommandUserArea() map[string]interface{} {
	return map[string]interface{}{
		"id":            "wnd[0]/usr",
		"element_order": []string{},
		"elements":      map[string]interface{}{},
		"field_order":   []string{},
		"fields":        map[string]interface{}{},
	}
}

func mapFromAny(value interface{}) map[string]interface{} {
	if typed, ok := value.(map[string]interface{}); ok {
		return typed
	}
	return nil
}

func stringsFromAny(value interface{}) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []interface{}:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := strings.TrimSpace(fmt.Sprint(item)); text != "" {
				out = append(out, text)
			}
		}
		return out
	default:
		return nil
	}
}

func firstNonNil(values ...interface{}) interface{} {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func boolFromInterface(value interface{}) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	default:
		return false
	}
}

func sendCommandFieldKey(id string) string {
	id = responseElementID(id)
	if idx := strings.LastIndex(id, "/"); idx >= 0 {
		id = id[idx+1:]
	}
	for _, prefix := range []string{"ctxt", "txt", "cmb", "chk", "rad"} {
		if strings.HasPrefix(id, prefix) {
			return strings.TrimPrefix(id, prefix)
		}
	}
	return id
}

func detectSendCommandFailure(result map[string]interface{}, dispatchErr error) map[string]interface{} {
	if dispatchErr != nil {
		return map[string]interface{}{
			"type":   "dispatch_error",
			"reason": "dispatch_failed",
			"source": "dispatch",
			"text":   dispatchErr.Error(),
		}
	}

	if postAction := sendCommandPostActionFailure(result); postAction != nil {
		return postAction
	}

	if modal := sendCommandModalFailure(result); modal != nil {
		return modal
	}

	statusbar := sendCommandStatusbar(result)
	text := stringFromMap(statusbar, "text")
	messageType := strings.ToUpper(strings.TrimSpace(stringFromMap(statusbar, "message_type")))
	messageAsPopup, _ := statusbar["message_as_popup"].(bool)
	if messageType == "E" || messageType == "A" || messageType == "W" && messageAsPopup {
		return map[string]interface{}{
			"type":         "statusbar_error",
			"reason":       sendCommandFailureReason(text),
			"source":       "statusbar",
			"text":         text,
			"message_type": messageType,
		}
	}
	return nil
}

func sendCommandPostActionFailure(result map[string]interface{}) map[string]interface{} {
	state := strings.TrimSpace(stringFromMap(result, "post_action_state"))
	errors, _ := result["post_action_errors"].([]map[string]interface{})
	if state == "" || state == "available" {
		if len(errors) == 0 {
			return nil
		}
	}
	text := "post-action GUI state could not be verified"
	if len(errors) > 0 {
		text = firstNonEmpty(stringFromMap(errors[0], "message"), stringFromMap(errors[0], "error_code"), text)
	}
	return map[string]interface{}{
		"type":   "post_action_unavailable",
		"reason": "post_action_unavailable",
		"source": "post_action",
		"text":   text,
	}
}

// finalizeSendCommandResult is the single verdict point for send_command. A
// dispatch acknowledgement is not a business success: any queued, busy,
// unreadable or unknown post-dispatch state fails closed and is not retry-safe.
func finalizeSendCommandResult(result map[string]interface{}, dispatchErr error) {
	if result == nil {
		return
	}
	result["dispatch_accepted"] = dispatchErr == nil
	result["business_success"] = false
	result["pending"] = false
	result["retry_safe"] = false

	failure := detectSendCommandFailure(result, dispatchErr)
	if failure == nil {
		result["success"] = true
		result["business_success"] = true
		result["operation_state"] = "completed"
		result["message"] = "SAP command completed"
		return
	}

	result["success"] = false
	result["failure"] = failure
	result["message"] = sendCommandFailureMessage(failure)
	switch failure["type"] {
	case "dispatch_error":
		result["dispatch_accepted"] = false
		result["retry_safe"] = true
		result["operation_state"] = "dispatch_failed"
	case "post_action_unavailable":
		result["pending"] = true
		result["retry_safe"] = false
		result["action_result_unknown"] = true
		result["operation_state"] = "pending"
	case "modal_popup":
		result["pending"] = true
		result["retry_safe"] = false
		result["operation_state"] = "blocked"
	default:
		result["retry_safe"] = false
		result["operation_state"] = "failed"
	}
}

func sendCommandModalFailure(result map[string]interface{}) map[string]interface{} {
	modals, ok := result["modals"].(map[string]interface{})
	if !ok {
		return nil
	}
	hasModal, _ := modals["has_modal_window"].(bool)
	if !hasModal {
		return nil
	}
	text := ""
	if windows, ok := modals["windows"].([]map[string]interface{}); ok && len(windows) > 0 {
		text = firstNonEmpty(stringFromMap(windows[0], "popup_dialog_text"), stringFromMap(windows[0], "title"))
	}
	return map[string]interface{}{
		"type":   "modal_popup",
		"reason": "popup_blocked",
		"source": "modal",
		"text":   text,
	}
}

func sendCommandStatusbar(result map[string]interface{}) map[string]interface{} {
	screen, ok := result["screen"].(map[string]interface{})
	if !ok {
		return map[string]interface{}{}
	}
	statusbar, ok := screen["statusbar"].(map[string]interface{})
	if !ok {
		return map[string]interface{}{}
	}
	return statusbar
}

func stringFromMap(data map[string]interface{}, key string) string {
	if data == nil {
		return ""
	}
	value, _ := data[key].(string)
	return value
}

func sendCommandFailureReason(text string) string {
	lower := strings.ToLower(strings.TrimSpace(text))
	switch {
	case strings.Contains(lower, "not authorized"),
		strings.Contains(lower, "no authorization"),
		strings.Contains(lower, "without authorization"),
		strings.Contains(lower, "not have authorization"),
		strings.Contains(lower, "无权限"),
		strings.Contains(lower, "沒有權限"),
		strings.Contains(lower, "没有权限"),
		strings.Contains(lower, "未授权"):
		return "authorization_failed"
	case strings.Contains(lower, "transaction") && strings.Contains(lower, "does not exist"),
		strings.Contains(lower, "unknown transaction"),
		strings.Contains(lower, "invalid transaction"),
		strings.Contains(lower, "事务") && strings.Contains(lower, "不存在"),
		strings.Contains(lower, "交易") && strings.Contains(lower, "不存在"),
		strings.Contains(lower, "无效") && strings.Contains(lower, "事务"):
		return "invalid_transaction"
	default:
		return "sap_blocked"
	}
}

func sendCommandFailureMessage(failure map[string]interface{}) string {
	switch failure["type"] {
	case "modal_popup":
		return "SAP command blocked by popup"
	case "dispatch_error":
		return "SAP command could not be dispatched"
	case "post_action_unavailable":
		return "SAP command result is pending or unverifiable"
	default:
		return "SAP command blocked"
	}
}

func (s *Server) getActionBar(session *sapgui.GuiSession, windowCtx *windowContext, includeTbar0 bool) *ActionBar {
	windowID := "wnd[0]"
	if windowCtx != nil && windowCtx.ID != "" {
		windowID = windowCtx.ID
	}

	var items []map[string]interface{}
	if includeTbar0 {
		items = append(items, s.collectToolbarButtons(session, windowID+"/tbar[0]", "standard")...)
	}
	items = append(items, s.collectToolbarButtons(session, windowID+"/tbar[1]", "application")...)

	if len(items) == 0 {
		return nil
	}

	desc := "Enabled buttons on tbar[1] (application-specific). Use inspect_sap_gui view=tree or find_by_id to inspect tbar[0] standard buttons if needed."
	if includeTbar0 {
		desc = "Enabled buttons on tbar[0] (standard: Enter/Save/Back/Exit/Cancel/Print/Find/PageUp/PageDown/Help/okcd) and tbar[1] (application-specific)"
	}
	return &ActionBar{
		Description: desc,
		Items:       items,
	}
}

func (s *Server) collectToolbarButtons(session *sapgui.GuiSession, toolbarID string, toolbarKind string) []map[string]interface{} {
	tbarComp, err := session.FindById(toolbarID)
	if err != nil {
		return nil
	}
	defer tbarComp.Release()

	toolbar := tbarComp.AsGuiToolbar()
	if toolbar == nil {
		return nil
	}

	tbarChildren, err := toolbar.Children()
	if err != nil {
		return nil
	}
	defer tbarChildren.Release()

	var items []map[string]interface{}
	tbarCount, countErr := tbarChildren.Count()
	if countErr != nil {
		slog.Warn("count toolbar children failed", "error", countErr)
		return nil
	}
	for i := 0; i < int(tbarCount); i++ {
		btn, err := tbarChildren.ElementAt(i)
		if err != nil {
			continue
		}
		if button := btn.AsGuiButton(); button != nil {
			changeable, err := button.Changeable()
			if err != nil || !changeable {
				btn.Release()
				continue
			}

			btnInfo := map[string]interface{}{
				"id":      observableComponentID(btn),
				"name":    observableComponentName(btn),
				"toolbar": toolbarKind,
			}
			if text, err := button.Text(); err == nil && text != "" {
				btnInfo["text"] = text
			}
			if tooltip, err := button.Tooltip(); err == nil && tooltip != "" {
				btnInfo["tooltip"] = tooltip
			}
			items = append(items, btnInfo)
		}
		btn.Release()
	}
	return items
}
