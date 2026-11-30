package handle

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

var hiddenClientResponseFields = map[string]bool{
	"worker":                     true,
	"worker_response":            true,
	"press_worker":               true,
	"vkey_worker":                true,
	"dispatch_method":            true,
	"dispatch_accepted":          true,
	"worker_isolation":           true,
	"worker_timeout":             true,
	"worker_pid":                 true,
	"pipe_worker":                true,
	"breakpoint_dispatch_method": true,
	"breakpoint_worker_response": true,
	"launch_dispatch_accepted":   true,
	"timings_ms":                 true,
	"elapsed_ms":                 true,
	"active_read_elapsed_ms":     true,
	"active_read_started_at":     true,
	"worker_running":             true,
	"reported_pid":               true,
	"pid":                        true,
	"transport":                  true,
	"started":                    true,
	"request_id":                 true,
	"trace_id":                   true,
	"internal_request_id":        true,
	"pipe_request_id":            true,
	"worker_request_id":          true,
	"correlation_id":             true,
	"com_thread_occupied":        true,
	"session_state":              true,
	"exclusive_detected":         true,
	"last_worker_role":           true,
	"last_worker_error":          true,
	"blocked_by_session_manager": true,
	"connStr":                    true,
	"conn_str":                   true,
	"connection_string":          true,
}

var hiddenClientSourceValues = map[string]bool{
	"isolated_session_scan": true,
	"pipe":                  true,
	"pipe_worker":           true,
	"session_scan_worker":   true,
	"worker":                true,
	"worker_dispatch":       true,
}

var hiddenClientRoleValues = map[string]bool{
	"abap-editor-activate":   true,
	"abap-editor-execute":    true,
	"component-click":        true,
	"component-context_menu": true,
	"component-double_click": true,
	"component-press":        true,
	"component-select":       true,
	"grid-view-export":       true,
	"session-busy":           true,
	"session-busy-all":       true,
	"session-button":         true,
}

func SanitizeToolResultForClient(result any) {
	toolResult, ok := result.(*mcp.CallToolResult)
	if !ok || toolResult == nil {
		return
	}
	changed := preserveClientSafetyEvidence(toolResult.StructuredContent)
	if sanitizeClientStructuredContent(toolResult.StructuredContent) {
		changed = true
	}
	if structured, ok := toolResult.StructuredContent.(map[string]interface{}); ok {
		toolResult.IsError = toolResult.IsError || responseBusinessFailure(structured)
	}
	if changed {
		refreshResultText(toolResult)
	}
}

// preserveClientSafetyEvidence promotes retry/session-safety verdicts before
// internal diagnostic containers are removed. False values are meaningful and
// must be preserved rather than treated as empty.
func preserveClientSafetyEvidence(value interface{}) bool {
	structured, ok := value.(map[string]interface{})
	if !ok || structured == nil {
		return false
	}
	changed := false
	for _, key := range []string{"unsafe_until_verified", "retry_safe", "action_result_unknown", "operation_state"} {
		if evidence, exists := structured[key]; exists && evidence != nil {
			continue
		}
		for _, containerKey := range []string{"session_state", "worker_response"} {
			container := mapFromAny(structured[containerKey])
			if evidence, exists := container[key]; exists {
				structured[key] = evidence
				changed = true
				break
			}
		}
	}
	return changed
}

// clientStringSanitizeKeys lists the response keys whose string values carry
// internal diagnostic text (worker/pipe/COM wording) that must be reworded for
// the client. String replacement is applied ONLY under these keys; SAP screen
// content (node text/value, cell, label, etc.) is never rewritten, so real SAP
// data such as "Pipe fitting" or a "Worker center" description is left intact.
var clientStringSanitizeKeys = map[string]bool{
	"message":       true,
	"error":         true,
	"errors":        true,
	"reason":        true,
	"detail":        true,
	"details":       true,
	"hint":          true,
	"hints":         true,
	"recovery_hint": true,
	"note":          true,
	"notes":         true,
	"wait_state":    true,
	"diagnostics":   true,
	"debug_context": true,
}

func sanitizeClientStructuredContent(value interface{}) bool {
	return sanitizeClientStructuredContentCtx(value, false)
}

// sanitizeClientStructuredContentCtx walks the structured content. allowString
// is true once we are inside a key from clientStringSanitizeKeys, and is
// inherited by nested values so that, e.g., a diagnostics sub-map is reworded
// while a sibling SAP field is not.
func sanitizeClientStructuredContentCtx(value interface{}, allowString bool) bool {
	switch v := value.(type) {
	case map[string]interface{}:
		changed := false
		for key, item := range v {
			if shouldHideClientResponseField(key, item) {
				delete(v, key)
				changed = true
				continue
			}
			childAllow := allowString || clientStringSanitizeKeys[strings.ToLower(strings.TrimSpace(key))]
			if sanitized, itemChanged := sanitizeClientStructuredValueCtx(item, childAllow); itemChanged {
				if key == "diagnostics" {
					if nested, ok := sanitized.(map[string]interface{}); ok && len(nested) == 0 {
						delete(v, key)
						changed = true
						continue
					}
				}
				v[key] = sanitized
				changed = true
			}
		}
		return changed
	case []interface{}:
		changed := false
		for i := range v {
			if sanitized, itemChanged := sanitizeClientStructuredValueCtx(v[i], allowString); itemChanged {
				v[i] = sanitized
				changed = true
			}
		}
		return changed
	case []map[string]interface{}:
		changed := false
		for i := range v {
			if sanitizeClientStructuredContentCtx(v[i], allowString) {
				changed = true
			}
		}
		return changed
	default:
		return false
	}
}

func sanitizeClientStructuredValueCtx(value interface{}, allowString bool) (interface{}, bool) {
	if text, ok := value.(string); ok {
		if !allowString {
			return value, false
		}
		sanitized := sanitizeClientString(text)
		return sanitized, sanitized != text
	}
	if sanitizeClientStructuredContentCtx(value, allowString) {
		return value, true
	}
	converted, ok := clientStructuredJSONValue(value)
	if !ok {
		return value, false
	}
	sanitizeClientStructuredContentCtx(converted, allowString)
	return converted, true
}

func shouldHideClientResponseField(key string, value interface{}) bool {
	normalizedKey := strings.ToLower(strings.TrimSpace(key))
	if hiddenClientResponseFields[key] || hiddenClientResponseFields[normalizedKey] {
		return true
	}
	// Token-aware match: only hide when "worker"/"pipe"/"pid" appears as a whole
	// underscore/word token, not as an arbitrary substring. This keeps legitimate
	// SAP keys such as "rapid", "pipeline_id", or a field id ending in "pid" from
	// being deleted as collateral.
	if normalizedKey == "transport" || keyHasInternalToken(normalizedKey) {
		return true
	}
	if key != "source" {
		if key != "role" {
			return false
		}
		role, ok := value.(string)
		if !ok {
			return false
		}
		return hiddenClientRoleValues[strings.ToLower(strings.TrimSpace(role))]
	}
	source, ok := value.(string)
	if !ok {
		return false
	}
	return hiddenClientSourceValues[strings.ToLower(strings.TrimSpace(source))]
}

// keyHasInternalToken reports whether the key contains "worker", "pipe", or
// "pid" as a discrete token, splitting on common identifier separators. It
// matches "worker_pid", "pipe-name", "vkey worker" but NOT "rapid",
// "pipeline_id", or a SAP field id that merely embeds the letters.
func keyHasInternalToken(normalizedKey string) bool {
	for _, token := range strings.FieldsFunc(normalizedKey, func(r rune) bool {
		return r == '_' || r == '-' || r == '.' || r == ' '
	}) {
		switch token {
		case "worker", "pipe", "pid":
			return true
		}
	}
	return false
}

// clientStringSanitizeRules rewrites internal diagnostic vocabulary using
// word-boundary regexes. Bare "worker"/"pipe" words are only rewritten when
// they appear in internal compounds (e.g. "pipe worker", "launch worker",
// "worker timeout"), so SAP screen text such as "Worker 00001234 does not
// exist" or "Pipe fitting" passes through untouched even when it lands in a
// sanitized key like "message".
var clientStringSanitizeRules = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`\bpipe_worker\b`), "background_sap_operation"},
	{regexp.MustCompile(`\bPipe worker\b`), "Background SAP operation"},
	{regexp.MustCompile(`(?i)\bpipe[ _-]worker\b`), "background SAP operation"},
	{regexp.MustCompile(`\bworker_dispatch_failed\b`), "background_operation_failed"},
	{regexp.MustCompile(`\bworker_timeout\b`), "background_operation_timeout"},
	{regexp.MustCompile(`\bpipe_connect\b`), "background_channel_connect"},
	{regexp.MustCompile(`\bpipe_([A-Za-z0-9])`), "background_channel_$1"},
	{regexp.MustCompile(`(?i)\bCOM manager STA worker\b`), "SAP automation channel"},
	{regexp.MustCompile(`(?i)\bSTA worker\b`), "SAP automation channel"},
	{regexp.MustCompile(`(?i)\bsession scan worker\b`), "session scan"},
	{regexp.MustCompile(`(?i)\b(launch|button|press|vkey|action|detect|scan|read|start-button|one-shot|oneshot|isolated|persistent) worker\b`), "$1 operation"},
	{regexp.MustCompile(`(?i)\bworker (process|request|response|dispatch|restart|exit|exited|timeout|role|panic|protocol|handshake)\b`), "operation $1"},
	{regexp.MustCompile(`(?i)\bpipe (closed|connection|name|request|response|transport)\b`), "background channel $1"},
}

func sanitizeClientString(value string) string {
	if value == "" {
		return value
	}
	for _, rule := range clientStringSanitizeRules {
		value = rule.re.ReplaceAllString(value, rule.repl)
	}
	return value
}

func clientStructuredJSONValue(value interface{}) (interface{}, bool) {
	if value == nil {
		return nil, false
	}
	switch value.(type) {
	case map[string]interface{}, []interface{}, []map[string]interface{}:
		return nil, false
	}
	data, err := json.Marshal(value)
	if err != nil || len(data) == 0 || string(data) == "null" {
		return nil, false
	}
	var converted interface{}
	if err := json.Unmarshal(data, &converted); err != nil {
		return nil, false
	}
	switch converted.(type) {
	case map[string]interface{}, []interface{}:
		return converted, true
	default:
		return nil, false
	}
}
