//go:build windows

package handle

import (
	"strings"
)

func debuggerContextData(snapshot debuggerContext, includeVariables bool) map[string]interface{} {
	data := map[string]interface{}{
		"location":         debuggerLocationMap(snapshot),
		"system":           debuggerSystemMap(snapshot.System),
		"stack":            snapshot.Stack,
		"context_complete": snapshot.ContextComplete,
	}
	if includeVariables {
		data["variables"] = snapshot.Variables
	}
	if reasons := uniqueDebuggerReasons(snapshot.IncompleteReasons); len(reasons) > 0 {
		data["context_incomplete_reason"] = strings.Join(reasons, "; ")
	}
	return data
}

func mergeDebuggerContextData(data map[string]interface{}, snapshot debuggerContext, includeVariables bool) {
	for key, value := range debuggerContextData(snapshot, includeVariables) {
		data[key] = value
	}
}

func debuggerLocationMap(snapshot debuggerContext) map[string]interface{} {
	location := map[string]interface{}{}
	if snapshot.Location.Program != "" {
		location["program"] = snapshot.Location.Program
	}
	if snapshot.Location.Include != "" {
		location["include"] = snapshot.Location.Include
	}
	if snapshot.Location.Event != "" {
		location["event"] = snapshot.Location.Event
	}
	if snapshot.Location.Line > 0 {
		location["line"] = snapshot.Location.Line
	}
	if snapshot.Location.Code != "" {
		location["code"] = snapshot.Location.Code
	}
	if len(snapshot.CodeBefore) > 0 {
		location["before"] = debuggerCodeLineMaps(snapshot.CodeBefore)
	}
	if len(snapshot.CodeAfter) > 0 {
		location["after"] = debuggerCodeLineMaps(snapshot.CodeAfter)
	}
	return location
}

func debuggerCodeLineMaps(lines []debuggerCodeLine) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(lines))
	for _, line := range lines {
		result = append(result, map[string]interface{}{"line": line.Line, "code": line.Code})
	}
	return result
}

func debuggerSystemMap(system debuggerSystemValues) map[string]interface{} {
	result := map[string]interface{}{}
	if system.SubrcObserved {
		result["sy_subrc"] = system.SYSubrc
	} else {
		result["sy_subrc"] = debuggerUnobservedValue(system.SubrcReason)
	}
	if system.TabixObserved {
		result["sy_tabix"] = system.SYTabix
	} else {
		result["sy_tabix"] = debuggerUnobservedValue(system.TabixReason)
	}
	return result
}

func debuggerUnobservedValue(reason string) map[string]interface{} {
	value := map[string]interface{}{"observed": false}
	if reason = strings.TrimSpace(reason); reason != "" {
		value["reason"] = reason
	}
	return value
}
