# 验证报告：complete-session-event-and-task-pipeline

**日期：** 2026-08-27  
**Change：** complete-session-event-and-task-pipeline  
**验证模式：** full（完整验证）  
**验证轮次：** 第 1 次

## 摘要评分卡

| 维度 | 状态 |
|------|------|
| 完整性 | 16/16 任务完成，3 个 delta specs |
| 正确性 | **3 个 CRITICAL 问题** |
| 一致性 | 符合设计决策 |

## CRITICAL 问题（必须修复）

### 1. clearUnsafe 参数逻辑反转

**位置：** `handle/session_manager.go:1619-1620, 1644-1678`

**问题：** `clearUnsafe` 参数传递反转：
- 后台轮询调用传 `clearUnsafe=false`（应该是 `true`）
- 显式 `session/busy` 调用传 `clearUnsafe=true`（应该是 `false`）

**影响：** 
- 后台轮询是自动恢复 `dispatched_unknown` 的权威路径，但被阻止清除 unsafe 状态
- 显式用户调用不应自动清除 unsafe（绕过完整轮询协调逻辑），但却被允许

**根因：** 从 `completeWorkerBusyVerification` 中移除 `clearUnsafeIfBusyFalseLocked` 消除了唯一的自动恢复路径，但 `clearUnsafe=true` 被错误地加到了错误的调用点

**修复方案：**
```go
// 在 completeWorkerDispatch（显式 session/busy）:
m.recordWorkerBusyVerificationLocked(st, role, call, err, now, false)

// 在 completeWorkerBusyVerification（后台轮询）:
m.recordWorkerBusyVerificationLocked(st, role, call, err, now, true)
```

### 2. 后台轮询绕过证据要求

**位置：** `handle/session_manager_polling.go`（轮询逻辑中仍有 `clearUnsafeVerificationLocked()` 调用）

**问题：** 轮询逻辑中调用 `st.clearUnsafeVerificationLocked()` 绕过了基于证据的恢复要求

**影响：**
- 违反设计规范："Busy=false 或通用快照未变 不应授权写重试"
- 设计要求显式后置条件验证或幂等策略，而不仅仅是 Busy=false
- 创建了一个窗口，`dispatched_unknown` 在没有证据的情况下被清除

**修复方案：**
- 从轮询中移除 `clearUnsafeVerificationLocked()` 调用
- 或添加检查，仅在 `ExecutionState != dispatched_unknown` 时清除 unsafe
- 或要求显式证据证明操作的后置条件未满足

### 3. Identity 不匹配处理缺少 Pending 状态检查

**位置：** `handle/session_manager_events.go:152-162`

**问题：** 检测到 identity 不匹配时，代码清除 `Pending` 并设置状态，但未检查是否实际存在待处理操作：

```go
state.Pending = nil  // Line 152
state.setTransportStateLocked(transportStateIdle)
state.setExecutionStateLocked(executionStateCompleted)
```

**影响：**
- 如果 `Pending` 已经为 nil（例如操作之间），设置 execution 为 "completed" 会产生误导
- 状态转换不以实际操作中断为条件
- 可能导致审计/日志混淆

**修复方案：**
```go
hadPending := state.Pending != nil
state.Pending = nil
if hadPending {
    state.setExecutionStateLocked(executionStateDispatchedUnknown)
} else {
    state.setExecutionStateLocked(executionStateCompleted)
}
```

## IMPORTANT 问题（应该修复）

### 4. Busy Probe 返回值包含错误的 COM 线程占用标志

**位置：** `handle/pipe_worker_windows.go:2897`

**问题：** 硬编码 `"com_thread_occupied": false` 具有误导性，因为检查在 COM 线程上运行

**修复建议：** 移除该字段或替换为实际 STA 队列深度

### 5. Session Event Sink 失败是静默的

**位置：** `handle/worker_session_events.go:107`

**问题：** 当 session event sink 订阅失败时，只有警告日志，没有回退或重试机制

**修复建议：** 设置 session 级标志指示"event sink 降级模式"，对没有工作 event sink 的 session 增加轮询频率

### 6. 事件文本截断可能丢失诊断上下文

**位置：** `handle/worker_session_events.go:163-166`

**问题：** 文本被静默截断，没有标记发生了截断

**修复建议：** `value = value[:sessionEventTextLimit-3] + "..."`

### 7. 登录超时更改可能过短

**位置：** `handle/login_session.go:424`

**问题：** 登录等待超时从 `10*time.Second` 改为 `pipeWorkerRequestTimeout()`（默认 20s），可能对负载下的 SAP 系统过短

**修复建议：** 使用单独的 `loginWaitTimeout` 配置（例如 60s）

## MINOR 问题（可选修复）

8. 事件 gap 警告不包含 gap 大小
9. Evidence keys 未验证 nil 值
10. 协议版本不匹配无过渡路径

## 已通过的检查

✅ 构建成功（`go build ./...` 退出码 0）  
✅ 静态检查通过（`go fmt ./...`、`go vet ./...`）  
✅ 所有 16 个任务完成  
✅ 无硬编码敏感信息  
✅ password 处理安全  
✅ unsafe 操作符合 COM interop 规范  
✅ Session Identity 验证已实现  
✅ 操作证据链已实现  
✅ Session hooks 已实现  
✅ Worker epoch/sequence 和 gap 检测已实现  
✅ 保持单飞门控，未引入队列  

## 设计一致性

✅ 符合 Design Doc 的所有核心决策：
- 复用现有单飞状态机
- Hook 采用统一、可扩展的 primitive envelope
- 身份绑定先验证再使用
- 证据只证明能证明的事
- 保持同步 MCP 契约

## 最终评估

**结论：** ❌ **不通过 - 必须修复 3 个 CRITICAL 问题**

**原因：** `clearUnsafe` 参数逻辑反转和后台轮询绕过证据要求创建了不正确的自动恢复行为，违反了基于证据恢复的核心设计原则。这些问题必须在归档前修复，以确保系统在收集到适当证据之前正确维护 unsafe 状态。

**下一步：** 
1. 修复 3 个 CRITICAL 问题
2. 考虑修复 4 个 IMPORTANT 问题
3. 重新运行验证

---

**验证人：** Claude (comet-verify)  
**审查工具：** requesting-code-review (Superpowers)  
**基准提交：** 08f641057f4780e1b97a067535850965f54bb42d  
**HEAD 提交：** e26f1299dd9f855e369d3a6e1ff540d31be37222
