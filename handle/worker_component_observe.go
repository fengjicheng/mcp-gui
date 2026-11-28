package handle

import (
	"log/slog"

	"sap-gui-mcp/sapgui"
)

// componentTextBestEffort 读取组件的文档化 Text 属性。
// 供 grid、window 与 debugger 快照等 best-effort 观察路径复用：
// 读取失败只记录 Debug 日志并返回空串，不中断调用方的降级逻辑。
func componentTextBestEffort(comp *sapgui.GuiComponent) string {
	if comp == nil {
		return ""
	}
	text, err := sapgui.NewGuiVComponentFromComponent(comp).Text()
	if err != nil {
		slog.Debug("read SAP GUI component text failed", "error", err)
		return ""
	}
	return text
}

// componentTooltipBestEffort 读取组件的文档化 Tooltip 属性，语义同
// componentTextBestEffort。
func componentTooltipBestEffort(comp *sapgui.GuiComponent) string {
	if comp == nil {
		return ""
	}
	tooltip, err := sapgui.NewGuiVComponentFromComponent(comp).Tooltip()
	if err != nil {
		slog.Debug("read SAP GUI component tooltip failed", "error", err)
		return ""
	}
	return tooltip
}
