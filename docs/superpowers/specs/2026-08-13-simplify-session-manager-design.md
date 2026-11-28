---
comet_change: simplify-session-manager
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-15-simplify-session-manager
status: final
---

# 深度技术设计：简化 sessionManager 状态机

上游事实源是 OpenSpec 产物，本文不重复需求：

- 动机与范围：`docs/openspec/changes/simplify-session-manager/proposal.md`
- 高层决策 D1–D8：`docs/openspec/changes/simplify-session-manager/design.md`
- 任务分解：`docs/openspec/changes/simplify-session-manager/tasks.md`

本文只记录 OpenSpec design.md **未覆盖的实施细节**：各删除点的完整引用图、跨函数依赖、边界条件处理，以及三处需要特别注意的语义保留点。

---

## 1. 各删除点的完整引用图

### 1.1 ActiveSession 观测链（D1）

```
sessionManager.activeSessionID / activeSessionObservedAt
  ├── 写入：recordActiveSessionObservation (:932)
  │     └── 调用：session_manager_polling.go:204 (scan.ActiveSessionID, scan.ActiveSessionObservedAt)
  │           └── 来源：pipe_worker_windows.go:1793-1794 ScanResult 结构体字段
  ├── 读取：resolveDebuggerExitFromActiveSessionLocked (:947)
  ├── 读取：executionWaitSnapshot (:1969-1972) → JSON 输出 active_session_id / active_session_observed_at
  └── 读取：clear() (:223) → 重置字段
```

**删除动作**：
- 删 `sessionManager.activeSessionID` / `activeSessionObservedAt` 字段（`:197-198`）
- 删 `recordActiveSessionObservation` 整函数（`:932-945`）
- 删 `resolveDebuggerExitFromActiveSessionLocked` 整函数（`:947-1005`）
- 删 `polling.go:204` 调用点；`scan.ActiveSessionID` / `ActiveSessionObservedAt` 字段保留在 `ScanResult`（`pipe_worker_windows.go:1793-1794`）——它们是 worker 协议字段，不在本 change 范围内删除，只停止消费
- 删 `executionWaitSnapshot:1969-1972` 中 `active_session_id` / `active_session_observed_at` 输出
- 删 `clear():223` 中对应重置行

### 1.2 `resolveTransitionAfterBusyLocked`（D4，F8 Bug 源头）

```
resolveTransitionAfterBusyLocked (:897-930)
  └── 调用点：session_manager_polling.go 中 Busy 恢复路径
```

用 `grep -n resolveTransitionAfterBusyLocked handle/session_manager_polling.go` 定位调用点后一并删除。

### 1.3 源会话挂起链（D3）

```
sessionPendingRequest.DebuggerHandoff (bool, :130)
  ├── 写入：completeDebuggerHandoffLocked:619 (source.Pending.DebuggerHandoff = true)
  ├── 读取：completeWorkerDispatch:1463 (LateCompletion 计算)
  ├── 读取：completeWorkerDispatch:1472 / :1494 / :1525 (三个分支)
  ├── 读取：completeWorkerDispatch:1560 (日志字段)
  └── 读取：snapshotLocked:382 / :2480 (JSON 输出 debugger_handoff)

sessionRuntimeState.DebuggerHandoffSessionID (string, :116)
  ├── 写入：completeDebuggerHandoffLocked:621
  ├── 写入：resolveDebuggerExitFromActiveSessionLocked:987 (清零，随 D1 删除)
  ├── 读取：executionWaitSnapshot:1914-1915 (resultSessionID 回退读取)
  ├── 读取：resolveAbapDebuggerSession:237 (跨 session 路由，D5 删除)
  ├── 读取：snapshotLocked:2535-2536 (JSON 输出)
  └── 读取：KnownSessionInfo:248 (列表快照 JSON)
```

**删除动作**：
- 删 `DebuggerHandoff` bool 字段（`:130`）及所有读写点
- 删 `DebuggerHandoffSessionID` string 字段（`:116`）及所有读写点
- `completeWorkerDispatch:1463`：`LateCompletion = pending.ForegroundTimedOut || pending.DebuggerHandoff` → 改为 `LateCompletion = pending.ForegroundTimedOut`
- `completeWorkerDispatch:1560`：删日志字段 `"debugger_handoff"`
- `executionWaitSnapshot:1909-1916`：删 `transitionResultNewSessionHandoff || executionStateNewSessionHandoff` 整个 case（见§2.1）
- `snapshotLocked`：删 `debugger_handoff` / `debugger_handoff_session_id` 输出行

### 1.4 ExecutionState 死常量链（D2）

删除后编译器会定位所有残留引用：

| 常量 | 生产者（删除后） | 消费者（随删） |
|------|----------------|----------------|
| `executionStateNone` | `newSessionRuntimeStateLocked` | 门控 + 日志 |
| `executionStateInSessionExclusive` | `resolveTransitionAfterWorkerFinalLocked:880`, `resolveTransitionAfterBusyLocked:914` | `sessionDispatchBlockLocked:2350`, `waitForSessionTransition` 等 |
| `executionStateNewSessionHandoff` | `completeDebuggerHandoffLocked:628`, `completeWorkerDispatch:1473/1495/1527` | `executionWaitSnapshot:1909`, `sessionDispatchBlockLocked` |
| `executionStateExecutionExited` | `resolveDebuggerExitFromActiveSessionLocked:982`, `resolveTransitionAfterWorkerFinalLocked:873`, `retireSessionRuntimeStateLocked:2258` | `executionWaitSnapshot:1917`, `abap_debugger_handler:90-101` |
| `transitionResultInSessionExclusive` | 同上 | `worker_dispatch.go:803-806`, `applySessionTransitionOutcome` |
| `transitionResultExecutionExited` | 同上 | `worker_dispatch.go:807-809`, `abap_debugger_handler:91` |
| `transitionResultNewSessionHandoff` | 同上 | `worker_dispatch.go:739/753/795/801`, `executionWaitSnapshot` |

`transitionResultNoSessionTransition` 是 `resolveTransitionAfterBusyLocked` 的生产者——随 D4 删除后无新生产者，但检查是否还有其他消费者后再删常量。

### 1.5 RoutingState `suspended` 链

```
routingStateSuspended (:40)
  ├── 写入：completeDebuggerHandoffLocked:629
  ├── 写入：completeWorkerDispatch:1474 / :1496 / :1527 (随 D3 删除)
  ├── 写入：retireSessionRuntimeStateLocked:2247 / :2259
  ├── 读取：sessionDispatchBlockLocked:2351 (阻塞条件，D7 删除)
  └── 读取：KnownSessionInfo / snapshotLocked (JSON 输出，取值收敛)
```

`retireSessionRuntimeStateLocked:2247/2259` 两处 `routingStateSuspended` 写入：删除后，`candidateDestroyed` 路径仍需标 `dispatched_unknown` + `UnsafeUntilVerified`（保留，语义正确）；`sourceDestroyed` 路径删 `setRoutingStateLocked(routingStateSuspended)` 即可，`executionStateExecutionExited` 随 D2 一并删除。

---

## 2. 三处语义保留点（实施时勿误删）

### 2.1 `handoffVerified` 通道保留（D4 核心）

`completeDebuggerHandoffLocked`（`:598-644`）目前做两件事：
1. 挂起源会话（D3 删除）
2. 向 `expectation.handoffVerified` 发送 `outcome`（**保留**）

第 2 件事是 `worker_dispatch.go:418` `case handoff := <-debuggerHandoff:` 的数据来源——它让 `callPipeWorker` 在调试会话验证后提前返回，把 `debug_session_id` 传回给 MCP 客户端。这条路径必须保留。

删除后 `completeDebuggerHandoffLocked` 仍然：
- 解析 transition expectation
- 设置 `expectation.Result`（改用新常量或保留 `transitionResultNewSessionHandoff`，仅语义变为"调试会话已出现"而非"源已挂起"）
- 设置 `expectation.ResultSessionID = sessionID`（debug session）
- 发送 `expectation.handoffVerified <- outcome`
- `close(expectation.leaseDone)`
- 不再设置 `source.Pending.DebuggerHandoff`、`source.DebuggerHandoffSessionID`、`source.setRoutingStateLocked(suspended)`、`source.setExecutionStateLocked(newSessionHandoff)`

`pipeWorkerDebuggerHandoffResponse`（`worker_dispatch.go:731-762`）：删 `source_session_frozen: true` 字段；`operation_state` 可改为 `"debugger_session_ready"` 或删除（客户端根据 `debug_session_id` 有无判断即可）；`hint` 文案同步更新，去掉"do not retry the pending source session"（源不再被冻结）。

`executionWaitSnapshot:1909-1916` 中读取 `st.DebuggerHandoffSessionID` 的代码随 D3 删除；`debug_session_id` 改从 `expectation.ResultSessionID` 读取（`:1897-1899` 已有 `resultSessionID = expectation.ResultSessionID`）。

### 2.2 `retireSessionRuntimeStateLocked` 中 `candidateDestroyed` 路径（保留 `dispatched_unknown`）

`:2243-2250`：调试 session 候选在验证期间被销毁时，源会话应标 `dispatched_unknown` + `UnsafeUntilVerified`——这是正确的不确定性标记，与 D2 不冲突（`dispatched_unknown` 是保留的 3 个值之一）。

需要改动的只是：删 `source.setRoutingStateLocked(routingStateSuspended)`（`:2247`）。`source.setExecutionStateLocked(executionStateDispatchedUnknown)` 保留。

`:2258-2259`（`sourceDestroyed`）：删 `executionStateExecutionExited` 和 `routingStateSuspended` 写入。退休时源会话的 ExecutionState 应落到 `completed`（使用兜底值）。

### 2.3 `beginWorkerDispatch` 中 `registerTransitionExpectationLocked` 的 `handoffVerified` 初始化

`:813-814`：
```go
if transitionType == transitionTypeDebuggerHandoff {
    expectation.handoffVerified = make(chan sessionTransitionOutcome, 1)
}
```

这行必须保留——它是 §2.1 `handoffVerified` 通道的创建点。`transitionTypeDebuggerHandoff` 常量本身也必须保留（不在删除列表内，它是 transition 类型而非状态值）。

---

## 3. `executionWaitSnapshot` 的 switch case 清理

删除三个死 case 后，`:1901` switch 保留：

```go
switch {
case expectationState == transitionStateDispatchFailed || expectationResult == "action_not_dispatched":
    // 保留
case expectationResult == transitionResultNewSessionHandoff:
    // 改为：只从 expectation.ResultSessionID 取 debug_session_id（不再读 DebuggerHandoffSessionID）
    // 操作状态改为 "debugger_session_ready"
case (expectationResult == transitionResultDispatchedUnknown || st.ExecutionState == executionStateDispatchedUnknown) && executionIntentHasSessionTransition(intent):
    // 保留
case (st.Pending != nil && ...) || (expectation != nil && ...):
    // 保留
default:
    return nil, false
}
```

删除 `transitionResultExecutionExited` case（`:1917-1924`）和 `transitionResultInSessionExclusive` case（`:1925-1929`）。

`applySessionTransitionOutcome`（`worker_dispatch.go:788-811`）同样删除 `in_session_exclusive` 和 `execution_exited` 两个 case；`new_session_handoff` case 更新操作状态字符串后保留。

---

## 4. `clearUnsafeVerificationLocked` 修复（D6）

当前实现（`:2554-2560`）：
```go
func (st *sessionRuntimeState) clearUnsafeVerificationLocked() {
    if st.Pending != nil {
        return
    }
    st.UnsafeUntilVerified = false
    st.ReadinessProbeRequired = false
}
```

改为：
```go
func (st *sessionRuntimeState) clearUnsafeVerificationLocked() {
    if st.Pending != nil {
        return
    }
    st.UnsafeUntilVerified = false
    st.ReadinessProbeRequired = false
    if st.ExecutionState == executionStateDispatchedUnknown {
        st.setExecutionStateLocked(executionStateCompleted)
    }
}
```

这一行改动修复 `dispatched_unknown` 永久锁定。调用链：`Busy=false` → `clearUnsafeIfBusyFalseLocked` → `clearUnsafeVerificationLocked`（`:2594-2604`）+ polling 的恢复循环（`:pollAllSessions`）。

---

## 5. 实施顺序与编译门禁策略

按 tasks.md 的 5 阶段顺序，关键约束：

- **阶段 1（删 ActiveSession + resolveTransitionAfterBusyLocked）**：最安全，无跨函数依赖，先跑门禁确认孤立删除正确。
- **阶段 2（删源挂起机制）**：`DebuggerHandoff` bool 删除后 `completeWorkerDispatch` 三处分支变为编译错误引导点，按错误逐一清理。注意 `completeDebuggerHandoffLocked` 保留 `handoffVerified` 发送（§2.1）。
- **阶段 3（精简枚举）**：删常量后编译器列出所有残留引用，机械替换/删除。`executionStateNone` → `executionStateCompleted` 替换时确认 `newSessionRuntimeStateLocked` 初始值也同步改。
- **阶段 4（transition 轻量化 + D6 修复）**：`clearUnsafeVerificationLocked` 的一行改动（§4）+ `resolveAbapDebuggerSession` 分支删除 + 门控删 `suspended`/`in_session_exclusive` 条件。
- **阶段 5（验证）**：静态门禁后真机抽验两个 Bug 场景。

每阶段结束必须通过 `go build ./...` + `go vet ./...` + `go fmt ./...`，零错误零警告后再提交再进下一阶段。

---

## 6. 真机回归补充：按钮成功响应的 handoff 字段

真机验证暴露的数据流如下：

```text
CreateSession 事件
  -> sessionTransitionOutcome.ResultSessionID
  -> pipeWorkerDebuggerHandoffResponse.Data["debug_session_id"]
  -> convertPipeWorkerCallToToolResult.StructuredContent
  -> cleanPressButtonResultMap
```

前三层均携带正确的调试 session ID。最后一层先调用 `promotePipeWorkerStableResultFields`，但只在 `success=false` 分支把 `debug_session_id` 等稳定字段复制到最终 `out`，因此 `success=true` 的 `debugger_session_ready` 响应丢失 ID。

修复限定在 `handle/button_response.go`：把以下现有字段复制移动到成功/失败公共路径，不改变字段集合或 worker/event 协议：

```go
copyPresent(out, data,
    "dispatch_accepted",
    "retry_safe",
    "operation_state",
    "source_session_id",
    "debug_session_id",
    "debugger_verification_state",
)
```

`applyPressButtonFrozenContract` 仍只在失败/超时分支执行。成功 handoff 的验收条件是最终 MCP `structuredContent` 同时包含 `wait_state=debugger_session_ready` 和非空 `debug_session_id`，可直接作为后续工具的 `session_id`。
