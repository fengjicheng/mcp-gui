//go:build windows
// +build windows

package utils

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/go-ole/go-ole"
)

// COM 错误处理和格式化函数
// 本文件包含用于识别、分类和格式化 COM 错误的辅助函数。

// isOleError 判断错误链中是否包含 go-ole 的 OleError。
func isOleError(err error) (*ole.OleError, bool) {
	if err == nil {
		return nil, false
	}
	var oleErr *ole.OleError
	if errors.As(err, &oleErr) {
		return oleErr, true
	}
	return nil, false
}

// formatError 为 COM 操作错误附加操作名和 HRESULT 详情。
func formatError(operation string, err error) error {
	if err == nil {
		return nil
	}
	if oleErr, ok := isOleError(err); ok {
		detail := fmt.Sprintf(" [HRESULT: 0x%08X", oleErr.Code())
		if desc := oleErr.Description(); desc != "" {
			detail += fmt.Sprintf(", Description: %s", desc)
		}
		detail += "]"
		return fmt.Errorf("%s failed: %w%s", operation, err, detail)
	}
	return fmt.Errorf("%s failed: %w", operation, err)
}

// logCOMPhase 记录 COM 调用阶段，失败阶段使用 warn，其余使用 debug。
func logCOMPhase(operation, member, target, phase, status string, err error) {
	attrs := []interface{}{
		"operation", operation,
		"member", member,
		"target", target,
		"phase", phase,
		"status", status,
	}
	if err != nil {
		attrs = append(attrs, "error", err)
		slog.Warn("ComManager COM phase failed", attrs...)
		return
	}
	slog.Debug("ComManager COM phase", attrs...)
}

// describeCOMTarget 返回 COM 调用目标的日志摘要。
// 对 locator 只输出定位元数据，不解析 COM 对象。
func describeCOMTarget(target interface{}) string {
	switch typed := target.(type) {
	case nil:
		return "<nil>"
	case *ole.IDispatch:
		if typed == nil {
			return "*ole.IDispatch(nil)"
		}
		return fmt.Sprintf("*ole.IDispatch(%p)", typed)
	case *ComLocator:
		return describeComLocator(typed)
	default:
		return fmt.Sprintf("%T", target)
	}
}

// describeComLocator 返回 locator 链路的日志摘要。
func describeComLocator(ref *ComLocator) string {
	if ref == nil {
		return "*ComLocator(nil)"
	}
	if ref.id != "" {
		return "locator:id=" + ref.id
	}
	if ref.property != "" {
		return "locator:property=" + ref.property + " parent=" + describeComLocator(ref.parent)
	}
	if ref.method != "" {
		return fmt.Sprintf("locator:method=%s args=%d parent=%s", ref.method, len(ref.args), describeComLocator(ref.parent))
	}
	return "locator:empty"
}
