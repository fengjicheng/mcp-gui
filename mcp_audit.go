package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sap-gui-mcp/config"
	"sap-gui-mcp/handle"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"gopkg.in/natefinch/lumberjack.v2"
)

type auditSpan struct {
	TraceID   string
	RequestID string
	SessionID string
	Method    mcp.MCPMethod
	StartedAt time.Time
}

type auditLogger struct {
	enabled        bool
	includeContent bool
	maxResultFiles int
	maxResultAge   time.Duration
	logger         *slog.Logger
	resultDir      string
	spans          sync.Map
	seq            atomic.Uint64
}

func newAuditLogger(cfg *config.Config) (*auditLogger, error) {
	logger := &auditLogger{
		enabled:        cfg.AuditLogEnabled,
		includeContent: cfg.AuditContentEnabled,
		maxResultFiles: cfg.AuditResultMaxFiles,
		maxResultAge:   time.Duration(cfg.AuditResultMaxAgeDays) * 24 * time.Hour,
		resultDir:      cfg.AuditResultDir,
	}
	if !cfg.AuditLogEnabled {
		return logger, nil
	}
	if err := config.EnsureWritableFile(cfg.AuditLogFile); err != nil {
		return nil, err
	}
	if cfg.AuditContentEnabled && strings.TrimSpace(cfg.AuditResultDir) != "" {
		if err := os.MkdirAll(cfg.AuditResultDir, 0o700); err != nil {
			return nil, fmt.Errorf("create audit result dir: %w", err)
		}
		if err := config.SecurePath(cfg.AuditResultDir, true); err != nil {
			return nil, err
		}
	}

	writer := &lumberjack.Logger{
		Filename:   cfg.AuditLogFile,
		MaxSize:    cfg.LogMaxSize,
		MaxBackups: cfg.LogMaxBackups,
		MaxAge:     cfg.LogMaxAge,
		Compress:   true,
	}

	logger.logger = slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: config.ParseLogLevel(cfg.AuditLogLevel),
	}))

	logger.log("audit_logger_initialized", slog.LevelInfo,
		slog.String("phase", "lifecycle"),
		slog.String("audit_log_file", cfg.AuditLogFile),
	)

	return logger, nil
}

func newServerHooks(audit *auditLogger) *server.Hooks {
	hooks := &server.Hooks{}

	hooks.AddBeforeAny(func(ctx context.Context, id any, method mcp.MCPMethod, message any) {
		if audit == nil || !audit.enabled {
			return
		}
		span := audit.startSpan(ctx, id, method)
		identifier := extractIdentifier(message)
		audit.log("mcp_request", slog.LevelInfo,
			baseAuditAttrs(span, method, "request", identifier)...,
		)
		if message != nil {
			audit.log("mcp_request_payload", slog.LevelDebug,
				append(baseAuditAttrs(span, method, "request_payload", identifier), slog.Any("payload", redactPayloadForAudit(message)))...,
			)
		}
	})

	hooks.AddOnSuccess(func(ctx context.Context, id any, method mcp.MCPMethod, message any, result any) {
		if audit == nil || !audit.enabled {
			return
		}
		span := audit.finishSpan(ctx, id, method)
		identifier := extractIdentifier(message)
		attrs := append(
			baseAuditAttrs(span, method, "response", identifier),
			slog.Int64("duration_ms", time.Since(span.StartedAt).Milliseconds()),
		)
		attrs = append(attrs, audit.compactResultAttrs(span, identifier, result)...)
		if toolResult, ok := result.(*mcp.CallToolResult); ok && toolResult != nil && toolResult.IsError {
			attrs = append(attrs, slog.Bool("is_error", true))
		}
		audit.log("mcp_response", slog.LevelInfo, attrs...)
	})

	hooks.AddOnError(func(ctx context.Context, id any, method mcp.MCPMethod, message any, err error) {
		if audit == nil || !audit.enabled {
			return
		}
		span := audit.finishSpan(ctx, id, method)
		identifier := extractIdentifier(message)
		audit.log("mcp_error", slog.LevelError,
			append(
				baseAuditAttrs(span, method, "error", identifier),
				slog.Int64("duration_ms", time.Since(span.StartedAt).Milliseconds()),
				slog.String("error", err.Error()),
			)...,
		)
	})

	hooks.AddOnRegisterSession(func(ctx context.Context, session server.ClientSession) {
		if audit == nil || !audit.enabled {
			return
		}
		audit.log("mcp_session_registered", slog.LevelInfo,
			slog.String("phase", "session"),
			slog.String("session_id", session.SessionID()),
		)
	})

	hooks.AddOnUnregisterSession(func(ctx context.Context, session server.ClientSession) {
		if audit == nil || !audit.enabled {
			return
		}
		audit.log("mcp_session_unregistered", slog.LevelInfo,
			slog.String("phase", "session"),
			slog.String("session_id", session.SessionID()),
		)
	})

	return hooks
}

func registerAuditNotifications(s *server.MCPServer, audit *auditLogger) {
	if audit == nil || !audit.enabled {
		return
	}

	for _, method := range []string{
		"notifications/initialized",
		"notifications/cancelled",
	} {
		currentMethod := method
		s.AddNotificationHandler(currentMethod, func(ctx context.Context, notification mcp.JSONRPCNotification) {
			audit.log("mcp_notification", slog.LevelDebug,
				slog.String("phase", "notification"),
				slog.String("session_id", sessionIDFromContext(ctx)),
				slog.String("method", currentMethod),
				slog.Any("payload", notification),
			)
		})
	}
}

func (a *auditLogger) startSpan(ctx context.Context, id any, method mcp.MCPMethod) auditSpan {
	span := auditSpan{
		TraceID:   a.nextTraceID(),
		RequestID: requestIDString(id),
		SessionID: sessionIDFromContext(ctx),
		Method:    method,
		StartedAt: time.Now(),
	}
	a.spans.Store(a.spanKey(span.SessionID, span.RequestID, method), span)
	return span
}

func (a *auditLogger) finishSpan(ctx context.Context, id any, method mcp.MCPMethod) auditSpan {
	key := a.spanKey(sessionIDFromContext(ctx), requestIDString(id), method)
	if value, ok := a.spans.LoadAndDelete(key); ok {
		if span, ok := value.(auditSpan); ok {
			return span
		}
	}

	return auditSpan{
		TraceID:   a.nextTraceID(),
		RequestID: requestIDString(id),
		SessionID: sessionIDFromContext(ctx),
		Method:    method,
		StartedAt: time.Now(),
	}
}

func (a *auditLogger) spanKey(sessionID, requestID string, method mcp.MCPMethod) string {
	return sessionID + "|" + requestID + "|" + string(method)
}

func (a *auditLogger) nextTraceID() string {
	seq := a.seq.Add(1)
	return fmt.Sprintf("trace-%d-%d", time.Now().UnixNano(), seq)
}

func (a *auditLogger) log(msg string, level slog.Level, attrs ...slog.Attr) {
	if !a.enabled || a.logger == nil {
		return
	}
	a.logger.LogAttrs(context.Background(), level, msg, attrs...)
}

func baseAuditAttrs(span auditSpan, method mcp.MCPMethod, phase, identifier string) []slog.Attr {
	attrs := []slog.Attr{
		slog.String("phase", phase),
		slog.String("trace_id", span.TraceID),
		slog.String("request_id", span.RequestID),
		slog.String("session_id", span.SessionID),
		slog.String("method", string(method)),
	}
	if identifier != "" {
		attrs = append(attrs, slog.String("identifier", identifier))
	}
	return attrs
}

func extractIdentifier(message any) string {
	switch request := message.(type) {
	case *mcp.CallToolRequest:
		return request.Params.Name
	case *mcp.GetPromptRequest:
		return request.Params.Name
	case *mcp.ReadResourceRequest:
		return request.Params.URI
	case *mcp.ListToolsRequest:
		return "tools/list"
	case *mcp.ListPromptsRequest:
		return "prompts/list"
	case *mcp.ListResourcesRequest:
		return "resources/list"
	default:
		return ""
	}
}

func requestIDString(id any) string {
	switch value := id.(type) {
	case nil:
		return ""
	case string:
		return value
	case int:
		return strconv.Itoa(value)
	case int32:
		return strconv.FormatInt(int64(value), 10)
	case int64:
		return strconv.FormatInt(value, 10)
	case float64:
		return strconv.FormatInt(int64(value), 10)
	default:
		return fmt.Sprintf("%v", value)
	}
}

func sessionIDFromContext(ctx context.Context) string {
	session := server.ClientSessionFromContext(ctx)
	if session == nil {
		return ""
	}
	return session.SessionID()
}

const auditRedactedValue = "***REDACTED***"

var sensitiveAuditKeys = map[string]bool{
	"password":          true,
	"passwd":            true,
	"pwd":               true,
	"token":             true,
	"authtoken":         true,
	"authorization":     true,
	"secret":            true,
	"apikey":            true,
	"cookie":            true,
	"confirmationtoken": true,
}

var auditTokenPattern = regexp.MustCompile(`(?i)\b[0-9a-f]{64}\b`)

// redactPayloadForAudit sanitizes every supported MCP request shape before it
// reaches a log sink. Redaction is recursive so nested metadata cannot bypass
// the field-name policy.
func redactPayloadForAudit(message any) any {
	switch request := message.(type) {
	case *mcp.CallToolRequest:
		if request == nil {
			return nil
		}
		args := redactAuditArguments(request.Params.Arguments)
		if request.Params.Name == "text" && strings.EqualFold(fmt.Sprint(args["action"]), "set") && handle.IsPasswordElementID(fmt.Sprint(args["element_id"])) {
			args["value"] = auditRedactedValue
		}
		return map[string]any{
			"method": "tools/call",
			"params": map[string]any{
				"name":      request.Params.Name,
				"arguments": args,
			},
		}
	case *mcp.GetPromptRequest:
		if request == nil {
			return nil
		}
		return map[string]any{
			"method": "prompts/get",
			"params": map[string]any{
				"name":      request.Params.Name,
				"arguments": redactAuditArguments(request.Params.Arguments),
			},
		}
	default:
		return redactAuditValue(message)
	}
}

func redactAuditArguments(arguments any) map[string]any {
	switch values := arguments.(type) {
	case map[string]any:
		return redactAuditMap(values)
	case map[string]string:
		converted := make(map[string]any, len(values))
		for key, value := range values {
			converted[key] = value
		}
		return redactAuditMap(converted)
	case nil:
		return map[string]any{}
	default:
		return map[string]any{"value": redactAuditValue(values)}
	}
}

func redactAuditMap(values map[string]any) map[string]any {
	if values == nil {
		return map[string]any{}
	}
	redacted := make(map[string]any, len(values))
	for key, value := range values {
		if isSensitiveAuditKey(key) {
			redacted[key] = auditRedactedValue
			continue
		}
		redacted[key] = redactAuditValue(value)
	}
	return redacted
}

func redactAuditValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return redactAuditMap(typed)
	case map[string]string:
		redacted := make(map[string]any, len(typed))
		for key, item := range typed {
			if isSensitiveAuditKey(key) {
				redacted[key] = auditRedactedValue
			} else {
				redacted[key] = item
			}
		}
		return redacted
	case []any:
		redacted := make([]any, len(typed))
		for i, item := range typed {
			redacted[i] = redactAuditValue(item)
		}
		return redacted
	case []string:
		redacted := make([]string, len(typed))
		copy(redacted, typed)
		return redacted
	case string:
		return auditTokenPattern.ReplaceAllString(typed, auditRedactedValue)
	default:
		return value
	}
}

func isSensitiveAuditKey(key string) bool {
	normalized := strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(strings.TrimSpace(key)))
	return sensitiveAuditKeys[normalized]
}

const auditMaxResultBytes = 4096

func (a *auditLogger) compactResultAttrs(span auditSpan, identifier string, result any) []slog.Attr {
	toolResult, ok := result.(*mcp.CallToolResult)
	if !ok || toolResult == nil {
		data, err := json.Marshal(result)
		if err != nil || a == nil || !a.includeContent {
			return []slog.Attr{slog.Bool("result_content_omitted", true)}
		}
		return []slog.Attr{slog.Int("result_bytes", len(data)), slog.Any("result", redactAuditValue(result))}
	}

	data, err := json.Marshal(toolResult)
	if err != nil {
		return []slog.Attr{slog.Bool("result_content_omitted", true)}
	}

	size := len(data)
	if a == nil || !a.includeContent {
		return []slog.Attr{
			slog.Int("result_bytes", size),
			slog.Bool("result_content_omitted", true),
		}
	}
	if size <= auditMaxResultBytes {
		return []slog.Attr{slog.Int("result_bytes", size), slog.Any("result", compactToolResultForAudit(toolResult))}
	}

	attrs := []slog.Attr{
		slog.Int("result_bytes", size),
		slog.Bool("result_truncated", false),
		slog.Bool("result_externalized", true),
	}
	if a != nil {
		if file, err := a.writeFullResult(span, identifier, toolResult); err == nil {
			attrs = append(attrs, slog.String("result_file", file))
		} else {
			attrs = append(attrs, slog.String("result_file_error", err.Error()))
			attrs = append(attrs, slog.Bool("result_truncated", true))
		}
	}
	if toolResult.StructuredContent != nil {
		if m, ok := toolResult.StructuredContent.(map[string]interface{}); ok {
			if action, ok := m["action"].(string); ok {
				attrs = append(attrs, slog.String("action", action))
			}
			if changed, ok := m["window_changed"].(bool); ok {
				attrs = append(attrs, slog.Bool("window_changed", changed))
			}
			if text, ok := m["text"].(string); ok {
				attrs = append(attrs, slog.String("result_text", text))
			}
			if nestedResult, ok := m["result"].(map[string]interface{}); ok {
				if changed, ok := nestedResult["window_changed"].(bool); ok {
					attrs = append(attrs, slog.Bool("window_changed", changed))
				}
				if text, ok := nestedResult["message"].(string); ok {
					attrs = append(attrs, slog.String("result_text", text))
				}
			}
			if dom, ok := m["gui_dom_tree"].(map[string]interface{}); ok {
				if fields, ok := dom["important_fields"].([]map[string]interface{}); ok {
					attrs = append(attrs, slog.Int("important_field_count", len(fields)))
				} else if fieldsAny, ok := dom["important_fields"].([]interface{}); ok {
					attrs = append(attrs, slog.Int("important_field_count", len(fieldsAny)))
				}
				if rawNodes, ok := dom["raw_nodes"].([]map[string]interface{}); ok {
					attrs = append(attrs, slog.Int("dom_raw_node_count", len(rawNodes)))
				} else if rawNodesAny, ok := dom["raw_nodes"].([]interface{}); ok {
					attrs = append(attrs, slog.Int("dom_raw_node_count", len(rawNodesAny)))
				}
				if nodes, ok := dom["nodes"].(map[string]interface{}); ok {
					attrs = append(attrs, slog.Int("dom_node_count", len(nodes)))
				}
			}
		}
	}
	return attrs
}

func compactToolResultForAudit(result *mcp.CallToolResult) map[string]interface{} {
	if result == nil {
		return nil
	}
	out := map[string]interface{}{
		"structuredContent": result.StructuredContent,
		"isError":           result.IsError,
	}
	if len(result.Content) > 0 {
		out["content_count"] = len(result.Content)
		out["content_note"] = "content omitted from audit because structuredContent is authoritative"
	}
	return redactAuditMap(out)
}

var auditFileSafePattern = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func (a *auditLogger) writeFullResult(span auditSpan, identifier string, result *mcp.CallToolResult) (string, error) {
	if a == nil || a.resultDir == "" {
		return "", fmt.Errorf("audit result directory is not configured")
	}
	data, err := marshalAuditResultFile(result)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(a.resultDir, 0o700); err != nil {
		return "", err
	}
	fileName := auditResultFileName(span, identifier)
	path := filepath.Join(a.resultDir, fileName)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	if err := config.SecurePath(path, false); err != nil {
		return "", err
	}
	a.pruneAuditResults()
	return path, nil
}

func marshalAuditResultFile(result *mcp.CallToolResult) ([]byte, error) {
	if result == nil {
		return []byte("null\n"), nil
	}
	contentData, err := json.Marshal(result.Content)
	if err != nil {
		return nil, err
	}
	var content any
	if err := json.Unmarshal(contentData, &content); err != nil {
		return nil, err
	}
	payload := redactAuditMap(map[string]interface{}{
		"content":           content,
		"structuredContent": result.StructuredContent,
		"isError":           result.IsError,
	})
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(payload); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (a *auditLogger) pruneAuditResults() {
	if a == nil || strings.TrimSpace(a.resultDir) == "" {
		return
	}
	entries, err := os.ReadDir(a.resultDir)
	if err != nil {
		return
	}
	type resultFile struct {
		path    string
		modTime time.Time
	}
	files := make([]resultFile, 0, len(entries))
	cutoff := time.Now().Add(-a.maxResultAge)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(a.resultDir, entry.Name())
		if a.maxResultAge > 0 && info.ModTime().Before(cutoff) {
			_ = os.Remove(path)
			continue
		}
		files = append(files, resultFile{path: path, modTime: info.ModTime()})
	}
	if a.maxResultFiles <= 0 || len(files) <= a.maxResultFiles {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].modTime.Before(files[j].modTime) })
	for _, file := range files[:len(files)-a.maxResultFiles] {
		_ = os.Remove(file.path)
	}
}

func auditResultFileName(span auditSpan, identifier string) string {
	name := identifier
	if name == "" {
		name = string(span.Method)
	}
	name = auditFileSafePattern.ReplaceAllString(name, "_")
	name = strings.Trim(name, "._-")
	if name == "" {
		name = "result"
	}

	requestID := auditFileSafePattern.ReplaceAllString(span.RequestID, "_")
	requestID = strings.Trim(requestID, "._-")
	if requestID == "" {
		requestID = "no-request-id"
	}

	startedAt := span.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	return fmt.Sprintf("%s_%s_%s.json", startedAt.Format("2006-01-02_15-04-05.000"), requestID, name)
}
