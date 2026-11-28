# 代码审查记录

`review_mode: thorough`。执行方式为主会话内联审查（用户在 build 阶段明确选择，理由：本会话有「除非用户要求否则不调用 Agent 工具」的约束，用户选择尊重该约束而非授权子代理）。

内联审查的已知局限：审查与实施在同一上下文中进行，客观性弱于隔离的 reviewer subagent。缓解手段是逐条对照预设的审查重点清单，并把结论落到本文件。

---

## 分段审查 #1 — Task 0 / 1 / 2

- 范围：`2da87eb..3041ccd`
- 源码文件：`utils/com_errors.go`、`com_busy_guard.go`、`sap.go`、`commanager.go`、`com_locator_target.go`、`com_dispatch.go`、`com_helpers.go`
- 门禁：`go build ./...` / `go vet ./...` / `gofmt -l .` 三条均无输出
- 导出面：声明行 59 → 57，差异恰为 `ComManager.ToBool` / `ComManager.ToInt32` 两个方法转发

### 审查点 1：`releaseAllReverse` 提取是否改变引用计数语义 — 通过

三处原实现（两处错误路径 + 一处返回闭包）的迭代顺序均为降序索引，提取后一致。闭包捕获的是 `releases` 变量本身；闭包在 `append` 循环结束后才创建，故新旧实现都在调用时读到最终切片。**释放顺序与释放次数均未变。**

### 审查点 2：`IsSapGuiRunning` 循环改写的路径等价性 — 通过

| 情形 | 原实现 | 新实现 |
|---|---|---|
| `Process32First` 失败 | `return nil` → `false` | `return false` |
| 找到 saplogon.exe | `&sapProcessInfo{}` → `true` | `return true` |
| `Process32Next` 枚举耗尽 | `break` → `return nil` → `false` | `return false` |
| `Process32Next` 真实错误 | 同上 → `false` | `return false` |

`defer windows.CloseHandle(snapshot)` 在所有 `return` 之前注册，全路径生效。

### 审查点 3：死分支删除的前提 — 通过（附 1 项 Minor）

`&ComManager{busyGuard: newBusyGuard()}`（`utils/commanager.go:131`）是**全仓唯一**构造点；无 `new(ComManager)`；`sapgui/` 与 `handle/` 均无构造。前提成立。

**Minor（已接受，不修）**：`ComManager` 是导出类型，外部理论上可写 `&utils.ComManager{}` 得到 nil `busyGuard`，从而在 `checkBusyGuardOnCOMThread` 处 panic。

接受理由与影响范围：
- 这种零值实例同时具有 nil `tasks`/`stop`/`done`，且不是 `GetComManager()` 返回的单例，会直接破坏「进程内单一 STA apartment」这一更根本的不变量——nil `busyGuard` 是其中最轻的症状
- 被删除的懒初始化本身也不构成安全网：它在 STA 线程内无锁写 `m.busyGuard` 字段，多 goroutine 下自身即为数据竞争
- Task 7c 把 `ComManager` 降为仅持协作者指针的 Facade 后，零值实例在任何方法上都会失败，此顾虑自然消解
- 影响范围：仅限外部包绕过 `GetComManager()` 直接零构造，当前全仓无此用法

### 审查点 4：常量取值 — 通过

diff 核验四组一一对应且逐字未变：`16`↔`maxSessionParentWalkDepth`、`65536`↔`maxBSTRLength`、`4096`↔`bstrFallbackScanLength`、`10ms`↔`staPumpInterval`。

### 结论

Critical 0 / Important 0 / Minor 1（已记录接受理由）。**可继续 Task 3。**

---

## 分段审查 #2 — Task 3 / 4 / 5

- 范围：`a0a404c..e204e10`
- 源码文件：`utils/com_tuning.go`（新增）、`utils/busy_guard.go`、`utils/com_execution_context.go`、`utils/commanager.go`、`config/ConfigType.go`、`config/config.go`、`main.go`、`handle/pipe_worker_windows.go`
- 门禁：三条均无输出
- 导出面：Task 3 新增 `ComTuning` + `ApplyComTuning`（计划允许的唯一新增）；Task 4、5 零变化

### 审查点 1：`COMTaskTimeout()` 在构造器中调用是否引入自死锁 — 通过

`NewComExecutionContext` 内调用 `COMTaskTimeout()` → `GetComManager().TaskTimeout()` → `m.mu.Lock()`。`sync.Mutex` 不可重入，若存在"持 `m.mu` 时构造 execution"的路径即死锁。

核查结论：`utils` 包内**无任何** `NewComExecutionContext` 调用点（唯一引用是 `NewScopedComExecutionContext:62` 的内部转调，该处不持锁）。locator 派生链走 `snapshotComExecutionContext`，它只做字段复制、不取任何锁。外部 4 处构造点均在包外，不可能持有 `m.mu`。**风险不成立。**

### 审查点 2：`tuningMu` 与 `g.mu` 的锁序 — 通过

两处 TTL 读取器调用均在 `g.mu` 临界区**之外**：
- `markUncertain`：`until := time.Now().Add(busyGuardUncertainTTL())` 在 `g.mu.Lock()` 之前（`busy_guard.go:61-62`）
- `decision`：`busyGuardReadTTL()` 在 `g.mu.Unlock()` 之后（`busy_guard.go:94-100`）

两把锁从不嵌套，不存在锁序反转。

### 审查点 3：超时快照的构造时序 — 通过

快照语义要求 execution 构造发生在配置注入之后，否则会快照到默认值。核查全部构造点：

| 构造点 | 时序 |
|---|---|
| `pipe_worker_windows.go:161`（`adviseWorkerEventSink`） | 在 `ensurePipeWorkerSapgui()`（`:110`）之后 ✓ |
| `pipe_worker_windows.go:2359` | 同上（由 `:161` 调用） ✓ |
| `pipe_worker_protocol.go:63` | per-request，远在 worker 初始化之后 ✓ |
| `examples/basic`、`examples/simple` | 不经 `sapgui.Init`，快照默认 20s——与重构前读全局默认值行为一致 ✓ |

### 审查点 4：`snapshotComExecutionContext` 字段遗漏 — 通过

`timeout` 已加入逐字段复制。该函数是 locator 派生链每一跳的必经路径，遗漏会让派生目标超时静默归零；已在注释中标注此约束，供后续新增字段时参照。

### 审查点 5：主循环 nil channel 合并 — 通过

- 四个派发要素（`case <-stop`、`case task := <-tasks`、`rejectStoppedSTATask`、`runSTATask`）各出现 1 次，合并前各 2 次
- nil channel 三要点齐备：`var pump <-chan time.Time` 零值声明、仅在 `eventSink != nil` 内赋值、`case <-pump` 空分支体
- `pump` 每轮重建，可响应运行期间的 sink 设置/清除

### 结论

Critical 0 / Important 0 / Minor 0。**可继续 Task 6。**

---

## 分段审查 #3 — Task 6 / 7a

- 范围：`8c1b87e..78fd717`
- 源码文件：`utils/com_methods.go`、`com_request_scope.go`、`com_locator.go`、`com_locator_target.go`、`com_busy_guard.go`、`busy_guard.go`、`com_session_probe.go`、`commanager.go`
- 门禁：三条均无输出
- 导出面：Task 6、7a 均零变化

### 审查点 1：数据竞争是否被结构性消除 — 通过

`m.sta` 的全部访问点及其锁状态：

| 位置 | 操作 | 锁 |
|---|---|---|
| `commanager.go:211` | 写（worker 启动绑定） | `m.mu` |
| `commanager.go:216-217` | 读 + 写（worker 退出解绑） | `m.mu` |
| `commanager.go:356` | 读（派发时快照，令牌产出点） | `m.mu` |
| `commanager.go:429` | 写（超时 detach） | `m.mu` |

`releaseAll(state)`（`:214`）使用 worker goroutine 的局部 `state`，不重读字段。

**无锁读取点已不存在**——竞争不是被"加锁修好"，而是读取路径本身被删除。Design Doc §1.3 的两个缺陷（形式竞争 + 孤儿任务语义矛盾）同时消除。

### 审查点 2：令牌产出点是否唯一 — 通过

`state := m.sta` 全仓仅 1 处（`runInSTAStateContext:356`）；`&comSTAState{}` 仅 1 处（`runSTAWorker:209`，`runtime.LockOSThread()` 的 goroutine 内）。令牌只能经派发闭包获得，无旁路。

### 审查点 3：A/B 分类边界 — 通过

A 类 27 个签名接收 `*comSTAState`（含 `comSTAState` 自身的 8 个方法）。B 类 9 个函数签名逐字未变，已 grep 核验无一误加令牌：`checkSessionBusyOnCOMThread`、`readProbeBusyOnSTA`、`readIdleSessionIdentityOnSTA`、`readInt32PropertyOnSTA`、`variantToStringSliceOnCOMThread`、`variantValueOnCOMThread`、`rawPropertyString`、`variantToStringSliceWith`、`variantElemToStringWith`。

`variantValueOnCOMThread` 作为具名 convert 传入的 2 处，用丢弃令牌的闭包包装，保持 B 类签名不变——这是刻意选择，避免 B 类被令牌污染。

### 审查点 4：引用计数 diff 形状（Design Doc §6.1 的核心验收） — 通过

`com_request_scope.go` 的 8 条可执行引用计数语句重构前后逐条对应：

| 语句 | 前 | 后 |
|---|---|---|
| `cached.AddRef()` | :49 | :51 |
| `dispatch.AddRef()`（cacheDispatch 存入） | :60 | :62 |
| `dispatch.AddRef()`（retainDispatch） | :78 | :83 |
| `dispatch.Release()` | :89 | :94 |
| `delete(scope.dispatches, key)` | :91 | :96 |
| `clear(scope.busyChecked)` | :111 | :116 |
| `delete(state.requestScopes, scopeID)` | :161 | :154 |
| `delete(s.requestScopes, scopeID)` | :173 | :166 |

顺序一致、内容逐字相同，仅行号因注释增加而位移。红旗 grep（`AddRef|Release|delete|clear`）在 diff 中的命中全为新增注释文本，无一为代码变更。

### 审查点 5：Task 6 策略构造器化 — 通过

- 四份策略 24 个字段值与重构前一致（显式传入 8 项 + 依赖零值 16 项）
- `logSilent` 死取值删除后 `>= 1` 恒真，5 处条件包裹消除；剩余 5 处经 `logsAllPhases()` 语义化
- `init()` panic 守卫删除，约束由构造器必填形参在编译期保证
- 七步管道顺序与三个 defer 注册顺序逐字未变

### 审查点 6：硬约束复核 — 通过

两个探针函数仍独立；`busy_guard.go` / `com_busy_guard.go` 仍分立；`staEventSinkRegistration` 未改动。

### 结论

Critical 0 / Important 0 / Minor 0。**可继续 Task 7b。**

---

## 最终完整审查 — 全 change 范围

- 范围：`2da87eb..HEAD`（全部 7 层）
- 门禁：`go build ./...` / `go vet ./...` / `gofmt -l .` 三条均无输出
- 导出面：声明行 59 → 59，差异恰为三类（删 2 个方法转发 + 新增 `ComTuning` / `ApplyComTuning`）
- 范围：`sapgui/` **零改动**；`handle/` 仅 6 行注入接线

### 审查点 1：四协作者的状态归属是否自洽 — 通过

| 类型 | 持有状态 | 评价 |
|---|---|---|
| `staExecutor` | `mu`/`tasks`/`stop`/`done`/`running`/`sta`/`nextTaskID`/`taskTimeout`/`onTaskTimeout`/`eventSinkQuarantine` | 线程与派发全部内聚 |
| `comSTAState` | `sap`/`engine`/`requestScopes`/`eventSink` | STA 资源单一所有，兼能力令牌 |
| `busyBinding` | `guard *busyGuard` | 仅绑定层，纯状态机仍在 `busy_guard.go` |
| `callPipeline` | `executor` + `busy` 引用，无自有状态 | 符合设计 |
| `ComManager` | 三个协作者指针，**零 COM 状态** | 纯 Facade |

### 审查点 2：依赖方向 — 发现并修复 1 项设计退化

**问题**：拆解过程中，`sta_executor.go` 的超时分支写成了 `GetComManager().markSessionUncertain(...)`——协作者绕过全局单例调用兄弟协作者。拆解前该处是 `m.markSessionUncertain(...)` 的自调用，拆解后退化为**隐式全局依赖**，正是本次重构意在消除的耦合类型。

**修复**：改为显式回调 `onTaskTimeout func(reason string)`，由 `newComManager()` 接线。执行器只报告"任务超时"这一事实，不需要知道 Busy 语义，也不反向依赖单例。依赖方向恢复单向（门面 → 协作者）。

修复后核验：`grep "GetComManager()" utils/sta_executor.go` 零命中。其余 `GetComManager()` 调用均位于包级便捷函数与包级转发点，属正常入口。

### 审查点 3：硬约束终检 — 全部守住

两个探针函数仍独立；`busy_guard.go` / `com_busy_guard.go` 仍分立；`staEventSinkRegistration` 三字段聚合未变；Busy TTL 默认值仍为 200ms/10s；`utils` 不 import `config`；`runSTACallWithPolicy` 七步顺序与 defer 注册顺序逐字未变；未退回四份脚手架。

### 审查点 4：净行数 — 如实记录

`utils/` 3291 → 3443 行（+152）。本 change 目标非减行数：增量来自新增配置注入能力（`com_tuning.go` 72 行）与把隐含约束写成显式设计注释；死代码删除净减 61 行。

### 结论

Critical 0 / Important 0（1 项设计退化在审查中发现并已修复）/ Minor 1（分段审查 #1 记录的零值 `ComManager` 顾虑，已随 Facade 化自然消解）。

**可进入 verify 阶段。**
