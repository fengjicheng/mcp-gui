package handle

import (
	"context"
	"log/slog"
	"sap-gui-mcp/config"
	"sap-gui-mcp/utils"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

type sapSystemSearchCandidate struct {
	Sid         string
	Description string
	ConnName    string
	Source      string
	Server      string
	Type        string
	User        string
	Mandt       string
	Language    string
}

type sapSystemSearchState struct {
	Sessions   []map[string]string
	LoginPages []map[string]string
}

// GetSapSystemSearch returns configured and SAP Logon landscape systems.
func (s *Server) GetSapSystemSearch(ctx context.Context, request mcp.CallToolRequest, keyword string) (*mcp.CallToolResult, error) {
	cfg, err := config.GetConfig()
	if err != nil {
		return ErrorResponse("Error Get Config Yaml: %v", err)
	}

	guiServices, err := utils.GetSapUILandscapeSystems()
	if err != nil {
		guiServices = []utils.SapUILandscapeService{}
	}

	candidates := buildSystemSearchCandidates(cfg.SapSystem, guiServices)
	if len(candidates) == 0 {
		return ErrorResponse("No SAP systems found in config or GUI landscape")
	}

	if keyword != "" && keyword != "*" {
		searchKeyword := strings.ToLower(strings.Trim(keyword, "*"))
		var filteredCandidates []sapSystemSearchCandidate
		for _, system := range candidates {
			if strings.Contains(strings.ToLower(system.Sid), searchKeyword) ||
				strings.Contains(strings.ToLower(system.Description), searchKeyword) ||
				strings.Contains(strings.ToLower(system.ConnName), searchKeyword) {
				filteredCandidates = append(filteredCandidates, system)
			}
		}
		if len(filteredCandidates) == 0 {
			return ErrorResponse("No SAP system found with SID/Description/ConnName containing: %s", keyword)
		}
		candidates = filteredCandidates
	}

	state, detectErr := s.detectSapSessionsFromWorker(ctx, request)
	if detectErr != nil {
		slog.Warn("Failed to detect SAP sessions from get_system_search", "error", detectErr)
	}

	status := "login_required"
	loginRequired := true
	if len(state.Sessions) > 0 {
		status = "logged_in"
		loginRequired = false
	} else if len(state.LoginPages) > 0 {
		status = "login_screen"
	}

	includeLogin := status != "logged_in"
	systems := make([]map[string]interface{}, 0, len(candidates))
	for _, system := range candidates {
		systemSessions := matchedSessionsForSystem(system, state.Sessions)
		systemLoginPages := matchedSessionsForSystem(system, state.LoginPages)
		systems = append(systems, buildSystemSearchResponse(system, systemSessions, systemLoginPages, includeLogin))
	}

	// Session identity is resolved per request rather than cached.

	response := map[string]interface{}{
		"status":         status,
		"login_required": loginRequired,
		"systems":        systems,
	}
	if status == "logged_in" {
		response["sessions"] = state.Sessions
	}
	if status == "login_screen" {
		response["login_pages"] = state.LoginPages
	}
	return JSONResponse(response)
}

func buildSystemSearchCandidates(configSystems []config.SapSystem, guiServices []utils.SapUILandscapeService) []sapSystemSearchCandidate {
	candidates := make([]sapSystemSearchCandidate, 0, len(configSystems)+len(guiServices))
	for _, system := range configSystems {
		candidates = append(candidates, sapSystemSearchCandidate{
			Sid:         system.SID,
			Description: system.Description,
			ConnName:    system.ConnName,
			Source:      "config",
			User:        system.User,
			Mandt:       system.Mandt,
			Language:    system.Language,
		})
	}

	for _, service := range guiServices {
		sid := service.SystemID
		if sid == "" {
			sid = service.Name
		}
		if systemCandidateExists(candidates, sid) {
			continue
		}
		candidates = append(candidates, sapSystemSearchCandidate{
			Sid:         sid,
			Description: service.Description,
			ConnName:    service.Name,
			Source:      "gui",
			Server:      service.Server,
			Type:        service.Type,
		})
	}
	return candidates
}

func systemCandidateExists(candidates []sapSystemSearchCandidate, sid string) bool {
	for _, candidate := range candidates {
		if candidate.Sid == sid {
			return true
		}
	}
	return false
}

func matchedSessionsForSystem(system sapSystemSearchCandidate, sessions []map[string]string) []map[string]string {
	matches := make([]map[string]string, 0)
	for _, session := range sessions {
		if strings.EqualFold(session["sid"], system.Sid) {
			matches = append(matches, session)
		}
	}
	return matches
}

func buildSystemSearchResponse(system sapSystemSearchCandidate, sessions []map[string]string, loginPages []map[string]string, includeLogin bool) map[string]interface{} {
	response := map[string]interface{}{
		"sid":         system.Sid,
		"description": system.Description,
		"source":      system.Source,
	}
	if system.ConnName != "" {
		response["connection"] = system.ConnName
	}
	if system.Server != "" {
		response["server"] = system.Server
	}
	if system.Type != "" {
		response["type"] = system.Type
	}
	if system.User != "" || system.Mandt != "" || system.Language != "" {
		response["configured_login"] = configuredLoginReference(system)
	}
	if len(sessions) > 0 {
		response["active_session_ids"] = sessionIDsFromSearchSessions(sessions)
		return response
	}
	if len(loginPages) > 0 {
		response["login_page_ids"] = sessionIDsFromSearchSessions(loginPages)
	}
	if includeLogin {
		response["login"] = loginActionForSystem(system)
	}
	return response
}

func configuredLoginReference(system sapSystemSearchCandidate) map[string]interface{} {
	reference := map[string]interface{}{}
	if system.Mandt != "" {
		reference["client"] = system.Mandt
	}
	if system.User != "" {
		reference["user"] = system.User
	}
	if system.Language != "" {
		reference["language"] = system.Language
	}
	return reference
}

func loginActionForSystem(system sapSystemSearchCandidate) map[string]interface{} {
	if system.Source == "config" {
		return map[string]interface{}{
			"tool": "open_sap_logon_pad",
			"args": map[string]interface{}{
				"auto_login": true,
				"system":     system.Sid,
			},
		}
	}
	return map[string]interface{}{
		"tool": "login_to_sap",
		"args": map[string]interface{}{
			"system": system.Sid,
		},
		"requires": []string{"client", "user", "password"},
	}
}

func sessionIDsFromSearchSessions(sessions []map[string]string) []string {
	ids := make([]string, 0, len(sessions))
	for _, session := range sessions {
		if sessionID := strings.TrimSpace(session["session_id"]); sessionID != "" {
			ids = append(ids, sessionID)
		}
	}
	return ids
}

// detectSapSessionsFromWorker returns logged-in sessions and login screens visible to SAP GUI scripting.
// Refactored (Task 17): reads from sessionStates registry instead of dispatching a worker round-trip.
func (s *Server) detectSapSessionsFromWorker(ctx context.Context, request mcp.CallToolRequest) (sapSystemSearchState, error) {
	if !utils.IsSapGuiRunning() {
		return sapSystemSearchState{}, nil
	}

	known := s.sessionManager.listKnownSessions()
	state := sapSystemSearchState{}
	for _, sess := range known {
		session := map[string]string{
			"session_id": sess.SessionID,
			"sid":        sess.System,
			"client":     sess.Client,
			"user":       sess.User,
		}
		session = compactStringMap(session)

		loginScreen := sess.User == "" && sess.Source != "event_watcher"
		if loginScreen {
			session["screen"] = "login"
			state.LoginPages = append(state.LoginPages, session)
			continue
		}
		state.Sessions = append(state.Sessions, session)
		slog.Info("Detected active session", "sid", sess.System, "user", sess.User, "session_id", sess.SessionID)
	}

	return state, nil
}

func compactStringMap(data map[string]string) map[string]string {
	for key, value := range data {
		if strings.TrimSpace(value) == "" {
			delete(data, key)
		}
	}
	return data
}

// GetSystemSearchHandler handles the get_system_search MCP tool.
func (s *Server) GetSystemSearchHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	keyword := request.GetString("keyword", "")
	return s.GetSapSystemSearch(ctx, request, keyword)
}
