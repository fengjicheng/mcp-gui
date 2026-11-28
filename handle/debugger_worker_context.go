//go:build windows

package handle

import (
	"fmt"
	"log/slog"
	"strings"

	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

const (
	debuggerRoleScoreThreshold = 0.30
)

// debuggerWorkerContext is the debugger metadata observed from the worker-owned
// SAP GUI session. It contains values and component identifiers only; no COM
// object may escape the resolver.
type debuggerWorkerContext struct {
	SessionID        string
	DebuggerVerified bool
	WindowID         string
	WindowTitle      string
	Identity         debuggerIdentityEvidence
	SourceEditor     *debuggerComponentCandidate
	RoleCandidates   map[string][]debuggerComponentCandidate
	ScannedNodes     int
	ScanTruncated    bool
}

type debuggerIdentityEvidence struct {
	Program   string
	Include   string
	Line      string
	EventType string
	EventName string
}

const (
	debuggerStepIntoButtonID = "wnd[0]/tbar[1]/btn[5]"
	debuggerStepOverButtonID = "wnd[0]/tbar[1]/btn[6]"
	debuggerStepOutButtonID  = "wnd[0]/tbar[1]/btn[7]"
	debuggerContinueButtonID = "wnd[0]/tbar[1]/btn[8]"
	debuggerStopButtonID     = "wnd[0]/tbar[0]/btn[15]"
)

type debuggerContextError struct {
	Code      string
	WaitState string
	Message   string
	Data      map[string]interface{}
}

func (e *debuggerContextError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func observeDebuggerComponent(component *sapgui.GuiComponent) debuggerComponentCandidate {
	typeInfo := component.ResolveTypeInfo()
	if typeInfo.Err != nil {
		return debuggerComponentCandidate{}
	}
	effectiveType := strings.TrimSpace(firstNonEmpty(typeInfo.EffectiveType, typeInfo.RawType))
	candidate := debuggerComponentCandidate{
		ID:      debuggerObservableValue(observableComponentID(component)),
		Type:    debuggerObservableValue(effectiveType),
		RawType: debuggerObservableValue(typeInfo.RawType),
		Name:    debuggerObservableValue(observableComponentName(component)),
	}

	if debuggerShouldReadText(effectiveType, typeInfo.RawType) {
		candidate.Text = strings.TrimSpace(componentTextBestEffort(component))
	}
	if debuggerShouldReadTooltip(effectiveType, typeInfo.RawType) {
		candidate.Tooltip = strings.TrimSpace(componentTooltipBestEffort(component))
	}
	if isDebuggerRowType(effectiveType) {
		candidate.Columns = debuggerComponentColumns(component, effectiveType)
	}
	return candidate
}

func resolveExplicitDebuggerCandidate(session *sapgui.GuiSession, elementID, role string) (debuggerComponentCandidate, error) {
	component, err := session.FindById(elementID)
	if err != nil {
		return debuggerComponentCandidate{}, fmt.Errorf("find explicit debugger element %s: %w", elementID, err)
	}
	if component == nil {
		return debuggerComponentCandidate{}, fmt.Errorf("find explicit debugger element %s: component not found", elementID)
	}
	defer component.Release()
	documentedType, ok := sapgui.ComponentTypeFromID(elementID)
	if !ok {
		return debuggerComponentCandidate{}, fmt.Errorf("component type cannot be determined from documented SAP GUI ID prefix")
	}
	if documentedType == "GuiShell" {
		typeInfo := component.ResolveTypeInfo()
		if typeInfo.Err != nil {
			return debuggerComponentCandidate{}, fmt.Errorf("resolve explicit debugger shell type: %w", typeInfo.Err)
		}
		documentedType = firstNonEmpty(typeInfo.EffectiveType, typeInfo.RawType)
	}
	return debuggerComponentCandidate{
		ID:      elementID,
		Type:    documentedType,
		RawType: documentedType,
	}, nil
}

func debuggerComponentColumns(component *sapgui.GuiComponent, effectiveType string) []string {
	columns := make([]string, 0, 8)
	switch {
	case strings.EqualFold(effectiveType, "GuiGridView"):
		grid, _ := sapgui.CreateComponent(component, "GuiGridView").(*sapgui.GuiGridView)
		if grid == nil {
			return columns
		}
		order, err := grid.ColumnOrder()
		if err != nil || order == nil {
			return columns
		}
		defer order.Release()
		count, err := order.Count()
		if err != nil {
			return columns
		}
		for index := 0; index < count && index < 32; index++ {
			value, itemErr := order.ElementAt(index)
			if itemErr != nil {
				continue
			}
			name := strings.TrimSpace(utils.VariantValueToString(value))
			if name == "" {
				continue
			}
			title, _ := grid.DisplayedColumnTitle(name)
			columns = appendUniqueDebuggerColumn(columns, name, title)
		}
	case strings.EqualFold(effectiveType, "GuiTableControl"):
		table, _ := sapgui.CreateComponent(component, "GuiTableControl").(*sapgui.GuiTableControl)
		if table == nil {
			return columns
		}
		collection, err := table.Columns()
		if err != nil || collection == nil {
			return columns
		}
		defer collection.Release()
		count, err := collection.Count()
		if err != nil {
			return columns
		}
		for index := 0; index < count && index < 32; index++ {
			column, columnErr := table.ColumnAt(index)
			if columnErr != nil || column == nil {
				continue
			}
			title := strings.TrimSpace(column.Title())
			columns = appendUniqueDebuggerColumn(columns, fmt.Sprintf("col_%d", index), title)
			column.Release()
		}
	case strings.EqualFold(effectiveType, "GuiTree"):
		tree, _ := sapgui.CreateComponent(component, "GuiTree").(*sapgui.GuiTree)
		if tree == nil {
			return columns
		}
		names, _ := tree.GetColumnNames()
		titles, _ := tree.GetColumnTitles()
		headers, _ := tree.GetColumnHeaders()
		for _, value := range append(append(names, titles...), headers...) {
			columns = appendUniqueDebuggerColumn(columns, value, "")
		}
	}
	return columns
}

func appendUniqueDebuggerColumn(columns []string, name, title string) []string {
	name = strings.TrimSpace(name)
	title = strings.TrimSpace(title)
	value := title
	if value == "" {
		value = name
	} else if name != "" && !strings.EqualFold(name, title) {
		value = name + " (" + title + ")"
	}
	if value == "" {
		return columns
	}
	for _, existing := range columns {
		if strings.EqualFold(existing, value) {
			return columns
		}
	}
	return append(columns, value)
}

func scoreDebuggerRole(role string, candidate debuggerComponentCandidate) (float64, []string) {
	idMetadata := strings.ToLower(strings.Join([]string{candidate.ID, candidate.Name, candidate.Text, candidate.Tooltip}, " "))
	// MAIN_TAB_STACK is the name of the Standard layout tab, not call-stack
	// evidence. Removing it prevents every descendant control from being scored
	// as a stack control.
	idMetadata = strings.ReplaceAll(idMetadata, "main_tab_stack", "standard_layout")
	columnMetadata := strings.ToLower(strings.Join(candidate.Columns, " "))
	score := 0.0
	evidence := []string{}
	add := func(weight float64, label string) {
		score += weight
		evidence = append(evidence, label)
	}

	switch role {
	case debuggerRoleVariables:
		if containsAnyDebuggerToken(idMetadata, "variable", "variables", "quick_vars", "quick vars", "quickvars", "field list", "felder") {
			add(0.40, "variable identifier")
		}
		if containsAnyDebuggerToken(columnMetadata, "variable", "field", "name", "symbol") {
			add(0.30, "variable/name column")
		}
		if containsAnyDebuggerToken(columnMetadata, "value", "contents", "content", "wert") {
			add(0.30, "value column")
		}
		if containsAnyDebuggerToken(columnMetadata, "type", "typ") {
			add(0.10, "type column")
		}
	case debuggerRoleCallStack:
		if containsAnyDebuggerToken(idMetadata, "call_stack", "callstack", "call stack", "stack_grid", "stack_control") {
			add(0.55, "call-stack identifier")
		}
		columnSignals := 0
		for _, signal := range []string{"program", "include", "event", "line"} {
			if strings.Contains(columnMetadata, signal) {
				columnSignals++
				add(0.14, signal+" column")
			}
		}
		if columnSignals >= 3 {
			add(0.25, "call-stack column set")
		}
	case debuggerRoleBreakpoints:
		if containsAnyDebuggerToken(idMetadata, "main_tab_bp", "breakpoint", "watchpoint", "break./watch") {
			add(0.60, "breakpoint identifier")
		}
		if containsAnyDebuggerToken(columnMetadata, "breakpoint", "watchpoint", "break", "watch") {
			add(0.35, "breakpoint column")
		}
		if containsAnyDebuggerToken(columnMetadata, "location", "line", "program", "include") {
			add(0.20, "location column")
		}
	}
	if score > 1 {
		score = 1
	}
	return score, evidence
}

func requestedDebuggerRole(req pipeWorkerRequest) string {
	if role := strings.ToLower(stringPayload(req.Payload, "read_role")); role != "" {
		return role
	}
	switch req.Action {
	case "info", "set_breakpoint", "delete_breakpoint":
		return debuggerRoleSourceEditor
	case "read_variable", "write_variable", "add_variable_watch":
		return debuggerRoleVariables
	case "select_stack_frame":
		return debuggerRoleCallStack
	}
	return ""
}

func debuggerExplicitLayoutError(ctx debuggerWorkerContext, role, elementID, actualType, reason string) error {
	candidateIDs := debuggerCandidateIDs(ctx.RoleCandidates[role], 5)
	slog.Warn("explicit debugger element does not match requested role",
		"session_id", ctx.SessionID,
		"requested_role", role,
		"requested_element_id", elementID,
		"actual_type", actualType,
		"candidate_ids", candidateIDs,
		"reason", reason,
	)
	return &debuggerContextError{
		Code:      "unsupported_layout",
		WaitState: "unsupported_layout",
		Message:   reason,
		Data: map[string]interface{}{
			"requested_role":       role,
			"requested_element_id": elementID,
			"actual_type":          actualType,
			"candidate_ids":        candidateIDs,
		},
	}
}

func debuggerMissingRoleError(ctx debuggerWorkerContext, role, elementID string) error {
	data := map[string]interface{}{
		"requested_role": role,
		"candidate_ids":  debuggerCandidateIDs(ctx.RoleCandidates[role], 5),
	}
	if elementID != "" {
		data["requested_element_id"] = elementID
	}
	return &debuggerContextError{
		Code:      "unsupported_layout",
		WaitState: "unsupported_layout",
		Message:   fmt.Sprintf("no supported Standard debugger control was found for role %s", role),
		Data:      data,
	}
}

func debuggerCandidateIDs(candidates []debuggerComponentCandidate, limit int) []string {
	if limit <= 0 || limit > len(candidates) {
		limit = len(candidates)
	}
	ids := make([]string, 0, limit)
	for _, candidate := range candidates[:limit] {
		if candidate.ID != "" {
			ids = append(ids, candidate.ID)
		}
	}
	return ids
}

func isDebuggerRowType(effectiveType string) bool {
	switch strings.ToLower(strings.TrimSpace(effectiveType)) {
	case "guigridview", "guitablecontrol", "guitree":
		return true
	default:
		return false
	}
}

func debuggerShouldReadText(effectiveType, rawType string) bool {
	metadata := strings.ToLower(effectiveType + " " + rawType)
	return isDebuggerRowType(effectiveType) || strings.Contains(metadata, "abapeditor") ||
		strings.Contains(metadata, "textfield") || strings.Contains(metadata, "label") ||
		strings.Contains(metadata, "tab") || strings.Contains(metadata, "button") ||
		strings.Contains(metadata, "titlebar")
}

func debuggerShouldReadTooltip(effectiveType, rawType string) bool {
	metadata := strings.ToLower(effectiveType + " " + rawType)
	return isDebuggerRowType(effectiveType) || strings.Contains(metadata, "abapeditor") ||
		strings.Contains(metadata, "tab") || strings.Contains(metadata, "button")
}

func debuggerObservableValue(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "error getting ") {
		return ""
	}
	return value
}

func debuggerMapString(values map[string]interface{}, key string) string {
	if values == nil || values[key] == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(values[key]))
}

func containsAnyDebuggerToken(value string, tokens ...string) bool {
	for _, token := range tokens {
		if strings.Contains(value, token) {
			return true
		}
	}
	return false
}
