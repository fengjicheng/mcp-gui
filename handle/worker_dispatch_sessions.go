package handle

import (
	"context"
	"log/slog"
)

func (s *Server) enrichReadWorkerResponse(role string, data map[string]interface{}) {
	if data == nil {
		return
	}
	switch role {
	case "session-busy-all", "session-list":
		s.enrichAllSessionsSafetyResult(data)
	case "session-busy":
		data["recommended_next_action"] = "proceed_if_busy_false"
	}
}

func (s *Server) enrichAllSessionsSafetyResult(result map[string]interface{}) {
	sessions := mapsFromAny(result["sessions"])
	delete(result, "debugger_session_id")
	if debugger, ok := firstVerifiedDebuggerFromDetection(sessions); ok {
		result["debugger_session_id"] = firstStringField(debugger, "session_id")
	}
	// 枚举到新 session 时异步预热 worker。
	prewarmWorkersFromSessions(sessions)
	usable, ok := firstUsableSessionFromDetection(sessions)
	if !ok {
		delete(result, "usable_session_id")
		result["recommended_next_action"] = "check_gui_busy_scope_all_sessions"
		result["safety_verified_fields"] = []string{}
		return
	}

	ref := firstStringField(usable, "session_id")

	result["session_info_equivalent"] = true
	result["do_not_call_session_info"] = true
	result["usable_session_id"] = ref
	result["safety_verified_fields"] = sessionSafetyFieldsPresent(usable)
	result["recommended_next_action"] = "use_ordinary_sap_gui_tool_with_usable_session_id"
	result["session_info_note"] = "This all-session response includes the safety fields normally checked before operating. Do not call sap_gui_get_session_info again unless statusbar/titlebar deep diagnostics are specifically needed."
}

func firstUsableSessionFromDetection(sessions []map[string]interface{}) (map[string]interface{}, bool) {
	var fallback map[string]interface{}
	var debuggerFallback map[string]interface{}
	for _, session := range sessions {
		ref := canonicalSessionIDInput(firstStringField(session, "session_id"))
		if ref == "" || !sessionStrictlyUsable(session) {
			continue
		}
		candidate, _ := boolFromMap(session, "debugger_candidate")
		verified, _ := boolFromMap(session, "debugger_verified")
		if candidate && !verified {
			continue
		}
		if candidate && verified && debuggerFallback == nil {
			debuggerFallback = session
			continue
		}
		if fallback == nil {
			fallback = session
		}
	}
	if debuggerFallback != nil {
		return debuggerFallback, true
	}
	if fallback != nil {
		return fallback, true
	}
	return nil, false
}

func firstVerifiedDebuggerFromDetection(sessions []map[string]interface{}) (map[string]interface{}, bool) {
	for _, session := range sessions {
		candidate, candidateKnown := boolFromMap(session, "debugger_candidate")
		verified, verifiedKnown := boolFromMap(session, "debugger_verified")
		if candidateKnown && candidate && verifiedKnown && verified && sessionStrictlyUsable(session) {
			return session, true
		}
	}
	return nil, false
}

func sessionStrictlyUsable(session map[string]interface{}) bool {
	busyKnown, busyKnownPresent := boolFromMap(session, "busy_known")
	busy, busyPresent := boolFromMap(session, "busy")
	return busyKnownPresent && busyKnown && busyPresent && !busy
}

func sessionSafetyFieldsPresent(session map[string]interface{}) []string {
	fields := []string{}
	for _, field := range []string{"system", "client", "user", "transaction", "title"} {
		value := firstStringField(session, field)
		if field == "title" && value == "" {
			value = firstStringField(session, "active_window_text")
		}
		if value != "" {
			fields = append(fields, field)
		}
	}
	return fields
}

// prewarmWorker 异步预拉 worker 子进程，使后续首个 action 不承担进程拉起+COM 初始化+pipe 连接延迟（D6）。
// 失败仅日志，不阻塞主流程、不 panic。StartWorker 对已存在且未关闭的 worker 直接返回，故幂等。
func prewarmWorker(sessionID string) {
	if sessionID = canonicalSessionIDInput(sessionID); sessionID == "" {
		return
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Warn("prewarm panic", "session_id", sessionID, "error", r)
			}
		}()
		if _, err := defaultPipeWorkerManager.StartWorker(context.Background(), sessionID); err != nil {
			slog.Warn("prewarm failed", "session_id", sessionID, "error", err)
		}
	}()
}

// prewarmWatcher 异步预拉常驻 watcher worker，使其在用户触发断点前已订阅事件
// （调试 session 的 CreateSession 发生在 press_button 期间，watcher 须已 advised）。
// 登录成功后调用——此时 SAP GUI 已运行，ensurePipeWorkerSapgui 能成功 advise。
// 幂等：HasWorker 已存活则跳过。失败仅日志不阻塞。
func prewarmWatcher() {
	if defaultPipeWorkerManager.HasWorker(watcherSessionKey) {
		return
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Warn("watcher prewarm panic", "error", r)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), pipeWorkerStartupTimeout())
		defer cancel()
		if _, err := defaultPipeWorkerManager.StartWatcher(ctx); err != nil {
			slog.Warn("watcher prewarm failed (non-blocking)", "error", err)
		}
	}()
}

// prewarmWorkersFromSessions 对 defaultPipeWorkerManager 中尚不存在的 sessionID 异步预热（D6）。
// 由 enrichAllSessionsSafetyResult 在 session/list、check_gui_busy scope=all_sessions、
// scanner detect_sessions 三条枚举路径的共同后处理点调用。
func prewarmWorkersFromSessions(sessions []map[string]interface{}) {
	prewarmWatcher() // 确保常驻 watcher 已预热（事件订阅须早于用户触发断点）
	for _, sess := range sessions {
		sid, _ := sess["session_id"].(string)
		sid = canonicalSessionIDInput(sid)
		if sid == "" || defaultPipeWorkerManager.HasWorker(sid) {
			continue
		}
		prewarmWorker(sid)
	}
}
