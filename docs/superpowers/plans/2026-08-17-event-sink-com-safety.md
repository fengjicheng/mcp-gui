---
change: fix-event-sink-com-safety
design-doc: docs/superpowers/specs/2026-08-17-event-sink-com-safety-design.md
base-ref: 3c9cd8cb0379d06e0d96afd107520ab0678ad9fb
archived-with: 2026-08-17-fix-event-sink-com-safety
---

# 事件 Sink COM 安全性修复实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 修复 SAP GUI Application 事件 sink 的 outgoing IID 协商、重复绑定资源所有权和事件参数生命周期契约，同时保持现有单 sink watcher 行为不变。

**Architecture:** `sapgui.GuiEventSink` 只负责 IDispatch 身份、IID 协商和同步回调；连接点、cookie 与防 GC 的 Go 引用继续唯一归属 `utils.comSTAState`。本次不改 coordinator、worker 调度或 `handle/` 调用点，运行日志中发现的其他问题仅登记为后续债务。

**Tech Stack:** Go 1.25、go-ole、Windows COM STA、SAP GUI Scripting API 8.00 PL08、Comet/OpenSpec。

## Global Constraints

- `sapgui/*` 的继承、方法、属性、事件和行为必须严格符合 `sap_gui_scripting_api8.00PL08.txt`。
- 所有 COM 操作必须经过 `utils/` helper；coordinator handler 不直接调用 SAP GUI COM。
- 只修改 `sapgui/GuiEventSink.go`、`sapgui/GuiApplication_events.go`、`utils/com_event_sink_windows.go`、`utils/commanager.go` 和当前 change 目录产物。
- 保持 `GuiEventSink.lpVtbl` 为首字段；连接点和 cookie 只由 `utils.comSTAState` 持有与释放。
- handler 内不得重入 ComManager task channel；`*ole.IDispatch` 参数不得逃逸出同步 handler 生命周期。
- 按项目规则不新增测试文件、不运行测试；验证仅使用 `go fmt ./...`、`go build ./...`、`go vet ./...`、代码核对和真机日志。
- 每个任务完成并验证后单独提交，不改写或丢弃用户已有提交。

---

### Task 1: 固化当前日志基线与真机待验清单

**Files:**
- Create: `docs/openspec/changes/fix-event-sink-com-safety/runtime-verification.md`
- Reference: `logs/mcp-audit.log`
- Reference: `logs/sapguimcp.log`
- Reference: `logs/workers/worker-session-event-watcher-8496.log`
- Reference: `logs/audit-results/*.json`

**Interfaces:**
- Consumes: 当前未修改实现产生的 MCP audit、coordinator 与 watcher 日志。
- Produces: 可复核的基线结论、实现后真机复验三项清单，以及不扩大本 change 代码范围的债务记录。

- [x] **Step 1: 记录 MCP 请求/响应完整性基线**

在 `runtime-verification.md` 写入可复核统计：122 个 MCP request 与 122 个 response 按 `trace_id` 一一对应；其中 60 个 `tools/call` 全部有响应；14 个外置结果文件存在且可解析为 JSON。

- [x] **Step 2: 记录 event sink 基线证据**

写入以下带时间戳证据：

```text
09:39:25.981 GuiEventSink discovered outgoing IID {53404125-E1FF-45CD-B335-3001C7628E72}
09:39:25.982 GuiEventSink advised cookie=1
09:40:57.230 ApplicationCreateSession con[1]/ses[1]
09:47:46.316 ApplicationDestroySession con[1]/ses[1]
09:49:46.368 ApplicationDestroySession con[1]/ses[0]
```

明确注明：旧实现发现第一个 IID 后立即返回，因此这份基线只能证明 advise 和事件触发正常，不能证明连接点总数为 1。

- [x] **Step 3: 登记与本 change 无关的日志观察**

只登记、不修改 `handle/`：

```text
- debugger continue 在 25 秒后返回 dispatched_unknown，最终约 5 分钟后由 session_destroyed 收敛。
- pending transition 期间两次 grid_view toolbar press 各等待 60 秒后失败；wait_for_processing 同期只报告目标 session Busy=false，未暴露 connection transition lease。
- scanner 对被阻塞拓扑发生 17 次 20 秒 ElementAt 超时，coordinator 记录 16 次 partial topology。
- grid_view list_buttons 的 ZBACK text/tooltip 含 U+FFFD 和问号，其他 13 个外置结果未出现同类字符。
- JSONResponse 对结构化 success=false 保持 MCP isError=false；参数校验错误使用 ErrorResponse/isError=true，这是当前代码契约。
```

- [x] **Step 4: 创建实现后真机待验清单**

使用未勾选复选框记录：watcher 启动后 advise 仍成功；CreateSession/DestroySession 仍触发；新版 `discoverEventIID` 日志显示全部候选与实际数量。

- [x] **Step 5: 检查并提交基线文档**

Run: `git diff --check`

Expected: 无 whitespace error，且本任务只新增 `runtime-verification.md`。

```bash
git add docs/openspec/changes/fix-event-sink-com-safety/runtime-verification.md
git commit -m "docs: record event sink runtime baseline"
```

### Task 2: 修复 outgoing IID 协商与 IDispatch 契约

**Files:**
- Modify: `sapgui/GuiEventSink.go:12`
- Modify: `sapgui/GuiEventSink.go:62`
- Modify: `sapgui/GuiEventSink.go:77`
- Modify: `sapgui/GuiEventSink.go:105`
- Modify: `sapgui/GuiEventSink.go:136`
- Modify: `sapgui/GuiEventSink.go:149`
- Modify: `sapgui/GuiEventSink.go:181`
- Modify: `sapgui/GuiEventSink.go:209`

**Interfaces:**
- Consumes: `discoverEventIID(*ole.IConnectionPointContainer) (*ole.GUID, error)` 与现有 go-ole connection point API。
- Produces: write-once `GuiEventSink.eventIID`；接受标准 IID 和实际 outgoing IID 的 `QueryInterface`；完整候选 IID 日志。

- [x] **Step 1: 在保持首字段不变量的前提下增加 outgoing IID 字段**

将字段模型调整为：

```go
type GuiEventSink struct {
	// lpVtbl 必须保持首字段；sink 首地址就是 COM identity。
	lpVtbl   *guiEventSinkVtbl
	ref      int32
	handler  EventHandler
	eventIID *ole.GUID // Advise 前写一次，发布给 COM 后只读
}
```

注释分别说明：`eventIID` 是 publish-before-write-once；`ref` 的串行性依赖 STA 回调假设，二者不能混为同一并发保证。

- [x] **Step 2: 让 QueryInterface 接受当前 sink 的 outgoing IID**

保留 nil 防御，并把判定写成：

```go
s := (*GuiEventSink)(unsafe.Pointer(this))
supported := ole.IsEqualGUID(iid, ole.IID_IUnknown) ||
	ole.IsEqualGUID(iid, ole.IID_IDispatch) ||
	(s.eventIID != nil && ole.IsEqualGUID(iid, s.eventIID))
if supported {
	guiSinkAddRef(this)
	*punk = this
	return uintptr(ole.S_OK)
}
```

`eventIID == nil` 时必须与当前行为一致。

- [x] **Step 3: 写清 AddRef/Release 的非所有权语义**

在 `guiSinkAddRef` 与 `guiSinkRelease` 前注明：计数只满足 COM 返回值契约，不触发释放、不决定生命周期；实际 Go 生命周期由 `comSTAState.eventSink` 持有，计数理论上可为负但不参与决策。

- [x] **Step 4: 为 DISPPARAMS 重解释增加编译期尺寸断言**

在 `dispParamsView` 后加入等长数组赋值断言：

```go
// 预期字段顺序与 ole.DISPPARAMS 一致：rgvarg、rgdispidNamedArgs、cArgs、cNamedArgs。
// 尺寸相等只能捕获布局大小变化，不能证明字段顺序相同。
var _ [unsafe.Sizeof(dispParamsView{})]byte = [unsafe.Sizeof(ole.DISPPARAMS{})]byte{}
```

- [x] **Step 5: 收紧 extractDispatchArgs 的 IDispatch 生命周期说明**

在 `ToIDispatch` 分支旁注明：未调用 `AddRef`，返回指针仅在同步 handler 执行期内有效；需要保留时必须自行 `AddRef`/`Release`，或立即读取标量后传递。

- [x] **Step 6: 标注 Application 事件 dispid 的实测来源**

在 `guiSinkInvoke` 的 2002-2005 分派前写明：这些值来自真机实测；官方 `GuiEventType` 只定义未引用，`GuiMagicDispIDs` 不含事件条目，不能据此臆造 session 事件 dispid。

- [x] **Step 7: 枚举全部 connection point 候选并设置 16 次上限**

将 `discoverEventIID` 改为收集候选而非首个即返回：每个有效 IID 记 info；候选数大于 1 记 warn；循环达到 16 次记 warn；没有候选仍返回现有错误；最终仍返回第一个候选，不在本 change 改选择策略。每轮必须在继续前 `cp.Release()`。

- [x] **Step 8: 在 Advise 前发布 eventIID**

调用顺序必须是：

```go
iid, err := discoverEventIID(container)
// ...错误处理与日志...
s.eventIID = iid
if err = container.FindConnectionPoint(iid, &cp); err != nil { /* ... */ }
if cookie, err = cp.Advise(s.COMIdentity()); err != nil { /* ... */ }
```

不得在 `Advise` 后再修改 `eventIID`。

- [x] **Step 9: 格式化、构建并提交 sapgui sink 修改**

Run: `go fmt ./sapgui`

Run: `go build ./...`

Expected: 两条命令退出码均为 0；不运行测试。

```bash
git add sapgui/GuiEventSink.go
git commit -m "fix: harden event sink IID negotiation"
```

### Task 3: 修复 utils 单 sink 替换所有权

**Files:**
- Modify: `utils/com_event_sink_windows.go:24`
- Modify: `utils/commanager.go:82`

**Interfaces:**
- Consumes: 旧 `eventSink`、`eventConnCP`、`eventCookie` 单份状态。
- Produces: 覆盖前先 Unadvise/Release 的替换协议；新 sink 无条件成为状态持有对象。

- [x] **Step 1: 明确 comSTAState 单份语义与清理责任**

更新字段注释，写清 `eventSink` 防 GC、`eventConnCP/eventCookie` 唯一拥有断开与释放责任、覆盖必须先清理；多 sink/map 化不在本 change 范围。

- [x] **Step 2: 在 SetSTAEventSink 中记录覆盖**

当 `state.eventSink != nil` 时记 warn，至少包含旧 cookie 与新 cookie；不得因为覆盖而拒绝新 sink。

- [x] **Step 3: 覆盖前清理旧连接点**

按固定顺序执行：旧 `eventConnCP != nil && eventCookie != 0` 时调用 `Unadvise`，失败记 warn 但继续；旧 `eventConnCP != nil` 时无条件 `Release()`；随后清空旧引用。

- [x] **Step 4: 无条件写入新 sink 状态**

即使旧 `Unadvise` 失败，也必须执行：

```go
state.eventSink = sink
state.eventConnCP = cp
state.eventCookie = cookie
state.sinkAdvised = true
```

在代码注释中解释：进入函数时新 sink 已经 Advise；不持有新 Go 引用会导致已发布裸指针被 GC，风险高于旧连接点泄漏。

- [x] **Step 5: 格式化、构建并提交 utils 修改**

Run: `go fmt ./utils`

Run: `go build ./...`

Expected: 退出码均为 0；不运行测试。

```bash
git add utils/com_event_sink_windows.go utils/commanager.go
git commit -m "fix: clean up replaced STA event sink"
```

### Task 4: 修正事件 handler 与 Unadvise 契约

**Files:**
- Modify: `sapgui/GuiApplication_events.go:11`
- Modify: `sapgui/GuiApplication_events.go:61`
- Create: `docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md`

**Interfaces:**
- Consumes: 官方 Application 事件签名 `sap_gui_scripting_api8.00PL08.txt:2035-2070`。
- Produces: 下游 handler 可直接执行的参数形状与生命周期契约；A/B/F/H/I 人工核对表。

- [x] **Step 1: 逐事件写明 EventHandler args 形状**

doc comment 必须逐项列出：

```text
CreateSession(Session): args[0] = *ole.IDispatch
DestroySession(Session): args[0] = *ole.IDispatch
Error(ErrorId, Desc1, Desc2, Desc3, Desc4): 5 个标量，无 Session
IgnoreSession(SessionMainWindowHandle): 1 个整数，无 Session
```

绑定官方文档行号，并明确只能把同步读出的标量放入 channel，不能把裸 `*ole.IDispatch` 或原始 args 切片异步传出。

- [x] **Step 2: 修正 UnadviseEvents 注释**

写明真实 cookie 来自 `utils.comSTAState.eventCookie`；形参 `cookie` 当前被 `_ = cookie` 丢弃，不做对称校验，不得再声称 sink 内部缓存 cookie。

- [x] **Step 3: 创建契约核对表**

创建 A/B/F/H/I 五行表格，列为：编号、可判真的契约断言、文档依据或“实测”、代码符号、核对方法。每项使用未勾选复选框，执行者逐项对照实现后勾选。

- [x] **Step 4: 格式化、构建并提交契约修改**

Run: `go fmt ./sapgui`

Run: `go build ./...`

Expected: 退出码均为 0；不运行测试。

```bash
git add sapgui/GuiApplication_events.go docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md
git commit -m "docs: define event sink callback contracts"
```

### Task 5: 完成静态门禁与真机交接

**Files:**
- Modify: `docs/openspec/changes/fix-event-sink-com-safety/tasks.md`
- Modify: `docs/openspec/changes/fix-event-sink-com-safety/runtime-verification.md`
- Modify: `docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md`

**Interfaces:**
- Consumes: Tasks 1-4 的提交与四个目标 Go 文件。
- Produces: 可进入 Comet verify 阶段的构建证据、契约核对证据和明确的真机未决项。

- [x] **Step 1: 运行项目静态门禁**

Run: `go fmt ./...`

Run: `go build ./...`

Run: `go vet ./...`

Expected: 三条命令退出码均为 0；不运行测试。

- [x] **Step 2: 核对改动范围**

Run: `git diff --name-only 3c9cd8cb0379d06e0d96afd107520ab0678ad9fb..HEAD`

Expected: 源码只包含以下四个文件，其他改动只能位于当前 change 目录：

```text
sapgui/GuiEventSink.go
sapgui/GuiApplication_events.go
utils/com_event_sink_windows.go
utils/commanager.go
```

- [x] **Step 3: 完成契约人工核对**

逐行阅读 `contract-checklist.md` 指向的符号，确认注释与实现一致后勾选 A/B/F/H/I；不得以构建通过代替契约核对。

- [x] **Step 4: 更新真机待验状态**

若当前仍有 SAP GUI 环境，重启 watcher 后核对新版日志并填写候选 IID 数量；若无法重启或触发事件，保持三项未勾选并注明“verify 阶段真机待验”，不得伪造通过。

- [x] **Step 5: 同步 tasks 并提交验证产物**

仅在对应实现和证据确实完成后勾选 `tasks.md`。记录静态门禁命令与退出码。

```bash
git add docs/openspec/changes/fix-event-sink-com-safety/tasks.md docs/openspec/changes/fix-event-sink-com-safety/runtime-verification.md docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md
git commit -m "chore: record event sink safety verification"
```

- [x] **Step 6: 最终差异检查**

Run: `git status --short`

Run: `git diff --check 3c9cd8cb0379d06e0d96afd107520ab0678ad9fb..HEAD`

Expected: 工作区没有未提交的实现改动，diff check 无输出。

### Task 6: 建立 state-bound registration 生命周期核心

**Files:**
- Modify: `utils/commanager.go:50-96`
- Modify: `utils/commanager.go:164-187`
- Modify: `utils/commanager.go:244-332`
- Modify: `utils/commanager.go:408-455`

**Interfaces:**
- Consumes: 现有 `comTask.fn func() (interface{}, error)`、`runInSTAContext` 超时解绑语义和 `scriptingEngineOnSTA` 缓存逻辑。
- Produces: `staEventSinkRegistration.disconnect() error`、`runInSTAState(name string, fn func(*comSTAState) (interface{}, error))`、`runInSTAStateContext(ctx context.Context, name string, fn func(*comSTAState) (interface{}, error))`、`scriptingEngineOnState(state *comSTAState) (*ole.IDispatch, error)`，以及仅用于 worker 退出失败的进程期 sink 根隔离。

- [x] **Step 1: 用单一 registration 替换三个并行字段**

在 `comSTAState` 之前定义不可拆分的所有权单元，并让 `comSTAState` 只持有它：

```go
type staEventSinkRegistration struct {
	sink   interface{}
	cp     *ole.IConnectionPoint
	cookie uint32
}

func (r *staEventSinkRegistration) disconnect() error {
	if r == nil {
		return nil
	}
	if r.cp == nil {
		return fmt.Errorf("event sink connection point is nil")
	}
	if r.cookie != 0 {
		if err := r.cp.Unadvise(r.cookie); err != nil {
			return err
		}
	}
	r.cp.Release()
	r.sink = nil
	r.cp = nil
	r.cookie = 0
	return nil
}

type comSTAState struct {
	sap    *ole.IDispatch
	engine *ole.IDispatch

	requestScopes map[string]*comRequestScopeState
	eventSink     *staEventSinkRegistration
}
```

`disconnect` 不得在 `Unadvise` 失败后 Release 或清空任一字段；`runSTAWorker` 的消息泵条件改为 `state.eventSink != nil`。不增加 map、session key 或多 sink 路由。

- [x] **Step 2: 在任务入队快照中绑定精确的 STA state**

保留现有无 state 回调入口作为薄包装，新增 state-aware 核心：

```go
func (m *ComManager) runInSTAContext(
	ctx context.Context,
	name string,
	fn func() (interface{}, error),
) (interface{}, error) {
	return m.runInSTAStateContext(ctx, name, func(*comSTAState) (interface{}, error) {
		return fn()
	})
}

func (m *ComManager) runInSTAState(
	name string,
	fn func(*comSTAState) (interface{}, error),
) (interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), m.TaskTimeout())
	defer cancel()
	return m.runInSTAStateContext(ctx, name, fn)
}
```

在 `runInSTAStateContext` 中，`Start()` 成功后必须在同一个 `m.mu` 临界区捕获 `tasks`、`done`、`running`、`state := m.sta` 和 `taskID`；构造任务时闭包绑定该 state：

```go
task := comTask{
	id:       taskID,
	name:     name,
	queuedAt: queuedAt,
	fn: func() (interface{}, error) {
		return fn(state)
	},
	resp: resp,
}
```

拒绝 `state == nil`；其余排队、超时、`detachStuckSTAWorker(tasks)` 与不健康标记行为保持原样。任何阻塞 COM 调用之后都不得重新读取 `m.sta`。

- [x] **Step 3: 让 ScriptingEngine 缓存显式使用捕获的 state**

把原实现主体移动到：

```go
func (m *ComManager) scriptingEngineOnState(state *comSTAState) (*ole.IDispatch, error)
```

该函数先校验 `state != nil`，之后只读写传入 state 的 `sap`/`engine`。现有 `scriptingEngineOnSTA()` 保留为内部兼容入口，但只负责 `stateOnSTA()` 后委托给 `scriptingEngineOnState(state)`；事件注册事务直接调用 state 版本。

- [x] **Step 4: 在 worker 退出失败时隔离 sink Go 根**

在 `ComManager` 增加：

```go
eventSinkQuarantine []interface{}
```

把 `state.releaseAll()` 改为 `m.releaseAll(state)`。正常路径调用 registration 的 `disconnect`；若 `Unadvise` 失败，则在原 STA 上记录 error、Release 本地 connection-point 引用并清空其 cp/cookie，把 sink 根追加到 `m.eventSinkQuarantine`，最后从旧 state 移除 registration。不得从新 apartment 重试 COM 清理，也不得为 quarantine 增加查询、路由或重试 API。

```go
func (m *ComManager) quarantineEventSink(sink interface{}) {
	if sink == nil {
		return
	}
	m.mu.Lock()
	m.eventSinkQuarantine = append(m.eventSinkQuarantine, sink)
	m.mu.Unlock()
}

func (m *ComManager) releaseAll(state *comSTAState) {
	state.releaseRequestScopes()
	if registration := state.eventSink; registration != nil {
		if err := registration.disconnect(); err != nil {
			cookie := registration.cookie
			sink := registration.sink
			if registration.cp != nil {
				registration.cp.Release()
				registration.cp = nil
			}
			registration.cookie = 0
			registration.sink = nil
			m.quarantineEventSink(sink)
			slog.Error("ComManager quarantined event sink after disconnect failure", "cookie", cookie, "error", err)
		}
		state.eventSink = nil
	}
	if state.engine != nil {
		state.engine.Release()
		state.engine = nil
		slog.Debug("ComManager released cached ScriptingEngine root")
	}
	if state.sap != nil {
		state.sap.Release()
		state.sap = nil
		slog.Debug("ComManager released cached SAPGUI root")
	}
}
```

- [x] **Step 5: 格式化、构建并提交生命周期核心**

Run: `go fmt ./utils`

Run: `go build ./...`

Expected: 两条命令退出码均为 0；不新增或运行测试。

```bash
git add utils/commanager.go
git commit -m "fix: bind event sink lifecycle to STA state"
```

### Task 7: 接入事务式事件注册 API

**Files:**
- Modify: `utils/com_event_sink_windows.go:5-77`
- Modify: `sapgui/GuiApplication_events.go:3-73`

**Interfaces:**
- Consumes: Task 6 的 `runInSTAState`、`scriptingEngineOnState`、`staEventSinkRegistration.disconnect`。
- Produces: `ReplaceSTAEventSink(advise func(*ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error)) (uint32, error)` 和自行排队的 `ClearSTAEventSink() error`；移除分离的 `RunInSTA`、`ScriptingEngineOnSTA`、`SetSTAEventSink` 事件注册入口。

- [x] **Step 1: 由 utils 独占替换事务**

实现以下顺序，且整个闭包只使用 `runInSTAState` 传入的 state：

```go
func (m *ComManager) ReplaceSTAEventSink(
	advise func(*ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error),
) (uint32, error) {
	result, err := m.runInSTAState("replace_event_sink", func(state *comSTAState) (interface{}, error) {
		if state.eventSink != nil {
			oldCookie := state.eventSink.cookie
			if err := state.eventSink.disconnect(); err != nil {
				return nil, fmt.Errorf("disconnect existing STA event sink cookie %d: %w", oldCookie, err)
			}
			state.eventSink = nil
		}

		engine, err := m.scriptingEngineOnState(state)
		if err != nil {
			return nil, err
		}
		sink, cp, cookie, err := advise(engine)
		if err != nil {
			return nil, err
		}
		state.eventSink = &staEventSinkRegistration{sink: sink, cp: cp, cookie: cookie}
		slog.Info("ComManager STA event sink advised", "cookie", cookie)
		return cookie, nil
	})
	if err != nil {
		return 0, err
	}
	cookie, ok := result.(uint32)
	if !ok {
		return 0, fmt.Errorf("replace STA event sink returned %T", result)
	}
	return cookie, nil
}
```

进入新 `advise` 前必须已成功断开旧 registration；旧 `Unadvise` 失败时保留旧 registration 并直接返回。新 sink 只有在 `AdviseOn` 全部成功后才写入同一个 state。

- [x] **Step 2: 让 ClearSTAEventSink 自行排队并保留失败状态**

`ClearSTAEventSink` 使用 `runInSTAState("clear_event_sink", ...)`。无 registration 时成功返回；有 registration 时调用 `disconnect`，失败则原样保留并返回包装错误，成功才设置 `state.eventSink = nil`。不再要求 sapgui 先调用 `RunInSTA`。

- [x] **Step 3: 把 GuiApplication 改为单一事务调用**

`AdviseEvents` 直接调用新 API，回调内只创建 sink 并执行 `AdviseOn`：

```go
return mgr.ReplaceSTAEventSink(func(engine *ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error) {
	sink := NewGuiEventSink(handler)
	cookie, cp, err := sink.AdviseOn(engine)
	return sink, cp, cookie, err
})
```

`UnadviseEvents` 改为 `_ = cookie; return mgr.ClearSTAEventSink()`。同步更新所有权注释为 `utils.staEventSinkRegistration`，不得保留旧 API 的兼容包装。

- [x] **Step 4: 格式化、构建并提交事务 API**

Run: `go fmt ./utils ./sapgui`

Run: `go build ./...`

Expected: 两条命令退出码均为 0；`rg "RunInSTA|ScriptingEngineOnSTA|SetSTAEventSink" utils sapgui` 不再命中事件注册旧入口；不新增或运行测试。

```bash
git add utils/com_event_sink_windows.go sapgui/GuiApplication_events.go
git commit -m "fix: replace STA event sink transactionally"
```

### Task 8: 区分枚举结束并收紧 handler 契约

**Files:**
- Modify: `sapgui/GuiEventSink.go:227-301`
- Modify: `sapgui/GuiApplication_events.go:7-25`
- Modify: `docs/openspec/changes/fix-event-sink-com-safety/runtime-verification.md`
- Modify: `docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md`

**Interfaces:**
- Consumes: go-ole 只导出 `S_OK`、未导出 `S_FALSE` 的事实，以及已批准的“已有候选仍选择第一个”策略。
- Produces: `rawEnumNext(enum *ole.IUnknown) (cp *ole.IConnectionPoint, done bool, err error)`；只声明 no-reenter 与 borrowed-args 两条硬约束的 `EventHandler` 注释；同步 pipe 写入作为范围外债务。

- [x] **Step 1: 区分 S_FALSE 正常结束与真实 HRESULT 错误**

定义并使用本地常量：

```go
const hresultSFalse uintptr = 1

func rawEnumNext(enum *ole.IUnknown) (cp *ole.IConnectionPoint, done bool, err error) {
	slots := (*[8]uintptr)(unsafe.Pointer(enum.RawVTable))
	var fetched uint32
	hr, _, _ := syscall.Syscall6(slots[3], 4,
		uintptr(unsafe.Pointer(enum)),
		1,
		uintptr(unsafe.Pointer(&cp)),
		uintptr(unsafe.Pointer(&fetched)),
		0, 0)
	if hr == hresultSFalse {
		return nil, true, nil
	}
	if hr != uintptr(ole.S_OK) {
		return nil, false, ole.NewError(hr)
	}
	if fetched == 0 {
		return nil, true, nil
	}
	return cp, false, nil
}
```

`discoverEventIID` 在 `done` 时正常停止；真实错误且尚无候选时返回包装错误，已有候选时记录 warn 后停止并继续选择第一个。日志必须包含 error 与 `candidate_count`，不得把错误描述为“完整枚举成功”。

- [x] **Step 2: 只保留可证明的 EventHandler 硬约束**

删除“仅允许日志/直接读取/非阻塞 channel”列表，改为：handler 同步运行在 STA `Invoke` 内，不得重入 ComManager；borrowed `*ole.IDispatch` 和原始 args 不得逃逸同步回调。同步读取标量后如何处理不在该类型契约中限制。

- [x] **Step 3: 登记同步 pipe 阻塞债务并完成契约核对**

在 `runtime-verification.md` 的范围外观察中新增：当前 `handle` 事件回调会同步写入并 flush pipe，可能阻塞 STA；本 change 保持 `handle/` 不变，后续应设计异步解耦。在 `contract-checklist.md` 重新核对 borrowed 参数与 no-reenter 两条断言，不能再把“非阻塞入队”写成当前实现保证。

- [x] **Step 4: 格式化、构建并提交枚举与契约修复**

Run: `go fmt ./sapgui`

Run: `go build ./...`

Expected: 两条命令退出码均为 0；不新增或运行测试。

```bash
git add sapgui/GuiEventSink.go sapgui/GuiApplication_events.go docs/openspec/changes/fix-event-sink-com-safety/runtime-verification.md docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md
git commit -m "fix: preserve event sink callback contracts"
```

### Task 9: 完成评审修复验证与 build guard

**Files:**
- Modify: `docs/openspec/changes/fix-event-sink-com-safety/tasks.md`
- Modify: `docs/openspec/changes/fix-event-sink-com-safety/runtime-verification.md`
- Modify: `docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md`

**Interfaces:**
- Consumes: Tasks 6-8 的三个实现提交和 change 基线 `3c9cd8cb0379d06e0d96afd107520ab0678ad9fb`。
- Produces: 5.1-5.6 完成证据、无 CRITICAL 遗留的 standard review、可进入 verify 的 Comet build 状态。

- [x] **Step 1: 运行项目静态门禁**

Run: `go fmt ./...`

Run: `go build ./...`

Run: `go vet ./...`

Run: `git diff --check`

Expected: 四条命令退出码均为 0；按项目规则不运行测试。

- [x] **Step 2: 核对源码范围与生命周期断言**

Run: `git diff --name-only 3c9cd8cb0379d06e0d96afd107520ab0678ad9fb..HEAD`

Expected: 源码仍只包含 `sapgui/GuiEventSink.go`、`sapgui/GuiApplication_events.go`、`utils/com_event_sink_windows.go`、`utils/commanager.go`；其余文件只属于当前 change 与 Superpowers 产物。人工确认旧 Unadvise 失败路径保留完整 registration、超时闭包只写捕获 state、worker 退出失败仅隔离 sink 根。

- [x] **Step 3: 执行 standard 最终代码审查**

使用 `requesting-code-review` 对 `3c9cd8cb0379d06e0d96afd107520ab0678ad9fb..HEAD` 做一次正确性、安全性和边界审查。CRITICAL 必须修复后重跑门禁；接受的非 CRITICAL 发现必须在 `runtime-verification.md` 记录理由和影响范围。

- [x] **Step 4: 同步完成证据并提交**

仅在实现、门禁和审查证据真实完成后勾选 `tasks.md` 的 5.1-5.6，并更新 `runtime-verification.md`/`contract-checklist.md`。真机无法复验时保留对应待验项，不得伪造通过。

```bash
git add docs/openspec/changes/fix-event-sink-com-safety/tasks.md docs/openspec/changes/fix-event-sink-com-safety/runtime-verification.md docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md
git commit -m "chore: verify event sink review fixes"
```

- [x] **Step 5: 运行 build guard 并解析下一阶段**

Run: `comet guard fix-event-sink-com-safety build --apply`

Expected: build guard 全部 PASS，并把 phase 推进为 `verify`。

Run: `comet state next fix-event-sink-com-safety`

Expected: 按 `NEXT`/`SKILL` 输出进入 `comet-verify`，不自行猜测下一阶段。
