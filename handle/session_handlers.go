package handle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"sap-gui-mcp/config"
	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"

	"github.com/mark3labs/mcp-go/mcp"
)

// OpenSapLogonPadHandler 打开 SAP Logon 工具
func (s *Server) OpenSapLogonPadHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return s.openSapLogonPadWithWorker(ctx, request)
}

func (s *Server) openSapLogonPadWithWorker(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	waitTime := request.GetFloat("launch_wait_seconds", 30.0)
	autoLogin := request.GetBool("auto_login", true)
	system := request.GetString("system", "")
	force := request.GetBool("force", false)

	// 检测是否已有相同系统的会话（除非 force=true）
	if !force && system != "" && autoLogin {
		// 尝试快速检测已有会话
		state, detectErr := s.detectSapSessionsFromWorker(ctx, request)
		if detectErr == nil && len(state.Sessions) > 0 {
			// 查找匹配的系统
			for _, session := range state.Sessions {
				if strings.EqualFold(session["sid"], system) {
					return SuccessResponse(map[string]interface{}{
						"success":           true,
						"already_logged_in": true,
						"skipped_new_login": true,
						"session_id":        session["session_id"],
						"system":            session["sid"],
						"user":              session["user"],
						"client":            session["client"],
						"transaction":       session["transaction"],
						"message":           fmt.Sprintf("System %s is already logged in with user %s", system, session["user"]),
						"hint":              "Reuse this session_id instead of creating a new connection. Use force=true to open a new connection anyway.",
						"next_actions": []string{
							fmt.Sprintf(`send_command {"command": "/nST06", "session_id": "%s"}`, session["session_id"]),
							fmt.Sprintf(`inspect_sap_gui {"session_id": "%s"}`, session["session_id"]),
						},
					})
				}
			}
		}
	}

	if !utils.IsSapGuiRunning() {
		cfg, err := config.GetConfig()
		if err != nil {
			return ErrorResponse("Failed to load config: %v", err)
		}
		sapGuiPath := cfg.SapGuiPath
		if _, err := os.Stat(sapGuiPath); os.IsNotExist(err) {
			if guiPath, err := utils.GetSapGuiExe(); err == nil {
				sapGuiPath = guiPath
			} else {
				return ErrorResponse("SAP Logon executable not found at %s: %v", cfg.SapGuiPath, err)
			}
		}
		cmd := exec.Command(sapGuiPath)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | 0x01000000,
		}
		if err := cmd.Start(); err != nil {
			return ErrorResponse("Failed to start SAP Logon: %v", err)
		}
		slog.Info("SAP Logon started", "pid", cmd.Process.Pid)
		_ = cmd.Process.Release()
		time.Sleep(time.Duration(waitTime) * time.Second)
	}

	if !autoLogin {
		recovered, recoverErr := s.callReadWorker(ctx, request, "session-recover-existing", "session", "recover_existing", map[string]interface{}{
			"system": system,
		})
		if recoverErr == nil && recovered != nil {
			if structured, ok := recovered.StructuredContent.(map[string]interface{}); ok {
				if okRecovered, _ := structured["recovered"].(bool); okRecovered {
					// Session identity is resolved per request rather than cached.
					return recovered, nil
				}
			}
		}

		return TextResponse("SAP Logon started successfully")
	}

	targetSystem, err := config.GetDefaultSapSystem()
	if system != "" {
		if configured, cfgErr := config.GetSapSystemBySID(system); cfgErr == nil {
			targetSystem = configured
		} else {
			slog.Warn("Specified system not found in config, using default", "system", system, "error", cfgErr)
		}
	}
	if err != nil {
		slog.Warn("Cannot auto-login: no system configuration found", "error", err)
		return TextResponse("SAP Logon started but auto-login failed (no system configuration)")
	}
	return s.loginWithWorker(ctx, request, loginParams{
		System:      targetSystem.SID,
		ConnStr:     targetSystem.ConnName,
		Client:      targetSystem.Mandt,
		User:        targetSystem.User,
		Password:    targetSystem.Password,
		Language:    targetSystem.Language,
		UsingConfig: true,
	})
}

// GetSessionInfoHandler 获取指定 SAP 会话的完整信息（会话状态 + 状态栏 + 标题栏）
func (s *Server) GetSessionInfoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	return s.callReadWorker(ctx, request, "session-info", "session", "info", nil)
}

func addSessionSafetyWarning(result map[string]interface{}) {
	result["session_safety_warning"] = "Before operating on SAP, verify this active session is the intended target. Check session.system, session.client, session.user, session.transaction, and titlebar.title. Do not run commands or edit fields if system/client/user do not match the user's requested session."
	result["required_session_checks"] = []string{
		"session.system",
		"session.client",
		"session.user",
		"session.transaction",
		"titlebar.title",
	}
}

// LoginGuideHandler 登录引导 Prompt 处理器
// 交互式引导用户完成 SAP 登录，收集必要信息后执行登录
func (s *Server) LoginGuideHandler(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	system := request.Params.Arguments["system"]
	client := request.Params.Arguments["client"]
	user := request.Params.Arguments["user"]
	password := request.Params.Arguments["password"]
	language := request.Params.Arguments["language"]

	// 检查必需参数
	missing := []string{}
	if client == "" {
		missing = append(missing, "client")
	}
	if user == "" {
		missing = append(missing, "user")
	}
	if password == "" {
		missing = append(missing, "password")
	}

	// 如果参数缺失，返回友好的提示信息
	if len(missing) > 0 {
		promptText := fmt.Sprintf(`请提供以下信息以完成 SAP 登录：

缺失的参数：%v

必需参数：
- client: SAP 客户端号（如：100）- 必需
- user: SAP 用户名 - 必需
- password: SAP 密码 - 必需

可选参数：
- system: SAP 系统ID（如：PRD、DEV）- 可选，不提供则使用配置中的默认系统
- language: SAP 语言代码（默认：EN）- 可选

示例：
- system: S4X
- client: 800
- user: basis
- password: ***
- language: EN`, missing)

		messages := []mcp.PromptMessage{
			mcp.NewPromptMessage(
				mcp.RoleUser,
				mcp.NewTextContent("I want to login to SAP"),
			),
			mcp.NewPromptMessage(
				mcp.RoleAssistant,
				mcp.NewTextContent(promptText),
			),
		}

		return mcp.NewGetPromptResult(
			"Login guide - waiting for user input",
			messages,
		), nil
	}

	// 所有参数都提供了，执行登录
	params := resolveLoginParams(system, client, user, password, language)

	// 通过 worker 执行登录
	mcpRequest := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "login_to_sap",
			Arguments: map[string]interface{}{
				"system":   params.System,
				"client":   params.Client,
				"user":     params.User,
				"password": params.Password,
				"language": params.Language,
			},
		},
	}
	result, err := s.loginWithWorker(ctx, mcpRequest, params)
	if err != nil {
		errorText := formatLoginError(err)
		messages := []mcp.PromptMessage{
			mcp.NewPromptMessage(
				mcp.RoleUser,
				mcp.NewTextContent(fmt.Sprintf("Login with system=%s, client=%s, user=%s", system, client, user)),
			),
			mcp.NewPromptMessage(
				mcp.RoleAssistant,
				mcp.NewTextContent(errorText),
			),
		}
		return mcp.NewGetPromptResult("Login failed", messages), nil
	}

	// 从结果中提取成功信息
	var successData map[string]interface{}
	if result.StructuredContent != nil {
		successData, _ = result.StructuredContent.(map[string]interface{})
	}

	successText := fmt.Sprintf(`登录成功！

系统信息：
- 系统: %s
- 连接: %s
- 用户: %s
- 客户端: %s
- 语言: %s
- 使用配置: %v`, system, params.ConnStr, params.User, params.Client, params.Language, params.UsingConfig)

	if successData != nil {
		if sysName, ok := successData["system"].(string); ok && sysName != "" {
			system = sysName
		}
	}

	messages := []mcp.PromptMessage{
		mcp.NewPromptMessage(
			mcp.RoleUser,
			mcp.NewTextContent(fmt.Sprintf("Login with system=%s, client=%s, user=%s", system, client, user)),
		),
		mcp.NewPromptMessage(
			mcp.RoleAssistant,
			mcp.NewTextContent(successText),
		),
	}

	return mcp.NewGetPromptResult("Login successful", messages), nil
}

// formatLoginError 格式化登录错误信息
func formatLoginError(err error) string {
	errLower := strings.ToLower(err.Error())
	if strings.Contains(errLower, "password") ||
		strings.Contains(errLower, "incorrect") ||
		strings.Contains(errLower, "invalid") ||
		strings.Contains(errLower, "wrong") {
		return fmt.Sprintf("登录失败：凭证无效（密码错误）。请检查用户名和密码。详情：%v", err)
	}
	return fmt.Sprintf("登录失败：%v", err)
}

// loginParams 解析后的登录参数
type loginParams struct {
	System      string
	ConnStr     string
	Client      string
	User        string
	Password    string
	Language    string
	UsingConfig bool
}

type loginSubmittedIncompleteError struct {
	Reason string
	Err    error
}

func (e *loginSubmittedIncompleteError) Error() string {
	if e == nil {
		return ""
	}
	if strings.TrimSpace(e.Reason) != "" {
		return e.Reason
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "login was submitted but final verification is incomplete"
}

func (e *loginSubmittedIncompleteError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func newLoginSubmittedIncompleteError(err error) error {
	reason := "login was submitted but final verification is incomplete"
	if err != nil && strings.TrimSpace(err.Error()) != "" {
		reason = err.Error()
	}
	return &loginSubmittedIncompleteError{Reason: reason, Err: err}
}

func isLoginSubmittedIncompleteError(err error) bool {
	var submitted *loginSubmittedIncompleteError
	return errors.As(err, &submitted)
}

// resolveLoginParams 从配置和用户输入解析登录参数
func resolveLoginParams(system, client, user, password, language string) loginParams {
	if language == "" {
		language = "EN"
	}

	if sysConfig, err := config.GetSapSystemBySID(system); err == nil {
		params := loginParams{
			System:      system,
			ConnStr:     sysConfig.ConnName,
			Client:      sysConfig.Mandt,
			User:        sysConfig.User,
			Password:    sysConfig.Password,
			Language:    sysConfig.Language,
			UsingConfig: true,
		}
		if client != "" {
			params.Client = client
		}
		if user != "" {
			params.User = user
		}
		if password != "" {
			params.Password = password
		}
		if language != "" && language != "EN" {
			params.Language = language
		}
		slog.Info("Using config for login", "sid", system, "connName", params.ConnStr, "user", params.User, "client", params.Client)
		return params
	}

	slog.Info("Using manual parameters for login", "connStr", system, "user", user, "client", client)
	return loginParams{
		System:      system,
		ConnStr:     system,
		Client:      client,
		User:        user,
		Password:    password,
		Language:    language,
		UsingConfig: false,
	}
}

// executeLogin 执行登录并设置当前会话

// performRobustLogin 执行健壮的登录流程
func performRobustLogin(app *sapgui.GuiApplication, connStr, client, user, password, lang string, execution *utils.ComExecutionContext) (*sapgui.GuiSession, error) {
	const maxValidationAttempts = 3
	const retryDelay = 2 * time.Second
	slog.Info("Performing robust login", "connStr", connStr, "user", user)
	slog.Info("Attempting login", "attempt", 1, "maxRetries", 1, "connStr", connStr, "user", user)

	// Create temporary config for login
	cfg := &config.Config{
		SapSystem: []config.SapSystem{
			{
				ConnName: connStr,
				Mandt:    client,
				User:     user,
				Password: password,
				Language: lang,
			},
		},
	}

	session, err := performBasicLoginInternal(app, connStr, cfg, execution)
	if err != nil {
		return nil, fmt.Errorf("login failed: %v", err)
	}

	for attempt := 1; attempt <= maxValidationAttempts; attempt++ {
		slog.Info("Validating login", "attempt", attempt, "maxAttempts", maxValidationAttempts, "connStr", connStr, "user", user)
		// 2. 等待登录处理
		time.Sleep(2 * time.Second)
		// 3. 处理登录后弹窗
		if err := handlePostLoginPopups(session); err != nil {
			slog.Warn("Failed to handle post-login popups", "attempt", attempt, "error", err)
			if statusErr := checkStatusBarErrors(session); isExplicitLoginFailure(statusErr) {
				return nil, statusErr
			}
			if attempt < maxValidationAttempts {
				time.Sleep(retryDelay)
				continue
			}
			return session, newLoginSubmittedIncompleteError(err)
		}

		// 4. 确认会话可用
		readyErr := safeWaitForProcessing(session, 10)
		if readyErr != nil {
			slog.Warn("Session not ready after login", "attempt", attempt, "error", readyErr)
			if statusErr := checkStatusBarErrors(session); isExplicitLoginFailure(statusErr) {
				return nil, statusErr
			}
			if attempt < maxValidationAttempts {
				time.Sleep(retryDelay)
				continue
			}
			return session, newLoginSubmittedIncompleteError(readyErr)
		}
		// 5. 验证登录状态
		if err := verifyLoginSuccess(session); err != nil {
			slog.Warn("Login verification failed", "attempt", attempt, "error", err)
			if isExplicitLoginFailure(err) {
				return nil, err
			}

			if attempt < maxValidationAttempts {
				time.Sleep(retryDelay)
				continue
			}
			return session, newLoginSubmittedIncompleteError(err)
		}
		slog.Info("Login successful", "attempt", attempt, "user", user, "connStr", connStr)
		return session, nil
	}

	return nil, fmt.Errorf("login failed: maximum validation attempts exceeded")
}

func isExplicitLoginFailure(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(strings.TrimSpace(err.Error()))
	if text == "" {
		return false
	}
	for _, marker := range []string{
		"login error detected",
		"password",
		"incorrect",
		"invalid",
		"wrong",
		"credentials may be invalid",
		"still on login screen",
	} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

// verifyLoginSuccess 验证登录是否成功
// 参考 Python 代码中的登录结果验证逻辑
func verifyLoginSuccess(session *sapgui.GuiSession) error {
	// 1. 检查连接状态
	if err := checkConnectionStatus(session); err != nil {
		return err
	}

	// 2. 检查状态栏错误信息
	if err := checkStatusBarErrors(session); err != nil {
		return err
	}

	// 3. 检查是否已登录
	if err := checkIsLoggedIn(session); err != nil {
		return err
	}

	return nil
}

// checkConnectionStatus 检查连接状态
func checkConnectionStatus(session *sapgui.GuiSession) error {
	// 检查会话是否仍然连接
	info, err := session.Info()
	if err != nil {
		return fmt.Errorf("failed to get session info: %v", err)
	}
	defer info.Release()

	// 检查连接是否有效
	transaction := info.Transaction()

	// 如果事务为空或包含错误信息，可能登录失败
	if transaction == "" {
		// 检查是否在登录屏幕
		if isLoginScreen(session) {
			return fmt.Errorf("still on login screen - credentials may be invalid")
		}
	}

	return nil
}

// checkStatusBarErrors 检查状态栏错误信息
// 参考 Python 代码中的 has_in_text('logon)') 检查
func checkStatusBarErrors(session *sapgui.GuiSession) error {
	component, err := session.FindById("wnd[0]/sbar")
	if err != nil {
		slog.Debug("status bar not available during login verification", "error", err)
		return nil
	}
	defer component.Release()

	statusbar := &sapgui.GuiStatusbar{
		GuiVComponent: sapgui.GuiVComponent{
			GuiComponent: *component,
		},
	}

	messageType, err := statusbar.MessageType()
	if err != nil {
		slog.Debug("status bar MessageType not available during login verification", "error", err)
	}
	if messageType == "E" || messageType == "A" {
		messageText, textErr := statusbar.Text()
		if textErr != nil {
			return fmt.Errorf("login error detected in status bar with message type %s", messageType)
		}
		return fmt.Errorf("login error detected in status bar: %s", messageText)
	}

	messageText, err := statusbar.Text()
	if err != nil {
		slog.Debug("status bar text not available during login verification", "error", err)
		return nil
	}

	// 检查常见的登录错误信息
	errorKeywords := []string{
		"logon)",
		"incorrect",
		"invalid",
		"wrong",
		"failed",
		"error",
		"password",
	}

	messageTextLower := strings.ToLower(messageText)
	for _, keyword := range errorKeywords {
		if strings.Contains(messageTextLower, keyword) {
			return fmt.Errorf("login error detected in status bar: %s", messageText)
		}
	}

	return nil
}

// isLoginScreen 检查是否在登录屏幕
func isLoginScreen(session *sapgui.GuiSession) bool {
	// 尝试查找登录屏幕的元素
	loginFields := []string{
		"wnd[0]/usr/txtRSYST-BNAME",
		"wnd[0]/usr/pwdRSYST-BCODE",
	}

	for _, fieldID := range loginFields {
		_, err := session.GetFieldValue(fieldID)
		if err == nil {
			return true
		}
	}
	return false
}

// checkIsLoggedIn 检查会话是否已登录（辅助函数）
func checkIsLoggedIn(session *sapgui.GuiSession) error {
	// 检查用户名是否不为空
	info, err := session.Info()
	if err != nil {
		return fmt.Errorf("failed to get session info: %v", err)
	}
	defer info.Release()

	user := info.User()
	if user == "" {
		return fmt.Errorf("session is not logged in - no user")
	}

	// 检查是否不在登录屏幕
	if isLoginScreen(session) {
		return fmt.Errorf("session is not logged in - still on login screen")
	}

	return nil
}

// handlePostLoginPopups 处理登录后可能出现的弹窗
func handlePostLoginPopups(session *sapgui.GuiSession) error {
	const maxPopupChecks = 5
	const popupCheckDelay = 500 * time.Millisecond

	for i := 0; i < maxPopupChecks; i++ {
		time.Sleep(popupCheckDelay)

		// 直接调用新函数，不再通过 pipe
		if err := handlePostLoginPopup(session); err != nil {
			if strings.Contains(err.Error(), "no popup") {
				break // 正常退出
			}
			return err
		}
	}

	return nil
}

// LoginToSapHandler 登录到 SAP 系统（手动登录）
func (s *Server) LoginToSapHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	system := request.GetString("system", "")
	client := request.GetString("client", "")
	user := request.GetString("user", "")
	password := request.GetString("password", "")
	language := request.GetString("language", "EN")

	if client == "" || user == "" || password == "" {
		missingParams := []string{}
		if client == "" {
			missingParams = append(missingParams, "client")
		}
		if user == "" {
			missingParams = append(missingParams, "user")
		}
		if password == "" {
			missingParams = append(missingParams, "password")
		}

		return ErrorResponse("Missing required parameters: %v. The login_to_sap tool requires client, user, and password. Use open_sap_logon_pad with auto_login=true for automatic login.", missingParams)
	}
	if isMaskedPassword(password) {
		return JSONResponse(map[string]interface{}{
			"success":          false,
			"business_success": false,
			"verified":         true,
			"operation_state":  "blocked",
			"wait_state":       "masked_password_rejected",
			"error_code":       "masked_password_rejected",
			"system":           system,
			"message":          "login_to_sap rejected a masked password. Password values such as ****** from get_system_search are not usable credentials.",
			"recovery_hint":    "For Source='config' systems, call open_sap_logon_pad with auto_login=true and system=<Sid>. Use login_to_sap only when the user explicitly provides the real password.",
		})
	}

	params := resolveManualLoginParams(system, client, user, password, language)
	return s.loginWithWorker(ctx, request, params)
}

func isMaskedPassword(password string) bool {
	password = strings.TrimSpace(password)
	if password == "" {
		return false
	}
	for _, r := range password {
		if r != '*' {
			return false
		}
	}
	return true
}

func resolveManualLoginParams(system, client, user, password, language string) loginParams {
	params := resolveLoginParams(system, client, user, password, language)
	params.User = user
	params.Password = password
	params.Client = client
	params.UsingConfig = false
	if strings.TrimSpace(language) != "" {
		params.Language = language
	}
	return params
}

func (s *Server) loginWithWorker(ctx context.Context, request mcp.CallToolRequest, params loginParams) (*mcp.CallToolResult, error) {
	result, err := s.callReadWorker(ctx, request, "session-login", "session", "login", map[string]interface{}{
		"system":       params.System,
		"conn_str":     params.ConnStr,
		"client":       params.Client,
		"user":         params.User,
		"password":     params.Password,
		"language":     params.Language,
		"using_config": params.UsingConfig,
	})
	if err != nil {
		return ErrorResponse("Login failed: %v", err)
	}
	if result == nil {
		return ErrorResponse("Login failed: worker returned no result")
	}
	structured, ok := result.StructuredContent.(map[string]interface{})
	if !ok || structured == nil {
		return ErrorResponse("Login failed: worker returned an invalid structured result")
	}
	success, _ := structured["success"].(bool)
	if !success {
		return result, nil
	}
	sessionID := canonicalSessionIDInput(firstStringField(structured, "session_id"))
	if sessionID == "" {
		return ErrorResponse("Login failed: worker response did not include a stable session_id")
	}

	// Immediate registration: auto_login is the fastest source (~0ms after login completes)
	defaultSessionManager.registerSession(sessionID, "auto_login", map[string]interface{}{
		"system": params.System,
		"user":   params.User,
		"client": params.Client,
	})

	// The bootstrap worker is not bound to the returned canonical session, so warm
	// the session worker used by subsequent operations.
	prewarmWorker(sessionID)
	prewarmWatcher() // 登录成功后预热常驻 watcher（SAP 已运行，事件 sink 能 advise）
	return result, nil
}

// SessionManageHandler handles session-level operations.
// action: "list" | "create"
func (s *Server) SessionManageHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	action, err := request.RequireString("action")
	if err != nil {
		return ErrorResponse("action is required: %v", err)
	}
	switch action {
	case "list":
		// Registry-backed list (Task 14): read directly from sessionStates instead of
		// dispatching a worker round-trip. The registry is kept current by three sources:
		// auto_login (immediate), com_enumeration (busy polling), and event_watcher
		// (pipe push). listKnownSessions returns KnownSessionInfo entries that already
		// carry source/system/user/client/busy metadata, so no COM call is needed here.
		sessions := s.sessionManager.listKnownSessions()
		return JSONResponse(map[string]interface{}{
			"sessions": sessions,
			"count":    len(sessions),
		})
	case "create":
		if _, err := requireExplicitSessionID(request); err != nil {
			return ErrorResponse("session_id is required for action=%s", action)
		}
		return s.callReadWorker(ctx, request, "session-"+action, "session", action, nil)
	}
	return ErrorResponse("Invalid action '%s'. Valid: list, create", action)
}
