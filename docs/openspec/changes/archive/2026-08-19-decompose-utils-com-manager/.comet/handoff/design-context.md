# Comet Design Handoff

- Change: decompose-utils-com-manager
- Phase: design
- Mode: compact
- Context hash: 4565db99e9ebe098bfab09a4dbd6a3a0dccf1c3dce7000b79e41347232ac1a2f

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## docs/openspec/changes/decompose-utils-com-manager/proposal.md

- Source: docs/openspec/changes/decompose-utils-com-manager/proposal.md
- Lines: 1-97
- SHA256: 9bd3c7abe0bb0c5faefb792455549d2b7731990973ee52388d7256a332d38811

[TRUNCATED]

```md
## Why

`utils/` 是 18 个文件、3291 行的 SAP GUI COM 层底座，被 `sapgui/`（88 文件）与 `handle/`（66 文件）以 1500+ 处调用消费。2026-08-15 的 `refactor-utils-com-layer` 已经合并了 4 份重复的 STA 调用脚手架、删除死常量、收窄导出面并修了 3 个缺陷；那一轮解决的是**同层内的横向重复**。本轮针对的是它**明确未触及的纵向问题**：职责归属与可配置性。

- **`ComManager` 是 God Object，上一轮只做了文件级拆分而非职责拆分。** `commanager.go:6-18` 的文件头注释列出 5 个"已拆分到专门模块"，但 `com_methods.go`、`com_busy_guard.go`、`com_errors.go`、`com_request_scope.go` 中的函数**仍全部是 `*ComManager` 的方法**——文件分了，类型没分。单一类型同时承担：STA 线程生命周期、任务队列、超时配置、ScriptingEngine 缓存、Busy 守卫、请求作用域缓存、事件 sink 所有权、错误格式化、类型转换、COM 调用管道。其中 `isOleError`（`com_errors.go:19`）、`ToBool`/`ToInt32`（`commanager.go:628-631`）根本不使用接收者 `m`，是纯函数披着方法外壳。

- **COM 任务超时是全局可变状态，而承载它的参数对象早已存在却没用上。** `m.taskTimeout`（`commanager.go:61`）与 STA channel 共用同一把 `m.mu`，每次派发要取三次锁读它（`commanager.go:391 / 417 / 478`）；且它是进程级可变的——`SetTaskTimeout` 可在任意时刻改写，正在排队的任务与其超时判据之间没有绑定关系。与此同时 `ComExecutionContext`（`com_execution_context.go:25`）**已经是每次 COM 调用随目标传递的执行策略参数对象**，它携带了 `TaskPolicy`，唯独没携带 timeout。策略的两半被拆在了两个所有权层级上。

- **时间与边界常量无配置入口，与已配置化的超时形成不一致。** `comTaskTimeoutSeconds` 有完整的 config → `sapgui.Init` → `SetTaskTimeout` 注入链路，但同为运行时调优参数的 Busy 守卫 TTL（`busy_guard.go:18-19`，200ms / 10s）只是包级常量；消息泵 tick（`commanager.go:239`，10ms）、父链遍历深度（`com_dispatch.go:30`，16）、BSTR 长度上限（`com_helpers.go:83,91`，65536 / 4096）连常量都不是，是内联字面量。同一层内两套待遇。

- **上一轮只审计了导出面，遗漏了非导出死代码。** 其 proposal 原话是"66 个导出名中 20 个零外部引用，但**无一是真死代码**"——该结论对导出面成立，但 `containsAny`（`com_errors.go:31`）与 `isApplicationTreeMutation`（`com_busy_guard.go:108`）是**非导出且全仓零调用者**的真死函数，未被覆盖。

现在做的理由：下一个已规划的 change 要接入 session 级事件（StartRequest / EndRequest / ProgressIndicator / AbapScriptingEvent）并需要**多个 sink 共存**（见 `2026-08-17-fix-event-sink-com-safety` 的 Why 与 `commanager.go:121-123` 的字段注释）。多 sink 会同时触碰 STA 生命周期、事件订阅所有权和消息泵三块职责——正是当前全部糊在 `ComManager` 上的那三块。先完成职责拆分，后续接线才不会在 God Object 上继续叠加。

## What Changes

**职责拆解（本 change 的定义性工作）**

- 把 `ComManager` 按职责拆为独立协作类型：STA 执行器（线程生命周期 + 任务队列 + 消息泵）、Busy 守卫绑定层、请求作用域缓存、COM 调用管道。`ComManager` 保留为**门面（Facade）**，`GetComManager()` 的进程级单例语义与 `sapgui.Init()` 调用链（`sapgui/GuiComponent.go:1219-1225`）不变。
- 不使用接收者的伪方法降为包级纯函数：`isOleError`、`ToBool`/`ToInt32` 的方法转发外壳（`commanager.go:628-631`）。

**超时参数化**

- 把 COM 任务超时并入 `ComExecutionContext`，与既有的 `TaskPolicy` 合为同一个执行策略参数对象。`execution == nil` 的默认路径仍取配置值，行为与重构前一致。
- `SetTaskTimeout` / `TaskTimeout()` / `COMTaskTimeout()` 的导出签名保持不变（`COMTaskTimeout()` 有外部调用点 `handle/worker_dispatch.go:584`）。

**常量配置化 — 配置化 ≠ 改默认值**

- 新增 config 项承载 Busy 守卫 TTL，字段风格对齐既有 `comTaskTimeoutSeconds`。**默认值保持 200ms / 10s 不变**。
- 消息泵 tick、父链遍历深度、BSTR 长度上限从内联字面量提升为具名常量（是否进一步配置化在 design 阶段定夺）。

**死代码与残留样板清理**

- 删除真死代码：`containsAny`（`com_errors.go:31`）、`isApplicationTreeMutation`（`com_busy_guard.go:108`）、`sapProcessInfo.ParentPID`（`sap.go:60`，只写不读）。
- 删除 `busyGuard` 懒初始化的 3 份死分支（`com_busy_guard.go:24 / 33 / 82`）——单例构造 `commanager.go:126` 已保证其非 nil。
- 收敛写了 3 遍的反向释放循环（`com_locator_target.go:63-66 / 70-73 / 87-89`）。

**`staCallPolicy` 增量打磨（打磨上一轮的成果，非推翻）**

- `staCallPolicy`（`com_methods.go:15-33`）是上一轮合并 4 份脚手架的产物，方向正确但落地形态有毛刺：4 个 bool 标志 + `logVerbosity int` 魔数（0/1/2）在管道内散成 10 处 `>= 1` / `>= 2` 判断，还需要 `init()`（`com_methods.go:92-103`）用 panic 兜"防零值陷阱"。改为构造器/选项模式，把零值约束移到编译期。

**明确不做（非目标）**

前三条是对既有归档决策的尊重，不因本轮范围更深而推翻：

- **不合并两个探针函数** `ProbeSessionBusyByID` / `ReadIdleSessionIdentityByID`。`2026-08-15-refactor-utils-com-layer` 已明确列为非目标：一次 `runInSTAWithExecutionContext` = 一个排队 `comTask`，"先读 Busy 再读身份"在单 task 内原子；拆开会让 Busy 在两次读取间翻转，违反 `debugger-lifecycle` 的「禁止并发 Busy probe 和普通 COM action」，并丢失 MCP 可观测的 `probe_phase` 字段。`wrapProbeError` 是该轮的"窄去重"成果，保留。
- **不合并 `busy_guard.go` 与 `com_busy_guard.go`**。同一归档 change 明确其为"纯状态机 vs ComManager 绑定"的干净分层。
- **不改动 `staEventSinkRegistration` 的聚合语义**。`2026-08-17-fix-event-sink-com-safety`（缺陷 E）刚落地；`commanager.go:121-123` 注明"单 sink 语义是有意的；多 sink 只需把该字段换为 registration map"。本次拆解必须**保留该演进路径**，不得使多 sink 接线变难。
- **不改变 Busy 门控判定语义**：TTL 默认取值、uncertain 语义、bypass 清单均不变。
- **不改变 utils 任何导出 API 签名**。1500+ 调用点零改动（`CallVoidMethod` 265、`CallMethodValue` 228、`GetPropertyValue` 161、`VariantAs` 137、`GetInt32Property` 135…）。
- 不改动 `sapgui/` 与 `handle/` 的业务逻辑。
- 不改变 STA 单线程串行模型、进程隔离模型、COM 引用计数策略。
- 不新增测试文件（项目交付门禁为 build + 静态检查，见 `CLAUDE.md` "Verification" 节）。
- 不做真机 SAP 抽验作为门禁（与既有归档 change 做法一致，记为待验债务）。

**不拆分为多个 change 的理由**：单包重构，各部分强耦合——职责拆解依赖死代码清理与常量收敛先行，否则要在移动中的目标上做手术；导出面冻结意味着不存在可独立设计、构建、验证、归档的对外能力切片。

## Capabilities

### New Capabilities

无。本次不引入新能力。

### Modified Capabilities

无。现有 4 个 spec（`alv-grid-operations`、`debugger-lifecycle`、`gui-data-export`、`session-state-reporting`）定义的都是 MCP coordinator 的响应契约，均未规定 utils COM 层的内部类型结构、超时所有权或常量取值来源。

本 change 为纯内部重构：导出面签名冻结、Busy 门控判定语义不变、TTL 默认值不变、MCP 可观测响应不变。因此 `.openspec.yaml` 设置 `skip_specs: true`，不臆造 spec 增量来满足校验。此处理与两个同类归档 change（`2026-08-15-refactor-utils-com-layer`、`2026-08-17-fix-event-sink-com-safety`）一致。

## Impact

**直接改动**

| 范围 | 内容 |
|------|------|
| `utils/`（18 文件 3291 行） | 职责拆解主体。核心集中在 `commanager.go`(631)、`com_methods.go`(489)、`com_session_probe.go`(288)、`com_helpers.go`(269)、`busy_guard.go`(247)、`com_locator.go`(230)、`com_request_scope.go`(175) |
| `config/` | 新增 Busy 守卫 TTL 配置项（`ConfigType.go` + `config.go` 默认值），风格对齐 `comTaskTimeoutSeconds` |
| `ComExecutionContext` 构造点 | 4 处（`NewComExecutionContext` 3 处 + `NewScopedComExecutionContext` 1 处），承载 timeout 并入 |

**不涉及**：`sapgui/` 业务逻辑、`handle/` 业务处理器、`tools_register.go`、MCP 响应结构与错误文案。

```

Full source: docs/openspec/changes/decompose-utils-com-manager/proposal.md

## docs/openspec/changes/decompose-utils-com-manager/design.md

- Source: docs/openspec/changes/decompose-utils-com-manager/design.md
- Lines: 1-134
- SHA256: aebc72e8b87d964a65a2b6d4f2772d45867a365e2e4b620a44a64b6030ead23e

[TRUNCATED]

```md
## Context

动机与问题清单见 `proposal.md — Why`，此处不重复。本节只列约束边界。

**包依赖形态（硬约束）**：`utils` 与 `config` 都是叶子包，互不依赖；接线由 `main.go` / `handle/pipe_worker_windows.go` 经 `sapgui.Init()` 完成（`sapgui → utils` 单向）。当前唯一的运行时参数注入通道是 `sapgui.Init(taskTimeout ...time.Duration)` → `utils.SetTaskTimeout()`。

**STA 亲和性（硬约束）**：`comSTAState` 持有的 `sap` / `engine` / `requestScopes` / `eventSink` 只能在 STA worker goroutine 内访问。`detachStuckSTAWorker`（`commanager.go:433`）依赖"整组 tasks/stop/done/sta 原子替换"来实现超时后的惰性重建——任何把 state 拆散给多个持有者的方案都会破坏该原子性。

**演进约束**：`commanager.go:121-123` 注明单 sink 是有意设计，"多 sink 只需把该字段换为 registration map"。下一个已规划 change 需要多 sink 共存。

**回归网缺口**：项目禁止测试文件，门禁只有 `go build` / `go vet` / `go fmt`。上一轮重构的改动是编译器可捕获的机械变换；本轮涉及状态所有权迁移，编译器捕获不到"所有权划分是否仍满足 STA 亲和性"。

## Goals / Non-Goals

**Goals（设计层面，proposal 范围之外的补充边界）：**

- 拆解后的类型划分要让"下一个多 sink change"变容易，而非变难——事件订阅所有权必须有明确归属，且能从单 registration 平滑扩为 map。
- 消除重复时优先选**零运行时开销**的方案；不接受"为了少写一份代码而引入空转唤醒"。
- 配置注入不得破坏 `utils` 的叶子包属性。

**Non-Goals（设计层面）：**

- 不把 `utils` 拆成多个子包。子包会改变导入路径并引入循环依赖风险，收益（可见性隔离）可用同包内未导出类型达成。
- 不引入依赖注入框架或接口抽象层。当前每个职责只有一个实现，接口化只会重演 `variantToStringSliceWith`（`com_helpers.go:147`）那种"注入点只有一个实现"的空抽象。
- 不改变 `runSTACallWithPolicy` 七步管道的步骤顺序与 defer 注册顺序（上一轮已逐字段对照落地，本轮只改策略的**表达形式**）。

## Decisions

### D1 — 同包内拆为未导出协作类型，`ComManager` 降为门面

**决定**：在 `utils` 包内把职责拆为 4 个未导出类型（STA 执行器、Busy 守卫绑定层、请求作用域缓存、COM 调用管道），`ComManager` 保留为 Facade，仅持有协作者并转发。`GetComManager()` 单例语义、既有方法集、`sapgui.Init()` 调用链均不变。

**为什么不是别的**：

| 方案 | 否决理由 |
|------|---------|
| 仅把不用 receiver 的方法降为包级函数 | 只处理了 `isOleError` / `ToBool` / `ToInt32` 三处表象，10 项职责仍在一个类型上 |
| 拆为独立子包 `utils/com/sta` 等 | 改导入路径；且 Busy 守卫需要调用管道、调用管道需要 STA 执行器、请求作用域需要 STA state，跨包会形成循环依赖，必须再引入接口层来打破——为拆而拆 |
| 拆为独立**导出**类型 | 扩大导出面，与"导出面冻结"目标相悖；调用方无一需要直接持有这些类型 |

**代价**：同包内拆分不提供编译期的可见性隔离，纪律靠约定维持。接受——收益是职责边界清晰，而非物理隔离。

### D2 — `comSTAState` 保持单一所有权，归 STA 执行器

**决定**：`comSTAState` 整体归 STA 执行器所有。其他协作者不持有 state 分片，一律通过执行器提供的"在 STA 内执行"入口（现有 `runInSTAState` / `runInSTAStateContext` 的内部形态）访问。

**理由**：`detachStuckSTAWorker` 的正确性建立在"state 与 tasks/stop/done 同生共死、整组替换"之上（`commanager.go:433-449` 只在 `m.tasks == stuckTasks` 时才解绑，避免误伤重建后的 worker）。若把 `requestScopes` 交给缓存类型、`eventSink` 交给订阅类型各自持有，超时重建时就需要多方协调回滚——把一个当前正确的原子操作变成分布式问题。

**被否决的替代**：各协作者各持 state 分片。否决理由如上。

**对多 sink 演进的影响**：`eventSink` 字段仍留在 `comSTAState` 内，升级为 `map[IID]*staEventSinkRegistration` 时只动执行器内部，不触碰其他协作者。演进路径保留 ✓

### D3 — 超时并入 `ComExecutionContext`，用可选值而非零值哨兵

**决定**：`ComExecutionContext` 增加可选超时（指针或等价的"已设置"标记），`nil`/未设置时回退到进程级配置值。`SetTaskTimeout` / `TaskTimeout()` / `COMTaskTimeout()` 三个既有导出保持签名不变，语义变为"进程级默认值"。

**为什么不用 `Timeout time.Duration` 零值哨兵**：`ComExecutionContext` 有 `snapshotComExecutionContext`（`com_execution_context.go:72`）做逐字段复制，还有 `NewComExecutionContext` / `NewScopedComExecutionContext` 两个构造点。零值 `0` 既可能表示"没设置"也可能表示"立即超时"，正是 `staCallPolicy` 已经踩过的坑——它不得不用 `init()` panic 来兜零值陷阱（`com_methods.go:92-103`）。同一个包内不应重复同一个错误。

**与 `ComTaskPolicyWaitForCompletion` 的关系**：该策略走 `context.WithoutCancel`，本就不设 deadline（`commanager.go:474-476`）。超时值对它无意义，二者是**互斥维度**而非叠加维度。设计上须显式表达这一点，不能让"设了 timeout 又选了 WaitForCompletion"变成静默忽略。

**开放点（留给 Design Doc）**：互斥关系的表达形式——是让策略本身携带超时（`ComTaskPolicy` 从枚举升为带载荷的类型），还是保持两字段但在构造器内校验。两种都不改变本文档的其余决策与任务拆分。

### D4 — 配置经新增的单一注入入口，不让 `utils` import `config`

**决定**：新增一个 utils 侧的调优参数聚合类型 + 单个 setter，由 `main.go` / `pipe_worker` 在现有 `sapgui.Init()` 附近调用。`utils` 不 import `config`。

**为什么不扩 `sapgui.Init` 变参**：`Init(taskTimeout ...time.Duration)` 已经是变参，再加参数会退化成位置依赖的 `Init(t1, t2, t3)`——不可读且无法向后扩展。且 `sapgui.Init` 是导出 API。

**为什么不让 `utils` import `config`**：会把叶子包变成依赖节点。当前 `utils` 无项目内依赖，这是它能被 `sapgui`(88 文件) 和 `handle`(66 文件) 双向消费而不产生循环的原因。

**默认值处理**：聚合类型的未设置字段回退到既有常量值（Busy TTL 200ms / 10s）。**配置化 ≠ 改默认值**——不注入时行为与重构前逐字一致。

### D5 — STA 主循环用 nil channel 合并双分支，而非引入无条件轮询

**决定**：把 `commanager.go:220-255` 的 sink / 无 sink 双 `select` 合并为单个 `select`，泵 tick 用**每轮按需置为 nil 的 channel** 表达：

```
每轮循环:
  if 有 sink { 排空消息; pump = time.After(pumpInterval) }
  else       { pump = nil }        // 从 nil channel 接收永久阻塞

```

Full source: docs/openspec/changes/decompose-utils-com-manager/design.md

## docs/openspec/changes/decompose-utils-com-manager/tasks.md

- Source: docs/openspec/changes/decompose-utils-com-manager/tasks.md
- Lines: 1-81
- SHA256: 1086ff7d3d89d853a8d53bea879ede8b8bd394cbc1dfb4538dee3c099f3e61db

[TRUNCATED]

```md
## 1. 基线与证据固定

- [ ] 1.1 记录重构前基线：`go build ./...`、`go vet ./...`、`go fmt -l ./...` 三项输出存档，确认起点干净
- [ ] 1.2 生成导出面基线快照 `go doc -all ./utils`，落盘为对比基准（`design.md — D7` 的验收口径依据）
- [ ] 1.3 记录 `utils/` 各文件行数基线（当前 18 文件 3291 行），供收尾时统计净变化

## 2. 死代码与死分支清理（迁移第 1 层）

- [ ] 2.1 删除 `containsAny`（`utils/com_errors.go:31`）——全仓零调用者
- [ ] 2.2 删除 `isApplicationTreeMutation`（`utils/com_busy_guard.go:108`）——全仓零调用者
- [ ] 2.3 删除 `sapProcessInfo.ParentPID` 字段及其赋值（`utils/sap.go:60,93`）——只写不读；同时评估 `sapProcessInfo` 是否可退化为 bool（`IsSapGuiRunning` 是唯一消费者）
- [ ] 2.4 删除 `busyGuard` 懒初始化的 3 份死分支（`utils/com_busy_guard.go:24-26 / 33-35 / 82-84`）——单例构造 `commanager.go:126` 已保证非 nil
- [ ] 2.5 删除 `ToBool` / `ToInt32` 的方法转发外壳（`utils/commanager.go:627-631`），保留包级函数
- [ ] 2.6 把 `isOleError` 从 `*ComManager` 方法降为包级纯函数（`utils/com_errors.go:19`，不使用接收者），同步更新 `formatError:49` 调用点
- [ ] 2.7 收敛写了 3 遍的反向释放循环（`utils/com_locator_target.go:63-66 / 70-73 / 87-89`）为单一辅助
- [ ] 2.8 本层验证：`go build ./...` + `go vet ./...` + `go fmt -l ./...` 通过，导出面与 1.2 基线比对（本层不应有任何导出变化），提交

## 3. 常量收敛（迁移第 2 层）

- [ ] 3.1 消息泵 tick 从内联字面量提升为具名常量（`utils/commanager.go:239` 的 `10 * time.Millisecond`）
- [ ] 3.2 父链遍历深度上限提升为具名常量（`utils/com_dispatch.go:30` 的 `16`）
- [ ] 3.3 BSTR 长度上限与兜底缓冲提升为具名常量（`utils/com_helpers.go:83` 的 `65536`、`:91` 的 `4096`）
- [ ] 3.4 本层验证：`go build ./...` + `go vet ./...` + `go fmt -l ./...` 通过，确认三处取值与提升前逐字相同，提交

## 4. 配置注入通道（迁移第 3 层，`design.md — D4`）

- [ ] 4.1 在 `utils` 新增调优参数聚合类型 + 单个 setter；未设置字段回退到既有常量值。**`utils` 不得 import `config`**（叶子包属性是硬约束）
- [ ] 4.2 `busyGuardReadTTL`（`utils/busy_guard.go:18`，200ms）与 `busyGuardUncertainTTL`（`:19`，10s）改为从聚合类型读取，默认值保持不变
- [ ] 4.3 在 `config/ConfigType.go` + `config/config.go` 新增对应配置项，字段命名与默认值处理风格对齐既有 `comTaskTimeoutSeconds`
- [ ] 4.4 在 `main.go` 与 `handle/pipe_worker_windows.go:3709` 现有 `sapgui.Init()` 附近接线（**不扩 `sapgui.Init` 变参**，理由见 D4）
- [ ] 4.5 处理 tick / depth / BSTR 三项（第 3 组已提升为具名常量）：止于具名常量或进一步纳入聚合类型，按 Design Doc 对 `design.md — Open Questions` 第 2 项的定夺执行
- [ ] 4.6 本层验证：不注入配置时行为与重构前逐字一致（默认值路径）；注入后读取到配置值；`go build`/`vet`/`fmt` 通过；导出面新增项显式列举，提交

## 5. 超时参数化（迁移第 4 层，`design.md — D3`）

- [ ] 5.1 按 Design Doc 定夺的形式（策略带载荷 vs 构造器校验，`Open Questions` 第 1 项）为 `ComExecutionContext` 增加可选超时，**不得使用零值哨兵**（理由见 D3）
- [ ] 5.2 更新 `snapshotComExecutionContext`（`utils/com_execution_context.go:72`）逐字段复制，确保新字段被正确传播
- [ ] 5.3 更新 4 处构造点：`NewComExecutionContext`（`:41`）、`NewScopedComExecutionContext`（`:50`）及其外部调用方
- [ ] 5.4 `runInSTAWithExecutionContext`（`utils/commanager.go:460`）改为优先取 execution 携带的超时，`nil`/未设置时回退进程级默认值
- [ ] 5.5 显式表达超时与 `ComTaskPolicyWaitForCompletion` 的互斥关系，不得静默忽略（该策略走 `context.WithoutCancel`，本就不设 deadline）
- [ ] 5.6 确认 `SetTaskTimeout` / `TaskTimeout()` / `COMTaskTimeout()` 三个导出签名不变（`COMTaskTimeout()` 有外部调用点 `handle/worker_dispatch.go:584`）
- [ ] 5.7 本层验证：`execution == nil` 路径超时行为与重构前一致；`WaitForCompletion` 仍不继承前台取消与 deadline；`go build`/`vet`/`fmt` 通过，提交

## 6. STA 主循环合并（迁移第 5 层，`design.md — D5`）

- [ ] 6.1 用 nil channel 技巧把 `runSTAWorker` 的 sink / 无 sink 双 `select`（`utils/commanager.go:220-255`）合并为单个 `select`：有 sink 时 `pump = time.After(tick)`，无 sink 时 `pump = nil`
- [ ] 6.2 验证无 sink 路径**零空转唤醒**——与合并前的纯阻塞 `select` 行为逐字等价（这是本层的核心验收点，不接受无条件轮询）
- [ ] 6.3 验证 sink 可在循环运行期间由 `ReplaceSTAEventSink` 动态设置/清除时，pump 能按轮响应变化（不可用一次性创建的 ticker）
- [ ] 6.4 确认 `rejectStoppedSTATask`（`:260`）与 `runSTATask`（`:274`）的调用语义在合并后不变
- [ ] 6.5 本层验证：`go build`/`vet`/`fmt` 通过，独立成 commit 便于单独回退（唯一触及热路径调度的改动）

## 7. `staCallPolicy` 形式化（迁移第 6 层，`design.md — D6`）

- [ ] 7.1 为 `staCallPolicy`（`utils/com_methods.go:15-33`）引入构造器，强制提供 `invoke` 与 `baseKind`
- [ ] 7.2 `logVerbosity int` 魔数（0/1/2）替换为具名类型，管道内 10 处 `>= 1` / `>= 2` 判断（`:122,127,135,140,158,165,170,189,194,199`）收敛为语义化判定
- [ ] 7.3 删除 `init()` 的 panic 零值守卫（`utils/com_methods.go:92-103`）——约束已由构造器在编译期保证
- [ ] 7.4 保持四种调用形态各一份策略描述符的结构不变，**不退回四份脚手架**（会重新引入 `2026-08-15-refactor-utils-com-layer` 修复的策略漂移）
- [ ] 7.5 保持 `runSTACallWithPolicy` 七步管道的步骤顺序与 defer 注册顺序逐字不变
- [ ] 7.6 本层验证：四份策略的 5 个维度取值与重构前逐字段核对一致；`go build`/`vet`/`fmt` 通过，提交

## 8. 职责拆解（迁移第 7 层，`design.md — D1 + D2`）

- [ ] 8.1 在 `utils` 包内定义 4 个未导出协作类型：STA 执行器、Busy 守卫绑定层、请求作用域缓存、COM 调用管道
- [ ] 8.2 `comSTAState` 整体归 STA 执行器单一所有（D2），其他协作者不持有 state 分片，一律经执行器的"在 STA 内执行"入口访问
- [ ] 8.3 `ComManager` 降为 Facade：仅持有协作者并转发；`GetComManager()` 单例语义与既有方法集不变
- [ ] 8.4 迁移 Busy 守卫绑定方法（`utils/com_busy_guard.go` 的 `markSessionUncertain` / `checkBusyGuardOnCOMThread` / `recordBusyProbeResultOnCOMThread` / `markMutatingOperationOnCOMThread`）；**不合并 `busy_guard.go` 与 `com_busy_guard.go`**（既有分层决策）
- [ ] 8.5 迁移请求作用域缓存（`utils/com_request_scope.go` 全部方法），逐点核对 5 个入口的 AddRef/Release 配平：`cacheRequestDispatchOnSTA` / `retainRequestDispatchOnSTA` / `invalidateExecutionScopeOnSTA` / `releaseExecutionScope` / `releaseRequestScopes`
- [ ] 8.6 迁移 COM 调用管道（`utils/com_methods.go` 的 `runSTACallWithPolicy` 及其上层方法）
- [ ] 8.7 验证 `detachStuckSTAWorker`（`utils/commanager.go:433-449`）的"整组 tasks/stop/done/sta 原子替换"语义不变——这是 D2 单一所有权决策的正确性依据
- [ ] 8.8 验证多 sink 演进路径保留：给出 `comSTAState.eventSink` 升级为 `map[IID]*staEventSinkRegistration` 的具体路径，确认只动执行器内部、不触碰其他协作者（下一个已规划 change 的前置条件）
- [ ] 8.9 确认 `sapgui.Init()` 调用链（`sapgui/GuiComponent.go:1219-1225`）行为不变
- [ ] 8.10 本层验证：`go build`/`vet`/`fmt` 通过，提交

## 9. 收尾验证

- [ ] 9.1 完整门禁：`go build ./...` + `go vet ./...` + `go fmt -l ./...` 全通过
- [ ] 9.2 导出面终检：`go doc -all ./utils` 与 1.2 基线对比，既有符号逐行一致，新增符号（仅 D4 的配置注入入口）显式列举并逐个审查
- [ ] 9.3 非目标核查：确认未合并两个探针函数、未合并 `busy_guard.go`/`com_busy_guard.go`、未改动 `staEventSinkRegistration` 聚合语义、Busy TTL 默认值仍为 200ms/10s
- [ ] 9.4 调用点核查：确认 `sapgui/`(88 文件) 与 `handle/`(66 文件) 的 1500+ 调用点零改动（`git diff --stat` 证明改动仅落在 `utils/`、`config/` 及 4.4 的接线点）
- [ ] 9.5 统计并记录 `utils/` 净行数变化与职责拆解后的类型清单

```

Full source: docs/openspec/changes/decompose-utils-com-manager/tasks.md
