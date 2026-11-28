package handle

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"sap-gui-mcp/config"
	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

// login_session.go - 登录会话管理
// 职责：字段填充、提交、登录完成检测、登录后弹窗处理

// ============================================================================
// 字段填充
// ============================================================================

// setFieldText 设置字段文本（使用 sapgui 封装）
func setFieldText(session *sapgui.GuiSession, fieldID, value string) error {
	if value == "" {
		return nil // 空值跳过
	}

	comp, err := session.FindById(fieldID)
	if err != nil {
		return fmt.Errorf("字段 %s 不存在: %w", fieldID, err)
	}
	defer comp.Release()

	// 根据字段 ID 判断类型
	if strings.Contains(fieldID, "pwdPassword") {
		pwdField := sapgui.NewGuiPasswordFieldFromComponent(comp)
		defer pwdField.Release()
		return pwdField.SetText(value)
	}

	txtField := sapgui.NewGuiTextFieldFromComponent(comp)
	defer txtField.Release()
	return txtField.SetText(value)
}

// setLoginFieldsBatch 批量设置登录字段
func setLoginFieldsBatch(session *sapgui.GuiSession, cfg *config.Config) error {
	system := cfg.SapSystem[0]
	fields := map[string]string{
		"wnd[0]/usr/txtRSYST-MANDT": system.Mandt,
		"wnd[0]/usr/txtRSYST-BNAME": system.User,
		"wnd[0]/usr/pwdRSYST-BCODE": system.Password,
		"wnd[0]/usr/txtRSYST-LANGU": system.Language,
	}

	for fieldID, value := range fields {
		if err := setFieldText(session, fieldID, value); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================================
// 组件查找
// ============================================================================

// matchesTypeAndText 检查组件是否匹配类型和文本
func matchesTypeAndText(comp *sapgui.GuiComponent, typ string, candidates []string) bool {
	if comp.Type() != typ {
		return false
	}

	// 转换为 GuiVComponent 以访问 Text 和 Tooltip
	vcomp := comp.AsGuiVComponent()
	if vcomp == nil {
		return false
	}
	defer vcomp.Release()

	text, _ := vcomp.Text()
	tooltip, _ := vcomp.Tooltip()
	textLower := strings.ToLower(text)
	tooltipLower := strings.ToLower(tooltip)

	for _, candidate := range candidates {
		lower := strings.ToLower(candidate)
		if strings.Contains(textLower, lower) || strings.Contains(tooltipLower, lower) {
			return true
		}
	}

	return false
}

// findComponentByTypeAndText 按类型和文本查找组件（使用 sapgui 封装替代 BFS）
func findComponentByTypeAndText(container *sapgui.GuiContainer, typ string, candidates []string) (*sapgui.GuiComponent, error) {
	// 获取所有子组件（递归）
	children, err := container.GetAllChildren(true)
	if err != nil {
		return nil, fmt.Errorf("获取子组件失败: %w", err)
	}

	// 保持 120 节点扫描上限作为安全保护
	maxScan := 120
	if len(children) > maxScan {
		children = children[:maxScan]
	}

	// 线性搜索匹配组件
	var match *sapgui.GuiComponent
	for _, child := range children {
		if match == nil && matchesTypeAndText(child, typ, candidates) {
			match = child
		} else {
			child.Release()
		}
	}
	if match == nil {
		return nil, fmt.Errorf("未找到类型 %s 包含文本 %v 的组件", typ, candidates)
	}
	return match, nil
}

// ============================================================================
// 弹窗处理
// ============================================================================

// loginPopupCandidates 登录后弹窗确认按钮的候选文本
var loginPopupCandidates = []string{"继续", "continue", "确定", "ok"}

// popupPresent 检测 wnd[1] 弹窗是否存在，返回是否存在与窗口标题
func popupPresent(session *sapgui.GuiSession) (bool, string) {
	window, err := session.FindById("wnd[1]")
	if err != nil {
		return false, ""
	}
	defer window.Release()

	mainWindow := sapgui.NewGuiMainWindowFromComponent(window)
	defer mainWindow.Release()

	vcomp := mainWindow.AsGuiVComponent()
	if vcomp == nil {
		return true, ""
	}
	defer vcomp.Release()

	title, _ := vcomp.Text()
	return true, title
}

// dismissLoginPopup 在 wnd[1] 弹窗中查找并点击确认按钮以关闭弹窗
// 替代旧 dismissModalPopup 的盲发 Enter，改用按钮 Press 更可靠
func dismissLoginPopup(session *sapgui.GuiSession) error {
	window, err := session.FindById("wnd[1]")
	if err != nil {
		return err
	}
	defer window.Release()

	mainWindow := sapgui.NewGuiMainWindowFromComponent(window)
	defer mainWindow.Release()

	container := mainWindow.AsGuiContainer()
	if container == nil {
		return fmt.Errorf("无法转换为 GuiContainer")
	}
	defer container.Release()

	comp, err := findComponentByTypeAndText(container, "GuiButton", loginPopupCandidates)
	if err != nil {
		return err
	}
	defer comp.Release()

	button := sapgui.NewGuiButtonFromComponent(comp)
	defer button.Release()

	return button.Press()
}

// ============================================================================
// 登录完成检测
// ============================================================================

// loginCompleted 判定登录是否完成
// 完成：事务码非空且非 S000（已离开登录屏幕），或登录用户名字段已消失
func loginCompleted(session *sapgui.GuiSession) (string, bool) {
	if info, err := session.Info(); err == nil {
		transaction := info.Transaction()
		info.Release()
		if transaction != "" && transaction != "S000" {
			return transaction, true
		}
	}

	// 登录用户名字段消失即视为已离开登录屏幕
	if _, err := session.FindById("wnd[0]/usr/txtRSYST-BNAME"); err != nil {
		transaction := ""
		if info2, err2 := session.Info(); err2 == nil {
			transaction = info2.Transaction()
			info2.Release()
		}
		return transaction, true
	}

	return "", false
}

// handlePostLoginPopup 处理登录后可能出现的弹窗（30秒超时）
// worker robust 登录路径在 canonical session 建立后使用
func handlePostLoginPopup(session *sapgui.GuiSession) error {
	maxWait := 30 * time.Second
	startTime := time.Now()

	for time.Since(startTime) < maxWait {
		busy, err := session.Busy()
		if err != nil {
			return fmt.Errorf("检查 session busy 失败: %w", err)
		}

		if !busy {
			// 关闭 wnd[1] 弹窗（无弹窗或无法识别则忽略，连续弹窗由循环逐轮关闭）
			_ = dismissLoginPopup(session)

			// 再次检查是否还忙碌
			busy, err = session.Busy()
			if err == nil && !busy {
				return nil // 登录完成
			}
		}

		time.Sleep(300 * time.Millisecond)
	}

	return fmt.Errorf("等待登录完成超时（30秒）")
}

// ============================================================================
// 登录提交
// ============================================================================

// sendLoginEnter 发送回车键提交登录
func sendLoginEnter(session *sapgui.GuiSession) error {
	window, err := session.FindById("wnd[0]")
	if err != nil {
		return err
	}
	defer window.Release()
	if frame := window.AsGuiFrameWindow(); frame != nil {
		return frame.SendVKey(0)
	}
	return fmt.Errorf("wnd[0] is not a GuiFrameWindow (type: %s)", window.Type())
}

// ============================================================================
// worker 侧入口
// ============================================================================

// handlePostLoginPopupWorker Worker 侧处理登录后弹窗（用于 pipe worker）
func handlePostLoginPopupWorker(req pipeWorkerRequest) (map[string]interface{}, error) {
	start := time.Now()
	data := map[string]interface{}{
		"handled":    false,
		"popup_type": "none",
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, fmt.Errorf("定位会话失败: %w", err)
	}
	defer session.Release()

	present, title := popupPresent(session)
	if !present {
		data["message"] = "no popup window"
		data["elapsed_ms"] = time.Since(start).Milliseconds()
		return data, nil
	}

	data["window_id"] = "wnd[1]"
	data["title"] = title
	titleLower := strings.ToLower(title)

	// 处理安全弹窗
	if strings.Contains(titleLower, "sap gui") && (strings.Contains(titleLower, "security") || strings.Contains(titleLower, "安全")) {
		if err := dismissLoginPopup(session); err == nil {
			data["handled"] = true
			data["popup_type"] = "security"
			data["elapsed_ms"] = time.Since(start).Milliseconds()
			return data, nil
		}
	}

	// 处理多重登录弹窗（不依赖标题，直接尝试关闭）
	if err := dismissLoginPopup(session); err == nil {
		data["handled"] = true
		data["popup_type"] = "multi_login"
		data["elapsed_ms"] = time.Since(start).Milliseconds()
		return data, nil
	}

	// 处理版权/信息弹窗
	if strings.Contains(titleLower, "copyright") || strings.Contains(titleLower, "information") {
		if err := dismissLoginPopup(session); err == nil {
			data["handled"] = true
			if strings.Contains(titleLower, "copyright") {
				data["popup_type"] = "copyright"
			} else {
				data["popup_type"] = "information"
			}
			data["elapsed_ms"] = time.Since(start).Milliseconds()
			return data, nil
		}
	}

	data["message"] = "popup was not recognized"
	data["elapsed_ms"] = time.Since(start).Milliseconds()
	return data, nil
}

// submitLoginWorker Worker 侧登录提交函数（用于 pipe worker）
func submitLoginWorker(req pipeWorkerRequest, client, user, password, lang string) (map[string]interface{}, error) {
	start := time.Now()

	// 创建临时配置
	cfg := &config.Config{
		SapSystem: []config.SapSystem{
			{
				Mandt:    client,
				User:     user,
				Password: password,
				Language: lang,
			},
		},
	}

	// 获取 session 对象
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, fmt.Errorf("定位会话失败: %w", err)
	}
	defer session.Release()

	// 填充登录字段
	if err := setLoginFieldsBatch(session, cfg); err != nil {
		return nil, fmt.Errorf("填充登录字段失败: %w", err)
	}

	// 发送回车提交
	if err := sendLoginEnter(session); err != nil {
		return nil, fmt.Errorf("提交登录失败: %w", err)
	}

	// 等待登录完成（最多 30 秒）
	timeout := time.After(30 * time.Second)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	result := map[string]interface{}{
		"session_id": resolvedRef,
		"submitted":  true,
	}

	for {
		select {
		case <-timeout:
			return nil, fmt.Errorf("等待登录完成超时（30秒）")
		case <-ticker.C:
			// 先关闭弹窗（Copyright/多重登录等），避免遮挡登录完成判定
			if present, title := popupPresent(session); present {
				if err := dismissLoginPopup(session); err != nil {
					result["modal"] = map[string]interface{}{
						"title":   title,
						"handled": false,
					}
					return result, fmt.Errorf("登录被弹窗阻挡: %s", title)
				}
				continue
			}
			// 判定登录是否完成
			if tx, done := loginCompleted(session); done {
				result["login_complete"] = true
				result["transaction"] = tx
				result["elapsed_ms"] = time.Since(start).Milliseconds()
				return result, nil
			}
		}
	}
}

// ============================================================================
// worker 登录 bootstrap（performRobustLogin 调用）
// ============================================================================

// performBasicLoginInternal 内部函数：执行基本登录流程（返回 session 对象）
// 用于 worker 侧尚无 canonical session locator 的登录 bootstrap
func performBasicLoginInternal(app *sapgui.GuiApplication, connStr string, cfg *config.Config, execution *utils.ComExecutionContext) (*sapgui.GuiSession, error) {
	// 设置应用选项
	if err := app.AllowSystemMessagesSet(true); err != nil {
		// 非致命错误，仅记录
	}
	if err := app.HistoryEnabledSet(true); err != nil {
		// 非致命错误，仅记录
	}

	// 打开连接（白名单操作）
	var conn *sapgui.GuiConnection
	var err error
	trimmedConnStr := strings.TrimSpace(connStr)
	if utils.IsSAPConnectionStringValid(trimmedConnStr) {
		conn, err = app.OpenConnectionByConnectionString(trimmedConnStr, true, false)
	} else {
		conn, err = app.OpenConnection(connStr, true, false)
	}
	if err != nil {
		return nil, fmt.Errorf("打开连接失败: %w", err)
	}
	defer conn.Release()

	// 等待登录会话出现
	// 使用固定的 10 秒超时（而非 pipeWorkerRequestTimeout 的 25 秒），
	// 以确保在总超时前有足够的时间返回错误响应。
	// 余量：25 - 10 = 15 秒，用于错误处理和响应序列化。
	loginWaitTimeout := 10 * time.Second
	slog.Info("Waiting for SAP login session", "timeout", loginWaitTimeout, "connection", connStr)
	session, err := waitForLoginSessionFromConn(conn, loginWaitTimeout, execution)
	if err != nil {
		return nil, err
	}

	// 填充登录字段
	if err := setLoginFieldsBatch(session, cfg); err != nil {
		session.Release()
		return nil, fmt.Errorf("填充登录字段失败: %w", err)
	}

	// 发送回车提交
	if err := sendLoginEnter(session); err != nil {
		session.Release()
		return nil, fmt.Errorf("提交登录失败: %w", err)
	}

	return session, nil
}

// waitForLoginSessionFromConn 从连接等待登录会话出现
func waitForLoginSessionFromConn(conn *sapgui.GuiConnection, timeout time.Duration, execution *utils.ComExecutionContext) (*sapgui.GuiSession, error) {
	if execution == nil || execution.Context == nil {
		return nil, errors.New("worker request is missing COM execution context")
	}
	deadline := time.Now().Add(timeout)
	var lastErr error

	for time.Now().Before(deadline) {
		sessions, err := conn.Sessions()
		if err != nil {
			lastErr = err
			time.Sleep(300 * time.Millisecond)
			continue
		}

		sessionCount, countErr := sessions.Count()
		if countErr != nil {
			sessions.Release()
			lastErr = fmt.Errorf("count login sessions: %w", countErr)
			time.Sleep(300 * time.Millisecond)
			continue
		}

		if sessionCount == 0 {
			sessions.Release()
			lastErr = fmt.Errorf("连接中无会话")
			time.Sleep(300 * time.Millisecond)
			continue
		}

		sessComp, err := sessions.ElementAt(0)
		sessions.Release()
		if err != nil {
			lastErr = err
			time.Sleep(300 * time.Millisecond)
			continue
		}

		discoveredSession := sapgui.NewGuiSessionFromRef(sessComp.Ref())
		sessComp.Release()
		if discoveredSession == nil {
			lastErr = errors.New("login session has no COM locator")
			time.Sleep(300 * time.Millisecond)
			continue
		}
		rawID, idErr := discoveredSession.Id()
		ref := sessionIDFromID(rawID)
		discoveredSession.Release()
		if idErr != nil {
			lastErr = fmt.Errorf("read login session id: %w", idErr)
			continue
		}
		if ref == "" {
			lastErr = errors.New("login session has no canonical id")
			time.Sleep(300 * time.Millisecond)
			continue
		}
		session, sessionErr := newWorkerGuiSession(execution, ref)
		if sessionErr != nil {
			lastErr = sessionErr
			time.Sleep(300 * time.Millisecond)
			continue
		}

		// 检查登录字段是否存在
		component, findErr := session.FindById("wnd[0]/usr/txtRSYST-MANDT")
		if findErr == nil {
			component.Release()
			return session, nil
		}

		session.Release()
		lastErr = findErr
		time.Sleep(300 * time.Millisecond)
	}

	if lastErr != nil {
		return nil, fmt.Errorf("登录屏幕未就绪 after %s: %w", timeout, lastErr)
	}
	return nil, fmt.Errorf("登录屏幕未就绪 after %s", timeout)
}
