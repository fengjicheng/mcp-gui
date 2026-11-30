package handle

import (
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// pipeErrorOpts carries the shared inputs for building a pipe-worker error
// response. Domain adapters (component/gridview/table/tree/abap_editor/export)
// construct this and delegate to buildPipeErrorResponse; domain-specific fields
// are passed via extra, and the worker key placement semantics via workerAlways.
type pipeErrorOpts struct {
	action, sessionID, elementID  string
	waitState, errorCode, message string
	recoveryHint                  string
	worker                        map[string]interface{}
	workerAlways                  bool                   // component/gridview: always emit worker key (even nil)
	extra                         map[string]interface{} // domain-specific fields
	workerResponses               []map[string]interface{}
}

// buildPipeErrorResponse assembles the common pipe-worker error response body,
// applies domain-specific extras, handles the worker key null-vs-absent
// semantics, and promotes stable worker result fields when a worker response
// is present. This preserves the exact field/JSON shape each domain function
// produced before consolidation.
func buildPipeErrorResponse(opts pipeErrorOpts) (*mcp.CallToolResult, error) {
	result := map[string]interface{}{
		"success":           false,
		"action":            opts.action,
		"element_id":        opts.elementID,
		"session_id":        opts.sessionID,
		"dispatch_method":   "pipe_worker",
		"dispatch_accepted": false,
		"wait_state":        opts.waitState,
		"error_code":        opts.errorCode,
		"message":           opts.message,
		"recovery_hint":     opts.recoveryHint,
	}
	// worker key: component/gridview emit it unconditionally (even "worker":null);
	// table/tree/abap_editor omit the key when worker is nil.
	if opts.workerAlways || opts.worker != nil {
		result["worker"] = opts.worker
	}
	for key, value := range opts.extra {
		result[key] = value
	}
	if len(opts.workerResponses) > 0 {
		promotePipeWorkerStableResultFields(result, opts.workerResponses[0])
	}
	return JSONResponse(result)
}

var pipeWorkerStableResultFields = []string{
	"timeout",
	"worker_timeout",
	"timeout_kind",
	"timeout_ms",
	"action_result_unknown",
	"verification_required",
	"unsafe_until_verified",
	"readiness_probe_required",
	"retry_safe",
	"dispatch_accepted",
	"operation_state",
	"source_session_id",
	"debug_session_id",
	"debugger_verification_state",
}

func promotePipeWorkerStableResultFields(dst map[string]interface{}, src interface{}) {
	if dst == nil || src == nil {
		return
	}
	data := mapFromAny(src)
	if data == nil {
		return
	}
	for _, key := range pipeWorkerStableResultFields {
		if value, ok := data[key]; ok {
			dst[key] = value
		}
	}
	applyPipeWorkerStableResultSemantics(dst)
}

func applyPipeWorkerStableResultSemantics(dst map[string]interface{}) {
	if pipeWorkerBoolField(dst, "action_result_unknown") {
		dst["retry_safe"] = false
	}
}

func pipeWorkerBoolField(data map[string]interface{}, key string) bool {
	if data == nil {
		return false
	}
	switch value := data[key].(type) {
	case bool:
		return value
	case string:
		return strings.EqualFold(strings.TrimSpace(value), "true")
	default:
		return false
	}
}
