package handle

import (
	"fmt"
	"log/slog"
	"sap-gui-mcp/sapgui"
	"strings"
	"time"
)

// SecurityDialogResult 安全对话框处理结果
type SecurityDialogResult struct {
	Found      bool   // 是否发现对话框
	Dismissed  bool   // 是否成功关闭
	WindowType string // 窗口类型
	Title      string // 对话框标题
	WaitedMs   int64  // 等待时长（毫秒）
	Error      error  // 错误信息
}

// WaitAndDismissSecurityDialog 等待并关闭 SAP GUI 安全对话框
// 最多等待 maxWaitMs 毫秒，如果对话框出现则尝试关闭
func WaitAndDismissSecurityDialog(session *sapgui.GuiSession, maxWaitMs int) SecurityDialogResult {
	result := SecurityDialogResult{
		Found:     false,
		Dismissed: false,
	}

	if maxWaitMs <= 0 {
		maxWaitMs = 3000 // 默认 3 秒
	}

	maxWait := time.Duration(maxWaitMs) * time.Millisecond
	checkInterval := 200 * time.Millisecond
	startTime := time.Now()

	slog.Debug("WaitAndDismissSecurityDialog started",
		"max_wait_ms", maxWaitMs,
		"check_interval_ms", checkInterval.Milliseconds(),
	)

	checkCount := 0
	dialogDetectedOnce := false
	for time.Since(startTime) < maxWait {
		time.Sleep(checkInterval)
		checkCount++

		// 尝试查找模态窗口 wnd[1]
		windowComponent, err := session.FindById("wnd[1]")
		if err != nil {
			// 对话框还未出现或已经关闭
			slog.Debug("WaitAndDismissSecurityDialog check iteration - no wnd[1] found",
				"check_count", checkCount,
				"elapsed_ms", time.Since(startTime).Milliseconds(),
				"error", err.Error(),
			)
			// 如果之前检测到过对话框，现在找不到了，说明已关闭
			if dialogDetectedOnce {
				result.Dismissed = true
				slog.Info("Security dialog dismissed successfully (verified by absence)",
					"title", result.Title,
					"total_time_ms", time.Since(startTime).Milliseconds(),
				)
				return result
			}
			continue
		}

		// 立即获取窗口信息后释放，避免资源泄漏
		windowType := windowComponent.Type()
		windowID := observableComponentID(windowComponent)
		modalWindow := sapgui.NewGuiModalWindowFromComponent(windowComponent)
		windowTitle, _ := modalWindow.Title()
		windowComponent.Release()

		// 首次检测到对话框
		if !dialogDetectedOnce {
			result.Found = true
			result.WaitedMs = time.Since(startTime).Milliseconds()
			result.WindowType = windowType
			result.Title = windowTitle
			dialogDetectedOnce = true

			slog.Info("Worker detected modal dialog",
				"check_count", checkCount,
				"window_id", windowID,
				"window_type", result.WindowType,
				"title", result.Title,
				"waited_ms", result.WaitedMs,
			)
		}

		// 判断是否为安全对话框（根据标题关键字或窗口类型）
		titleLower := strings.ToLower(windowTitle)
		hasSecurity := strings.Contains(titleLower, "security")
		hasAnquan := strings.Contains(titleLower, "安全")
		hasSicherheit := strings.Contains(titleLower, "sicherheit")
		hasWarning := strings.Contains(titleLower, "warning")
		hasJingGao := strings.Contains(titleLower, "警告")
		hasConfirm := strings.Contains(titleLower, "confirm")
		hasQueRen := strings.Contains(titleLower, "确认")
		hasInformation := strings.Contains(titleLower, "information")
		hasXinXi := strings.Contains(titleLower, "信息")
		isModalWindow := windowType == "GuiModalWindow"

		// 放宽匹配条件：任何模态窗口或包含关键字的对话框都尝试处理
		isSecurityDialog := hasSecurity || hasAnquan || hasSicherheit ||
			hasWarning || hasJingGao || hasConfirm || hasQueRen ||
			hasInformation || hasXinXi || isModalWindow

		slog.Debug("WaitAndDismissSecurityDialog dialog type check",
			"title", windowTitle,
			"window_type", windowType,
			"has_security_keyword", hasSecurity,
			"has_anquan_keyword", hasAnquan,
			"has_sicherheit_keyword", hasSicherheit,
			"has_warning_keyword", hasWarning,
			"has_jinggao_keyword", hasJingGao,
			"has_confirm_keyword", hasConfirm,
			"has_queren_keyword", hasQueRen,
			"has_information_keyword", hasInformation,
			"has_xinxi_keyword", hasXinXi,
			"is_modal_window", isModalWindow,
			"is_security_dialog", isSecurityDialog,
		)

		if !isSecurityDialog {
			result.Error = fmt.Errorf("found modal window but not a recognized security dialog: type=%s, title=%s", windowType, windowTitle)
			slog.Warn("WaitAndDismissSecurityDialog rejected non-security dialog",
				"window_type", windowType,
				"title", windowTitle,
			)
			return result
		}

		// 尝试按下第一个按钮（通常是"确定"或"允许"）
		// 尝试多个可能的按钮 ID
		buttonIDs := []string{
			"wnd[1]/tbar[0]/btn[0]",      // 标准确定按钮
			"wnd[1]/usr/btnSPOP-OPTION1", // POPUP 对话框的按钮1
			"wnd[1]/usr/btn[0]",          // 用户区按钮0
			"wnd[1]/usr/btn[1]",          // 用户区按钮1（可能是"是"）
			"wnd[1]/tbar[0]/btn[1]",      // 工具栏按钮1
		}

		buttonPressed := false
		var lastButtonError error
		for _, btnID := range buttonIDs {
			slog.Debug("WaitAndDismissSecurityDialog trying button",
				"button_id", btnID,
			)
			buttonComponent, err := session.FindById(btnID)
			if err != nil {
				lastButtonError = err
				slog.Debug("WaitAndDismissSecurityDialog button not found",
					"button_id", btnID,
					"error", err.Error(),
				)
				continue
			}
			button := sapgui.NewGuiButtonFromComponent(buttonComponent)
			pressErr := button.Press()
			button.Release()

			if pressErr == nil {
				buttonPressed = true
				slog.Info("Worker pressed dialog button", "button_id", btnID, "check_count", checkCount)
				break
			} else {
				lastButtonError = pressErr
				slog.Debug("WaitAndDismissSecurityDialog button press failed",
					"button_id", btnID,
					"error", pressErr.Error(),
				)
			}
		}

		if !buttonPressed {
			slog.Warn("WaitAndDismissSecurityDialog failed to press any button on this attempt",
				"tried_buttons", buttonIDs,
				"last_error", lastButtonError,
				"check_count", checkCount,
				"will_retry", true,
			)
			// 不要立即返回，继续循环重试
			continue
		}

		// 按钮按下成功，等待一小段时间让对话框响应
		slog.Debug("WaitAndDismissSecurityDialog waiting for dialog to close", "wait_ms", 300)
		time.Sleep(300 * time.Millisecond)

		// 下一次循环会检查对话框是否已关闭
		// 如果关闭了，dialogDetectedOnce=true 且 FindById 失败会返回成功
		// 如果没关闭，继续循环重试
	}

	// 超时后最后检查一次
	slog.Debug("WaitAndDismissSecurityDialog timeout reached, performing final check",
		"total_checks", checkCount,
		"max_wait_ms", maxWaitMs,
		"actual_wait_ms", time.Since(startTime).Milliseconds(),
	)

	windowComponent, err := session.FindById("wnd[1]")
	if err == nil {
		finalType := windowComponent.Type()
		modalWindow := sapgui.NewGuiModalWindowFromComponent(windowComponent)
		finalTitle, _ := modalWindow.Title()
		windowComponent.Release()
		result.Found = true
		result.Error = fmt.Errorf("security dialog detected but not automatically dismissed within %dms; manual intervention may be required", maxWaitMs)
		slog.Warn("WaitAndDismissSecurityDialog timeout with dialog still present",
			"final_title", finalTitle,
			"final_type", finalType,
			"max_wait_ms", maxWaitMs,
		)
		return result
	}

	// 在等待期间没有发现对话框，这是正常情况
	slog.Debug("No security dialog detected during wait period",
		"total_checks", checkCount,
		"waited_ms", maxWaitMs,
	)
	return result
}
