# 事件 Sink 契约核对表

以下契约无法由编译器验证。逐项阅读所列符号，确认注释与实现一致后再勾选。

| 编号 | 可判真的契约断言 | 文档依据或实测 | 代码符号 | 核对方法 |
|------|------------------|----------------|----------|----------|
| [x] A | `extractDispatchArgs` 返回的 `*ole.IDispatch` 未经 `AddRef`，只在同步 handler 内有效；跨出 handler 前必须自行 `AddRef`，或先读取标量。 | 实测（go-ole `VARIANT.ToIDispatch`） | `sapgui/GuiEventSink.go:extractDispatchArgs` | 确认 dispatch 分支未调用 `AddRef`，且生命周期注释位于该分支旁。 |
| [x] B | CreateSession/DestroySession 各含一个 Session；Error 含 5 个标量且无 Session；IgnoreSession 含 1 个整数且无 Session。 | `sap_gui_scripting_api8.00PL08.txt:2035-2070` | `sapgui/GuiApplication_events.go:EventHandler` | 逐事件对照官方签名与 doc comment 中的 args 形状。 |
| [x] F | `guiSinkAddRef`/`guiSinkRelease` 的计数只满足 COM 返回值契约，不决定 sink 生命周期或释放资源。 | 实测（当前所有权模型） | `sapgui/GuiEventSink.go:guiSinkAddRef`、`guiSinkRelease` | 确认计数变化不触发释放，Go 引用由 `utils.comSTAState.eventSink.sink` 持有。 |
| [x] H | Application 事件 dispid 2002-2005 来自真机实测，不是官方文档给出的事件 dispid。 | 实测 | `sapgui/GuiEventSink.go:guiSinkInvoke` | 确认 switch 前标注实测来源，并禁止从 `GuiEventType` 臆造其他事件 dispid。 |
| [x] I | `UnadviseEvents` 使用 `utils.comSTAState.eventSink.cookie` 断开；其 `cookie` 形参当前被丢弃且不校验。 | 实测（当前所有权模型） | `sapgui/GuiApplication_events.go:UnadviseEvents` | 对照 `ClearSTAEventSink` 与 `_ = cookie`，确认注释未声称 sink 缓存 cookie。 |
| [x] INV-5 | `EventHandler` 在 STA `Invoke` 内不得把任务投递回 ComManager；borrowed dispatch 和原始 args 不得逃逸同步回调。 | 当前 STA 调度架构 | `sapgui/GuiApplication_events.go:EventHandler` | 确认注释只声明 no-reenter 与 borrowed 参数生命周期，不把非阻塞入队写成当前实现保证。 |
