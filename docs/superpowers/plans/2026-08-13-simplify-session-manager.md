---
change: simplify-session-manager
design-doc: docs/superpowers/specs/2026-08-13-simplify-session-manager-design.md
base-ref: b676913304e384267c9f2396ee3ee83d48a324d9
archived-with: 2026-08-15-simplify-session-manager
---

# 实施计划：简化 sessionManager 状态机

参考：
- 高层决策：`docs/openspec/changes/simplify-session-manager/design.md`（D1–D8）
- 实施细节：`docs/superpowers/specs/2026-08-13-simplify-session-manager-design.md`（引用图、语义保留点）
- 任务边界：`docs/openspec/changes/simplify-session-manager/tasks.md`

---

## 阶段 1：删除 ActiveSession 观测推断与 `resolveTransitionAfterBusyLocked`

对应 tasks.md §1（任务 1.1–1.6）

### 任务 1.1 — 删除 `activeSessionID` / `activeSessionObservedAt` 字段

**文件**：`handle/session_manager.go`

1. 删除 `sessionManager` 结构体字段 `:197-198`：
   ```go
   activeSessionID         string
   activeSessionObservedAt time.Time
   ```
2. 删除 `clear()` 中对应重置行（搜 `activeSessionID` / `activeSessionObservedAt` 定位）
3. 删除 `executionWaitSnapshot:1969-1972` 中 `active_session_id` / `active_session_observed_at` 输出块

验收：`go build ./...` 无报错（编译器会列出残留引用）

---

### 任务 1.2 — 删除 `recordActiveSessionObservation` 整函数

**文件**：`handle/session_manager.go:932-945`

整函数删除。

验收：编译通过（调用点 `polling.go:204` 已在任务 1.4 清理，但此任务先删函数，编译会失败，需与 1.4 合并为一次提交）

---

### 任务 1.3 — 删除 `resolveDebuggerExitFromActiveSessionLocked` 整函数

**文件**：`handle/session_manager.go:947-1005`

整函数删除。

验收：编译通过（调用点在 `recordActiveSessionObservation:944`，随任务 1.2 已删）

---

### 任务 1.4 — 清理 `session_manager_polling.go` 调用点

**文件**：`handle/session_manager_polling.go:204`

删除：
```go
m.recordActiveSessionObservation(scan.ActiveSessionID, scan.ActiveSessionObservedAt)
```

`scan.ActiveSessionID` / `scan.ActiveSessionObservedAt` 字段保留在 `ScanResult` 结构体（`pipe_worker_windows.go:1793-1794`），只停止消费，不删除协议字段。

验收：编译通过

---

### 任务 1.5 — 删除 `resolveTransitionAfterBusyLocked` 整函数及调用点

**文件**：`handle/session_manager.go:897-930`

1. 整函数删除
2. 用 `grep -n resolveTransitionAfterBusyLocked handle/` 定位所有调用点，全部删除

验收：编译通过

---

### 任务 1.6 — 阶段 1 门禁

```bash
go build ./...
go vet ./...
go fmt ./...
```

全部通过后提交：
```
refactor: remove ActiveSession observation and resolveTransitionAfterBusyLocked (simplify-session-manager phase1)
```

---

## 阶段 2：删除源会话挂起机制

对应 tasks.md §2（任务 2.1–2.5）

### 任务 2.1 — 删除 `DebuggerHandoffSessionID` 字段及引用

**文件**：`handle/session_manager.go`

删除点（见设计文档 §1.3 引用图）：
- `:116` `sessionRuntimeState.DebuggerHandoffSessionID string` 字段
- `:248` `KnownSessionInfo.DebuggerHandoffSessionID` JSON 字段
- `:411` snapshot 输出行
- `:621` `completeDebuggerHandoffLocked` 中写入行（`source.DebuggerHandoffSessionID = sessionID`）
- `:1914-1915` `executionWaitSnapshot` 中 `resultSessionID` 回退读取（删整个 `if st.DebuggerHandoffSessionID != ""` 块）
- `:2535-2536` `snapshotLocked` 中 JSON 输出行

**注意**：`:966` `resolveDebuggerExitFromActiveSessionLocked` 中的读取随任务 1.3 已删。`:237` `resolveAbapDebuggerSession` 中的读取在任务 4.1 清理。

验收：编译通过（任务 2.1 + 2.2 可合并提交）

---

### 任务 2.2 — 删除 `sessionPendingRequest.DebuggerHandoff` 字段及所有读写点

**文件**：`handle/session_manager.go`

删除点：
- `:130` `DebuggerHandoff bool` 字段
- `:619` `completeDebuggerHandoffLocked` 中 `source.Pending.DebuggerHandoff = true`
- `:382` `snapshotLocked` 中 `"debugger_handoff": st.Pending.DebuggerHandoff` 输出行
- `:2480` 同上另一处 snapshot 输出行

注：`:1472`、`:1494`、`:1525` 三处 `completeWorkerDispatch` 分支在任务 2.3 删除。

验收：编译报错定位 `completeWorkerDispatch` 三处引用 → 任务 2.3 清理

---

### 任务 2.3 — 删除 `completeWorkerDispatch` 中三处 `DebuggerHandoff` 分支

**文件**：`handle/session_manager.go`

三处分支（`:1472-1474`、`:1494-1496`、`:1525-1527`）均为：
```go
if pending.DebuggerHandoff {
    st.setExecutionStateLocked(executionStateNewSessionHandoff)
    st.setRoutingStateLocked(routingStateSuspended)
}
```
或其 else 变体。整块删除，保留其余 `setExecutionStateLocked` 逻辑（超时 / 失败路径）。

`completeDebuggerHandoffLocked:628-629` 中的 `source.setExecutionStateLocked(executionStateNewSessionHandoff)` 和 `source.setRoutingStateLocked(routingStateSuspended)` 一并删除。

验收：编译通过

---

### 任务 2.4 — 简化 `LateCompletion` 计算与日志字段

**文件**：`handle/session_manager.go`

- `:1463`：`pending.LateCompletion = pending.ForegroundTimedOut || pending.DebuggerHandoff` → 改为 `pending.LateCompletion = pending.ForegroundTimedOut`
- `:1560`：删日志字段 `"debugger_handoff", pending.DebuggerHandoff`

验收：编译通过

---

### 任务 2.5 — 阶段 2 门禁

```bash
go build ./...
go vet ./...
go fmt ./...
```

全部通过后提交：
```
refactor: remove source session suspension mechanism (simplify-session-manager phase2)
```

---

## 阶段 3：精简 ExecutionState 枚举与 RoutingState

对应 tasks.md §3（任务 3.1–3.6）

### 任务 3.1 — 删除 ExecutionState 死常量

**文件**：`handle/session_manager.go:31-37`

删除：
```go
executionStateNone               = "none"
executionStateInSessionExclusive = "in_session_exclusive"
executionStateNewSessionHandoff  = "new_session_handoff"
executionStateExecutionExited    = "execution_exited"
```

保留：`executionStateDispatching`、`executionStateDispatchedUnknown`、`executionStateCompleted`

删除后编译器列出所有残留引用 → 逐一清理（主要在 `resolveTransitionAfterWorkerFinalLocked`、`completeWorkerDispatch`、`retireSessionRuntimeStateLocked`、`sessionDispatchBlockLocked`、`executionWaitSnapshot`、`worker_dispatch.go`）

对应 `transitionResult*` 死常量：
- `:64-66` 删除 `transitionResultNewSessionHandoff`、`transitionResultInSessionExclusive`、`transitionResultExecutionExited`
- 编译器定位消费点后逐一清理（`worker_dispatch.go:739/753/795-809`、`abap_debugger_handler.go:91`、`executionWaitSnapshot` 等）

**例外**：`transitionResultNewSessionHandoff` 在 `completeDebuggerHandoffLocked:604` 中仍被使用（§2.1 语义保留点）。如果删除该常量，此处改用字符串字面量 `"debugger_session_ready"` 或新常量 `transitionResultDebuggerSessionReady`，并同步更新 `executionWaitSnapshot` 中对应 case。

验收：编译通过（允许多次编译→修复循环）

---

### 任务 3.2 — 删除 `routingStateSuspended` 常量及引用

**文件**：`handle/session_manager.go:40`

删除常量后，按编译错误定位：
- `completeDebuggerHandoffLocked:629`（任务 2.3 已删）
- `completeWorkerDispatch:1474/1496/1527`（任务 2.3 已删）
- `retireSessionRuntimeStateLocked:2247`：删 `source.setRoutingStateLocked(routingStateSuspended)` 行；`:2259` 删 `st.setRoutingStateLocked(routingStateSuspended)` 行
- `sessionDispatchBlockLocked:2351`（任务 4.4 清理）

验收：编译通过

---

### 任务 3.3 — 替换 `executionStateNone` 引用为 `executionStateCompleted`

编译器列出残留引用后逐一替换。主要位置：`newSessionRuntimeStateLocked`、`completeWorkerDispatch` 的"失败前未派发"路径（`:1500`、`:1503`）。

检查每处语义：原本表示"从未派发"的 `none`，改为 `completed` 兜底后语义为"派发结束且无未决 unsafe"，等价于"可以继续派发"。

验收：编译通过

---

### 任务 3.4 — 删除 `resolveTransitionAfterWorkerFinalLocked` 中 `debugger_ready` / `exited` 分支

**文件**：`handle/session_manager.go:867-888`

删除 `case "exited", executionStateExecutionExited:` 分支（`:869-877`）和 `case "debugger_ready":` 分支（`:878-887`）。保留 `dispatched_unknown` 路径和 fallback。

`transitionResultExecutionExited` / `transitionResultInSessionExclusive` 常量已在任务 3.1 删除，编译会引导此处同步修改。

验收：编译通过

---

### 任务 3.5 — 更新新会话初始 ExecutionState 为 `completed`

**文件**：`handle/session_manager.go`

`newSessionRuntimeStateLocked`（`:2128`）中：
```go
ExecutionState: executionStateNone,
```
改为：
```go
ExecutionState: executionStateCompleted,
```

（若任务 3.3 已替换，此处可能已完成）

验收：编译通过

---

### 任务 3.6 — 阶段 3 门禁

```bash
go build ./...
go vet ./...
go fmt ./...
```

全部通过后提交：
```
refactor: collapse ExecutionState 7→3, remove suspended RoutingState (simplify-session-manager phase3)
```

---

## 阶段 4：transition 轻量化、路由/门控收敛与 `dispatched_unknown` 修复

对应 tasks.md §4（任务 4.1–4.6）

### 任务 4.1 — 简化 `resolveAbapDebuggerSession`

**文件**：`handle/abap_debugger_handler.go:219-249`

删除 `:237-243` 的 `DebuggerHandoffSessionID` 查找分支：
```go
if source.DebuggerHandoffSessionID != "" {
    for _, candidate := range known {
        if candidate.SessionID == source.DebuggerHandoffSessionID && candidate.DebuggerVerified {
            return candidate.SessionID, "", ""
        }
    }
    return "", "debugger_not_verified", "debugger handoff target is no longer verified"
}
```

简化后逻辑：`DebuggerVerified` → 返回自身 session ID；否则返回 `debugger_not_verified`。

验收：编译通过

---

### 任务 4.2 — 删除 `abap_debugger_handler.go` 中 `execution_state: exited` 死代码

**文件**：`handle/abap_debugger_handler.go:90-101`

删除消费 `transitionResultExecutionExited` 生成 `execution_state: exited` 的分支：
```go
if outcome, ok := s.sessionManager.transitionOutcome(req.RequestID); ok &&
    outcome.State == transitionStateResolved && outcome.Result == transitionResultExecutionExited && outcome.ResultSessionID != "" {
    return JSONResponse(map[string]interface{}{...})
}
```

`continue` 动作直接走 `compactAbapDebuggerCall(call, callErr, targetSessionID, action)`。

验收：编译通过

---

### 任务 4.3 — 修复 `clearUnsafeVerificationLocked`（D6，dispatched_unknown 永久锁定）

**文件**：`handle/session_manager.go:2554-2560`

在清标志后追加折叠逻辑：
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

验收：编译通过

---

### 任务 4.4 — 收敛 `sessionDispatchBlockLocked` 门控条件

**文件**：`handle/session_manager.go:2349-2351`

删除：
```go
(st.ExecutionState == executionStateInSessionExclusive && st.RoutingState != routingStateDebuggerVerified) ||
st.RoutingState == routingStateSuspended ||
```

保留阻塞条件：`dispatched_unknown` + `UnsafeUntilVerified`。整个 if 条件变为：
```go
if st.ExecutionState == executionStateDispatchedUnknown || st.UnsafeUntilVerified {
```

（`executionStateInSessionExclusive` 和 `routingStateSuspended` 已在前置阶段删除，此处编译会自动引导）

验收：编译通过

---

### 任务 4.5 — 简化 `worker_dispatch.go` 中 `debuggerHandoff` 相关逻辑

**文件**：`handle/worker_dispatch.go`

1. `pipeWorkerDebuggerHandoffResponse`（`:731-762`）：
   - 删 `"source_session_frozen": true` 字段
   - 将 `"operation_state": transitionResultNewSessionHandoff` 改为 `"operation_state": "debugger_session_ready"`（或对应新常量）
   - 更新 `hint` 文案，去掉"do not retry the pending source session"
2. `applySessionTransitionOutcome`（`:788-811`）：
   - 删除 `case transitionResultInSessionExclusive:` 整块（`:803-806`）
   - 删除 `case transitionResultExecutionExited:` 整块（`:807-809`）
   - `case transitionResultNewSessionHandoff:` 保留，`operation_state` 字符串同步更新
3. `callPipeWorker:298-303`（`debuggerHandoff` 返回处理）：保留，这是返回 `debug_session_id` 的核心路径

验收：编译通过

---

### 任务 4.6 — 阶段 4 门禁

```bash
go build ./...
go vet ./...
go fmt ./...
```

全部通过后提交：
```
fix: simplify transition mechanism, fix dispatched_unknown lockout, simplify debugger routing (simplify-session-manager phase4)
```

---

## 阶段 5：验证

对应 tasks.md §5（任务 5.1–5.4）

### 任务 5.1 — 全量静态门禁

```bash
go build ./...
go vet ./...
go fmt ./...
```

零错误零警告。

---

### 任务 5.2 — 真机 SAP 抽验：F8 Bug

**场景**：
1. 在 SAP ABAP 调试器中按 F8 `continue`（触发调试动作超时或调试器退出）
2. 超时后切回主窗口（原 ses[0]）
3. 验证主窗口会话可正常派发操作（如 `inspect_sap_gui`）
4. **预期**：主窗口不再被 `routing_state=suspended` 阻塞

---

### 任务 5.3 — 真机 SAP 抽验：`dispatched_unknown` 锁定

**场景**：
1. 执行写操作（如 `press_button`）并触发超时，使会话进入 `dispatched_unknown`
2. 调用 `check_gui_busy` 或 `session_manage action=list`，触发 `Busy=false` 恢复路径
3. 再次派发操作到该会话
4. **预期**：`Busy=false` 后 `ExecutionState` 自动折叠为 `completed`，操作可正常派发

---

### 任务 5.4 — 记录抽验结果

记录真机抽验结果到 git commit body 或 verify 阶段报告。未跑项记为待验债务（与项目现有做法一致）。

---

## 阶段 7：修复 `press_button` 成功 handoff 响应字段丢失

阶段 6 已由 standard review 修复提交完成，详见 tasks.md §6。本阶段对应 tasks.md §7（任务 7.1-7.3）与设计决策 D9。

### 任务 7.1 — 将稳定 handoff 字段复制移到公共路径

**文件**：`handle/button_response.go`

在 `cleanPressButtonResultMap` 中，将现有稳定字段的 `copyPresent(...)` 调用移到成功/失败分支之前，紧跟 `error_code` / `wait_state` 字段复制：

```go
copyPresent(out, data, "error_code", "wait_state")
copyPresent(out, data,
	"dispatch_accepted",
	"retry_safe",
	"operation_state",
	"source_session_id",
	"debug_session_id",
	"debugger_verification_state",
)
```

失败分支继续只负责默认失败消息、`applyPressButtonFrozenContract` 和提前返回；不要改变 frozen 契约。普通成功响应仍由 `copyPresent` 保持紧凑，仅输出实际存在的字段。

本阶段不修改事件检测、transition/session manager handoff 生成、worker response 转换或按钮响应清洗入口。

验收：

- `wait_state=debugger_session_ready` 的成功响应保留非空 `debug_session_id`
- 已存在的其他稳定 handoff 字段在成功和失败响应中均不再被清洗器丢弃
- 普通按钮成功响应不新增空字段
- 失败/frozen 响应行为不变

---

### 任务 7.2 — 静态门禁

按顺序执行：

```bash
go fmt ./...
go build ./...
go vet ./...
git diff --check
```

全部通过。按项目约束，不新增或运行测试。

---

### 任务 7.3 — Standard review

审查 `handle/button_response.go` 的最小改动及以下三条响应路径：

1. 普通成功：保持现有紧凑响应，不出现不存在的 handoff 字段
2. debugger handoff 成功：保留 `wait_state=debugger_session_ready`、`debug_session_id` 及实际存在的稳定字段
3. 失败/frozen：默认错误消息、frozen 契约和提前返回顺序保持不变

确认未绕过 `cleanPressButtonResultMap`，也未修改事件检测和 session-manager handoff 生成逻辑。修复前真机响应只能作为缺陷复现证据；用户重新运行前，不记录修复后 SAP 真机验证通过。
