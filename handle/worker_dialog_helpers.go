package handle

import (
	"fmt"
	"log/slog"
	"sap-gui-mcp/sapgui"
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

		// Never auto-accept a modal. Title and position are not sufficient
		// authority to distinguish security, overwrite, commit, delete, or
		// business warnings.
		result.Error = fmt.Errorf("user_action_required: SAP GUI modal %q (%s) must be handled by the user; automation will not press a dialog button", windowTitle, windowType)
		slog.Warn("SAP GUI modal requires user action",
			"window_type", windowType,
			"title", windowTitle,
			"action", dialogAutomationAction(windowTitle),
		)
		return result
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
		result.Error = fmt.Errorf("user_action_required: SAP GUI modal %q (%s) is still present after %dms", finalTitle, finalType, maxWaitMs)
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

// waitForUserDismissedModal polls without pressing any button. The user can
// handle the dialog in SAP GUI while the worker waits; timeout fails closed.
func waitForUserDismissedModal(session *sapgui.GuiSession, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		present, title := popupPresent(session)
		if !present {
			return nil
		}
		slog.Warn("waiting for user to dismiss SAP GUI modal", "title", title, "action", dialogAutomationAction(title))
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("user_action_required: modal was not dismissed before timeout")
}
