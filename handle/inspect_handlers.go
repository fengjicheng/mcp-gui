package handle

import (
	"context"
	"fmt"
	"strings"
	"time"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

var validInspectViews = map[string]bool{
	"screen":    true,
	"tree":      true,
	"menus":     true,
	"statusbar": true,
	"windows":   true,
	"element":   true,
	"session":   true,
}

// InspectSapGuiHandler is the unified read-only SAP GUI inspection entry point.
func (s *Server) InspectSapGuiHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	views, err := inspectViewsFromRequest(request)
	if err != nil {
		return ErrorResponse("%v", err)
	}
	if result := s.ensureInspectReadAllowed(ctx, request); result != nil {
		return result, nil
	}
	payload := inspectPayloadFromRequest(request, views)
	return s.callReadWorker(ctx, request, "sap-gui-inspect", "inspect", "read", payload)
}

func (s *Server) ensureInspectReadAllowed(ctx context.Context, request mcp.CallToolRequest) *mcp.CallToolResult {
	sessionID := canonicalSessionIDInput(requestSessionID(request))
	if sessionID == "" {
		return nil
	}
	state := s.sessionManager.sessionStateSnapshot(sessionID)
	if !stateFieldBool(state, "unsafe_until_verified", "true") {
		return nil
	}

	probeReq := pipeWorkerRequest{
		Tool:      "session",
		Action:    "busy",
		SessionID: sessionID,
	}
	probeCall, probeErr := s.callPipeWorker(ctx, "inspect-busy-preflight", sessionID, probeReq, pipeWorkerBusyProbeTimeout())
	updatedState := s.sessionManager.sessionStateSnapshot(sessionID)
	if probeErr != nil || !probeCall.Response.Success {
		message := "SAP GUI session Busy state could not be verified; inspect_sap_gui was not executed."
		if probeErr != nil {
			message = fmt.Sprintf("%s: %v", message, probeErr)
		} else if probeCall.Response.Message != "" {
			message = probeCall.Response.Message
		}
		result := inspectBusyPreflightBlockedResult(sessionID, "session_not_safe_to_dispatch", "session_not_safe_to_dispatch", message, updatedState, map[string]interface{}{
			"busy_known": false,
		})
		response, _ := JSONResponse(result)
		return response
	}
	busy, ok := boolFromMap(probeCall.Response.Data, "busy")
	if !ok {
		result := inspectBusyPreflightBlockedResult(sessionID, "session_not_safe_to_dispatch", "session_not_safe_to_dispatch", "SAP GUI session Busy probe did not return a busy flag; inspect_sap_gui was not executed.", updatedState, map[string]interface{}{
			"busy_known": false,
		})
		response, _ := JSONResponse(result)
		return response
	}
	if busy {
		result := inspectBusyPreflightBlockedResult(sessionID, "session_busy", "session_busy", "SAP GUI session is busy; inspect_sap_gui was not executed.", updatedState, map[string]interface{}{
			"busy":       true,
			"busy_known": true,
		})
		response, _ := JSONResponse(result)
		return response
	}
	return nil
}

func inspectBusyPreflightBlockedResult(sessionID, waitState, errorCode, message string, state map[string]interface{}, extra map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{
		"success":                    false,
		"tool":                       "inspect_sap_gui",
		"dispatch_method":            "pipe_worker",
		"dispatch_accepted":          false,
		"blocked_by_busy_preflight":  true,
		"blocked_by_session_manager": false,
		"session_id":                 sessionID,
		"wait_state":                 waitState,
		"error_code":                 errorCode,
		"message":                    message,
		"session_state":              state,
		"hint":                       "Use check_gui_busy scope=all_sessions or session_manage action=list before retrying.",
	}
	enrichSessionStateFields(result, state)
	for key, value := range extra {
		result[key] = value
	}
	return result
}

func inspectViewsFromRequest(request mcp.CallToolRequest) ([]string, error) {
	views := request.GetStringSlice("views", nil)
	if len(views) == 0 {
		if view := strings.TrimSpace(request.GetString("view", "")); view != "" {
			views = []string{view}
		}
	}
	if len(views) == 0 {
		views = []string{"screen"}
	}

	seen := map[string]bool{}
	normalized := make([]string, 0, len(views))
	for _, view := range views {
		view = strings.ToLower(strings.TrimSpace(view))
		if view == "" {
			continue
		}
		if !validInspectViews[view] {
			return nil, fmt.Errorf("invalid inspect view %q; valid views: screen, tree, menus, statusbar, windows, element, session", view)
		}
		if seen[view] {
			continue
		}
		seen[view] = true
		normalized = append(normalized, view)
	}
	if len(normalized) == 0 {
		normalized = []string{"screen"}
	}
	return normalized, nil
}

func inspectPayloadFromRequest(request mcp.CallToolRequest, views []string) map[string]interface{} {
	args := request.GetArguments()
	payload := map[string]interface{}{
		"views":     views,
		"view":      firstInspectView(views),
		"window_id": request.GetString("window_id", ""),
		"options":   mapFromAny(args["options"]),
	}
	copyStringArg(payload, args, "root")
	copyStringArg(payload, args, "element_id")
	copyStringArg(payload, args, "filter")
	copyStringArg(payload, args, "mode")
	copyStringArg(payload, args, "message_type")
	copyNumberArg(payload, args, "depth")
	copyNumberArg(payload, args, "max_nodes")
	copyNumberArg(payload, args, "pane_index")
	copyNumberArg(payload, args, "timeout")
	copyBoolArg(payload, args, "force_full_tree")
	copyBoolArg(payload, args, "raise_error")
	copyBoolArg(payload, args, "include_actions")
	return payload
}

func firstInspectView(views []string) string {
	if len(views) == 0 {
		return "screen"
	}
	return views[0]
}

func copyStringArg(dst map[string]interface{}, src map[string]interface{}, key string) {
	if value, ok := src[key].(string); ok {
		dst[key] = value
	}
}

func copyNumberArg(dst map[string]interface{}, src map[string]interface{}, key string) {
	switch value := src[key].(type) {
	case int:
		dst[key] = value
	case int32:
		dst[key] = int(value)
	case int64:
		dst[key] = int(value)
	case float64:
		dst[key] = int(value)
	}
}

func copyBoolArg(dst map[string]interface{}, src map[string]interface{}, key string) {
	if value, ok := src[key].(bool); ok {
		dst[key] = value
	}
}

func workerInspectSapGui(req pipeWorkerRequest, payload map[string]interface{}) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	srv := NewServer()

	views := inspectViewsFromPayload(payload)
	if err := validateInspectViewCombination(views, payload); err != nil {
		return nil, err
	}

	options := inspectOptions(payload)
	windowID := inspectStringOption(payload, options, "screen", "window_id", stringPayload(payload, "window_id"))
	windowCtx, err := srv.resolveWindowContext(session, windowID)
	if err != nil {
		return nil, err
	}

	requestEcho := inspectRequestEcho(payload, views, windowCtx)
	result := map[string]interface{}{
		"success":  true,
		"tool":     "inspect_sap_gui",
		"views":    views,
		"view":     firstInspectView(views),
		"session":  inspectSessionSummary(session, resolvedRef),
		"request":  requestEcho,
		"data":     map[string]interface{}{},
		"warnings": []interface{}{},
	}

	for _, view := range views {
		data, viewErr := srv.inspectView(session, resolvedRef, windowCtx, view, payload, options)
		if viewErr != nil {
			partial := ensureMap(result, "partial_errors")
			partial[view] = map[string]interface{}{
				"message": viewErr.Error(),
			}
			continue
		}
		if view == "screen" {
			result["screen"] = data
			continue
		}
		ensureMap(result, "data")[view] = data
	}

	if _, ok := result["screen"]; !ok {
		result["screen"] = srv.inspectScreen(session, windowCtx, payload, options)
	}
	if partial, ok := result["partial_errors"].(map[string]interface{}); ok && len(partial) > 0 {
		result["success"] = false
		result["message"] = "One or more inspect views failed; see partial_errors."
	}
	return result, nil
}

func inspectViewsFromPayload(payload map[string]interface{}) []string {
	raw := payload["views"]
	views := make([]string, 0)
	switch values := raw.(type) {
	case []string:
		views = append(views, values...)
	case []interface{}:
		for _, value := range values {
			if s, ok := value.(string); ok {
				views = append(views, s)
			}
		}
	}
	if len(views) == 0 {
		if view := stringPayload(payload, "view"); view != "" {
			views = append(views, view)
		}
	}
	if len(views) == 0 {
		views = []string{"screen"}
	}

	seen := map[string]bool{}
	out := make([]string, 0, len(views))
	for _, view := range views {
		view = strings.ToLower(strings.TrimSpace(view))
		if !validInspectViews[view] || seen[view] {
			continue
		}
		seen[view] = true
		out = append(out, view)
	}
	if len(out) == 0 {
		return []string{"screen"}
	}
	return out
}

func validateInspectViewCombination(views []string, payload map[string]interface{}) error {
	if !inspectHasView(views, "statusbar") {
		return nil
	}
	mode := inspectStatusbarMode(payload, inspectOptions(payload))
	if mode == "wait_message" && len(views) > 1 {
		return fmt.Errorf("statusbar mode wait_message must be requested alone because it blocks")
	}
	return nil
}

func inspectHasView(views []string, expected string) bool {
	for _, view := range views {
		if view == expected {
			return true
		}
	}
	return false
}

func inspectOptions(payload map[string]interface{}) map[string]interface{} {
	return mapFromAny(payload["options"])
}

func inspectViewOptions(options map[string]interface{}, view string) map[string]interface{} {
	if options == nil {
		return nil
	}
	return mapFromAny(options[view])
}

func inspectStringOption(payload, options map[string]interface{}, view, key, fallback string) string {
	if viewOptions := inspectViewOptions(options, view); viewOptions != nil {
		if value, ok := viewOptions[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	if value, ok := payload[key].(string); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func inspectIntOption(payload, options map[string]interface{}, view, key string, fallback int) int {
	if viewOptions := inspectViewOptions(options, view); viewOptions != nil {
		if value, ok := intFromAny(viewOptions[key]); ok {
			return value
		}
	}
	if value, ok := intFromAny(payload[key]); ok {
		return value
	}
	return fallback
}

func inspectBoolOption(payload, options map[string]interface{}, view, key string, fallback bool) bool {
	if viewOptions := inspectViewOptions(options, view); viewOptions != nil {
		if value, ok := viewOptions[key].(bool); ok {
			return value
		}
	}
	if value, ok := payload[key].(bool); ok {
		return value
	}
	return fallback
}

func inspectRequestEcho(payload map[string]interface{}, views []string, windowCtx *windowContext) map[string]interface{} {
	options := inspectOptions(payload)
	resolvedWindowID := ""
	if windowCtx != nil {
		resolvedWindowID = windowCtx.ID
	}
	return map[string]interface{}{
		"views":           views,
		"view":            firstInspectView(views),
		"window_id":       responseElementID(firstNonEmpty(stringPayload(payload, "window_id"), resolvedWindowID)),
		"root":            responseElementID(inspectStringOption(payload, options, "tree", "root", "")),
		"element_id":      responseElementID(inspectStringOption(payload, options, "element", "element_id", "")),
		"depth":           inspectIntOption(payload, options, "tree", "depth", 6),
		"filter":          inspectStringOption(payload, options, "tree", "filter", "actionable"),
		"max_nodes":       inspectIntOption(payload, options, "tree", "max_nodes", 200),
		"include_actions": inspectBoolOption(payload, options, "screen", "include_actions", false),
		"options":         options,
	}
}

func inspectSessionSummary(session *sapgui.GuiSession, resolvedRef string) map[string]interface{} {
	result := map[string]interface{}{
		"session_id": resolvedRef,
	}
	if session == nil {
		return result
	}
	if info, err := session.Info(); err == nil && info != nil {
		if transaction := info.Transaction(); transaction != "" {
			result["transaction"] = transaction
		}
		if systemSessionID := info.SystemSessionId(); systemSessionID != "" {
			result["system_session_id"] = systemSessionID
		}
		if systemName := info.SystemName(); systemName != "" {
			result["system_name"] = systemName
		}
		if client := info.Client(); client != "" {
			result["client"] = client
		}
		if user := info.User(); user != "" {
			result["user"] = user
		}
		info.Release()
	}
	return result
}

func (s *Server) inspectView(session *sapgui.GuiSession, resolvedRef string, windowCtx *windowContext, view string, payload, options map[string]interface{}) (map[string]interface{}, error) {
	switch view {
	case "screen":
		return s.inspectScreen(session, windowCtx, payload, options), nil
	case "tree":
		return s.inspectTree(session, windowCtx, payload, options)
	case "menus":
		return s.inspectMenus(session, resolvedRef)
	case "statusbar":
		return s.inspectStatusbar(session, windowCtx, payload, options)
	case "windows":
		return s.inspectWindows(session, windowCtx, payload, options), nil
	case "element":
		return s.inspectElement(session, payload, options)
	case "session":
		return s.inspectSession(session, resolvedRef), nil
	default:
		return nil, fmt.Errorf("unsupported inspect view %s", view)
	}
}

func (s *Server) inspectScreen(session *sapgui.GuiSession, windowCtx *windowContext, payload, options map[string]interface{}) map[string]interface{} {
	screenInfo := s.getScreenInfo(session, windowCtx)
	screen := buildGuiTreeScreenSummary(screenInfo, windowCtx)
	windowID := "wnd[0]"
	if windowCtx != nil && windowCtx.ID != "" {
		windowID = windowCtx.ID
	}
	if statusbar := s.collectStatusbarDetails(session, windowID); statusbar != nil {
		screen["statusbar"] = statusbar
	}

	actionButtons := s.getActionBar(session, windowCtx, true)
	if inspectBoolOption(payload, options, "screen", "include_actions", false) {
		if actionButtons != nil {
			screen["actions"] = actionButtons.Items
		} else {
			screen["actions"] = []interface{}{}
		}
	}
	windows := s.listActiveWindows(session)
	screen["modals"] = buildModalSummary(windows)

	tree := s.inspectScreenImportantTree(session, windowCtx)
	dom := BuildGuiDomStructure(screenInfo, tree, actionButtons)
	screen["important_fields"] = dom["important_fields"]

	// Add required fields summary
	summary := buildRequiredFieldsSummary(dom["important_fields"])
	if summary != nil {
		screen["required_fields_summary"] = summary
	}

	screen["stats"] = map[string]interface{}{
		"tree_included":          false,
		"node_count":             len(mapFromAny(dom["nodes"])),
		"action_count":           len(mapsFromAny(actionButtonsMap(actionButtons))),
		"important_field_count":  len(mapsFromAny(dom["important_fields"])),
		"full_tree_request_hint": "use views=[\"tree\"] with depth/root/max_nodes when full DOM is needed",
	}
	return screen
}

func actionButtonsMap(actionButtons *ActionBar) interface{} {
	if actionButtons == nil {
		return []map[string]interface{}{}
	}
	return actionButtons.Items
}

func (s *Server) inspectScreenImportantTree(session *sapgui.GuiSession, windowCtx *windowContext) *TreeNode {
	windowID := "wnd[0]"
	if windowCtx != nil && windowCtx.ID != "" {
		windowID = windowCtx.ID
	}
	windowComp, err := session.FindById(windowID)
	if err != nil {
		return nil
	}
	defer windowComp.Release()
	container := &sapgui.GuiContainer{GuiComponent: *windowComp}
	children, err := container.Children()
	if err != nil {
		return nil
	}
	defer children.Release()
	tree, err := s.buildGuiTree(children, 0, 3, "actionable", false)
	if err != nil {
		return nil
	}
	return tree
}

func (s *Server) inspectTree(session *sapgui.GuiSession, windowCtx *windowContext, payload, options map[string]interface{}) (map[string]interface{}, error) {
	depth := inspectIntOption(payload, options, "tree", "depth", 6)
	if depth < 1 {
		depth = 1
	}
	filter := inspectStringOption(payload, options, "tree", "filter", "actionable")
	maxNodes := inspectIntOption(payload, options, "tree", "max_nodes", 200)
	if maxNodes < 1 {
		maxNodes = 200
	}

	rootID := inspectStringOption(payload, options, "tree", "root", "")
	if rootID == "" {
		rootID = windowCtx.ID
	}
	screenInfo := s.getScreenInfo(session, windowCtx)
	actionButtons := s.getActionBar(session, windowCtx, true)
	rootComp, err := session.FindById(rootID)
	if err != nil {
		return nil, err
	}
	defer rootComp.Release()
	rootContainer := &sapgui.GuiContainer{GuiComponent: *rootComp}
	children, err := rootContainer.Children()
	if err != nil {
		return nil, err
	}
	defer children.Release()
	tree, err := s.buildGuiTree(children, 0, depth, filter, false)
	if err != nil {
		return nil, err
	}
	dom := BuildGuiDomStructure(screenInfo, tree, actionButtons)
	delete(dom, "schema_version")
	delete(dom, "hints")
	applyDomNodeLimit(dom, maxNodes)
	return map[string]interface{}{
		"root":      responseElementID(rootID),
		"depth":     depth,
		"filter":    filter,
		"max_nodes": maxNodes,
		"dom":       dom,
	}, nil
}

func applyDomNodeLimit(dom map[string]interface{}, maxNodes int) {
	if maxNodes <= 0 {
		return
	}
	nodes := mapFromAny(dom["nodes"])
	order := stringsFromAny(dom["node_order"])
	// Gate on BOTH the node map and the order slice. Using OR previously meant a
	// DOM with orphan nodes (present in nodes but missing from node_order) could
	// have len(order) <= maxNodes while len(nodes) was huge, skipping truncation
	// entirely and leaving the node map unbounded.
	if len(nodes) <= maxNodes && len(order) <= maxNodes {
		stats := ensureMap(dom, "stats")
		stats["max_nodes"] = maxNodes
		stats["truncated"] = false
		return
	}

	// Keep at most maxNodes ordered ids, clamped to the order length so the slice
	// bound can never exceed the slice (orphan nodes make len(order) < maxNodes
	// possible even when len(nodes) > maxNodes).
	keepN := maxNodes
	if keepN > len(order) {
		keepN = len(order)
	}
	keep := map[string]bool{}
	for _, id := range order[:keepN] {
		keep[id] = true
	}
	for id := range nodes {
		if !keep[id] {
			delete(nodes, id)
		}
	}
	dom["node_order"] = order[:keepN]
	for area, value := range mapFromAny(dom["areas"]) {
		ids := stringsFromAny(value)
		filtered := make([]string, 0, len(ids))
		for _, id := range ids {
			if keep[id] {
				filtered = append(filtered, id)
			}
		}
		mapFromAny(dom["areas"])[area] = filtered
	}
	// Drop important_fields that point at trimmed nodes so the capped DOM does not
	// carry dangling id references into a node map that no longer contains them.
	if fields, ok := dom["important_fields"].([]map[string]interface{}); ok {
		kept := make([]map[string]interface{}, 0, len(fields))
		for _, field := range fields {
			id, _ := field["id"].(string)
			if id == "" || keep[id] {
				kept = append(kept, field)
			}
		}
		dom["important_fields"] = kept
	}
	stats := ensureMap(dom, "stats")
	stats["node_count"] = len(nodes)
	stats["max_nodes"] = maxNodes
	stats["truncated"] = true
}

func (s *Server) inspectMenus(session *sapgui.GuiSession, resolvedRef string) (map[string]interface{}, error) {
	mbarComp, err := session.FindById("wnd[0]/mbar")
	if err != nil {
		return nil, err
	}
	defer mbarComp.Release()
	menubar := mbarComp.AsGuiMenubar()
	if menubar == nil {
		return nil, fmt.Errorf("wnd[0]/mbar is not a GuiMenubar")
	}
	children, err := menubar.Children()
	if err != nil {
		return nil, err
	}
	defer children.Release()
	count32, countErr := children.Count()
	if countErr != nil {
		return nil, fmt.Errorf("count menubar children: %w", countErr)
	}
	count := int(count32)
	limit := count
	if limit >= 2 {
		limit = count - 2
	}
	menus := make([]map[string]interface{}, 0, limit)
	for i := 0; i < limit; i++ {
		comp, err := children.ElementAt(i)
		if err != nil {
			continue
		}
		menu := comp.AsGuiMenu()
		if menu == nil {
			comp.Release()
			continue
		}
		enabled, known := menuAvailability(menu)
		if !known || !enabled {
			comp.Release()
			continue
		}
		node := s.buildMenuNode(menu, comp)
		if subItems := s.buildMenuTree(menu); len(subItems) > 0 {
			node["children"] = subItems
		}
		menus = append(menus, node)
		comp.Release()
	}
	return map[string]interface{}{
		"session_id": resolvedRef,
		"menus":      menus,
		"guidance":   "use select_menu with a leaf menu id",
	}, nil
}

func (s *Server) inspectStatusbar(session *sapgui.GuiSession, windowCtx *windowContext, payload, options map[string]interface{}) (map[string]interface{}, error) {
	mode := inspectStatusbarMode(payload, options)
	windowID := "wnd[0]"
	if windowCtx != nil && windowCtx.ID != "" {
		windowID = windowCtx.ID
	}
	switch mode {
	case "message":
		return s.collectStatusbarDetails(session, windowID), nil
	case "pane":
		paneIndex := inspectIntOption(payload, options, "statusbar", "pane_index", 0)
		return inspectStatusbarPane(session, windowID, paneIndex)
	case "panes":
		return map[string]interface{}{"panes": panesFromStatusbarDetails(s.collectStatusbarDetails(session, windowID))}, nil
	case "wait_message":
		return inspectStatusbarWaitMessage(session, windowID, inspectStringOption(payload, options, "statusbar", "message_type", ""), inspectIntOption(payload, options, "statusbar", "timeout", 10))
	default:
		return nil, fmt.Errorf("invalid statusbar mode %q; valid modes: message, pane, panes, wait_message", mode)
	}
}

func inspectStatusbarMode(payload, options map[string]interface{}) string {
	mode := inspectStringOption(payload, options, "statusbar", "mode", "")
	if mode == "" {
		mode = "message"
	}
	return strings.ToLower(mode)
}

func inspectStatusbarPane(session *sapgui.GuiSession, windowID string, paneIndex int) (map[string]interface{}, error) {
	paneID := fmt.Sprintf("%s/sbar/pane[%d]", windowID, paneIndex)
	component, err := session.FindById(paneID)
	if err != nil {
		return nil, err
	}
	defer component.Release()
	pane := component.AsGuiStatusPane()
	if pane == nil {
		return nil, fmt.Errorf("%s is not a GuiStatusPane", paneID)
	}
	item := map[string]interface{}{
		"pane_index": paneIndex,
		"id":         responseElementID(paneID),
	}
	if text, err := pane.Text(); err == nil && readableStatusbarText(text) {
		item["text"] = text
	}
	if tooltip, err := pane.Tooltip(); err == nil && tooltip != "" {
		item["tooltip"] = tooltip
	}
	if accText, err := pane.AccText(); err == nil && accText != "" {
		item["acc_text"] = accText
	}
	return item, nil
}

func panesFromStatusbarDetails(details map[string]interface{}) interface{} {
	if details == nil {
		return []interface{}{}
	}
	if panes, ok := details["panes"]; ok {
		return panes
	}
	return []interface{}{}
}

func inspectStatusbarWaitMessage(session *sapgui.GuiSession, windowID, messageType string, timeoutSec int) (map[string]interface{}, error) {
	if timeoutSec <= 0 {
		timeoutSec = 10
	}
	component, err := session.FindById(windowID + "/sbar")
	if err != nil {
		return nil, err
	}
	defer component.Release()
	statusbar := component.AsGuiStatusbar()
	if statusbar == nil {
		return nil, fmt.Errorf("%s/sbar is not a GuiStatusbar", windowID)
	}
	start := time.Now()
	deadline := start.Add(time.Duration(timeoutSec) * time.Second)
	for time.Now().Before(deadline) {
		currentType, _ := statusbar.MessageType()
		currentText, _ := statusbar.Text()
		if currentType != "" && (messageType == "" || strings.EqualFold(currentType, messageType)) {
			return map[string]interface{}{
				"found":        true,
				"message_type": currentType,
				"message_text": currentText,
				"wait_time_ms": time.Since(start).Milliseconds(),
			}, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return map[string]interface{}{
		"found":        false,
		"timeout":      true,
		"wait_time_ms": time.Since(start).Milliseconds(),
	}, nil
}

func (s *Server) inspectWindows(session *sapgui.GuiSession, windowCtx *windowContext, payload, options map[string]interface{}) map[string]interface{} {
	windows := s.listActiveWindows(session)
	return map[string]interface{}{
		"current_window":      cloneWindowContext(windowCtx),
		"window_count":        len(windows),
		"windows":             windows,
		"has_modal_window":    buildModalSummary(windows)["has_modal_window"],
		"modal_window_count":  buildModalSummary(windows)["modal_window_count"],
		"modal_window_titles": buildModalSummary(windows)["modal_window_titles"],
	}
}

func (s *Server) inspectElement(session *sapgui.GuiSession, payload, options map[string]interface{}) (map[string]interface{}, error) {
	elementID := inspectStringOption(payload, options, "element", "element_id", "")
	if elementID == "" {
		return nil, fmt.Errorf("element_id is required for view=element")
	}
	component, err := session.FindById(elementID)
	if err != nil {
		if !inspectBoolOption(payload, options, "element", "raise_error", true) {
			return map[string]interface{}{
				"found":      false,
				"element_id": responseElementID(elementID),
			}, nil
		}
		return nil, err
	}
	defer component.Release()
	return inspectComponentData(component, elementID), nil
}

func inspectComponentData(component *sapgui.GuiComponent, requestedID string) map[string]interface{} {
	id := responseElementID(requestedID)
	if documentedType, ok := sapgui.ComponentTypeFromID(requestedID); ok {
		result := map[string]interface{}{
			"found":          true,
			"id":             id,
			"element_id":     id,
			"type":           documentedType,
			"element_type":   documentedType,
			"effective_type": documentedType,
		}
		addInspectElementHint(result, component, documentedType)
		return result
	}
	if id == "" {
		id = observableComponentID(component)
	}
	typeInfo := component.ResolveTypeInfo()
	containerType, containerErr := component.ContainerType()
	isContainer, containerStateErr := component.IsContainer()
	result := map[string]interface{}{
		"found":          true,
		"id":             id,
		"element_id":     id,
		"name":           observableComponentName(component),
		"type":           typeInfo.RawType,
		"element_type":   typeInfo.RawType,
		"effective_type": typeInfo.EffectiveType,
		"shell_sub_type": typeInfo.SubType,
	}
	if containerErr == nil {
		result["container_type"] = containerType
	}
	if containerStateErr == nil {
		result["is_container"] = isContainer
	}
	if typeInfo.RawType == "GuiCustomControl" {
		result["wrapper_hint"] = "GuiCustomControl is only a wrapper. Inspect inner_shell_id/effective_type when present."
	}
	addInspectElementHint(result, component, typeInfo.EffectiveType)
	return result
}

func addInspectElementHint(result map[string]interface{}, component *sapgui.GuiComponent, resolvedType string) {
	compType := resolvedType
	if compType == "" {
		compType, _ = result["element_type"].(string)
	}
	switch {
	case compType == "GuiTextField" || compType == "GuiCTextField" || compType == "GuiPasswordField":
		result["hint"] = "use text action=get/set for this field"
	case compType == "GuiButton":
		result["hint"] = "use press_button to click this button"
	case compType == "GuiCheckBox":
		result["hint"] = "use checkbox action=get/set for this control"
	case compType == "GuiComboBox":
		result["hint"] = "use combo_box action=get/set for this control"
	case compType == "GuiRadioButton":
		result["hint"] = "use radio_button action=get/select for this control"
	case compType == "GuiGridView":
		result["hint"] = "use table_read/table_select/table_write or grid_view for this grid"
	case compType == "GuiTree":
		result["hint"] = "use tree operation=read/node/item/context_menu for this tree"
	case compType == "GuiTab" || compType == "GuiTabStrip":
		result["hint"] = "use tab action=select/get_info for this tab control"
	case compType == "GuiStatusbar":
		result["hint"] = "use inspect_sap_gui views=[statusbar] for status bar details"
	case func() bool { value, _ := component.IsContainer(); return value }() || strings.Contains(compType, "Shell"):
		result["hint"] = "use inspect_sap_gui views=[tree] with root set to this element when children are needed"
	}
}

func (s *Server) inspectSession(session *sapgui.GuiSession, resolvedRef string) map[string]interface{} {
	result := inspectSessionSummary(session, resolvedRef)
	result["busy_known"] = false
	if busy, err := session.Busy(); err == nil {
		result["busy"] = busy
		result["busy_known"] = true
	}
	if testToolMode, err := session.TestToolMode(); err == nil {
		result["test_tool_mode"] = testToolMode
	}
	return result
}
