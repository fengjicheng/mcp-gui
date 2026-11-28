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
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sap-gui-mcp/config"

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
	enabled   bool
	logger    *slog.Logger
	resultDir string
	spans     sync.Map
	seq       atomic.Uint64
}

func newAuditLogger(cfg *config.Config) (*auditLogger, error) {
	logger := &auditLogger{enabled: cfg.AuditLogEnabled, resultDir: cfg.AuditResultDir}
	if !cfg.AuditLogEnabled {
		return logger, nil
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

// sensitiveToolParams maps tool names to parameter names that must be redacted in audit logs.
var sensitiveToolParams = map[string][]string{
	"login_to_sap": {"password"},
}

// redactPayloadForAudit returns a sanitized representation of the message for logging.
// For CallToolRequest with sensitive parameters, it masks those values with "***REDACTED***".
func redactPayloadForAudit(message any) any {
	request, ok := message.(*mcp.CallToolRequest)
	if !ok || request == nil {
		return message
	}

	sensitiveKeys, hasSensitive := sensitiveToolParams[request.Params.Name]
	if !hasSensitive || request.Params.Arguments == nil {
		return message
	}

	args, ok := request.Params.Arguments.(map[string]any)
	if !ok {
		return message
	}

	redacted := make(map[string]any, len(args))
	for k, v := range args {
		redacted[k] = v
	}
	for _, key := range sensitiveKeys {
		if _, exists := redacted[key]; exists {
			redacted[key] = "***REDACTED***"
		}
	}

	return map[string]any{
		"method": "tools/call",
		"params": map[string]any{
			"name":      request.Params.Name,
			"arguments": redacted,
		},
	}
}

const auditMaxResultBytes = 4096

func (a *auditLogger) compactResultAttrs(span auditSpan, identifier string, result any) []slog.Attr {
	toolResult, ok := result.(*mcp.CallToolResult)
	if !ok || toolResult == nil {
		return []slog.Attr{slog.Any("result", result)}
	}

	data, err := json.Marshal(toolResult)
	if err != nil {
		return []slog.Attr{slog.Any("result", result)}
	}

	size := len(data)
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
	return out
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
	if err := os.MkdirAll(a.resultDir, 0o755); err != nil {
		return "", err
	}
	fileName := auditResultFileName(span, identifier)
	path := filepath.Join(a.resultDir, fileName)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func marshalAuditResultFile(result *mcp.CallToolResult) ([]byte, error) {
	payload := compactToolResultForAudit(result)
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(payload); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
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
