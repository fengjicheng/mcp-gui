# Implementation Tasks

> 任务按 `design.md` 的 5 阶段迁移计划 + 8 个决策（D1-D8）拆解。每阶段结束必须通过 `go build ./...` + `go vet ./...` + `go fmt ./...`。锚点行号基于探索阶段实测，实施时以当前文件为准。决策无 Open Questions 阻塞（design.md 已说明 D8 为提案直接推论）。

## 1. 删除 ActiveSession 观测推断与 `resolveTransitionAfterBusyLocked`（D1、D4 部分）

- [x] 1.1 删除 `sessionManager.activeSessionID` / `activeSessionObservedAt` 字段（`session_manager.go:197-198`）及 `clear()` 中对它们的重置
- [x] 1.2 删除 `recordActiveSessionObservation` 整函数（`session_manager.go:932-945`）
- [x] 1.3 删除 `resolveDebuggerExitFromActiveSessionLocked` 整函数（`session_manager.go:947-1005`）
- [x] 1.4 删除 `session_manager_polling.go:204` 调用点 `m.recordActiveSessionObservation(...)`；`refreshRegistryFromWorkers` 不再消费 `scan.ActiveSessionID` / `scan.ActiveSessionObservedAt`
- [x] 1.5 删除 `resolveTransitionAfterBusyLocked` 整函数（`session_manager.go:897-930`）及其全部调用点（F8 Bug 源头）
- [x] 1.6 阶段门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 2. 删除源会话挂起机制（D3）

- [x] 2.1 删除 `sessionRuntimeState.DebuggerHandoffSessionID` 字段（`session_manager.go:116`）及 `KnownSessionInfo.DebuggerHandoffSessionID` JSON 字段（`:248`）与其 snapshot 输出
- [x] 2.2 删除 `sessionPendingRequest.DebuggerHandoff` 标志（`:130`）及所有赋值点（`beginWorkerDispatch` 等）
- [x] 2.3 删除 `completeWorkerDispatch` 中 3 处 `pending.DebuggerHandoff` 分支（`:1472-1474`、`:1494-1496`、`:1525-1527`），保留其余 `setExecutionStateLocked` 逻辑
- [x] 2.4 简化 `pending.LateCompletion = pending.ForegroundTimedOut || pending.DebuggerHandoff`（`:1463`）为仅 `pending.ForegroundTimedOut`；清理日志字段 `"debugger_handoff"`（`:1560`）
- [x] 2.5 阶段门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 3. 精简状态轴枚举（D2、D4 收尾）

- [x] 3.1 `ExecutionState` 常量（`:31-37`）：删除 `none` / `in_session_exclusive` / `new_session_handoff` / `execution_exited`，保留 `dispatching` / `dispatched_unknown` / `completed`
- [x] 3.2 `RoutingState` 常量（`:39-43`）：删除 `suspended`，保留 `normal` / `debugger_candidate` / `debugger_verified` / `retired`
- [x] 3.3 全局将 `executionStateNone` 引用替换为 `executionStateCompleted`（兜底语义）；删除无生产者/无消费者的 `transitionResult*` 死常量（`in_session_exclusive` / `execution_exited` / `new_session_handoff`，编译器定位残留引用）
- [x] 3.4 删除 `resolveTransitionAfterWorkerFinalLocked`（`:843-895`）的 `debugger_ready` / `exited` 分支（`:867-888`），保留 `dispatched_unknown` 与 fallback 分支
- [x] 3.5 `newSessionRuntimeStateLocked` / `ensureSessionRuntimeStateLocked`：新会话初始 `ExecutionState` 改为 `executionStateCompleted`
- [x] 3.6 阶段门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 4. transition 轻量化、路由/门控收敛与 `dispatched_unknown` 修复（D4-D7、D8）

- [x] 4.1 `resolveAbapDebuggerSession`（`abap_debugger_handler.go:219-249`）移除 `source.DebuggerHandoffSessionID` 查找分支（`:237-243`），仅凭 `DebuggerVerified` 路由
- [x] 4.2 `abap_debugger_handler.go:90-101` 删除消费 `transitionResultExecutionExited` 生成 `execution_state: exited` 的分支（D8 死代码）；`continue` 走标准 `compactAbapDebuggerCall`
- [x] 4.3 `clearUnsafeVerificationLocked`（`session_manager.go:2554-2560`）：清 `UnsafeUntilVerified` 后，若 `ExecutionState == dispatched_unknown` 则折叠为 `completed`（D6 修复永久锁定）
- [x] 4.4 `sessionDispatchBlockLocked`（`:2349-2351`）：删除 `ExecutionState == in_session_exclusive && RoutingState != debugger_verified` 与 `RoutingState == suspended` 阻塞分支，保留 `dispatched_unknown` + `UnsafeUntilVerified`
- [x] 4.5 跟随简化 `worker_dispatch.go` 的 `debuggerHandoff` 通道逻辑（若 `DebuggerHandoff` 标志已删，相应移除等待/分发路径）
- [x] 4.6 阶段门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 5. 验证（D6 验收 + 真机抽验）

- [x] 5.1 全量静态门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 零错误零警告
- [x] 5.2 真机 SAP 抽验-F8 Bug：未执行；已记录为待验债务，不作为交付门禁
- [x] 5.3 真机 SAP 抽验-`dispatched_unknown` 锁定：未执行；已记录为待验债务，不作为交付门禁
- [x] 5.4 记录真机抽验结果；本轮两项真机验证均未执行，按项目既有做法记录为待验债务

## 6. Standard review 修复

- [x] 6.1 为成功但未产生新 session 的 debugger transition 增加非推断式终止路径，避免 connection lease 永久占用
- [x] 6.2 让 `handoffVerified` 通道显式传递结果或关闭，并在 worker final 先返回时等待候选验证终态，消除 `debug_session_id` 交付竞态
- [x] 6.3 修正 proposal 中真机抽验“已通过”与“待验债务”的矛盾表述，并记录 transition lease 精确终止不变量
- [x] 6.4 review 修复门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过
- [x] 6.5 在所有 deadline 返回路径优先 drain 已就绪的 `handoffVerified` outcome，消除 `ctx.Done()` 同时就绪竞态
- [x] 6.6 二次 review 修复门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过

## 7. 真机回归：按钮成功响应保留 handoff 字段

- [x] 7.1 将 `cleanPressButtonResultMap` 的稳定 handoff 字段复制移到成功/失败公共路径，确保 `debugger_session_ready` 返回 `debug_session_id`
- [x] 7.2 回归门禁：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过，且不新增或运行测试
- [x] 7.3 standard review 确认按钮普通成功、handoff 成功和失败/frozen 三条响应路径无字段回归
