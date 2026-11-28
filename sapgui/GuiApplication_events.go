package sapgui

import (
	"sap-gui-mcp/utils"

	"github.com/go-ole/go-ole"
)

// EventHandler 接收 SAP GUI Application 级事件回调。
//
// args 按 SAP GUI Scripting API 8.00 PL08 第 2035-2070 行定义为：
//   - CreateSession(Session)：args[0] = *ole.IDispatch
//   - DestroySession(Session)：args[0] = *ole.IDispatch
//   - Error(ErrorId, Desc1, Desc2, Desc3, Desc4)：5 个标量，无 Session
//   - IgnoreSession(SessionMainWindowHandle)：1 个整数，无 Session
//
// Session dispatch 不包装成 *GuiSession，且未经 AddRef，仅在 handler 同步执行期间
// 有效。不得把裸 *ole.IDispatch 或原始 args 切片异步传出；需要保留 dispatch 时，
// handler 必须自行 AddRef 并负责 Release，或先同步读取 Id 等标量再传递。
//
// 硬约束（no-reenter，design D5 / Requirement 5）：handler 在 ComManager STA
// 线程的 Invoke 内同步触发，不得把任务投递回 ComManager，否则同线程死锁。
// 除 no-reenter 与 borrowed dispatch/args 不得逃逸外，本类型不限制同步读取出的
// 标量如何处理；调用方需要自行评估后续操作是否会阻塞 STA。
type EventHandler func(event GuiEventType, args []interface{})

// AdviseEvents 在 ComManager STA 线程内把一个事件 sink 绑定到 ScriptingEngine 的
// outgoing dispinterface，返回连接 cookie。复用 ComManager 缓存的 ScriptingEngine
// （不触发第二次 ROT 绑定，符合 worker-direct-dispatch-organization）。
// sink 的 Invoke 覆盖 CreateSession/DestroySession/Error/IgnoreSession。
//
// 触发后 runSTAWorker 切到消息泵模式（PeekMessage 交错）。handler 不得重入
// ComManager 任务通道（见 EventHandler 约束）。
//
// 合约（F-3，connCP 所有权）：sink.AdviseOn 返回的 sink/cp/cookie 作为一个
// utils.staEventSinkRegistration 交给 ComManager；sapgui 不再持有或释放它们。
func (a *GuiApplication) AdviseEvents(handler EventHandler) (uint32, error) {
	mgr := utils.GetComManager()
	return mgr.ReplaceSTAEventSink(func(engine *ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error) {
		sink := NewGuiEventSink(handler)
		cookie, cp, err := sink.AdviseOn(engine)
		return sink, cp, cookie, err
	})
}

// UnadviseEvents 在 STA 线程内断开 sink 并释放 COM 资源，runSTAWorker 回到无泵模式。
// 实际 cookie 来自 utils.staEventSinkRegistration；形参当前被丢弃，不做一致性校验。
func (a *GuiApplication) UnadviseEvents(cookie uint32) error {
	_ = cookie
	return utils.GetComManager().ClearSTAEventSink()
}
