# Comet Design Handoff

- Change: simplify-session-state-mirrors
- Phase: design
- Mode: compact
- Context hash: 4c41967efdea5944b5b61b2c1d591e818d7a4b7e1155f34de81186d5df1f8a32

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## docs/openspec/changes/simplify-session-state-mirrors/proposal.md

- Source: docs/openspec/changes/simplify-session-state-mirrors/proposal.md
- Lines: 1-53
- SHA256: 4b11ea2c53126e9120fc48a5b131b4793629c19f52d2a30cc3a30fa4acac3088

```md
## Why

`handle/session_manager.go` 的 `sessionRuntimeState` 并列维护 7 条状态轴（`State`、`TransportState`、`ExecutionState`、`RoutingState`、`DispatchState`、`ReadinessState`、`ActionState`），其中 5 条不携带独立信息，只是其他轴的机械镜像。镜像轴散落在约 40 处写入点上，每次新增状态流转都必须记得同步全部镜像，漏改一处就产生自相矛盾的 session 状态，而编译器无法检出这类错误。

真相源不唯一是这里的根本问题，字段数量只是症状。

## What Changes

- 从 `sessionRuntimeState` 删除 5 个派生镜像字段：`DispatchState`、`Occupied`、`ActionState`、`ReadinessState`、`State`
- 保留 5 项 COM 无法直接回答的独立事实：`TransportState`、`ExecutionState`、`RoutingState`、`Busy` + `BusyKnown` 三态、`UnsafeUntilVerified`，以及 `transitionExpectations` 握手机制
- 把 `failed_before_dispatch` 提升为 `ExecutionState` 的合法取值。这是删 `ActionState` 的前置条件：`ExecutionState=none` 当前同时对应 `ActionState=none`（初始）和 `ActionState=failed_before_dispatch`（派发前失败），直接删会丢掉这一位信息
- **BREAKING** MCP 响应移除 5 个键：`dispatch_state`、`occupied`、`action_state`、`readiness_state`、`state`。保留 `transport_state`、`execution_state`、`routing_state`、`busy`、`busy_known`、`unsafe_until_verified`
- `worker_dispatch.go:79` 的派发阻塞判定改读 `transport_state`，不再读 `dispatch_state`。这是唯一一处派生键参与**行为**决策而非仅上报的地方
- `element_handlers.go:806-815` 的 all_sessions 聚合 readiness 改由 `busy` / `busy_known` 表达

## Capabilities

### New Capabilities

- `session-state-reporting`: 约束 coordinator 通过 MCP 工具上报 session 运行时状态的字段集与语义——哪些状态轴对外可见、每条轴的取值域、以及派生信息为何不出现在响应中。本次首次固化该契约，同时收窄它。

### Modified Capabilities

无。已核验 `debugger-lifecycle` spec 只约束 `execution_state` 及 `debugger_ready` / `exited` / `pending` / `dispatched_unknown` 的可区分性，这些取值全部保留；新增 `failed_before_dispatch` 取值不削弱既有区分要求。`alv-grid-operations` 与 `gui-data-export` 不涉及 session 状态字段。

## Impact

**对外契约面（MCP 客户端可见）**

- `KnownSessionInfo`（`session_manager.go:245-270`）的 json tag：删 `state`、`readiness_state`
- `snapshotLocked`（2565-2597）与 `sessionStateSnapshot` 空 session 默认值（1858-1869）的 map 键：删 `dispatch_state`、`action_state`、`readiness_state`、`state`、`occupied`
- `enrichSessionStateFields`（`worker_dispatch.go:764-789`）拷贝清单同步收窄，该函数把状态键注入几乎所有工具响应
- 受影响工具：`session_manage list`、`check_gui_busy all_sessions`、`worker_diagnostics`，以及所有经 `enrichSessionStateFields` 富化的响应

**代码改动面**

- `handle/session_manager.go` 为主：`setTransportStateLocked`（2505-2518）与 `setExecutionStateLocked`（2520-2531）的镜像赋值整体移除；`compatStateLocked`（2735-2756）和 `effectiveState`（2539-2563）当前都**读** `ReadinessState`，须改读 `Busy` / `BusyKnown`；1838 `st.State = "busy"`、2337 `st.State = "retired"` 是绕过 compat 函数的字面量直写点，须一并处理
- `handle/worker_dispatch.go`：行为判定 + 拷贝清单
- `handle/element_handlers.go`：760-768 条目构造、806-815 聚合推导
- `handle/worker_diagnostics_handlers.go`：49-53 条目构造

**非目标**

- 不收敛为「COM 枚举 session list + `Busy()`」最小模型。仓库既有结论已否决该方向：COM 枚举对调试 session 返回空，而 event sink 的 `CreateSession` 回调能捕获到，这正是 registry 需要三个来源（`auto_login` / `com_enumeration` / `event_watcher`）的原因；且调试器激活时 COM 调用会挂起（`comTaskTimeoutSeconds` 因此从 120 降到 20），`Busy()` 不是可靠的同步 bool，`BusyKnown` 三态必须保留
- 不改 `transitionExpectations` 握手机制、busy 轮询频率、worker 生命周期

**验证方式**

按 CLAUDE.md，本项目禁止新增测试文件，交付门禁为 `go build ./...`、`go fmt ./...`、`go vet ./...`。删字段的收益之一是编译器会直接定位全部残留引用。

**已知邻接风险（本次不扩范围，仅记录）**

`enrichSessionStateFields` 会用 coordinator 的 `execution_state` 覆盖 worker 在 `debugger_worker_actions.go:140-144` 写入的 `exited` / `debugger_ready` / `pending`。这是既有行为，非本次引入；因本次要改该函数的拷贝清单，故在此登记，供 design 阶段判断是否需要单独 change。

```

## docs/openspec/changes/simplify-session-state-mirrors/design.md

- Source: docs/openspec/changes/simplify-session-state-mirrors/design.md
- Lines: 1-191
- SHA256: d8d030d0220782f2103579b15dde4fc0fa571c2722311e7d909baf104bba11bb

[TRUNCATED]

```md
## Context

动机见 `proposal.md` — Why。本节只记录约束设计的现状事实（均由实读 `handle/session_manager.go`、
`handle/session_manager_polling.go`、`handle/worker_dispatch.go`、`handle/element_handlers.go` 确认）：

- `sessionRuntimeState` 目前有 7 条并行状态轴：`State` / `TransportState` / `ExecutionState` /
  `RoutingState` / `DispatchState` / `ReadinessState` / `ActionState`，外加 `Busy` / `BusyKnown` /
  `Occupied` / `UnsafeUntilVerified` 等布尔位。
- `DispatchState` 与 `Occupied` 只在 `setTransportStateLocked`（session_manager.go:2505-2518）内被
  机械翻转，无任何独立写入点。
- `ReadinessState` **不是三值枚举**。活代码有两处把任意 wait-state 串写入它：
  `markSessionReadinessProbeFailed`（session_manager.go:2262）与 `recordWorkerBusyProbe`
  （session_manager_polling.go:262 / 271）。但存在不变式（两文件逐行配对已核）：
  `BusyKnown=true` ⟺ `ReadinessState ∈ {busy_true, busy_false}` 且与 `Busy` 一致；
  其余任意取值恒伴随 `BusyKnown=false`。
- `ReadinessState` 有 **4 个**行为读取点，全部只区分 `busy_true` / `busy_false` / 其余：
  `resolveTransitionAfterBusyLocked:932`、`registerExternallyObservedDebuggerExpectationLocked:1085`、
  `effectiveState:2553-2556`、`compatStateLocked:2749-2753`。
- `State` 由 `compatStateLocked`（2735-2756）与 `effectiveState`（2539-2563）从其他轴重算，
  另有字面量直写（如 1838 `"busy"`、2337 `"retired"`）。
- `ActionState` **全仓无行为读取点**，唯一消费者是 `snapshotLocked` 的 `action_state` 键。
  `setExecutionStateLocked` 只映射 7 个执行态中的 2 个，`failed_before_dispatch` 由 5 处直写
  （1540 / 1544 / 1573 / 1578 / 2472）。
- `retry_safe` 由 transition expectation 推导（`executionWaitSnapshot`，1968-1974：
  `expectationState == transitionStateDispatchFailed || expectationResult == "action_not_dispatched"`），
  **与 `ActionState` 无关**。
- `sessionDispatchBlockLocked`（2373-2433）是真正的派发门控，只读 `Retired` / `DeleteAfterFinal` /
  `BusyProbeRequestID` / `DebuggerVerifyInFlight` / `Pending` / `TransportState` / `ExecutionState` /
  `RoutingState` / `UnsafeUntilVerified`，**不读任何待删字段**。
- `recordWorkerBusyProbe`（session_manager_polling.go:240-288）是**活代码**，由
  `worker_dispatch.go:219` 调用，且仅在 busy 预检被拒分支进入
  （worker_dispatch.go:206：`probeErr != nil || !Success || waitState != "busy_false"`）。
  它与兄弟函数 `recordWorkerBusyVerificationLocked`（1805-1846）存在两处分歧：
  (a) `busy=false` 时不调用 `clearUnsafeIfBusyFalseLocked`；(b) 用字符串字面量而非枚举常量。
- `actionStateUnsafeUntilVerified` 虽与 `ActionState` 同前缀，但被复用作 `WaitState` / `ErrorCode`
  的字面值来源（如 `sessionDispatchBlockLocked:2431-2432`、`markSessionUnsafeLocked:2500-2501`），
  **不随 `ActionState` 删除**。
- 状态经三个出口对外可见：`KnownSessionInfo` 的 JSON tag（246-270）、`snapshotLocked` /
  `sessionStateSnapshot` 的 map 键（1856-1880、2565-2610）、`enrichSessionStateFields`
  （worker_dispatch.go:764-789）的拷贝清单。`slimSessionResponse` 不过滤这些键，故它们原样出现在
  MCP 响应中。
- 存在一处行为读取（非纯展示）：`worker_dispatch.go:79` 用
  `stateFieldBool(state, "dispatch_state", dispatchStateRunning)` 参与 `sessionBlocked` 判定。
- 诊断细节独立于 `ReadinessState` 存在：`LastWaitState` / `LastErrorCode` 经 `snapshotLocked`
  的 `last_wait_state` / `last_error_code`（2648-2652）出 wire。

约束：本项目禁止新增测试文件，交付门禁为 `go build ./...` / `go fmt ./...` / `go vet ./...`
（CLAUDE.md — Verification）。

## Goals / Non-Goals

**Goals:**

- 让每个状态事实在内存中只有一个存储位置，消除“写入点必须记得同步 N 个镜像”这一类缺陷的
  结构性可能。
- 削减写入点数量：镜像字段消失后，`setTransportStateLocked` / `setExecutionStateLocked` 不再
  承担同步职责。
- 保持 COM 确实无法回答的三项事实不变：Busy 三态、`UnsafeUntilVerified`、
  `transitionExpectations` 握手。
- 保持**零运行时语义变更**：本 change 是纯结构收敛。

**Non-Goals（设计层边界，proposal 已列范围非目标，此处不重复）：**

- 不改变 busy 轮询频率、bypass 名单、独占恢复路径或 worker 生命周期逻辑。
- 不重命名保留字段，不调整 `transport_state` / `execution_state` / `routing_state` 的取值集合。
- 不改 `sessionDispatchBlockLocked`。
- 不修复 `enrichSessionStateFields` 既有覆盖隐患（见 Risks）。

## Decisions

### D1：删存储字段，同时删 wire 键，不在序列化边界重算

镜像字段有两种删法：(a) 删存储、在 `snapshotLocked` / `KnownSessionInfo` 构造处按纯函数重算，
wire 逐字节不变；(b) 删存储也删键。

选 (b)。理由：(a) 虽然零客户端影响，但把“派生关系”从写入点搬到序列化点，派生逻辑仍然存在，
未来仍可能与保留轴产生语义漂移；(b) 让这些概念在系统里彻底不存在，是结构性保证而非纪律性保证。
代价是 MCP 响应契约破坏，已在 proposal 标注 **BREAKING** 并由 `session-state-reporting` spec
固化新契约。


```

Full source: docs/openspec/changes/simplify-session-state-mirrors/design.md

## docs/openspec/changes/simplify-session-state-mirrors/tasks.md

- Source: docs/openspec/changes/simplify-session-state-mirrors/tasks.md
- Lines: 1-60
- SHA256: 143348c60e8e6363cb57e5110ef36e7e975a03c40d2d4e0e78fbc1b850da75ef

```md
> 行号均为改动前锚点，随编辑推移会漂移；定位以符号名为准。
> 阶段顺序有约束（见 design.md D4）：`State` 轴必须先于 `ReadinessState` 删除。
> 每个阶段结束时代码树必须可编译，`go build ./...` 是每阶段的独立验收手段。

## 1. 保行为改写（不删任何字段）

- [ ] 1.1 改写两个**存活**的 `ReadinessState` 行为读取点为读 `BusyKnown` / `Busy`：`resolveTransitionAfterBusyLocked`（session_manager.go:932，`!= readinessStateBusyFalse` → `!st.BusyKnown || st.Busy`）与 `registerExternallyObservedDebuggerExpectationLocked`（:1085，`== readinessStateBusyTrue` → `st.BusyKnown && st.Busy`）。另两个读取点（`effectiveState` / `compatStateLocked`）随阶段 2 整体删除，不在此改写
- [ ] 1.2 D5：`worker_dispatch.go:79` 改为 `stateFieldBool(state, "transport_state", transportStateOccupied, transportStatePending)`。**逐字确认变参同时含 `occupied` 与 `pending`**——遗漏 `pending` 会放宽派发门控，且 build/vet 检不出
- [ ] 1.3 `go build ./...` 通过，确认保行为改写未破坏编译

## 2. 删 `State` 轴（连带 compat 函数与另两个 ReadinessState 读取点）

- [ ] 2.1 `sessionRuntimeState` 删 `State` 字段；删约 20 处 `st.State = ...` 赋值，含 `"busy"`（:1838）与 `"retired"`（:2337）两处字面量直写。实际处数以编译器报错为准，不以此估值为准
- [ ] 2.2 `KnownSessionInfo` 删 `State` 字段及 `json:"state"` tag，修正 `listKnownSessions`（:415-440）构造
- [ ] 2.3 `snapshotLocked`（:2570-2597）与 `sessionStateSnapshot` nil 分支（:1858-1869）删 `state` 键
- [ ] 2.4 `element_handlers.go:768` 删 entry 的 `state`
- [ ] 2.5 `worker_diagnostics_handlers.go:50` 删 entry 的 `state`（design 阶段预扫补入；原清单只列了 :51 的 `readiness_state`）
- [ ] 2.6 `lifecycleEpochExhaustedBlockLocked`（session_manager.go:2284）删 `"state": "unavailable"` 字面量键。**该处不读 `sessionRuntimeState`，删字段后编译器不会报错，但键仍随 `sessionDispatchBlock.State` → 响应 `session_state` 出现在 wire 上，违反 spec**。不可用语义已由同 map 的 `error_code: session_lifecycle_epoch_exhausted` 表达
- [ ] 2.7 删已无消费者的 `effectiveState`（:2539-2563）与 `compatStateLocked`（:2735-2756）
- [ ] 2.8 `go build ./...` 通过

## 3. 删 `ReadinessState`

- [ ] 3.1 `sessionRuntimeState` 与 `KnownSessionInfo` 删 `ReadinessState` 字段及 `json:"readiness_state"` tag，修正 `listKnownSessions` 构造
- [ ] 3.2 删全部 `ReadinessState` 写入点（session_manager.go 约 17 处；session_manager_polling.go 的 :262/:271/:279/:283 —— **`recordWorkerBusyProbe` 函数本身保留，只删其中的 `ReadinessState` 写入**，:260 的 `LastWaitState = "busy_probe_failed"` 诊断串保留）
- [ ] 3.3 删 `readinessStateBusyTrue` / `readinessStateBusyFalse` / `readinessStateBusyUnknown` 常量
- [ ] 3.4 `snapshotLocked` 与 `sessionStateSnapshot` nil 分支删 `readiness_state` 键
- [ ] 3.5 `element_handlers.go`：删 entry 的 `readiness_state`（:761）与聚合 `readiness_state`（:806-815），保留 `allBusyKnown` / `anyBusy` 算出的 `busy_known` / `busy`
- [ ] 3.6 `worker_diagnostics_handlers.go:51` 删 `readiness_state`
- [ ] 3.7 **不要误删 `ReadinessProbeRequired`**——同族名但非镜像字段，是独立事实，须保留
- [ ] 3.8 `go build ./...` 通过

## 4. 删 `ActionState`

- [ ] 4.1 `sessionRuntimeState` 删 `ActionState` 字段
- [ ] 4.2 删 `setExecutionStateLocked`（:2520-2531）中的派生 switch，简化为只赋 `ExecutionState`
- [ ] 4.3 删 5 处 `failed_before_dispatch` 直写（:1540 / :1544 / :1573 / :1578 / :2472）与 :661 的 `dispatched_unknown` 直写
- [ ] 4.4 删 `actionStateNone` / `actionStateCompleted` / `actionStateFailedBeforeDispatch` / `actionStateDispatchedUnknown` 常量。**`actionStateUnsafeUntilVerified` 必须保留**——它是 `WaitState` / `ErrorCode` 的字面值来源（`sessionDispatchBlockLocked:2431-2432`、`markSessionUnsafeLocked:2500`），误删会改变对外 `wait_state` / `error_code` 取值
- [ ] 4.5 `snapshotLocked` 与 `sessionStateSnapshot` nil 分支删 `action_state` 键
- [ ] 4.6 **确认 `ExecutionState` 取值集合未变**——按修订后 D2，不新增 `failed_before_dispatch`
- [ ] 4.7 `go build ./...` 通过

## 5. 删 `DispatchState` 与 `Occupied`

- [ ] 5.1 `sessionRuntimeState` 删 `DispatchState` 与 `Occupied` 字段
- [ ] 5.2 `setTransportStateLocked`（:2505-2518）简化为只赋 `TransportState`，删整个 switch
- [ ] 5.3 删 `dispatchStateIdle` / `dispatchStateRunning` 常量
- [ ] 5.4 `snapshotLocked` 删 `dispatch_state` / `occupied` 键及局部变量 `dispatchState`；`sessionStateSnapshot` nil 分支删 `dispatch_state`
- [ ] 5.5 `enrichSessionStateFields`（worker_dispatch.go:768-783）从 copyKeys 删 `dispatch_state` / `readiness_state` / `action_state`
- [ ] 5.6 `go build ./...` 通过

## 6. 验收

- [ ] 6.1 零残留核验（以**编译器**为主、grep 为辅）：`DispatchState` / `Occupied` / `ActionState` / `ReadinessState` / `sessionRuntimeState.State` 在 `handle/` 下无残留。预期例外仅两个：`actionStateUnsafeUntilVerified` 常量、`ReadinessProbeRequired` 字段
- [ ] 6.2 **wire 出口完备性核验**：全 `handle/` 搜字面量键 `"state"` / `"readiness_state"` / `"action_state"` / `"dispatch_state"` / `"occupied"`，确认没有 handler 自行构造 map 时直写这些键（该情形能编译通过但违反 spec，是本 change 唯一"编译干净仍失败"的风险面）。**已知假阳性，必须排除不得删**：`sen_command_handlers.go:178` 的 `"state": outcome.State` —— 那是 `transitionOutcomeMap` 内的 `sessionTransitionOutcome.State`（取值 `pending|verifying|resolved|dispatch_failed|unresolved`，transition 状态机），与 `sessionRuntimeState.State` 只是同名，删它会破坏 `session_transition` 对外结构。design 阶段预扫已确认此判定；另注：预扫未覆盖 `"occupied"` 键，也未扫 `handle/` 之外，本任务须补齐
- [ ] 6.3 确认 `sessionDispatchBlockLocked` 未被改动——它是真正的派发门控，本 change 不应触碰
- [ ] 6.4 门禁：`go build ./...`、`go fmt ./...`、`go vet ./...` 全通过（本项目禁新增测试文件）
- [ ] 6.5 逐条对齐 `specs/session-state-reporting/spec.md` 的全部场景（含本阶段 Spec Patch 后的「动作在派发前失败」新表述），确认三个出口键集合与 spec 一致，且 `transport_state` / `execution_state` / `routing_state` / `busy` / `busy_known` / `unsafe_until_verified` / `last_wait_state` 仍在
- [ ] 6.6 把三项移交观察写入 change handoff：`enrichSessionStateFields` 覆盖 worker 侧 `execution_state` 的既有隐患；`recordWorkerBusyProbe` 与 `recordWorkerBusyVerificationLocked` 在 `busy=false` 时的不对称（design D6 判定为可辩护，不修）；`logStaleSessionWrite` 疑似把 `callback` 当 `session_id` 记日志
- [ ] 6.7 把三个出口的响应形状真机 SAP 抽验标记为已知待验债务（门禁无法覆盖 wire 形状）

```

## docs/openspec/changes/simplify-session-state-mirrors/specs/session-state-reporting/spec.md

- Source: docs/openspec/changes/simplify-session-state-mirrors/specs/session-state-reporting/spec.md
- Lines: 1-111
- SHA256: 92aa7dcb0c48c1ee89599accd4ce78b40a0d4e730797b0f94c300955efd325ee

[TRUNCATED]

```md
## Purpose

定义 MCP coordinator 向客户端上报 SAP GUI session 运行时状态的契约：哪些状态轴是独立事实、必须出现在响应中，以及客户端应据此如何判断某个 session 现在能不能安全操作。

## ADDED Requirements

### Requirement: 会话状态响应只暴露独立状态轴

暴露 session 运行时状态的 MCP 工具响应 SHALL 只包含彼此独立、不可由其他字段推导的状态轴：`transport_state`、`execution_state`、`routing_state`、`busy`、`busy_known`、`unsafe_until_verified`。

响应 SHALL NOT 包含以下派生镜像字段，因为它们的取值可由上述独立轴完全确定，同时出现会让客户端面对互相矛盾的状态描述：`dispatch_state`、`occupied`、`action_state`、`readiness_state`、`state`。

#### Scenario: 查询已知 session 列表

- **WHEN** 客户端调用 `session_manage action=list`
- **THEN** 每个 session 条目 SHALL 包含 `transport_state`、`execution_state`、`routing_state`、`busy_known` 和 `unsafe_until_verified`
- **AND** 条目 SHALL NOT 包含 `dispatch_state`、`occupied`、`action_state`、`readiness_state` 或 `state`

#### Scenario: 读取 worker 诊断信息

- **WHEN** 客户端调用 `worker_diagnostics`
- **THEN** 每个 session 条目 SHALL 只使用上述独立状态轴描述会话状态
- **AND** 条目 SHALL NOT 包含任何派生镜像字段

#### Scenario: 业务动作响应携带会话状态

- **WHEN** 任一携带 `session_id` 的业务工具返回响应，且该响应附带会话状态字段
- **THEN** 附带的状态字段 SHALL 只包含独立状态轴
- **AND** SHALL NOT 包含任何派生镜像字段

### Requirement: Busy 必须以三态表达

会话的 SAP GUI 忙碌状态 SHALL 通过 `busy_known` 与 `busy` 两个字段联合表达，覆盖「已知空闲」、「已知忙碌」和「未知」三种情形。

`busy_known=false` 时响应 SHALL 省略 `busy`，MUST NOT 用 `busy=false` 表示「未知」。协调进程在调试器激活等场景下调用 COM 可能挂起并失败，因此「未知」是一个必须能被如实表达的正常结果，而不是错误。

#### Scenario: Busy 状态已确认为空闲

- **WHEN** 某 session 的 Busy 属性最近一次探测成功且返回 false
- **THEN** 响应 SHALL 包含 `busy_known=true` 与 `busy=false`

#### Scenario: Busy 状态无法确认

- **WHEN** 某 session 的 Busy 探测失败、超时，或该 session 仅由事件推送发现而尚未被探测
- **THEN** 响应 SHALL 包含 `busy_known=false`
- **AND** 响应 SHALL NOT 包含 `busy`

### Requirement: 全会话忙碌查询以三态聚合

`check_gui_busy` 的全会话查询 SHALL 使用 `busy_known` 与 `busy` 聚合上报，MUST NOT 使用单一枚举字符串字段表达聚合忙碌状态。

只有当全部已知 session 的 Busy 状态都已确认时，聚合结果才 SHALL 报告 `busy_known=true`；只要存在任一状态未确认的 session，聚合结果 SHALL 报告 `busy_known=false` 并省略 `busy`，以免把「有会话状态未知」误报为「全部空闲」。

#### Scenario: 全部会话状态已确认且均空闲

- **WHEN** 客户端查询全会话忙碌状态，且所有已知 session 的 Busy 均已确认为 false
- **THEN** 响应 SHALL 包含 `busy_known=true` 与 `busy=false`

#### Scenario: 存在忙碌会话

- **WHEN** 客户端查询全会话忙碌状态，且所有 session 状态均已确认、其中至少一个 Busy 为 true
- **THEN** 响应 SHALL 包含 `busy_known=true` 与 `busy=true`

#### Scenario: 存在状态未知的会话

- **WHEN** 客户端查询全会话忙碌状态，且至少一个已知 session 的 Busy 状态尚未确认
- **THEN** 响应 SHALL 包含 `busy_known=false`
- **AND** 响应 SHALL NOT 包含 `busy`

### Requirement: 动作未派发必须与结果未知可区分

响应 SHALL 能区分「动作根本没有派发到 SAP」与「动作已派发但结果未知」两种结局，因为前者可安全重试、后者不可。

动作在到达 SAP GUI 之前即失败时，`wait_state` 与 `error_code` SHALL 表达该未派发结局，且响应 SHALL 报告 `unsafe_until_verified=false`；动作已派发但结果无法确认时，`execution_state` SHALL 报告 `dispatched_unknown`，且响应 SHALL 同时报告 `unsafe_until_verified=true`。

`execution_state` 的取值集合 SHALL NOT 为表达「未派发」而扩充。未派发是传输层结局，由 `wait_state` / `error_code` 承载；`execution_state` 只描述已进入执行流程的会话状态。

#### Scenario: 动作在派发前失败

- **WHEN** 某业务动作因参数非法或传输在派发前失败而未到达 SAP GUI

```

Full source: docs/openspec/changes/simplify-session-state-mirrors/specs/session-state-reporting/spec.md
