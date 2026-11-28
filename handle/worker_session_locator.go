package handle

import (
	"errors"
	"strings"

	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

// newWorkerGuiSession 是 worker 侧唯一的 app-relative session locator 拼装点。
// 它接收请求绑定的 COM 执行上下文与 canonical session ref，返回现有的
// GuiSession wrapper。
//
// 该 helper 不解析或改写 connection/session index，不缓存 locator，也不改变
// wrapper 的 Release 责任；调用方的引用所有权与原先逐处拼装时完全一致。
func newWorkerGuiSession(execution *utils.ComExecutionContext, ref string) (*sapgui.GuiSession, error) {
	if execution == nil || execution.Context == nil {
		return nil, errors.New("worker request is missing COM execution context")
	}
	ref = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ref), "/app/"))
	if ref == "" {
		return nil, errors.New("worker session reference is empty")
	}
	locator := utils.NewComLocatorByIDWithContext("/app/"+ref, execution)
	session := sapgui.NewGuiSessionFromRef(locator)
	if session == nil {
		return nil, errors.New("worker session locator could not be wrapped")
	}
	return session, nil
}
