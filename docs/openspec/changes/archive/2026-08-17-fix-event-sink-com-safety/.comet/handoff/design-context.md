# Comet Design Handoff

- Change: fix-event-sink-com-safety
- Phase: design
- Mode: compact
- Context hash: 5d3a5a35e130051e5f94281ce7ed0cd78446bd506bf84f168891b97a9d39667a

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## docs/openspec/changes/fix-event-sink-com-safety/proposal.md

- Source: docs/openspec/changes/fix-event-sink-com-safety/proposal.md
- Lines: 1-56
- SHA256: 143d06ad01a3ca117bebcf264db7d34248efbc8375ea5829b03225641478a077

```md
## Why

`sapgui/GuiEventSink.go` 是手写的 IDispatch 事件接收器，用于接收 SAP GUI ScriptingEngine 的 outgoing dispinterface 回调。代码审查发现 9 处 COM 正确性缺陷与契约欠账（编号 A–I）：其中两项（IDispatch 生命周期、事件 sink 重复绑定）在特定调用序列下会导致 use-after-free 与连接点泄漏。

**9 项全部是潜伏问题，没有一项在当前调用路径上活跃发作** —— 唯一的 advise 调用点是 `handle/pipe_worker_windows.go:161`，仅 watcher 角色、进程生命周期内一次；唯一的 handler 经 `utils.SessionIDFromEventArgs` 同步读出字符串，裸 COM 指针从不逃逸。

现在修的理由是：下一个 change 要把 SAP GUI 的 session 级事件（StartRequest / EndRequest / ProgressIndicator / AbapScriptingEvent）接进来，届时需要**多个 sink 同时存在**、需要 sink 绑定到 **GuiSession 的另一个 outgoing IID**、需要**新增 handler**。这三件事会分别踩中 E、C、A 三个潜伏缺陷。先把地基修正，后续接线才不会在错误的前提上叠加。

## What Changes

**正确性修复**

- **E** — `SetSTAEventSink` 覆盖已有 sink 前，先 `Unadvise` + `Release` 旧连接点并记 warn 日志。当前无条件覆盖：旧连接点从不解绑与释放（泄漏），旧 sink 的 Go 引用被丢弃后可被 GC，而旧连接点仍持有其裸指针并会继续 `Invoke`（use-after-free）。
- **C** — `AdviseOn` 把运行时发现的 outgoing IID 存入 sink，`QueryInterface` 相应接受该 IID。当前仅接受 `IID_IUnknown` / `IID_IDispatch`；按连接点契约 `Advise` 会对 sink 查询该连接点的 IID，现在能工作是依赖 SAP 走 IDispatch 路径这一实现细节。
- **D** — `discoverEventIID` 枚举全部连接点并记录所有候选 IID；发现多于一个时不再静默取第一个。
- **G** — 为 `dispParamsView` 对 `ole.DISPPARAMS` 的布局重解释添加编译期尺寸断言。

**契约修正**（不改变代码行为）

- **A + B** — 重写 `EventHandler` 契约：逐事件写清 args 形状（四个事件签名各不相同），并明确 `*ole.IDispatch` 的生命周期边界 —— 它不经 `AddRef`，仅在 handler 同步执行期内有效，**不得跨出 handler**。当前契约把「入队到非阻塞 channel」笼统列为允许操作，字面允许了 use-after-free 用法。
- **F** — 注明 `guiSinkAddRef` / `guiSinkRelease` 的引用计数仅为满足 COM 返回值契约，不参与生命周期管理（实际生命周期由 `utils.comSTAState.eventSink` 的 Go 引用持有）。
- **H** — 注明事件 dispid 来源是实测而非官方文档。`GuiEventType`（文档 §1.4.3）在全文中只定义、零引用；文档的 dispid 表 `GuiMagicDispIDs`（§1.4.5）只收录属性与方法，无任何事件条目。
- **I** — 修正 `UnadviseEvents` 的注释：它声称「使用 sink 内部缓存的 cookie」，但 sink 已移除该字段，实际用的是 `comSTAState.eventCookie`；同时说明 `cookie` 参数当前被丢弃的事实。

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

```

## docs/openspec/changes/fix-event-sink-com-safety/design.md

- Source: docs/openspec/changes/fix-event-sink-com-safety/design.md
- Lines: 1-116
- SHA256: bffa0d4a764ee707705e1d54e80948d79b19d470d8259e229b1443db7ac63621

[TRUNCATED]

```md
## Context

见 proposal.md「Why」。此处只补充影响方案选择的当前状态与约束。

**事件 sink 的现有结构**

```
sapgui/GuiEventSink.go
  GuiEventSink{ lpVtbl, ref, handler }   手写 IDispatch vtable
  AdviseOn(engine)  QI IConnectionPointContainer
                    -> discoverEventIID  运行时枚举，取第一个
                    -> FindConnectionPoint(iid) -> Advise -> (cookie, cp)
                        │
                        └─ 所有权移交给 utils，sink 自身不持有

utils/commanager.go  comSTAState{ eventSink interface{}, eventConnCP, eventCookie, sinkAdvised }
                     单份字段，非集合
```

**三条硬约束**

1. `sapgui → utils` 是既定单向依赖。sink 对象在 sapgui 包，其连接点与 cookie 的所有权在 `utils.comSTAState`；utils 以 `interface{}` 持有 sink 的 Go 引用防 GC。本设计不改变该归属。
2. 所有 sink 回调在 ComManager 的 STA 线程内同步触发（`Invoke` 内），handler 不得重入 ComManager 任务通道。
3. COM 行为无法在无 SAP GUI 的环境中验证。任何"改了之后 Advise 还能不能成功"的问题都只能靠真机确认。

**下一个 change 的三个已知需求**（决定本次取舍方向）

- 多个 sink 同时存在（per-session advise）
- sink 绑定到 GuiSession 的另一个 outgoing IID
- 新增 handler（会重新面对 IDispatch 生命周期问题）

## Goals / Non-Goals

**Goals**

- 消除两处潜伏的内存安全问题（重复绑定的 use-after-free 与连接点泄漏、裸 IDispatch 越界使用）
- 把「靠对方实现细节侥幸成立」的地方改成「按 COM 契约成立」
- 把隐含假设显式化：go-ole 结构体布局、dispid 来源、引用计数语义
- 保持现有单 sink 流程的可观察行为**完全不变**

**Non-Goals**

- 不做 `comSTAState` 的单份 → map 改造（那是下个 change 的功能需求，不是本次的缺陷）
- 不引入 session 级事件的任何 dispid、case 或 advise 逻辑
- 不改动 `handle/` 下的调用点
- 不为 COM 行为补自动化测试（项目约定不以测试为交付门禁）

## Decisions

### D1 — E 的修法：覆盖前清理，而非拒绝，也不改 map

`SetSTAEventSink` 在已有 sink 时，先 `Unadvise` + `Release` 旧连接点、清空旧引用，再写入新值，并记 warn 日志。

| 方案 | 评价 |
|------|------|
| **覆盖前清理 + warn**（选中） | 修掉泄漏与 UAF；warn 仍暴露调用方 bug 不至于掩盖；下个 change 改 map 时这段清理逻辑自然演化为 delete 路径 |
| 拒绝二次 advise 并返回错误 | 更严格，但下个 change 的 per-session advise 会立刻推翻它 |
| 直接改成 map | 越界。map 是为多 sink 服务的功能改造，不是当前缺陷的修复；且会把本次从"行为不变"变成"结构变更" |

### D2 — A 的修法：只收紧契约，不在 `extractDispatchArgs` 内 AddRef

`extractDispatchArgs` 保持不 `AddRef`；改为在 `EventHandler` 契约中写明：args 中的 `*ole.IDispatch` **不得跨出 handler 生命周期**，需要保留必须在 handler 内自行 `AddRef` 或读出标量。

不做内部 `AddRef` 的理由：一旦 sink 增加引用，就必须定义谁在何时 `Release`，而 handler 是用户提供的闭包，无法保证。当前唯一 handler（`SessionIDFromEventArgs`）已经是"同步读出字符串"的正确用法，加 `AddRef` 对它零收益却引入新的泄漏面。

### D3 — C 的修法：sink 记住 advise 用的 IID

`AdviseOn` 把 `discoverEventIID` 返回的 IID 存入 sink 字段，`guiSinkQueryInterface` 在原有 `IID_IUnknown` / `IID_IDispatch` 之外也接受该 IID。

按 COM 连接点契约，`IConnectionPoint::Advise` 会对传入的 IUnknown 查询该连接点的 IID。当前实现能工作，是因为 SAP 走了 dispinterface 的 IDispatch 路径 —— 这是对方的实现细节，不是契约保证。此外，下个 change 要 advise 到 GuiSession，那是**另一个 IID**，硬编码两个标准 IID 的做法届时无法扩展。

字段写入发生在 `AdviseOn` 内、`Advise` 调用之前，且全程在 STA 线程内，不引入并发问题。

### D4 — D 的修法：枚举全部并记录，但仍选第一个（本次不改选择策略）

`discoverEventIID` 改为枚举**全部**连接点、日志列出每个候选 IID，然后**仍然返回第一个**。多于一个候选时额外记 warn。

这是本设计里唯一一处"明知不够好但故意不改到位"的决定，理由是：

- 当前实现取到第一个就 `return`，**从未枚举完**，所以我们并不知道 ScriptingEngine 到底暴露几个连接点

```

Full source: docs/openspec/changes/fix-event-sink-com-safety/design.md

## docs/openspec/changes/fix-event-sink-com-safety/tasks.md

- Source: docs/openspec/changes/fix-event-sink-com-safety/tasks.md
- Lines: 1-24
- SHA256: 5687867448aa69d2b1b579d6972b17b7a5529fae9286afc1e3566cbd7bd5deac

```md
## 1. sapgui 侧正确性修复

- [ ] 1.1 为 `GuiEventSink` 增加 outgoing IID 字段，`AdviseOn` 在调用 `Advise` 之前把 `discoverEventIID` 返回的 IID 写入该字段（design D3 前半）
- [ ] 1.2 `guiSinkQueryInterface` 在 `IID_IUnknown` / `IID_IDispatch` 之外增加接受 sink 记录的 outgoing IID；字段为空时行为与现状一致（design D3 后半）
- [ ] 1.3 `discoverEventIID` 改为枚举全部连接点、逐个记录候选 IID 到日志，多于一个候选时额外记 warn，返回值仍为第一个候选（design D4）
- [ ] 1.4 为 `dispParamsView` 添加编译期尺寸断言校验与 `ole.DISPPARAMS` 一致，并在断言旁注明预期字段顺序与"尺寸相等不证明顺序相同"的局限（design D5）

## 2. utils 侧正确性修复

- [ ] 2.1 `SetSTAEventSink` 在已存在 sink 时，先 `Unadvise` 旧 cookie、`Release` 旧连接点、清空旧 sink 引用，再写入新值，并记 warn 日志说明发生了覆盖（design D1）
- [ ] 2.2 更新 `comSTAState` 的 `eventSink` / `eventConnCP` / `eventCookie` 字段注释，写明单份语义、覆盖时的清理责任，以及"多 sink 支持不在本次范围"

## 3. 契约修正

- [ ] 3.1 重写 `EventHandler` 契约注释：逐个列出 4 个事件的 args 形状（CreateSession/DestroySession 为 `args[0]=*ole.IDispatch`；Error 为 ErrorId + Desc1..4 共 5 个标量、无 Session；IgnoreSession 为单个窗口句柄、无 Session），并绑定官方文档行号 `sap_gui_scripting_api8.00PL08.txt:2035-2070`
- [ ] 3.2 在同一契约中明确 `*ole.IDispatch` 的生命周期边界：不经 `AddRef`，仅在 handler 同步执行期内有效，不得跨出 handler；需保留必须自行 `AddRef` 或先读出标量。删除现有"入队到非阻塞 channel"这一笼统措辞可能造成的误导（design D2）
- [ ] 3.3 为 `guiSinkAddRef` / `guiSinkRelease` 增加注释，说明引用计数仅为满足 COM 返回值契约、不参与生命周期管理，实际生命周期由 `utils.comSTAState.eventSink` 的 Go 引用持有
- [ ] 3.4 在 `guiSinkInvoke` 的 dispid 分派处增加注释，说明 2002–2005 的取值来源是实测而非官方文档，并指出 `GuiEventType`（文档 §1.4.3）全文零引用、`GuiMagicDispIDs`（§1.4.5）不含事件条目
- [ ] 3.5 修正 `UnadviseEvents` 注释中"使用 sink 内部缓存的 cookie"这一与实现不符的描述（实际使用 `comSTAState.eventCookie`），并说明 `cookie` 参数当前被丢弃的事实

## 4. 门禁与债务登记

- [ ] 4.1 `go build ./...`、`go fmt ./...`、`go vet ./...` 全部通过，且 `git diff` 确认改动仅落在 `sapgui/GuiEventSink.go`、`sapgui/GuiApplication_events.go`、`utils/com_event_sink_windows.go`、`utils/commanager.go` 四个文件
- [ ] 4.2 在 change 目录下创建真机待验清单，登记三项：watcher 启动后 advise 仍成功、CreateSession/DestroySession 事件仍能触发、`discoverEventIID` 枚举日志显示的 ScriptingEngine 连接点实际数量

```
