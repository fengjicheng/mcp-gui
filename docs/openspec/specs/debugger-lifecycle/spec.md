# debugger-lifecycle Specification

## Purpose
为 ABAP 调试器控制、变量诊断和 session handoff 提供可查询、可收敛且不误报的行为契约，避免旧 session 或未完成 worker 阻塞后续安全操作。
## Requirements
### Requirement: Debugger control lifecycle is observable
调试器控制动作 SHALL 返回明确的 `dispatch_accepted`、`execution_state` 和 `wait_state`，并区分 `debugger_ready`、`exited`、`pending` 与 `dispatched_unknown`。

#### Scenario: Continue exits the source session
- **WHEN** continue 已被 SAP GUI 接受且 source session 不再是可操作目标
- **THEN** 响应 SHALL 返回 source/debug session handoff 或 `execution_state=exited`，并允许通过 session 查询接口获取最终生命周期状态

#### Scenario: Continue remains pending
- **WHEN** SAP GUI 尚未给出退出或新 debugger session 的证据
- **THEN** 系统 SHALL 保留 pending 状态、退役不可安全复用的旧 worker，并禁止把同一 inflight worker 当作可并发目标

#### Scenario: Continue enters a new debugger session
- **WHEN** 完整拓扑发现新的 debugger session，无论 source session Busy 是否发生变化
- **THEN** 系统 SHALL 仅在新 session Busy/readiness 可验证后返回 `debug_session_id`，并暂停 source session 的普通 GUI 路由但保留其 registry 生命周期

#### Scenario: F8 remains in the existing debugger session
- **WHEN** session 拓扑和 identity 未变化，原 session 的 debugger action 仍在执行或等待 readiness 恢复
- **THEN** 系统 SHALL 保留原 `session_id`，依据 session Busy/readiness 与 execution state 收敛，不得伪造 handoff 或等待 registry 删除；窗口级 Busy 只能作为可选诊断证据

### Requirement: Processing wait can observe debugger state
`wait_for_processing` SHALL 能在 debugger session 生命周期查询路径中返回状态证据；它不得通过绕过 inflight gate 来并发执行 COM。

#### Scenario: Wait is requested while debugger action is inflight
- **WHEN** 同一 session 存在未完成 debugger action
- **THEN** 系统 SHALL 返回 `debugger_action_pending`、request 标识与 dispatch/execution 证据，而不是无上下文的 `worker_pending` 拒绝

#### Scenario: Wait observes in-session exclusive state
- **WHEN** debugger F8 正在同一 session 内执行且 session readiness 尚未恢复
- **THEN** 系统 SHALL 返回 `debugger_exclusive_pending` 及 session Busy/readiness 证据，不得发起并发 COM

### Requirement: Variable lookup is case-insensitive end to end
变量 watch/read 的名称匹配和校验 SHALL 对 SAP 返回的大小写变化保持一致，并在返回中保留实际显示名称。

#### Scenario: Requested variable differs only by case
- **WHEN** 请求 `gt_item` 且 SAP 网格显示 `GT_ITEM`
- **THEN** 系统 SHALL 将其视为同一变量，返回实际显示名称和值，不得报告变量不存在

### Requirement: Execution transition intent is generalized
系统 SHALL 按 execution intent 识别可能触发 debugger、活动窗口切换或 session 拓扑变化的动作，而不得只按 F8 或单一 handler 名称识别。

#### Scenario: Step and continue controls share one lifecycle
- **WHEN** `debug/control` 执行 step_into、step_over、step_out、continue 或 stop
- **THEN** 系统 SHALL 注册统一 transition expectation，并依据 Busy/readiness、topology、debugger signature 和 worker final evidence 收敛结果

#### Scenario: Editor or UI execution may hit a delayed breakpoint
- **WHEN** ABAP editor、OKCode、按钮、菜单或 toolbar action 已返回，但稍后才命中断点或创建 debugger session
- **THEN** watcher/topology SHALL 能创建 externally-observed expectation；不得因为原请求已完成而丢失后续 handoff 证据

### Requirement: Busy is readiness evidence, not transition proof
系统 SHALL 将 `Busy=false` 解释为“该次探测时 session 可继续派发 COM”，不得单独据此清除有副作用 action 的 transition 或判定 debugger 未发生。

#### Scenario: Source Busy stays false during handoff
- **WHEN** source session Busy 在执行前后均为 false，但 topology 出现新的 debugger candidate
- **THEN** 系统 SHALL 继续验证 candidate，并可返回 `debug_session_id`；source Busy 变化不是 handoff 的必要条件

#### Scenario: Busy is unknown while worker is inflight
- **WHEN** 同一 worker 仍有未完成 COM action
- **THEN** 系统 SHALL 保持 `busy_unknown`，禁止并发 Busy probe 和普通 COM action；`wait_for_processing` SHALL 返回 coordinator snapshot 证据

### Requirement: Lifecycle states are separated
系统 SHALL 分离 transport、readiness、execution 和 routing 四层状态，任何迟到 callback SHALL 校验 request id、lifecycle epoch、candidate epoch 和 verification token。

#### Scenario: Action evidence is incomplete
- **WHEN** action 已 dispatch 但 worker timeout、session destroyed 或 topology/signature 证据不足
- **THEN** 系统 SHALL 保留 `dispatched_unknown`/tombstone 语义，禁止自动重试或复活旧 session

### Requirement: Active session return resolves debugger exit
系统 SHALL 使用 dispatch 之后的 `GuiApplication.ActiveSession` 观测与 source Busy/readiness 共同判断 debugger control 是否已经把执行职责交还 source，不得要求 debugger session 先从拓扑消失。

#### Scenario: Source is active while debugger worker remains blocked
- **WHEN** debugger control 已 dispatch，之后 ActiveSession 切回关联 source，且 source `BusyKnown=true`、`Busy=false`、无 pending、非 unsafe，但 debugger session 和其 inflight worker 仍存在
- **THEN** 系统 SHALL 将 expectation 收敛为 `execution_exited`，恢复 source 普通路由，保留 debugger target 的 pending 安全边界，并返回真实 `source_session_id`

#### Scenario: Continue reaches another breakpoint
- **WHEN** debugger control 已 dispatch，但 ActiveSession 仍指向 debugger session，即使其他 session 为 `Busy=false`
- **THEN** 系统 SHALL 保持 debugger transition 未决或 exclusive，不得误判 `execution_exited`

#### Scenario: Active session evidence predates dispatch
- **WHEN** scanner 的 ActiveSession 观测时间早于或等于当前 control dispatch 时间
- **THEN** 系统 SHALL 忽略该观测作为本次 transition 的退出证据

