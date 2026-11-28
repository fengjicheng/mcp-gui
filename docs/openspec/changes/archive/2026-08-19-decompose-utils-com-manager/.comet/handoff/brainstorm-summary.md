# Brainstorm Summary

- Change: decompose-utils-com-manager
- Date: 2026-08-18
- 状态：**已定稿**（用户已确认设计方案，Design Doc 待创建）

## 确认的技术方案

### F1 — `stateOnSTA()` 的数据竞争与未完成迁移，纳入本次范围

**证据**：
- `runInSTAStateContext`（`utils/commanager.go:363-390`）在派发时于 `m.mu` 锁内快照 `state`，随闭包传入；注释声明「超时后的孤儿任务始终操作原 state，不会重新读取并误写重建后的 `m.sta`」
- `stateOnSTA()`（`utils/commanager.go:497-502`）是并存的另一套模式——在任务内**无锁重读** `m.sta`
- `detachStuckSTAWorker`（`:433-449`）在**调用方 goroutine**、`m.mu` 锁内写 `m.sta = nil`，且明确不 join `done`，孤儿任务在此后继续运行

**后果**：(1) Go 内存模型下的数据竞争；(2) 语义与 `runInSTAStateContext` 声明的意图矛盾——走 `stateOnSTA()` 的路径在孤儿态会失败而非操作原 state。

**8 个调用点**：`com_request_scope.go:43 / 70 / 102 / 123 / 136 / 155`、`commanager.go:507`（`scriptingEngineOnSTA`）、`:562`（`resolveDispatchByIDOnCOMThread`）。

**决定**：彻底执行 D2——state 一路显式流动，删除 `stateOnSTA()`。竞争在编译期不可表达。全部未导出，导出面仍冻结。

### F2 — 拆解形态采用方案 A：作用域操作移回 `comSTAState`

**先例（本方案是推广而非发明）**：`2026-08-17` event sink change 已引入 state 显式传递模式——`runInSTAState`（`commanager.go:355`）+ `scriptingEngineOnState`（`:515`），但只覆盖 event sink 一条路径，重读 `m.sta` 的双胞胎 `scriptingEngineOnSTA()`（`:506`）至今并存。

**核心机制：`*comSTAState` 作为 STA 能力令牌**——只有 `staExecutor` 能在任务闭包内产出它；持有令牌 ⟺ 确实在 STA 线程上；删除 `stateOnSTA()` 后无处可重读 `m.sta`。解决现状：`OnSTA`/`OnCOMThread` 后缀是 23 个函数上纯靠命名约定、编译器完全不检查的契约。

**传递面 A/B 分类（避免机械噪音）**

| 类别 | 判据 | 数量 | 处理 |
|---|---|---|---|
| A — 需要 state | 触碰 `sap`/`engine`/`requestScopes`/`eventSink` | 约 14 个 | 加 `*comSTAState` 首参 |
| B — 只需在 STA 线程 | 已持有 dispatch，纯 `oleutil` 操作 | 9 个 | 不动（`checkSessionBusyOnCOMThread`、`readProbeBusyOnSTA`、`variantToStringSliceOnCOMThread`、`rawPropertyString` 等） |

A 类传递链：`runInSTAWithExecutionContext` → `runSTACallWithPolicy` → `resolveCOMTargetOnCOMThread` → `ComLocator.resolveOnCOMThread` → `resolveDispatchByID` / `resolveCOMParams` / `replayAddItems`。

**四个协作者**

| 类型 | 状态 | 职责 |
|---|---|---|
| `staExecutor` | `mu`/`tasks`/`stop`/`done`/`running`/`sta`/`nextTaskID`/`quarantine` | 线程生命周期、任务队列、消息泵、派发、detach 重建 |
| `comSTAState` | `sap`/`engine`/`requestScopes`/`eventSink` | STA 内资源 + 请求作用域；能力令牌 |
| `busyBinding` | `*busyGuard` | COM 线程上的 Busy 门控绑定 |
| `callPipeline` | 无状态（持 executor 引用） | 七步管道 + 四份策略 + `Call*`/`Get*`/`Put*` 家族 |
| `ComManager` | 持有上述四者 | Facade：转发既有方法集，`GetComManager()` 单例与 `sapgui.Init()` 链路不变 |

**与 design.md D1 的偏离（已确认）**：D1 字面写"4 个未导出**新**类型"，实为 3 新 + `comSTAState` 扩充。理由：作用域数据本就在 `comSTAState` 内（它已有 `requestScope()` / `releaseRequestScopes()` 两个方法作先例），独立 `scopeCache` 会是空结构体。满足 D1 意图。

**detachStuckSTAWorker 正确性**：整组 `tasks/stop/done/sta` 原子替换完全落在 `staExecutor` 内部（独占 `mu` 与全部 channel），语义不变。

### F3 — Open Question 1：超时构造时快照，未导出字段承载

**已验证前提**：外部**从不**用复合字面量构造 `ComExecutionContext`（全仓仅 `com_execution_context.go:45,76` 两处，均在 utils 内），只经 `NewComExecutionContext` / `NewScopedComExecutionContext`；且只有 `handle/pipe_worker_protocol.go:59-63` 一处选择 policy。

**否决方案**：`ComTaskPolicy` 升为带载荷结构体。它是导出类型，两个导出常量外部 5 处引用，底层从 `uint8` 变结构体后常量须降为 `var`，属导出面破坏。

**采用**：`ComExecutionContext` 增加未导出 `timeout time.Duration`，构造时从进程配置快照一次。
- 消除 `commanager.go:391/417/478` 每次派发的三次锁读
- 互斥由构造器独占保证；`ComTaskPolicyWaitForCompletion` 走 `context.WithoutCancel` 根本不读该字段
- **行为逐字等价论证**：快照与"派发时读全局"的唯一差异是 `SetTaskTimeout` 不影响已构造的 execution；而其唯一调用点是 `sapgui.Init()`（`sapgui/GuiComponent.go:1222`），只在 `main.go:44` 与 `handle/pipe_worker_windows.go:3709` 进程启动期各调一次 ⟹ 实际调用序列下差异为零
- **YAGNI**：不新增导出构造器（当前无调用方需要 per-call 超时）；`execution == nil` 仍回退读全局

### F4 — Open Question 2：三项常量止于具名常量，不进配置

判据为「策略参数 vs 防御性上限」：

| 项 | 性质 | 判定 |
|---|---|---|
| Busy TTL 200ms / 10s | 策略参数——权衡 COM 往返次数与状态及时性，有真实调优动机 | 进配置（D4） |
| 消息泵 tick 10ms | 事件投递延迟上限，调大延迟事件、调小烧 CPU | 具名常量 |
| 父链深度 16 | 防御性上限，需要调它意味着遇到畸形树（bug 而非配置） | 具名常量 |
| BSTR 65536 / 4096 | 兜底读取安全上限，无业务含义 | 具名常量 |

把防御性上限做成配置项，等于把"不该发生的情况"变成可调参数，会掩盖真问题。⟹ `tasks.md` 4.5 确定为"止于具名常量"，第 3 组 3.1-3.3 即终态。

### F5 — 引用计数流对照表（`tasks 8.5`）

核心论证是 **diff 形状**，不是重新推导引用计数：迁移后 5 个入口的函数体**除 state 获取行外逐字不变**。

| 入口 | 契约（迁移前后相同） | AddRef/Release 点 | 迁移后 |
|---|---|---|---|
| `cacheRequestDispatchOnSTA` `:37` | 返回值调用方持 1（须 Release）；缓存另持 1 | AddRef ×2（`:49` 命中、`:60` 存入） | `(s *comSTAState) cacheDispatch` |
| `retainRequestDispatchOnSTA` `:64` | 不转移所有权；key 未占用时 scope 持 1 | AddRef ×1（`:78`） | `(s *comSTAState) retainDispatch` |
| `invalidateExecutionScopeOnSTA` `:97` | 释放 scope 全部引用并清空 map，scope 保留 | Release 经 `releaseRequestScopeDispatches` | `(s *comSTAState) invalidateScope` |
| `releaseExecutionScope` `:143` | 释放并删除整个 scope | 同上 | 改用 `runInSTAState` 取得 state |
| `releaseRequestScopes` `:170` | worker 退出时释放全部 scope | 同上 | **已是 `comSTAState` 方法，无需迁移** |

**验收**：检查每个入口 diff **只含**两类修改（删 `stateOnSTA` 调用、加 state 参数）。任何触及 `AddRef`/`Release`/`delete` 的行出现在 diff 里即为红旗。

**须保留的文档说明**：`retainRequestDispatchOnSTA` 的 AddRef 必要性——调用点 `com_methods.go:326` 传入 `result.ToIDispatch()`，VARIANT 仍持有它，管道 Step 6 `defer res.Clear()` 释放 VARIANT 那一份。

### F6 — `eventSink` 多 sink 升级路径（`tasks 8.8`）

全部触碰点共 5 处，方案 A 之下全在 `staExecutor` + `comSTAState` 内：

| 触碰点 | 升级为 `map[ole.GUID]*staEventSinkRegistration` 后 |
|---|---|
| 字段声明 `commanager.go:123` | 改为 map |
| 泵门控 `commanager.go:221` | `!= nil` → `len(...) > 0`（一行） |
| `releaseAll` `commanager.go:306-323` | 外层加 range；单 registration 的 disconnect + quarantine 逻辑逐字不变 |
| `ReplaceSTAEventSink` `com_event_sink_windows.go:14-47` | 增加 IID 键参数，事务性替换变 per-key |
| `ClearSTAEventSink` `:51-65` | 增加 IID 键或清全部 |

**论证**：`busyBinding` 与 `callPipeline` 完全不触碰 `eventSink`。D2 单一所有权把多 sink 改动面**收窄**到两个类型内。`staEventSinkRegistration` 聚合语义原封不动——正是它封装了 per-registration 逻辑，才使 map 化只需加一层循环。

### F7 — D5 主循环合并形态

```go
for {
    var pump <-chan time.Time
    if state.eventSink != nil {
        var msg x64MSG
        for peekMessage(&msg) { dispatchMessage(&msg) }
        pump = time.After(staPumpInterval)
    }
    select {
    case <-stop:
        slog.Info("ComManager STA worker stopped")
        return
    case task := <-tasks:
        if m.rejectStoppedSTATask(task, stop) { return }
        m.runSTATask(task)
    case <-pump:   // pump == nil 时永久阻塞 ⟹ 等价于当前两 case select
    }
}
```

无 sink 时零空转唤醒。仍用 `time.After`（非复用 Timer）是刻意的：与当前实现逐字相同的分配行为，满足零回归。

### F8 — D6 策略形式化，死取值消除带来意外收益

`logSilent = 0` 声明后从未使用（四份策略实取 1,1,1,2）。删除后 **`>= 1` 恒真**，`com_methods.go:127/140/158/170/194` 五处条件判断直接消失。

- `logVerbosity int`（0/1/2 魔数，10 处判断）→ `type comLogVerbosity uint8`，取值 `logErrorOnly`（零值，安全默认）/ `logAllPhases`，5 处判断经 `policy.logsAllPhases()` 语义化
- 零值从"静默"变为"只记错误"，**零值陷阱按构造消失**
- 构造器采用**必填参数 + 选项结构体**（非 functional options——4 个内部字面量，变参是过度设计）：`baseKind` 与 `invoke` 成为必填形参 ⟹ 遗漏是编译错误，`init()` panic 守卫删除
- 保留上一轮"逐字段对照差异表"的可核对性

## 关键取舍与风险

- **F1 纳入使第 7 层成为唯一结构性手术层**，需独立成 commit 以便回退
- **方案 A 偏离 D1 字面**（3 新类型 + 1 已有类型扩充），已向用户说明并确认；判断依据是"数据在哪，操作在哪"
- **同包内拆分不提供编译期可见性隔离**，纪律靠约定；收益是导入路径不变、零循环依赖风险
- **`time.After` 每轮分配**：刻意保留当前行为，不为 10ms 垃圾引入 Timer 复用的复杂度
- **超时快照的行为差异为零**依赖于"`SetTaskTimeout` 仅在启动期调用一次"这一事实；若未来引入运行时改超时的需求，需重新评估

## 测试策略

项目禁止测试文件，门禁仅 `go build` / `go vet` / `go fmt`。本 change 的测试策略形态是**把正确性转化为编译期或确定性 diff 可证明的形式**：

| 手段 | 证明什么 | 强度 |
|---|---|---|
| 能力令牌（删 `stateOnSTA()`） | STA-only 操作无 state 不可调用 | 编译期 |
| 构造器必填参数 | 策略零值陷阱不可表达 | 编译期 |
| `go doc -all ./utils` 前后 diff | 既有导出签名逐行一致 | 确定性 diff |
| 5 个作用域入口的 diff 形状核验 | 引用计数逻辑未被触碰 | 确定性 diff（小到可完全人工核验） |
| `go vet` | printf、锁复制等 | 静态 |

**局限（不可粉饰，须写入 Design Doc）**：

1. 令牌证明"你持有 state"，**不证明"你在那个 goroutine 上"**。真正的 STA 线程亲和性无法由 Go 类型系统表达。缓解是收窄产出点——只有 `staExecutor` 的任务闭包能拿到 `*comSTAState`，且它由 `runtime.LockOSThread()` 的 goroutine 独占创建。
2. COM 运行时行为无法在无 SAP GUI 环境验证，记为真机待验债务，与既有归档 change 做法一致。

## Spec Patch

无。`.openspec.yaml` 设 `skip_specs: true`（纯内部重构）。设计过程中未发现任何 spec 级行为变更：导出面签名冻结、Busy 门控判定语义不变、TTL 默认值不变、MCP 可观测响应不变。
