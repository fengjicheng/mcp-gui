package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiDialogShell 对话框Shell
// GuiDialogShell extends GuiVContainer
// 类型前缀: shell
// 表示SAP GUI中的对话框窗口，支持关闭操作
// 文件位置: sapgui/GuiDialogShell.go
type GuiDialogShell struct {
	GuiVContainer
}

// Close 关闭对话框
// 对应SAP GUI API: Close
// 功能说明: 关闭当前对话框窗口
// 错误处理: 如果COM调用失败，返回详细错误信息
func (s *GuiDialogShell) Close() error {
	err := utils.CallVoidMethod(s.comObj, "Close")
	if err != nil {
		return fmt.Errorf("关闭对话框失败: %w", err)
	}
	return nil
}

// Title 获取对话框标题
// 对应SAP GUI API: Title属性
// 返回类型: string
// 功能说明: 获取对话框窗口的标题文本
// 错误处理: 如果COM对象为nil或属性获取失败，返回空字符串
func (s *GuiDialogShell) Title() string {
	result, err := utils.GetPropertyValue(s.comObj, "Title")
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(result)
}
