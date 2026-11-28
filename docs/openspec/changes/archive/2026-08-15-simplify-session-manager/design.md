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

**transition 生命周期不变量**：每个 connection transition lease 必须精确终止并关闭一次。worker final 时，尚无候选的 debugger handoff 直接终止，不推断任何活动会话状态；已有候选处于验证中时保留至验证成功或失败。派发结果未知的 expectation 在严格 `Busy=false` 证据后释放；若期间已有候选进入验证，则也可由候选验证终态释放。`handoffVerified` 通道在已验证时发送结果后关闭，在确认无 handoff 时直接关闭，使 worker result 与验证结果的并发顺序不影响 `debug_session_id` 交付。

### D5. `resolveAbapDebuggerSession` 仅认 `DebuggerVerified`

**选择**：`abap_debugger_handler.go:219` 的 `resolveAbapDebuggerSession` 移除 `source.DebuggerHandoffSessionID` 查找分支（`:237-243`），改为：`DebuggerVerified` → 返回自身；否则返回 `debugger_not_verified`。

**理由**：`DebuggerHandoffSessionID` 是 D3 删除的源挂起链接字段。简化后，调试会话的身份验证结果（`DebuggerVerified`）就足够路由——客户端把 `debug/control` 发到已验证的调试会话即可，不需要源会话做中介。

### D6. 修 `dispatched_unknown` 永久锁定：恢复路径折叠 `ExecutionState`

**选择**：`Busy=false` 恢复路径在清 `UnsafeUntilVerified` 的同时，把 `ExecutionState=dispatched_unknown` 折叠为 `completed`。具体落在 `clearUnsafeVerificationLocked`（`:2554`）：在清标志后，若 `ExecutionState == dispatched_unknown` 则置 `completed`。

**根因复盘**：当前 `clearUnsafeVerificationLocked` 只清 `UnsafeUntilVerified` / `ReadinessProbeRequired`，不碰 `ExecutionState`。于是 `dispatched_unknown` 的会话在 unsafe 清除后仍保持 `dispatched_unknown`，而 `sessionDispatchBlockLocked`（`:2349`）对 `dispatched_unknown` 持续阻塞 → 永久锁定。

**替代方案**：在 `sessionDispatchBlockLocked` 里对"`dispatched_unknown` 且 `!UnsafeUntilVerified`"放行。**否决**——门控里加例外会让"何时算恢复"的判定分散到多处；单一恢复点（`clearUnsafeVerificationLocked`）折叠状态更内聚，且让 `dispatched_unknown` 严格等价于"有未决 unsafe"，语义清晰。

### D7. 分发门控 `sessionDispatchBlockLocked` 收敛

**选择**：阻塞条件收敛为 `Pending` / `BusyProbeRequestID` / `DebuggerVerifyInFlight` / `UnsafeUntilVerified` / `TransportState(occupied|pending)` / `Retired`。删除基于 `RoutingState=suspended` 和 `ExecutionState=in_session_exclusive` 的阻塞分支（`:2349-2351`）。

**理由**：D3 删除 `suspended`，D2 删除 `in_session_exclusive`，对应分支无存在依据。保留的每个阻塞条件都有明确的恢复路径：`Pending` → worker 回调；`BusyProbe` → 探针完成；`DebuggerVerifyInFlight` → 验证完成；`UnsafeUntilVerified` → D6 的 `Busy=false` 折叠。

### D8. F8 continue 不再自动返回 `execution_state: exited`

**选择**：随 D2 删除 `transitionResultExecutionExited` 的生产者后，`abap_debugger_handler.go:90-101` 消费 `transitionResultExecutionExited` 生成 `execution_state: exited` 响应的分支变为死代码，跟随删除。F8 `continue` 改为返回标准的 `compactAbapDebuggerCall` 派发响应。

**理由**：`execution_exited` 由 `resolveDebuggerExitFromActiveSessionLocked`（D1 删除）和 `resolveTransitionAfterWorkerFinalLocked` exited 分支（D4 删除）生产，删除后无生产者。"协调器主动判定调试器已退出"本身就是 D1 要消除的推断。F8 后调试会话是否仍可用、主会话是否恢复活动，由客户端通过 `check_gui_busy` / `session_manage list` 的 `Busy` 证据判断——这才是可靠信号。

**可观测行为变化**：`abap_debugger action=continue` 的响应不再含 `execution_state: exited` 自动检测；`execution_state` 取值集合从含 `exited` 收敛为 `dispatching` / `dispatched_unknown` / `completed`。这符合提案 Non-goals 的"取值集合收敛但字段名不变"。

### D9. `press_button` 成功响应保留稳定 handoff 字段

**问题**：真机验证确认 `pipeWorkerDebuggerHandoffResponse` 已通过事件验证得到 `debug_session_id`，但 `cleanPressButtonResultMap` 只在 `success=false` 分支复制 handoff 字段。结果是最终响应包含 `wait_state=debugger_session_ready` 和验证成功 message，却没有后续工具必须使用的 `debug_session_id`。

**选择**：把现有稳定字段复制移到成功/失败公共路径，使 `dispatch_accepted`、`retry_safe`、`operation_state`、`source_session_id`、`debug_session_id`、`debugger_verification_state` 在存在时都能穿过按钮响应清洗器。失败分支继续单独应用 frozen 契约；普通按钮成功响应仍只输出实际存在的字段。

**理由**：事件、transition outcome 和 pipe response 都已携带正确 ID，缺陷只存在于最终响应适配器。复用现有 stable-field 白名单可以修复数据丢失，同时不绕过按钮统一响应结构，也不引入新的 special-case handoff 响应类型。

## Risks / Trade-offs

- **[风险] `sessionManager` 是全部 36 个工具的路由中枢，回归影响面大，且无自动化测试网** → 缓解：状态轴收敛与字段/常量删除均为编译器可捕获的机械变换，漏改必然构建失败；两个 Bug 有真实 SAP 复现路径作为验证锚点（F8 后主窗口可用、`dispatched_unknown` 在 `Busy=false` 后自动恢复）。每阶段实施后立即 `go build`+`go vet`+`go fmt`。
- **[风险] D8 改变 F8 continue 的可观测响应** → 缓解：删除 `exited` 是提案"取值集合收敛"的直接推论；客户端原本就不应依赖协调器推断的"调试器已退出"，而应看 `Busy`。若客户端确有依赖，可在审查时反馈保留 `exited` 检测（但需重新引入推断机制，与 D1 冲突）。
- **[权衡] `transition` 保留但职责收窄** → 保留 `transition` 是因为 `debug_session_id` 的身份传递无法被 `Busy` 替代（`Busy` 不告诉你是哪个会话）。代价是 `transition` 期望机制仍有一定复杂度，但已无状态推断分支。
- **[权衡] `completed` 兜底 `none`** → 牺牲了"从未派发"与"派发完成"的语义区分。可接受，因为门控行为等价，且 `LastWorkerAction` 等审计字段仍可追溯是否派发过。
- **[风险] 按钮清洗器丢失 handoff ID** → 缓解：D9 要求成功和失败响应统一保留已存在的稳定 handoff 字段，确保 `debugger_session_ready` 可直接驱动后续工具调用。

## Migration Plan

无外部数据迁移（纯内存状态机重构）。实施按提案的 5 阶段顺序推进，每阶段结束必须通过 `go build ./...` + `go vet ./...` + `go fmt ./...`：

1. **删除 `ActiveSession` 观测 + `resolveTransitionAfterBusyLocked`**（D1、D4 部分）
2. **删除源会话挂起机制**（D3）
3. **精简 `ExecutionState` 7→3 + `RoutingState` 删 `suspended`**（D2）
4. **轻量化 `transition` + `resolveAbapDebuggerSession` + 门控收敛 + `dispatched_unknown` 修复**（D4-D7）
5. **静态门禁全通过 + 两个 Bug 真机 SAP 抽验**（F8 后主窗口可用、`dispatched_unknown` 自动恢复）

**回滚策略**：变更集中在 `session_manager.go` / `session_manager_polling.go` 两文件，跟随改动在 `abap_debugger_handler.go` / `worker_dispatch.go`。若真机抽验失败且无法快速定位，`git revert` 单次提交即可回到简化前状态（实施时按阶段分提交，便于定点回滚）。

**真机抽验债务**：两个 Bug 的真实 SAP 复现路径记为待验债务，与项目现有做法一致（静态门禁为交付门禁，真机抽验为补充验证）。

## Open Questions

无。D8 的 F8 响应行为变化已在 Decisions 中明确为提案"取值集合收敛"的直接推论；若审查时认为必须保留 `execution_state: exited`，需重新评估 D1 的边界（会重新引入协调器推断），届时再行决策。
