# Comet Design Handoff

- Change: simplify-session-manager
- Phase: design
- Mode: compact
- Context hash: d5929a6773742370cbc1b9c3401048616bb1b9f4d6bb4841d4455e162b236a30

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## docs/openspec/changes/simplify-session-manager/proposal.md

- Source: docs/openspec/changes/simplify-session-manager/proposal.md
- Lines: 1-67
- SHA256: ac2a85a364fecaef231f7700273e82d05e6354d2c56ca45ac6905b4411ca84b0

```md
## Why

`handle/session_manager.go`（2692 行、140 个符号、60 个方法）承载了一套由 **3 个状态轴**（`ExecutionState` 7 值、`RoutingState` 5 值、`TransportState` 4 值）驱动的会话状态机。这套机制在调试场景下已被实证有缺陷：

- **F8 `continue` 超时 Bug**：`resolveTransitionAfterBusyLocked`（`:897`）在 `Busy=false` 时把 `debug/control` 期望错误地映射为 `in_session_exclusive`，而迟到的 worker 最终回调又把源会话重新挂起（`routing_state=suspended`），导致主窗口被判定为不可用、操作全部路由到调试窗口。
- **`dispatched_unknown` 永久锁定**：`Busy=false` 恢复路径只清 `UnsafeUntilVerified` 标志，不折叠 `ExecutionState`，会话永久卡在 `dispatched_unknown`。
- **`ActiveSession` 观测推断**：`recordActiveSessionObservation`（`:932`）+ `resolveDebuggerExitFromActiveSessionLocked`（`:947`）用扫描器轮询的 `active_session_id` 推断调试器退出，但 `active_session` 既非权威也非实时，与事件驱动的 `transition` 机制相互打架，是状态机分叉的根源。
- **源会话挂起机制**：`DebuggerHandoffSessionID`（`:116`）+ `RoutingState=suspended` 让协调器主动“冻结”源会话、把控制权移交调试会话。但调试会话的身份与生命周期本应由事件 sink（`CreateSession`）和 `transition` 期望唯一确定，挂起源会话只是引入了一个与真实 SAP GUI 活动会话不同步的镜像状态。

根本原因：协调器试图在 COM 层之外，用一套自维护的多轴状态机去**推断** SAP GUI 的活动会话归属，而 SAP GUI 的活动会话只有 `Busy()` 一个可靠信号。状态轴越多、推断分支越多，bug 就越多。

现在做的理由：F8 与 `dispatched_unknown` 锁定已在真实 SAP 调试中被复现并卡死用户操作；`session manager` 已成为最复杂的单文件，继续在多轴状态机上打补丁只会再生同类 bug。

## What Changes

以 **Busy 为唯一可靠信号**重构 `sessionManager`，删除所有基于推断的活动会话归属机制。

- **删除 `ActiveSession` 观测推断**：移除 `recordActiveSessionObservation`（`:932`）、`resolveDebuggerExitFromActiveSessionLocked`（`:947`）、`sessionManager.activeSessionID` / `activeSessionObservedAt` 字段，以及 `session_manager_polling.go:204` 的调用点。`refreshRegistryFromWorkers` 不再消费扫描器返回的 `active_session_id`。
- **删除 `resolveTransitionAfterBusyLocked`**（`:897`）：`Busy=false` 的恢复语义收敛到单一函数——直接清 `UnsafeUntilVerified` 且折叠 `ExecutionState` 到 `completed/none`，不再按 `tool/action` 分支推断 `in_session_exclusive`。**修 F8 超时 Bug**。
- **删除源会话挂起机制**：移除 `sessionRuntimeState.DebuggerHandoffSessionID`（`:116`）、`sessionPendingRequest.DebuggerHandoff`（`:130`），以及 `completeWorkerDispatch` 中 3 处 `pending.DebuggerHandoff` 分支（`:1472`、`:1494`、`:1525`）。协调器不再挂起源会话、不再把源会话标为 `routing_state=suspended`。
- **精简 `ExecutionState` 枚举**：7 值 → 3 值（`dispatching` / `dispatched_unknown` / `completed`）。删除 `none`（用 `completed` 兜底）、`in_session_exclusive`、`new_session_handoff`、`execution_exited`。`resolveTransitionAfterWorkerFinalLocked` 中对应分支同步删除。
- **精简 `RoutingState`**：删除 `suspended`。`normal` / `debugger_candidate` / `debugger_verified` / `retired` 保留（调试会话身份验证仍需 `debugger_candidate→debugger_verified`）。
- **简化分发门控 `sessionDispatchBlockLocked`**（`:2300`）：阻塞条件收敛为仅检查 `Pending` / `UnsafeUntilVerified` / `BusyProbe` / `DebuggerVerifyInFlight` / `TransportState occupied`；删除基于 `RoutingState=suspended` 和 `ExecutionState=in_session_exclusive` 的阻塞分支。
- **保留轻量级 `transition`**：`transition` 期望仍用于检测 `session_create`（新会话出现）和 `debugger_handoff`（调试会话出现），但其职责收敛为**仅返回 `debug_session_id`** 给调用方（`resolveAbapDebuggerSession`），不再挂起源会话、不再在 `Busy` 恢复时改写 `RoutingState`。
- **修 `dispatched_unknown` 永久锁定**：`Busy=false` 恢复路径同时折叠 `ExecutionState=dispatched_unknown` → `completed`，不再只清标志。

明确不做（非目标）：

- 不改变任何 MCP 工具的请求参数或响应结构（`transition`、`execution_state`、`routing_state`、`transport_state`、`wait_state`、`error_code` 等 JSON 字段保留，取值集合收敛但字段名不变）
- 不改变 STA 单线程串行模型、进程隔离模型、Pipe worker 协议
- 不改变调试会话身份验证流程（`debugger_candidate → debugger_verified` 的事件驱动验证保留）
- 不改变 `Busy` 门控的判定语义（TTL、bypass 清单、uncertain 机制不变）
- 不新增测试文件（项目交付门禁为 `go build` + 静态检查）
- 不重构 `handle/` 业务 handler 逻辑（仅跟随删除字段引用）或 `sapgui/` 控件层

## Capabilities

### New Capabilities

无。本次不引入新能力。

### Modified Capabilities

无。`openspec/specs/` 当前为空（项目尚未建立任何 spec capability），且本次为 `sessionManager` 内部状态机简化，所有可观测 JSON 字段名与判定语义的外部契约不变（取值集合收敛，但调用方可观测的 `busy`、`session_id`、`debug_session_id`、`wait_state` 恢复语义均不变）。因此本 change 为纯重构，`.openspec.yaml` 设置 `skip_specs: true`，不臆造 spec 增量来满足校验。

## Impact

**直接改动**：`handle/session_manager.go`（2692 行）、`handle/session_manager_polling.go`（300 行）。核心集中在：
- 状态轴常量与结构体字段（`:26-118`）
- `resolveTransitionAfterBusyLocked`（`:897`）、`recordActiveSessionObservation`（`:932`）、`resolveDebuggerExitFromActiveSessionLocked`（`:947`）——整函数删除
- `completeWorkerDispatch`（`:1403`）的 `DebuggerHandoff` 分支
- `sessionDispatchBlockLocked`（`:2300`）的阻塞条件
- `resolveTransitionAfterWorkerFinalLocked`（`:843`）的 `debugger_ready` / `exited` 分支

**跟随改动**：`handle/abap_debugger_handler.go`（`resolveAbapDebuggerSession` `:219` 不再读 `DebuggerHandoffSessionID`，改为只接受 `transition` 返回的 `debug_session_id`）；`handle/worker_dispatch.go` 的 `debuggerHandoff` 通道逻辑（若 `DebuggerHandoff` 标志删除则相应简化）。

**净减量**（基于探索阶段实测）：
```
删除约 840 行（含整函数 + 状态轴分支 + DebuggerHandoff 三处分支 + ActiveSession 推断链）
修改约 300 行（completeWorkerDispatch / sessionDispatchBlockLocked / resolveAbapDebuggerSession 跟随）
────────────────────────────────────────────
净减约 540 行（session_manager.go 从 2692 行降至约 2150 行）
```

**风险**：`sessionManager` 是全部 36 个 MCP 工具的会话路由中枢，回归会影响所有工具；项目禁止测试文件，无自动化回归网。缓解依据：状态轴收敛与字段删除均为编译器可捕获的机械变换，漏改必然构建失败；F8 与 `dispatched_unknown` 两个 bug 的修复有真实 SAP 复现路径作为验证锚点。

**验收方式**：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过；两个 bug 的真实 SAP 复现场景（F8 continue 后主窗口可用、`dispatched_unknown` 在 `Busy=false` 后自动恢复）人工抽验通过。真机抽验记为待验债务，与项目现有做法一致。

```

## docs/openspec/changes/simplify-session-manager/design.md

- Source: docs/openspec/changes/simplify-session-manager/design.md
- Lines: 1-124
- SHA256: e5ab05b3302b7c56f6a6fb48607c6034c4103847e398254c952543628770ea2b

[TRUNCATED]

```md
## Context

`sessionManager` 是全部 36 个 MCP 工具的会话路由中枢，当前由 **3 个状态轴**驱动：`ExecutionState`（7 值）、`RoutingState`（5 值）、`TransportState`（4 值）。协调器在 COM 层之外用这套自维护的多轴状态机**推断** SAP GUI 的活动会话归属，而 SAP GUI 的活动会话只有 `Busy()` 一个可靠信号。

两个已确认 Bug 都源于这套推断机制：

- **F8 超时**：`resolveTransitionAfterBusyLocked`（`:897`）在 `Busy=false` 时按 `tool/action` 把 `debug/control` 错误映射为 `in_session_exclusive`；迟到的 `completeWorkerDispatch` 回调又经 `pending.DebuggerHandoff` 分支把源会话标为 `routing_state=suspended`，导致主窗口被永久判定为不可用。
- **`dispatched_unknown` 永久锁定**：`clearUnsafeVerificationLocked`（`:2554`）清了 `UnsafeUntilVerified` 标志却未折叠 `ExecutionState`，会话卡在 `dispatched_unknown`，被 `sessionDispatchBlockLocked`（`:2349`）持续阻塞。

设计约束（见 proposal.md - Why/What Changes，不在此重述动机）：

1. **纯协调器模式**：协调器只做参数校验、session_id 解析、worker 调度、响应组装、日志；SAP GUI COM 只在 pipe worker 子进程执行（登录与 Busy 轮询白名单除外）。
2. **无测试门禁**：项目交付门禁为 `go build ./...` + `go vet ./...` + `go fmt ./...`，无自动化回归网。
3. **外部 JSON 契约不变**：字段名保留，仅取值集合收敛。

## Goals / Non-Goals

**Goals:**

- 让 `sessionManager` 的活动会话归属判定**只依赖 `Busy()`**，删除所有基于扫描器 `active_session_id` 的推断与基于 `tool/action` 的状态映射。
- 把三轴状态机收敛到最小必要集合，使每个保留的状态都有唯一、不可替代的语义。
- 修复 F8 continue 超时与 `dispatched_unknown` 永久锁定两个已复现 Bug，并提供真实 SAP 复现路径作为验证锚点。
- 保证所有删除点为编译器可捕获的机械变换（字段/常量删除 → 引用处编译失败），弥补无测试网的风险。

**Non-Goals（设计层面边界，不重述提案范围）：**

- 不重新设计调试会话身份验证流程（`debugger_candidate → debugger_verified` 的事件驱动验证保留）。
- 不改变 `Busy` 门控判定语义（TTL、bypass 清单、uncertain 机制、`comTaskTimeoutSeconds` 不变）。
- 不引入新的状态轴或新的推断信号源——任何"协调器主动判断活动会话"的新需求都应被视为对本设计的违背。
- 不改变 pipe worker 协议、STA 模型、进程隔离模型。

## Decisions

### D1. `Busy()` 作为活动会话归属的唯一可靠信号

**选择**：删除 `recordActiveSessionObservation`（`:932`）、`resolveDebuggerExitFromActiveSessionLocked`（`:947`）、`sessionManager.activeSessionID` / `activeSessionObservedAt` 字段，以及 `session_manager_polling.go:204` 的调用点。`refreshRegistryFromWorkers` 不再消费扫描器返回的 `active_session_id`。

**理由**：扫描器的 `active_session_id` 既非权威（worker 间无全局焦点真相）也非实时（~10s 轮询），与事件驱动的 `transition` 期望相互打架，是状态机分叉的根源。`Busy()` 由 pipe worker 在 COM 线程上直接读取，是 SAP GUI 会话空闲/独占状态的唯一可靠信号。

**替代方案**：保留 `active_session_id` 但降级为"提示"而非"判定"。**否决**——只要它参与状态机判定就会再生同类 bug，"提示"与"判定"的边界在多轴状态机里无法稳定维护。

### D2. `ExecutionState` 7 值 → 3 值

**选择**：保留 `dispatching` / `dispatched_unknown` / `completed`。删除 `none`、`in_session_exclusive`、`new_session_handoff`、`execution_exited`。

| 删除值 | 原语义 | 删除依据 |
|--------|--------|----------|
| `none` | 未派发 | 用 `completed` 兜底；新会话初始态即 `completed` |
| `in_session_exclusive` | 推断会话独占 | D1：独占判定只看 `Busy`/`UnsafeUntilVerified`，不需要独立 ExecutionState |
| `new_session_handoff` | 源会话已挂起、移交调试 | D3：删除源挂起机制后无生产者 |
| `execution_exited` | 推断调试器退出 | D1：退出推断由 `ActiveSession` 触发，删除后无生产者 |

**`completed` 的兜底语义**：`completed` 表示"派发已结束且无未决的 unsafe"。新会话初始态、读操作完成、写操作经 `Busy=false` 恢复后，均落入 `completed`。`none` 的"未派发"含义由"`Pending == nil` 且 `ExecutionState == completed` 且 `UnsafeUntilVerified == false`"的组合表达，无需单独状态。

**替代方案**：保留 `none` 与 `completed` 区分。**否决**——`none` 在门控里与 `completed` 行为完全等价（都不阻塞），多一个状态只增加映射分支。

### D3. 删除源会话挂起机制

**选择**：移除 `sessionRuntimeState.DebuggerHandoffSessionID`（`:116`）、`sessionPendingRequest.DebuggerHandoff`（`:130`），以及 `completeWorkerDispatch` 中 3 处 `pending.DebuggerHandoff` 分支（`:1472`、`:1494`、`:1525`）。从 `RoutingState` 删除 `suspended`。协调器不再挂起源会话、不再把源会话标为 `routing_state=suspended`。

**理由**：调试会话的身份与生命周期本应由事件 sink（`CreateSession`）和 `transition` 期望唯一确定。挂起源会话引入了一个与真实 SAP GUI 活动会话不同步的镜像状态——源会话被"冻结"在协调器里，但 SAP GUI 中它可能早已恢复活动（F8 后主窗口可用），这正是 F8 Bug 的直接表现。

**替代方案**：保留挂起但缩短超时自动恢复。**否决**——挂起状态本身就是错误前提（协调器无权声明哪个会话"不活动"），缩短超时只是把错误窗口变小，不消除错误。

### D4. `transition` 收敛为 `debug_session_id` 传递器

**选择**：保留 `transition` 期望用于检测 `session_create`（新会话出现）和 `debugger_handoff`（调试会话出现），但职责收敛为**仅向调用方返回 `debug_session_id`**。删除 `resolveTransitionAfterBusyLocked`（`:897`，F8 Bug 源头）。删除 `resolveTransitionAfterWorkerFinalLocked`（`:843`）的 `debugger_ready` / `exited` 分支——它们分别是 `in_session_exclusive` / `execution_exited` 的生产者，随 D2 删除。

**`transition` 保留的理由**：`resolveAbapDebuggerSession` 需要知道"这次 `debug/control` 派发是否催生了一个新的调试会话，它的 session_id 是什么"。这是**身份传递**（worker 事件 → 协调器），不是**状态推断**（协调器猜活动会话）。身份传递保留，状态推断删除。

**删除 `resolveTransitionAfterBusyLocked` 的理由**：它在 `Busy=false` 时按 `tool/action` 改写 `ExecutionState` 和 `RoutingState`——这是典型的"协调器推断活动会话"，与 D1 直接冲突。

### D5. `resolveAbapDebuggerSession` 仅认 `DebuggerVerified`

**选择**：`abap_debugger_handler.go:219` 的 `resolveAbapDebuggerSession` 移除 `source.DebuggerHandoffSessionID` 查找分支（`:237-243`），改为：`DebuggerVerified` → 返回自身；否则返回 `debugger_not_verified`。

**理由**：`DebuggerHandoffSessionID` 是 D3 删除的源挂起链接字段。简化后，调试会话的身份验证结果（`DebuggerVerified`）就足够路由——客户端把 `debug/control` 发到已验证的调试会话即可，不需要源会话做中介。

### D6. 修 `dispatched_unknown` 永久锁定：恢复路径折叠 `ExecutionState`


```

Full source: docs/openspec/changes/simplify-session-manager/design.md

## docs/openspec/changes/simplify-session-manager/tasks.md

- Source: docs/openspec/changes/simplify-session-manager/tasks.md
- Lines: 1-45
- SHA256: a0916692600b5c7d604ecca27659c60efb67a96f85db826cc96c0a459f95f268

```md
# Implementation Tasks

> 任务按 `design.md` 的 5 阶段迁移计划 + 8 个决策（D1-D8）拆解。每阶段结束必须通过 `go build ./...` + `go vet ./...` + `go fmt ./...`。锚点行号基于探索阶段实测，实施时以当前文件为准。决策无 Open Questions 阻塞（design.md 已说明 D8 为提案直接推论）。

## 1. 删除 ActiveSession 观测推断与 `resolveTransitionAfterBusyLocked`（D1、D4 部分）

- [ ] 1.1 删除 `sessionManager.activeSessionID` / `activeSessionObservedAt` 字段（`session_manager.go:197-198`）及 `clear()` 中对它们的重置
- [ ] 1.2 删除 `recordActiveSessionObservation` 整函数（`session_manager.go:932-945`）
- [ ] 1.3 删除 `resolveDebuggerExitFromActiveSessionLocked` 整函数（`session_manager.go:947-1005`）
- [ ] 1.4 删除 `session_manager_polling.go:204` 调用点 `m.recordActiveSessionObservation(...)`；`refreshRegistryFromWorkers` 不再消费 `scan.ActiveSessionID` / `scan.ActiveSessionObservedAt`
- [ ] 1.5 删除 `resolveTransitionAfterBusyLocked` 整函数（`session_manager.go:897-930`）及其全部调用点（F8 Bug 源头）
- [ ] 1.6 阶段门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 2. 删除源会话挂起机制（D3）

- [ ] 2.1 删除 `sessionRuntimeState.DebuggerHandoffSessionID` 字段（`session_manager.go:116`）及 `KnownSessionInfo.DebuggerHandoffSessionID` JSON 字段（`:248`）与其 snapshot 输出
- [ ] 2.2 删除 `sessionPendingRequest.DebuggerHandoff` 标志（`:130`）及所有赋值点（`beginWorkerDispatch` 等）
- [ ] 2.3 删除 `completeWorkerDispatch` 中 3 处 `pending.DebuggerHandoff` 分支（`:1472-1474`、`:1494-1496`、`:1525-1527`），保留其余 `setExecutionStateLocked` 逻辑
- [ ] 2.4 简化 `pending.LateCompletion = pending.ForegroundTimedOut || pending.DebuggerHandoff`（`:1463`）为仅 `pending.ForegroundTimedOut`；清理日志字段 `"debugger_handoff"`（`:1560`）
- [ ] 2.5 阶段门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 3. 精简状态轴枚举（D2、D4 收尾）

- [ ] 3.1 `ExecutionState` 常量（`:31-37`）：删除 `none` / `in_session_exclusive` / `new_session_handoff` / `execution_exited`，保留 `dispatching` / `dispatched_unknown` / `completed`
- [ ] 3.2 `RoutingState` 常量（`:39-43`）：删除 `suspended`，保留 `normal` / `debugger_candidate` / `debugger_verified` / `retired`
- [ ] 3.3 全局将 `executionStateNone` 引用替换为 `executionStateCompleted`（兜底语义）；删除无生产者/无消费者的 `transitionResult*` 死常量（`in_session_exclusive` / `execution_exited` / `new_session_handoff`，编译器定位残留引用）
- [ ] 3.4 删除 `resolveTransitionAfterWorkerFinalLocked`（`:843-895`）的 `debugger_ready` / `exited` 分支（`:867-888`），保留 `dispatched_unknown` 与 fallback 分支
- [ ] 3.5 `newSessionRuntimeStateLocked` / `ensureSessionRuntimeStateLocked`：新会话初始 `ExecutionState` 改为 `executionStateCompleted`
- [ ] 3.6 阶段门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 4. transition 轻量化、路由/门控收敛与 `dispatched_unknown` 修复（D4-D7、D8）

- [ ] 4.1 `resolveAbapDebuggerSession`（`abap_debugger_handler.go:219-249`）移除 `source.DebuggerHandoffSessionID` 查找分支（`:237-243`），仅凭 `DebuggerVerified` 路由
- [ ] 4.2 `abap_debugger_handler.go:90-101` 删除消费 `transitionResultExecutionExited` 生成 `execution_state: exited` 的分支（D8 死代码）；`continue` 走标准 `compactAbapDebuggerCall`
- [ ] 4.3 `clearUnsafeVerificationLocked`（`session_manager.go:2554-2560`）：清 `UnsafeUntilVerified` 后，若 `ExecutionState == dispatched_unknown` 则折叠为 `completed`（D6 修复永久锁定）
- [ ] 4.4 `sessionDispatchBlockLocked`（`:2349-2351`）：删除 `ExecutionState == in_session_exclusive && RoutingState != debugger_verified` 与 `RoutingState == suspended` 阻塞分支，保留 `dispatched_unknown` + `UnsafeUntilVerified`
- [ ] 4.5 跟随简化 `worker_dispatch.go` 的 `debuggerHandoff` 通道逻辑（若 `DebuggerHandoff` 标志已删，相应移除等待/分发路径）
- [ ] 4.6 阶段门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 5. 验证（D6 验收 + 真机抽验）

- [ ] 5.1 全量静态门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 零错误零警告
- [ ] 5.2 真机 SAP 抽验-F8 Bug：调试会话按 F8 `continue` 后，主窗口会话可正常派发操作（不再被 `routing_state=suspended` 阻塞）
- [ ] 5.3 真机 SAP 抽验-`dispatched_unknown` 锁定：写操作进入 `dispatched_unknown` 后，`Busy=false` 恢复路径自动折叠 `ExecutionState` 至 `completed`，会话可继续派发
- [ ] 5.4 记录真机抽验结果；未跑的真机项记为待验债务（与项目现有做法一致）

```
