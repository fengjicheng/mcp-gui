---
comet_change: decompose-utils-com-manager
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-19-decompose-utils-com-manager
status: final
---

# utils COM 层职责拆解 — 深度技术设计

本文档是 `docs/openspec/changes/decompose-utils-com-manager/design.md`（D1–D7 高层决策）的技术细化，不重复其动机与取舍。动机见 `proposal.md — Why`。

---

## 1. 设计的中心洞见：`*comSTAState` 作为 STA 能力令牌

### 1.1 当前的契约形态：编译器不检查的命名约定

`utils` 包内有 **23 个**以 `OnSTA` / `OnCOMThread` 结尾的函数。这个后缀表达的是一条真实且严格的契约——「本函数只能在 STA worker goroutine 内调用」——但它**完全靠命名约定维持，编译器一个都不检查**。

违反的代价不是编译错误，而是 COM apartment 违规：跨 apartment 访问 `IDispatch` 会返回 `RPC_E_WRONG_THREAD` 或在最坏情况下静默破坏引用计数。

### 1.2 已有先例：模式已存在，但只用在一条路径上

`2026-08-17-fix-event-sink-com-safety`（缺陷 E）为了让 event sink 的替换事务绑定到**精确的** STA state，引入了 state 显式传递：

- `runInSTAState(name, func(state *comSTAState) (interface{}, error))` — `commanager.go:355`
- `scriptingEngineOnState(state)` — `commanager.go:515`

同一轮还在 `runInSTAStateContext` 写下了明确意图（`commanager.go:361-362`）：

> 在同一快照中捕获 task channel 与对应 STA state。超时后的孤儿任务始终操作原 state，不会重新读取并误写重建后的 `m.sta`。

**但这次迁移没有完成**：重读 `m.sta` 的双胞胎 `scriptingEngineOnSTA()`（`commanager.go:506`）与 `stateOnSTA()`（`:497`）至今并存，另外 6 个作用域入口全部走后者。

本设计不是发明新模式，是**把已有的正确模式推广到全包并删除旧路径**。

### 1.3 遗留路径的两个缺陷

```
调用方 goroutine                          STA goroutine（孤儿任务仍在跑）
      │                                            │
  COM 任务超时                                task.fn() 执行中
      │                                            │
 detachStuckSTAWorker                              │
 m.mu.Lock()                                       │
   m.sta = nil        ────── 数据竞争 ──────▶  stateOnSTA() 无锁读 m.sta
 m.mu.Unlock()                                     │
 （明确不 join done）                     得到 nil → "worker is not initialized"
```

**缺陷 1（形式）**：`detachStuckSTAWorker`（`commanager.go:445`）在调用方 goroutine 于 `m.mu` 锁内写 `m.sta = nil`；`stateOnSTA()`（`:497-502`）在 STA goroutine **无锁读**同一字段。两个 goroutine 之间无 happens-before 关系 ⟹ Go 内存模型下的数据竞争。

**缺陷 2（语义）**：`detachStuckSTAWorker` 明确**不 join `done`**（注释：「旧 goroutine 仍卡在 `task.fn()`，join 会把调用方一并卡死」），因此孤儿任务在 `m.sta` 置 nil 后**继续运行**。此时它若调用任何走 `stateOnSTA()` 的操作，会得到 "COM STA worker is not initialized" 而失败——**与 `runInSTAStateContext` 声明的「孤儿任务始终操作原 state」直接矛盾**。

**受影响的 8 个调用点**：

| 文件 | 行 | 函数 |
|---|---|---|
| `com_request_scope.go` | 43 | `cacheRequestDispatchOnSTA` |
| `com_request_scope.go` | 70 | `retainRequestDispatchOnSTA` |
| `com_request_scope.go` | 102 | `invalidateExecutionScopeOnSTA` |
| `com_request_scope.go` | 123 | `executionScopeBusyCheckedOnSTA` |
| `com_request_scope.go` | 136 | `markExecutionScopeBusyCheckedOnSTA` |
| `com_request_scope.go` | 155 | `releaseExecutionScope`（任务闭包内） |
| `commanager.go` | 507 | `scriptingEngineOnSTA` |
| `commanager.go` | 562 | `resolveDispatchByIDOnCOMThread` |

### 1.4 令牌化：把约定变成类型

```
        staExecutor  ← 唯一能产出 *comSTAState 的地方
             │          （由 runtime.LockOSThread() 的 goroutine 独占创建）
             │
             │  runInSTAState(name, func(state *comSTAState) { ... })
             ▼
   ┌──────────────────────────────────────────────┐
   │  闭包内：持有 state ⟺ 你确实处于该 STA 任务中  │
   └──────────────────────────────────────────────┘
             │
     ┌───────┼────────────┬──────────────────┐
     ▼       ▼            ▼                  ▼
 state.cacheDispatch  state.retainDispatch  busyBinding.check(state,…)  callPipeline
 state.invalidateScope  …

  stateOnSTA() 删除 ⟹ 无令牌就无法调用 STA-only 操作 ⟹ 编译期强制
```

删除 `stateOnSTA()` 后，**代码里不再存在「重新读取 `m.sta`」这一操作**。缺陷 1 与缺陷 2 同时消失，且消失方式是"不可表达"而非"已修复"——后续改动无法重新引入。

---

## 2. 传递面：A/B 分类（避免机械噪音）

不是所有 `OnSTA` / `OnCOMThread` 函数都需要令牌。加错了会把设计变成"给 23 个函数统一加一个参数"的噪音。判据是**是否触碰 `comSTAState` 的字段**（`sap` / `engine` / `requestScopes` / `eventSink`）。

### A 类 — 需要令牌（约 14 个）

直接或间接触碰 state 字段。全部加 `*comSTAState` 作首参（或改为 `comSTAState` 的方法）。

传递链：

```
runInSTAWithExecutionContext
  └─ runSTACallWithPolicy
       ├─ resolveCOMTargetOnCOMThread
       │    └─ ComLocator.resolveOnCOMThread
       │         ├─ state.cacheDispatch          (原 cacheRequestDispatchOnSTA)
       │         ├─ resolveDispatchByIDOnCOMThread
       │         ├─ resolveCOMParams  ──┐
       │         └─ replayAddItems    ──┘（两者都可能递归解析 locator 参数）
       ├─ busyBinding.check(state, …)            (原 checkBusyGuardOnCOMThread)
       ├─ retainCOMResultOnSTA / resolveRequestLocatorIDOnSTA
       └─ busyBinding.recordProbe / markMutating
```

另有 `scriptingEngineOnState`（已存在，保留）与 `resolveProbeSessionOnSTA`（经前者获取 engine）。

### B 类 — 不需要令牌（9 个，保持不变）

已经持有解析好的 `*ole.IDispatch` 或 `*ole.VARIANT`，只做纯 `oleutil` 操作，不触碰 state：

`checkSessionBusyOnCOMThread`、`readProbeBusyOnSTA`、`readIdleSessionIdentityOnSTA`、`readInt32PropertyOnSTA`、`variantToStringSliceOnCOMThread`、`variantValueOnCOMThread`、`rawPropertyString`，以及 `variantToStringSliceWith` / `variantElemToStringWith`。

给它们加令牌不增加任何保证——它们的 STA 契约来自"持有的 dispatch 属于某个 STA"，而不是来自 state。

---

## 3. 职责拆解

### 3.1 四个协作者与 Facade

| 类型 | 持有状态 | 职责 |
|---|---|---|
| `staExecutor` | `mu`、`tasks`、`stop`、`done`、`running`、`sta`、`nextTaskID`、`eventSinkQuarantine` | STA 线程生命周期、任务队列与派发、消息泵、超时后 detach 与惰性重建 |
| `comSTAState` | `sap`、`engine`、`requestScopes`、`eventSink` | STA 内 COM 资源与请求作用域缓存；**兼任能力令牌** |
| `busyBinding` | `*busyGuard` | COM 线程上的 Busy 门控绑定（check / recordProbe / markMutating / markUncertain） |
| `callPipeline` | 仅持 `staExecutor` 引用，无自有状态 | `runSTACallWithPolicy` 七步管道、四份策略、`Call*` / `Get*` / `Put*` 家族 |
| `ComManager` | 持有上述四者 | **Facade**：转发既有方法集 |

`GetComManager()` 仍返回进程级单例；`sapgui.Init()`（`sapgui/GuiComponent.go:1219-1225`）的 `SetTaskTimeout` + `Start()` 调用链不变。

### 3.2 与 `design.md — D1` 字面的偏离（已经用户确认）

D1 写的是"拆为 4 个未导出**新**类型"。实际为 **3 新 + `comSTAState` 扩充**：请求作用域的操作移回 `comSTAState` 自身，而不是新建独立的 `scopeCache` 类型。

理由：

1. 作用域数据（`requestScopes`）本就是 `comSTAState` 的字段
2. `comSTAState` **已经**是有行为的类型——`requestScope(scopeID)`（`com_request_scope.go:19`）与 `releaseRequestScopes()`（`:170`）已是它的方法
3. 独立 `scopeCache` 会是**空结构体**：数据在 state、操作在别处，比现状更绕

D1 的意图（职责边界清晰）得到满足，边界更自然。

### 3.3 `detachStuckSTAWorker` 的原子性如何保持（D2 的正确性依据）

`detachStuckSTAWorker`（`commanager.go:433-449`）依赖三件事：

1. 独占 `m.mu`
2. 一次性替换 `tasks` / `stop` / `done` / `sta` 全组
3. 幂等守卫 `if m.tasks != stuckTasks { return }`，避免误解绑已重建的 worker

拆解后这三者**全部落在 `staExecutor` 内部**——它独占 `mu` 与全部 channel 字段。其他三个协作者不持有任何 channel，也不写 `sta`。因此原子替换的语义逐字不变。

这正是 D2 选择"`comSTAState` 单一所有权、不分片"的原因：若把 `requestScopes` 交给独立缓存类型、`eventSink` 交给独立订阅类型各自持有，超时重建就需要多方协调回滚——把一个当前正确的原子操作变成分布式问题。

---

## 4. 超时参数化（`design.md — D3` / Open Question 1）

### 4.1 前提验证

全仓检索确认：**外部从不用复合字面量构造 `ComExecutionContext`**。全部两处字面量都在 `utils` 包内（`com_execution_context.go:45` 与 `:76`）。外部只经两个构造器，且只有 `handle/pipe_worker_protocol.go:59-63` 一处选择 `TaskPolicy`。

⟹ 构造器是唯一入口，互斥关系可由它独占保证，不会被绕过。

### 4.2 否决的方案：`ComTaskPolicy` 升为带载荷类型

`ComTaskPolicy` 是导出类型，`ComTaskPolicyBounded` / `ComTaskPolicyWaitForCompletion` 是导出常量、外部 5 处引用。底层类型从 `uint8` 变结构体后，两个常量必须降为 `var` ⟹ 导出面破坏，与冻结约束冲突。

### 4.3 采用的方案：构造时快照 + 未导出字段

```go
type ComExecutionContext struct {
	context.Context
	TaskPolicy ComTaskPolicy   // 导出字段，签名不变
	timeout    time.Duration   // 新增，未导出：构造时从进程配置快照
	scope      *comExecutionScope
}
```

- `NewComExecutionContext` / `NewScopedComExecutionContext` 构造时读一次进程超时配置存入 `timeout`
- `snapshotComExecutionContext`（`com_execution_context.go:72`）逐字段复制须包含新字段
- 派发时 `runInSTAWithExecutionContext` 直读该字段 ⟹ **消除 `commanager.go:391 / 417 / 478` 每次派发的三次锁读**
- `ComTaskPolicyWaitForCompletion` 分支走 `context.WithoutCancel`，**根本不读** `timeout` ⟹ 互斥天然成立，不存在"设了却被静默忽略"
- `execution == nil` 时回退读全局默认值，与重构前一致

### 4.4 行为逐字等价的论证

快照语义与当前"派发时读全局"的唯一差异：快照后 `SetTaskTimeout` 不影响已构造的 execution。

而 `SetTaskTimeout` 的**唯一调用点**是 `sapgui.Init()`（`sapgui/GuiComponent.go:1222`），`Init` 只在 `main.go:44` 与 `handle/pipe_worker_windows.go:3709` 的进程启动期各调用一次。

⟹ **实际调用序列下差异为零**，并顺带消除了理论上"任务排队中途超时判据被改写"的风险。

**前提依赖**：该论证成立于"`SetTaskTimeout` 仅在启动期调用一次"。若未来引入运行时改超时的需求，须重新评估。此依赖应在代码注释中记录。

### 4.5 YAGNI 裁剪

不新增任何导出构造器。当前无调用方需要 per-call 超时；为尚不存在的需求扩大导出面与冻结约束冲突。若将来需要，未导出字段已就位，届时加构造器是增量动作。

---

## 5. 常量归属（`design.md — D4` / Open Question 2）

判据：**策略参数 vs 防御性上限**。

| 项 | 位置 | 性质 | 判定 |
|---|---|---|---|
| Busy 读 TTL 200ms | `busy_guard.go:18` | 策略参数——直接权衡 COM 往返次数与状态及时性 | **进配置** |
| Busy uncertain TTL 10s | `busy_guard.go:19` | 同上 | **进配置** |
| 消息泵 tick 10ms | `commanager.go:239` | 事件投递延迟上限；调大延迟事件、调小烧 CPU | 具名常量 |
| 父链遍历深度 16 | `com_dispatch.go:30` | 防御性上限；需要调它意味着遇到畸形组件树 | 具名常量 |
| BSTR 长度上限 65536 | `com_helpers.go:83` | 兜底读取安全上限，无业务含义 | 具名常量 |
| BSTR 兜底缓冲 4096 | `com_helpers.go:91` | 同上 | 具名常量 |

把防御性上限做成配置项，等于把"不该发生的情况"变成可调参数，会掩盖真问题。

**对 tasks 的影响**：`tasks.md` 4.5 确定为"止于具名常量"，第 3 组的 3.1–3.3 即为终态，无后续动作。

### 5.1 配置注入通道

`utils` 与 `config` 都是叶子包，互不依赖——这是 `utils` 能被 `sapgui`(88 文件) 与 `handle`(66 文件) 双向消费而不产生循环的原因。**本设计不改变该形态**。

方案：`utils` 新增调优参数聚合类型 + 单个 setter，由 `main.go` 与 `handle/pipe_worker_windows.go` 在现有 `sapgui.Init()` 附近调用。未设置字段回退既有常量值（200ms / 10s）。

不扩 `sapgui.Init(taskTimeout ...time.Duration)` 变参：它已是变参，再加会退化成位置依赖的 `Init(t1, t2, t3)`，不可读且无法向后扩展。

**配置化 ≠ 改默认值**：不注入时行为与重构前逐字一致。

---

## 6. 请求作用域缓存的引用计数迁移（`tasks 8.5`）

### 6.1 核心论证方式：diff 形状，而非重新推导

迁移后这些入口的函数体**除 state 获取行外逐字不变**。因此验收不是"重新推导每条引用计数路径"（易错、不可复核），而是**检查 diff 只包含预期的两类修改**：

1. 删除 `state, err := m.stateOnSTA()` 及其 error 处理（2–3 行）
2. 接收者/签名加 `*comSTAState`

任何触及 `AddRef` / `Release` / `delete` / `scope.dispatches[...]` 的行出现在 diff 中，即为红旗。这些 diff 小到可以完全人工核验。

### 6.2 契约对照表

| 入口 | 引用计数契约（迁移前后**相同**） | AddRef / Release 点 | 迁移后形态 |
|---|---|---|---|
| `cacheRequestDispatchOnSTA` `:37` | 无作用域时直接 `resolve()`（调用方持 1）；命中缓存时 `AddRef` 后返回（调用方持 1，scope 持 1）；未命中时 `resolve()` +1 给调用方、`AddRef` +1 给 scope | `AddRef` ×2：`:49`（命中）、`:60`（存入） | `(s *comSTAState) cacheDispatch(execution, key, resolve)` |
| `retainRequestDispatchOnSTA` `:64` | **不**转移所有权给调用方；key 未被占用时 scope `AddRef` 持 1 | `AddRef` ×1：`:78` | `(s *comSTAState) retainDispatch(execution, key, dispatch)` |
| `invalidateExecutionScopeOnSTA` `:97` | 释放 scope 持有的全部引用并清空 dispatch map，scope 对象本身保留（`busyChecked` 一并 `clear`） | 经 `releaseRequestScopeDispatches`（`:82-95`）每项 `Release` 1 次 | `(s *comSTAState) invalidateScope(execution, reason)` |
| `releaseExecutionScope` `:143` | 释放并从 `requestScopes` 删除整个 scope | 同上 | 改用 `runInSTAState` 从派发快照取得 state |
| `releaseRequestScopes` `:170` | worker 退出时释放全部 scope | 同上 | **已是 `(s *comSTAState)` 方法，无需迁移** |

第 5 项已经是 `comSTAState` 的方法——这是 §3.2 边界判断正确的旁证。

### 6.3 必须保留的说明

`retainRequestDispatchOnSTA` 的 `AddRef` 是**必需**的，原因不在函数内部：调用点 `com_methods.go:326` 传入的是 `result.ToIDispatch()`，此时 VARIANT 仍持有该 dispatch；管道 Step 6 的 `defer res.Clear()`（`com_methods.go:185`）会释放 VARIANT 那一份。若省略 `AddRef`，scope 里留下的将是悬空指针。

此说明当前散落在两个文件的隐含关系里，迁移时应写入 `retainDispatch` 的注释。

### 6.4 `releaseExecutionScope` 的附带修正

该函数当前自行 `runInSTA(...)` 派发任务，任务内调 `stateOnSTA()`。改用 `runInSTAState` 后，state 来自派发时的锁内快照，与其余路径一致。

---

## 7. `eventSink` 的多 sink 演进路径（`tasks 8.8`）

下一个已规划的 change 要接入 session 级事件（StartRequest / EndRequest / ProgressIndicator / AbapScriptingEvent），需要多个 sink 共存。`commanager.go:121-123` 已注明：「单 sink 语义是有意的；多 sink 只需把该字段换为 registration map」。

本设计必须证明拆解**不阻碍**该演进。

### 7.1 全部触碰点：5 处，集中在两个类型内

| 触碰点 | 位置 | 升级为 `map[ole.GUID]*staEventSinkRegistration` 后 |
|---|---|---|
| 字段声明 | `commanager.go:123` | 改为 map |
| 泵门控 | `commanager.go:221` | `state.eventSink != nil` → `len(state.eventSinks) > 0`（一行） |
| `releaseAll` | `commanager.go:306-323` | 外层加 `range` 循环；**单个 registration 的 disconnect + quarantine 逻辑逐字不变** |
| `ReplaceSTAEventSink` | `com_event_sink_windows.go:14-47` | 增加 IID 键参数；事务性「先断旧再 Advise 新」变为 per-key |
| `ClearSTAEventSink` | `com_event_sink_windows.go:51-65` | 增加 IID 键，或清除全部 |

### 7.2 论证

- 拆解后这 5 处**全部落在 `staExecutor` 与 `comSTAState` 内部**
- `busyBinding` 与 `callPipeline` **完全不触碰** `eventSink`
- ⟹ D2 的单一所有权把多 sink 的改动面**收窄**到两个类型，而非扩大

`staEventSinkRegistration` 的聚合语义（`2026-08-17` 缺陷 E）**原封不动**。正是它把 sink / connection point / cookie 的所有权与 `disconnect()` 的失败语义封装成一个不可拆分单元，才使 map 化只需在外层加一层循环，而不必重新推导每个 registration 的清理规则。

---

## 8. STA 主循环合并（`design.md — D5`）

### 8.1 目标形态

```go
for {
    var pump <-chan time.Time
    if state.eventSink != nil {
        // 事件 sink 已 Advise：先排空 Windows 消息（COM Invoke 经 dispatchMessage 投递）
        var msg x64MSG
        for peekMessage(&msg) {
            dispatchMessage(&msg)
        }
        pump = time.After(staPumpInterval)
    }
    select {
    case <-stop:
        slog.Info("ComManager STA worker stopped")
        return
    case task := <-tasks:
        if m.rejectStoppedSTATask(task, stop) {
            return
        }
        m.runSTATask(task)
    case <-pump:
        // pump == nil 时该 case 永久阻塞 ⟹ 与合并前的纯阻塞 select 逐字等价
    }
}
```

### 8.2 关键性质

- **无 sink 时零空转唤醒**：Go 中从 `nil` channel 接收永久阻塞，因此 `case <-pump` 等价于不存在，行为与合并前的两 case `select` 逐字相同
- **动态响应 sink 变化**：`eventSink` 可在循环运行期间由 `ReplaceSTAEventSink` / `ClearSTAEventSink` 任务设置或清除，因此 `pump` 必须**每轮重建**；一次性创建的 `Ticker` 无法响应该变化
- **仍用 `time.After` 而非复用 `Timer`**：与当前实现（`commanager.go:239`）的分配行为完全相同。为 10ms 粒度的定时器垃圾引入 `Timer` 复用会增加状态管理复杂度，且违背本层"零回归"要求

### 8.3 拒绝的替代方案

无条件 tick（不论有无 sink 都带 10ms 超时）：无 sink 时每秒 100 次空唤醒。为少写一份代码付出持续运行时代价，与本 change"精简设计"的目标背道而驰。

---

## 9. `staCallPolicy` 形式化（`design.md — D6`）

### 9.1 死取值消除带来的意外收益

策略描述符声明 `logVerbosity int` 并注释「0=silent, 1=error_only, 2=all_phases」（`com_methods.go:26-27`），但四份策略字面量实际取值为 **1, 1, 1, 2** —— **`0 = silent` 从未被使用**。

删除该取值后，`policy.logVerbosity >= 1` **恒为真**，`com_methods.go:127 / 140 / 158 / 170 / 194` 五处条件判断可直接消除（改为无条件调用）。10 处判断降为 5 处。

### 9.2 目标形态

```
logVerbosity int（0/1/2 魔数）      →   type comLogVerbosity uint8
  10 处 >= 1 / >= 2 散布判断              logErrorOnly  (零值，安全默认)
                                          logAllPhases
                                      →   5 处经 policy.logsAllPhases() 语义化判定
```

零值语义从"静默"变为"只记错误"——**零值陷阱按构造消失**，而非靠运行时守卫。

### 9.3 构造器：必填参数 + 选项结构体

```go
newSTACallPolicy(comOperationMutating, invokeCallMethod, staCallOptions{
    markMutating:       true,
    memberKindOverride: true,
})
```

- `baseKind` 与 `invoke` 是**必填形参** ⟹ 遗漏是**编译错误**，取代 `init()`（`com_methods.go:92-103`）的运行时 panic 守卫
- 其余 4 个维度经选项结构体，保留上一轮"四份全字段显式字面量，逐字段对照差异表"的可核对性
- **不用 functional options**：4 个包内静态字面量，变参闭包机制是过度设计（functional options 面向可扩展的公共 API）

### 9.4 不动的部分

- 四种调用形态各一份策略描述符的**结构**保持不变——它是 `2026-08-15-refactor-utils-com-layer` 合并 4 份重复脚手架的成果，退回会重新引入该 change 修复的策略漂移
- `runSTACallWithPolicy` 七步管道的**步骤顺序与 defer 注册顺序逐字不变**

---

## 10. 验证策略：把正确性转化为编译期与确定性 diff

项目禁止测试文件，门禁仅 `go build` / `go vet` / `go fmt`（`CLAUDE.md — Verification`）。上一轮重构的改动全是编译器可捕获的机械变换；本轮涉及状态所有权迁移，编译器捕获不到"所有权划分是否仍满足 STA 亲和性"。

因此本 change 的"测试策略"形态是：**尽可能把正确性转化为编译器或确定性 diff 能证明的形式**。

### 10.1 手段清单

| 手段 | 证明什么 | 强度 |
|---|---|---|
| 能力令牌（删除 `stateOnSTA()`） | STA-only 操作无 state 不可调用；"重读 `m.sta`"不可表达 | **编译期** |
| 构造器必填参数（`newSTACallPolicy`） | 策略零值陷阱不可表达 | **编译期** |
| `comLogVerbosity` 零值 = `logErrorOnly` | 遗漏日志级别不会退化为静默 | **编译期** |
| `go doc -all ./utils` 前后 diff | 既有导出符号逐行一致；新增仅 §5.1 的配置注入入口 | 确定性 diff |
| 5 个作用域入口的 diff 形状核验（§6.1） | 引用计数逻辑未被触碰 | 确定性 diff（小到可完全人工核验） |
| `git diff --stat` 范围核查 | 改动仅落在 `utils/`、`config/` 及接线点，`sapgui/` 与 `handle/` 的 1500+ 调用点零改动 | 确定性 diff |
| `go vet` | printf 格式、锁复制等 | 静态 |

### 10.2 局限（不粉饰）

1. **令牌证明"你持有 state"，不证明"你在那个 goroutine 上"。** 真正的 OS 线程亲和性无法由 Go 类型系统表达。缓解手段是**收窄产出点**——只有 `staExecutor` 的任务闭包能获得 `*comSTAState`，而该 state 由 `runtime.LockOSThread()` 的 goroutine 独占创建（`commanager.go:194, 204`）。这把"可能在任何地方违规"收窄为"只可能在故意把 state 传出闭包时违规"，是可审查的有限面。

2. **COM 运行时行为无法在无 SAP GUI 的环境中验证。** 记为真机待验债务，与 `2026-08-15-refactor-utils-com-layer`、`2026-08-17-fix-event-sink-com-safety` 两个归档 change 的做法一致。

3. **数据竞争的消除是结构性论证，不是 `-race` 实测。** 项目无法运行测试二进制，因此"竞争已消除"依据的是"读取点已不存在"这一编译期事实，而非运行时检测。

---

## 11. 分层实施与回退

沿用 `design.md — Migration Plan` 的 7 层，每层独立可构建、可回退：

| 层 | 内容 | 风险 | 本文档对应章节 |
|---|---|---|---|
| 1 | 死代码与死分支清理 | 最低（纯删减，编译器全覆盖） | — |
| 2 | 常量收敛 | 最低（纯提取） | §5 |
| 3 | 配置注入通道 | 低（新增，不改默认值） | §5.1 |
| 4 | 超时参数化 | 中（触碰 `ComExecutionContext`） | §4 |
| 5 | STA 主循环合并 | 中（唯一触及热路径调度） | §8 |
| 6 | `staCallPolicy` 形式化 | 中 | §9 |
| 7 | 职责拆解 + 令牌化 | **最高**（状态所有权迁移） | §1–§3, §6, §7 |

第 7 层是唯一的结构性手术层，必须独立成 commit：若需回退，不牵连 1–6 层已落地的收益。

---

## 12. 未决事项

无。`design.md` 的两个 Open Question 已在 §4 与 §5 解决，`tasks.md` 8.5 / 8.8 的验收前置已在 §6 与 §7 给出具体路径。
