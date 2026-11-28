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
- **删除 `resolveTransitionAfterBusyLocked`**（`:897`）：`Busy=false` 的恢复语义收敛到单一函数——直接清 `UnsafeUntilVerified` 且折叠 `ExecutionState` 到 `completed`，不再按 `tool/action` 分支推断 `in_session_exclusive`。**修 F8 超时 Bug**。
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

**验收方式**：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过；两个 bug 的真实 SAP 复现场景（F8 continue 后主窗口可用、`dispatched_unknown` 在 `Busy=false` 后自动恢复）已定义但本轮未执行。真机抽验记为待验债务，与项目现有做法一致。
