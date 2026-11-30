package handle

import (
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

// This file provides session routing helpers used inside worker-side SAP GUI
// operations. Coordinator Busy and polling paths consume worker pure data.

type sapSessionID struct {
	ConnectionIndex int
	SessionIndex    int
	MatchByID       bool
}

var sessionIDPattern = regexp.MustCompile(`(?i)con\[(\d+)\].*ses\[(\d+)\]`)
var partialSessionIDPattern = regexp.MustCompile(`(?i)(?:/app/)?con\[(\d+)\](?:/)?(?:ses)?\[?(\d+)\]?`)
var numericSessionIDPattern = regexp.MustCompile(`^(\d+):(\d+)$`)

func parseSessionID(ref string) (sapSessionID, error) {
	ref = canonicalSessionIDInput(ref)
	if ref == "" {
		return sapSessionID{}, fmt.Errorf("session_id is empty")
	}
	if matches := sessionIDPattern.FindStringSubmatch(ref); len(matches) == 3 {
		connIdx, _ := strconv.Atoi(matches[1])
		sessIdx, _ := strconv.Atoi(matches[2])
		return sapSessionID{ConnectionIndex: connIdx, SessionIndex: sessIdx, MatchByID: true}, nil
	}
	parts := strings.FieldsFunc(ref, func(r rune) bool {
		return r == ':' || r == ',' || r == '/'
	})
	if len(parts) == 2 {
		connIdx, err1 := strconv.Atoi(parts[0])
		sessIdx, err2 := strconv.Atoi(parts[1])
		if err1 == nil && err2 == nil && connIdx >= 0 && sessIdx >= 0 {
			return sapSessionID{ConnectionIndex: connIdx, SessionIndex: sessIdx, MatchByID: true}, nil
		}
	}
	return sapSessionID{}, fmt.Errorf("invalid session_id %q, expected con[0]/ses[0] or 0:0", ref)
}

func requestSessionID(request mcp.CallToolRequest) string {
	if ref := strings.TrimSpace(request.GetString("session_id", "")); ref != "" {
		return canonicalSessionIDInput(ref)
	}
	return ""
}

func requireExplicitSessionID(request mcp.CallToolRequest) (string, error) {
	ref, err := request.RequireString("session_id")
	if err != nil {
		return "", err
	}
	ref = canonicalSessionIDInput(ref)
	if ref == "" {
		return "", fmt.Errorf("session_id is required")
	}
	return ref, nil
}

func canonicalSessionIDInput(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	ref = strings.TrimPrefix(ref, "/app/")
	if derived := sessionIDFromID(ref); derived != "" {
		return derived
	}
	if matches := numericSessionIDPattern.FindStringSubmatch(ref); len(matches) == 3 {
		return fmt.Sprintf("con[%s]/ses[%s]", matches[1], matches[2])
	}
	if matches := partialSessionIDPattern.FindStringSubmatch(ref); len(matches) == 3 {
		return fmt.Sprintf("con[%s]/ses[%s]", matches[1], matches[2])
	}
	return ref
}

func sessionIDFromIndexes(connIdx, sessIdx int) string {
	return fmt.Sprintf("con[%d]/ses[%d]", connIdx, sessIdx)
}

func sessionIDFromID(id string) string {
	if matches := sessionIDPattern.FindStringSubmatch(id); len(matches) == 3 {
		return fmt.Sprintf("con[%s]/ses[%s]", matches[1], matches[2])
	}
	return ""
}

func sessionIdentifiers(session *sapgui.GuiSession, connIdx, sessIdx int) (string, string, string) {
	slog.Debug("sessionIdentifiers: start",
		"worker_pid", os.Getpid(),
		"connection_index", connIdx,
		"session_index", sessIdx)

	ref := sessionIDFromIndexes(connIdx, sessIdx)

	slog.Debug("sessionIdentifiers: calling session.Id()",
		"worker_pid", os.Getpid(),
		"connection_index", connIdx,
		"session_index", sessIdx)
	id, idErr := session.Id()
	slog.Debug("sessionIdentifiers: session.Id() returned",
		"worker_pid", os.Getpid(),
		"connection_index", connIdx,
		"session_index", sessIdx,
		"id", id,
		"error", idErr)

	if idErr == nil {
		if derived := sessionIDFromID(id); derived != "" {
			ref = derived
		}
	}

	systemSessionID := ""
	slog.Debug("sessionIdentifiers: calling session.Info()",
		"worker_pid", os.Getpid(),
		"connection_index", connIdx,
		"session_index", sessIdx)
	if info, err := session.Info(); err == nil && info != nil {
		slog.Debug("sessionIdentifiers: session.Info() succeeded, calling SystemSessionId()",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx,
			"session_index", sessIdx)
		systemSessionID = info.SystemSessionId()
		slog.Debug("sessionIdentifiers: SystemSessionId() returned",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx,
			"session_index", sessIdx,
			"system_session_id", systemSessionID)
		info.Release()
	} else if err != nil {
		slog.Warn("sessionIdentifiers: session.Info() failed",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx,
			"session_index", sessIdx,
			"error", err)
	}

	slog.Debug("sessionIdentifiers: complete",
		"worker_pid", os.Getpid(),
		"connection_index", connIdx,
		"session_index", sessIdx)
	return ref, id, systemSessionID
}

// sessionIDExists 检查指定的 session id 是否仍然存在
func cloneMap(data map[string]interface{}) map[string]interface{} {
	if data == nil {
		return nil
	}
	out := make(map[string]interface{}, len(data))
	for key, value := range data {
		out[key] = value
	}
	return out
}

func cloneMaps(items []map[string]interface{}) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		out = append(out, cloneMap(item))
	}
	return out
}

// getSessionInfo returns session information with busy pre-check.
// If session is busy, returns partial info with busy flag.
// If session is not busy, returns full session info.
func getSessionInfo(session *sapgui.GuiSession) (map[string]interface{}, error) {
	if session == nil {
		return nil, fmt.Errorf("session is nil")
	}

	data := map[string]interface{}{}

	// 1. Check busy status first
	busy, err := session.Busy()
	if err != nil {
		data["busy_known"] = false
		data["busy_check_error"] = err.Error()
	} else {
		data["busy"] = busy
		data["busy_known"] = true
	}

	// 2. If busy, skip detailed info
	if busy {
		data["busy_check_skipped"] = false
		data["info_skipped"] = true
		data["info_skip_reason"] = "session_busy"
		return data, nil
	}

	// 3. Not busy, get full info
	data["busy_check_skipped"] = false
	data["info_skipped"] = false

	if info, err := session.Info(); err == nil && info != nil {
		data["system"] = info.SystemName()
		data["client"] = info.Client()
		data["user"] = info.User()
		data["transaction"] = info.Transaction()
		data["program"] = info.Program()
		data["screen_number"] = info.ScreenNumber()
		data["round_trips"] = info.RoundTrips()
		data["session_number"] = info.SessionNumber()
		data["system_session_id"] = info.SystemSessionId()
		info.Release()
	}

	// 4. Get other safe fields
	if progress, err := session.ProgressText(); err == nil && progress != "" {
		data["progress_text"] = progress
	}
	if title, err := session.Title(); err == nil && title != "" {
		data["title"] = title
	} else if windowTitle, err := session.WindowText(); err == nil && windowTitle != "" {
		data["title"] = windowTitle
	}
	if testToolMode, err := session.TestToolMode(); err == nil {
		data["test_tool_mode"] = testToolMode
	}

	data["com_thread_occupied"] = false

	return data, nil
}

// listSessions enumerates all sessions and returns detailed info with busy checking.
// This replaces listSessionsRaw() and returns []map[string]interface{} directly.
func (s *Server) listSessions(app *sapgui.GuiApplication) []map[string]interface{} {
	connections, err := app.Connections()
	if err != nil {
		slog.Warn("listSessions: failed to get connections",
			"error", err,
			"worker_pid", os.Getpid())
		return nil
	}
	defer connections.Release()

	connCount32, countErr := connections.Count()
	if countErr != nil {
		slog.Warn("listSessions: failed to count connections",
			"error", countErr,
			"worker_pid", os.Getpid())
		return nil
	}
	connCount := int(connCount32)
	slog.Debug("listSessions: scanning sessions",
		"worker_pid", os.Getpid(),
		"connection_count", connCount)

	// Track active session
	activeRef := ""
	if activeSession, err := app.ActiveSession(); err == nil && activeSession != nil {
		activeRef = sessionIDFromID(observableComponentID(&activeSession.GuiComponent))
		activeSession.Release()
	}

	sessions := make([]map[string]interface{}, 0)
	for connIdx := 0; connIdx < connCount; connIdx++ {
		slog.Debug("listSessions: getting connection element",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx)
		connComp, err := connections.ElementAt(connIdx)
		if err != nil {
			slog.Warn("listSessions: failed to get connection element",
				"worker_pid", os.Getpid(),
				"connection_index", connIdx,
				"error", err)
			continue
		}

		slog.Debug("listSessions: creating GuiConnection from ref",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx)
		conn := sapgui.NewGuiConnectionFromRef(connComp.Ref())

		slog.Debug("listSessions: calling conn.Sessions()",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx)
		sessionsColl, err := conn.Sessions()
		if err != nil {
			slog.Warn("listSessions: failed to get sessions for connection",
				"worker_pid", os.Getpid(),
				"connection_index", connIdx,
				"error", err)
			connComp.Release()
			continue
		}

		sessCount32, sessCountErr := sessionsColl.Count()
		if sessCountErr != nil {
			slog.Warn("listSessions: failed to count sessions for connection",
				"worker_pid", os.Getpid(),
				"connection_index", connIdx,
				"error", sessCountErr)
			sessionsColl.Release()
			connComp.Release()
			continue
		}
		sessCount := int(sessCount32)
		slog.Debug("listSessions: scanning connection sessions",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx,
			"session_count", sessCount)

		for sessIdx := 0; sessIdx < sessCount; sessIdx++ {
			sessComp, err := sessionsColl.ElementAt(sessIdx)
			if err != nil {
				slog.Warn("listSessions: failed to get session element",
					"worker_pid", os.Getpid(),
					"connection_index", connIdx,
					"session_index", sessIdx,
					"error", err)
				continue
			}

			slog.Debug("listSessions: creating GuiSession from ref",
				"worker_pid", os.Getpid(),
				"connection_index", connIdx,
				"session_index", sessIdx)
			session := sapgui.NewGuiSessionFromRef(sessComp.Ref())
			if session == nil {
				slog.Warn("listSessions: GuiSession is nil",
					"worker_pid", os.Getpid(),
					"connection_index", connIdx,
					"session_index", sessIdx)
				sessComp.Release()
				continue
			}

			slog.Debug("listSessions: calling sessionIdentifiers",
				"worker_pid", os.Getpid(),
				"connection_index", connIdx,
				"session_index", sessIdx)
			ref, id, systemSessionID := sessionIdentifiers(session, connIdx, sessIdx)
			slog.Debug("listSessions: sessionIdentifiers completed",
				"worker_pid", os.Getpid(),
				"connection_index", connIdx,
				"session_index", sessIdx,
				"ref", ref,
				"id", id,
				"system_session_id", systemSessionID)
			isActive := ref == activeRef

			// Base data
			data := map[string]interface{}{
				"session_id":       ref,
				"id":               responseElementID(id),
				"connection_index": connIdx,
				"session_index":    sessIdx,
				"is_current":       isActive,
				"is_active":        isActive,
			}
			if systemSessionID != "" {
				data["system_session_id"] = systemSessionID
			}

			// Get detailed info with busy check
			sessionInfo, err := getSessionInfo(session)
			if err != nil {
				slog.Warn("listSessions: getSessionInfo failed",
					"worker_pid", os.Getpid(),
					"connection_index", connIdx,
					"session_index", sessIdx,
					"error", err)
			} else {
				// Merge sessionInfo into data
				for key, value := range sessionInfo {
					data[key] = value
				}
			}

			slog.Debug("listSessions: appending session",
				"worker_pid", os.Getpid(),
				"connection_index", connIdx,
				"session_index", sessIdx,
				"ref", ref)

			sessions = append(sessions, data)

			slog.Debug("listSessions: releasing session",
				"worker_pid", os.Getpid(),
				"connection_index", connIdx,
				"session_index", sessIdx)
			session.Release()
			sessComp.Release()
		}

		slog.Debug("listSessions: releasing sessions collection",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx)
		sessionsColl.Release()

		slog.Debug("listSessions: releasing connection",
			"worker_pid", os.Getpid(),
			"connection_index", connIdx)
		connComp.Release()
	}

	slog.Debug("listSessions: scan complete",
		"worker_pid", os.Getpid(),
		"total_sessions_found", len(sessions))

	return sessions
}
