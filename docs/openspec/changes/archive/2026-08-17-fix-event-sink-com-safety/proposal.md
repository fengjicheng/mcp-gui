## Why

`sapgui/GuiEventSink.go` 是手写的 IDispatch 事件接收器，用于接收 SAP GUI ScriptingEngine 的 outgoing dispinterface 回调。代码审查发现 9 处 COM 正确性缺陷与契约欠账（编号 A–I）：其中两项（IDispatch 生命周期、事件 sink 重复绑定）在特定调用序列下会导致 use-after-free 与连接点泄漏。

**9 项全部是潜伏问题，没有一项在当前调用路径上活跃发作** —— 唯一的 advise 调用点是 `handle/pipe_worker_windows.go:161`，仅 watcher 角色、进程生命周期内一次；唯一的 handler 经 `utils.SessionIDFromEventArgs` 同步读出字符串，裸 COM 指针从不逃逸。

现在修的理由是：下一个 change 要把 SAP GUI 的 session 级事件（StartRequest / EndRequest / ProgressIndicator / AbapScriptingEvent）接进来，届时需要**多个 sink 同时存在**、需要 sink 绑定到 **GuiSession 的另一个 outgoing IID**、需要**新增 handler**。这三件事会分别踩中 E、C、A 三个潜伏缺陷。先把地基修正，后续接线才不会在错误的前提上叠加。

## What Changes

**正确性修复**

- **E** — 用单个 `staEventSinkRegistration` 聚合 sink、连接点和 cookie，并在绑定到精确 STA state 的事务中先断开旧 registration、再 Advise 并保存新 registration。旧 `Unadvise` 失败时保留完整旧 registration 并拒绝发布新 sink；worker 退出时仍无法断开的 sink 根隔离到进程生命周期，避免 use-after-free。
- **C** — `AdviseOn` 把运行时发现的 outgoing IID 存入 sink，`QueryInterface` 相应接受该 IID。当前仅接受 `IID_IUnknown` / `IID_IDispatch`；按连接点契约 `Advise` 会对 sink 查询该连接点的 IID，现在能工作是依赖 SAP 走 IDispatch 路径这一实现细节。
- **D** — `discoverEventIID` 枚举全部连接点并记录所有候选 IID；发现多于一个时不再静默取第一个。
- **G** — 为 `dispParamsView` 对 `ole.DISPPARAMS` 的布局重解释添加编译期尺寸断言。

**契约修正**（不改变代码行为）

- **A + B** — 重写 `EventHandler` 契约：逐事件写清 args 形状（四个事件签名各不相同），并明确 `*ole.IDispatch` 的生命周期边界 —— 它不经 `AddRef`，仅在 handler 同步执行期内有效，**不得跨出 handler**。当前契约把「入队到非阻塞 channel」笼统列为允许操作，字面允许了 use-after-free 用法。
- **F** — 注明 `guiSinkAddRef` / `guiSinkRelease` 的引用计数仅为满足 COM 返回值契约，不参与生命周期管理（实际生命周期由 `utils.comSTAState.eventSink` 的 Go 引用持有）。
- **H** — 注明事件 dispid 来源是实测而非官方文档。`GuiEventType`（文档 §1.4.3）在全文中只定义、零引用；文档的 dispid 表 `GuiMagicDispIDs`（§1.4.5）只收录属性与方法，无任何事件条目。
- **I** — 修正 `UnadviseEvents` 的注释：sink 自身不缓存 cookie，最终实现使用 `comSTAState` 持有的 registration cookie；同时说明 `cookie` 参数当前被丢弃的事实。

无 **BREAKING** 变更。现有单 sink 流程（watcher 启动 advise → CreateSession / DestroySession 推送）的可观察行为不变。

## Capabilities

### New Capabilities

无。本次不引入任何新能力。

### Modified Capabilities

无。本次是 COM 层正确性修复与契约文档修正，不改变任何已规约的对外行为，因此在 `.openspec.yaml` 中设置 `skip_specs: true`。

此处理与同类归档 change 一致：`2026-08-15-refactor-utils-com-layer` 与 `2026-08-12-enforce-handle-sapgui-boundary` 同为 COM 层改造，均采用 `skip_specs: true`。

## Impact

**涉及文件**

| 文件 | 涉及项 |
|------|--------|
| `sapgui/GuiEventSink.go` | A、C、D、F、G、H |
| `sapgui/GuiApplication_events.go` | A、B、I |
| `utils/com_event_sink_windows.go` | E |
| `utils/commanager.go` | E（`comSTAState` 字段注释） |

**不涉及**：`handle/` 下的调用点。`adviseWorkerEventSink` 与 `SessionIDFromEventArgs` 的现有用法已经符合收紧后的契约，无需改动。

**跨包约束**：sink 对象位于 `sapgui` 包，其连接点与 cookie 的所有权位于 `utils.comSTAState`，两者之间存在既定的 `sapgui → utils` 单向依赖（utils 以 `interface{}` 持有 sink 防 GC）。E 的修复落在 utils 侧，不改变该所有权归属。

**依赖**：`github.com/go-ole/go-ole v1.3.0`。G 的编译期断言会把对该库 `DISPPARAMS` 内存布局的隐含假设显式化，后续升级 go-ole 时若布局变化将在编译期暴露。

**验证边界**：COM 行为无法在无 SAP GUI 的环境中验证。静态门禁为 `go build ./...` / `go fmt ./...` / `go vet ./...`；「advise 仍成功、事件仍能触发」需真机 SAP 验证，记为待验债务。
