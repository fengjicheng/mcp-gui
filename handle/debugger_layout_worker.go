//go:build windows

package handle

import (
	"fmt"
	"strings"
)

const (
	debuggerRoleSourceEditor = "source_editor"
	debuggerRoleVariables    = "variables"
	debuggerRoleCallStack    = "call_stack"
	debuggerRoleBreakpoints  = "breakpoints"

	debuggerCallStackTableName = "SAPLSTPDA_TOOL_STACKTC_STACK"
)

type debuggerComponentCandidate struct {
	ID         string
	Type       string
	RawType    string
	Name       string
	Text       string
	Tooltip    string
	Columns    []string
	Confidence float64
	Evidence   []string
}

type debuggerLayoutLocator struct {
	request *debuggerRequestContext
}

func newDebuggerLayoutLocator(request *debuggerRequestContext) debuggerLayoutLocator {
	return debuggerLayoutLocator{request: request}
}

func (l debuggerLayoutLocator) locate(req pipeWorkerRequest, role string) (debuggerComponentCandidate, error) {
	role = strings.ToLower(strings.TrimSpace(role))
	if elementID := stringPayload(req.Payload, "element_id"); elementID != "" {
		return l.locateExplicit(elementID, role)
	}

	switch role {
	case debuggerRoleVariables:
		return l.locateQuickVariables()
	case debuggerRoleCallStack:
		return l.locateNamedTable(debuggerCallStackTableName, role)
	case debuggerRoleBreakpoints:
		return debuggerComponentCandidate{}, debuggerMissingRoleError(debuggerWorkerContext{SessionID: l.request.SessionID}, role, "")
	default:
		return debuggerComponentCandidate{}, fmt.Errorf("unsupported debugger layout role %q", role)
	}
}

func (l debuggerLayoutLocator) locateSourceEditor(req pipeWorkerRequest) (debuggerComponentCandidate, error) {
	if elementID := stringPayload(req.Payload, "element_id"); elementID != "" {
		return l.locateExplicit(elementID, debuggerRoleSourceEditor)
	}
	component, err := l.request.Window.FindByName("shell", "GuiAbapEditor")
	if err == nil && component != nil {
		component.Release()
		return debuggerComponentCandidate{
			Name:       "shell",
			Type:       "GuiAbapEditor",
			RawType:    "GuiAbapEditor",
			Confidence: 1,
			Evidence:   []string{"Standard debugger source editor"},
		}, nil
	}
	return debuggerComponentCandidate{}, debuggerMissingRoleError(debuggerWorkerContext{SessionID: l.request.SessionID}, debuggerRoleSourceEditor, "")
}

func (l debuggerLayoutLocator) locateExplicit(elementID, role string) (debuggerComponentCandidate, error) {
	if l.request == nil || l.request.Session == nil {
		return debuggerComponentCandidate{}, fmt.Errorf("debugger request context is closed")
	}
	candidate, err := resolveExplicitDebuggerCandidate(l.request.Session, elementID, role)
	if err != nil {
		return debuggerComponentCandidate{}, debuggerExplicitLayoutError(debuggerWorkerContext{SessionID: l.request.SessionID}, role, elementID, "not_found", err.Error())
	}
	if role == debuggerRoleSourceEditor {
		if !strings.EqualFold(candidate.Type, "GuiAbapEditor") {
			return debuggerComponentCandidate{}, debuggerExplicitLayoutError(debuggerWorkerContext{SessionID: l.request.SessionID}, role, elementID, candidate.Type, "explicit element is not a GuiAbapEditor")
		}
		return candidate, nil
	}
	if !isDebuggerRowType(candidate.Type) {
		return debuggerComponentCandidate{}, debuggerExplicitLayoutError(debuggerWorkerContext{SessionID: l.request.SessionID}, role, elementID, candidate.Type, "explicit element is not a supported debugger row control")
	}
	score, evidence := scoreDebuggerRole(role, candidate)
	if score < debuggerRoleScoreThreshold {
		return debuggerComponentCandidate{}, debuggerExplicitLayoutError(debuggerWorkerContext{SessionID: l.request.SessionID}, role, elementID, candidate.Type, "explicit element metadata does not match the requested debugger role")
	}
	candidate.Confidence = score
	candidate.Evidence = evidence
	return candidate, nil
}

func (l debuggerLayoutLocator) locateQuickVariables() (debuggerComponentCandidate, error) {
	for index := 1; index <= 4; index++ {
		name := fmt.Sprintf("SAPLSTPDA_TOOL_QUICK_VARSTC_QUICK_VARS_%d", index)
		component, err := l.request.Window.FindByName(name, "GuiTableControl")
		if err != nil || component == nil {
			continue
		}
		component.Release()
		candidate := debuggerComponentCandidate{Name: name, Type: "GuiTableControl", RawType: "GuiTableControl"}
		candidate.Confidence = 1
		candidate.Evidence = []string{"Standard Quick Variables table name"}
		return candidate, nil
	}
	return debuggerComponentCandidate{}, debuggerMissingRoleError(debuggerWorkerContext{SessionID: l.request.SessionID}, debuggerRoleVariables, "")
}

func (l debuggerLayoutLocator) locateNamedTable(name, role string) (debuggerComponentCandidate, error) {
	component, err := l.request.Window.FindByName(name, "GuiTableControl")
	if err != nil {
		return debuggerComponentCandidate{}, debuggerMissingRoleError(debuggerWorkerContext{SessionID: l.request.SessionID}, role, "")
	}
	if component == nil {
		return debuggerComponentCandidate{}, debuggerMissingRoleError(debuggerWorkerContext{SessionID: l.request.SessionID}, role, "")
	}
	component.Release()
	candidate := debuggerComponentCandidate{Name: name, Type: "GuiTableControl", RawType: "GuiTableControl"}
	candidate.Confidence = 1
	candidate.Evidence = []string{"Standard debugger table name=" + name}
	return candidate, nil
}
