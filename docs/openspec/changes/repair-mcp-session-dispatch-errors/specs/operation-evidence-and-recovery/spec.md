## ADDED Requirements

### Requirement: Native MCP error state matches operation evidence
工具响应 MUST 同时表达传输是否返回、worker 是否接受以及业务结果是否成功。只要结构化结果表示业务或安全失败，MCP 原生错误标记 MUST 为 true；`dispatch_accepted=true` 不得单独被解释为成功。

#### Scenario: Worker accepted but business result failed
- **WHEN** worker 已接受请求但返回 `success=false` 或稳定 `error_code`
- **THEN** 响应 MUST 包含 `isError=true`，并保留 `dispatch_accepted`、`execution_state`、`wait_state` 和恢复提示

#### Scenario: Worker accepted and result is unknown
- **WHEN** 写操作已派发但 worker 在业务结果返回前终止或超时
- **THEN** 响应 MUST 使用 `execution_state=dispatched_unknown`、`unsafe_until_verified=true`，并禁止自动重试

### Requirement: Recovery evidence is bounded and idempotent
handoff 或 worker 终止后的收敛操作 MUST 可重复执行且不会重复注册 session、重复释放请求或覆盖更新的 epoch；恢复日志 MUST 包含源 request、session identity 和终态原因。

#### Scenario: Repeated cleanup notification
- **WHEN** 同一源 request 收到重复的终止或 handoff cleanup 事件
- **THEN** 系统 MUST 只产生一次终态变更，并保持相同的证据引用

