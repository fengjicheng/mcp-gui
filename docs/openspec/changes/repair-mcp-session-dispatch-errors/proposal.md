## Why

2026-08-31 的 MCP 调用日志显示三类相互关联的可靠性问题：调试 handoff 后源 session 的写 worker 长期悬挂；部分拓扑扫描失败时仍把索引漂移的 session 纳入注册表；worker 返回 `success:false` 时 MCP 原生 `isError` 仍为 false。它们会造成错误路由、持续 COM 超时，并让客户端误判失败调用为成功。

## What Changes

- 在 MCP 响应组装层统一传播结构化失败到原生 `CallToolResult.IsError`，同时保留 `error_code`、`wait_state` 和执行证据。
- 在拓扑不完整时禁止使用不完整扫描结果新增或重绑定 session；仅保留已验证注册表项，直到完整拓扑或事件证据确认身份。
- 在 debugger handoff 已验证新 session 后，终止或安全收敛源 session 的悬挂 worker 请求，保留 `dispatched_unknown` 语义和恢复证据，避免永久占用 worker。
- 保持单飞约束：同一 session 的并发调用继续立即返回可识别的忙状态，不启用隐式排队。
- 增加针对上述边界的日志/状态验证场景，确保 session 状态、事件顺序和 MCP 错误语义一致。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `session-state-reporting`: 结构化失败必须与 MCP 原生错误标记一致；不完整拓扑不得产生未经验证的 session 状态。
- `session-event-notifications`: handoff 后源 worker 的终止、事件顺序和状态收敛必须可观测且不可重复污染。
- `debugger-lifecycle`: 新 debugger session 验证成功后，源 session 普通路由暂停，悬挂 worker 必须安全收敛并保留不确定执行证据。
- `operation-evidence-and-recovery`: handoff/worker 终止场景必须区分已派发但结果未知与未派发，并提供可恢复的状态证据。

## Impact

- 代码：`handle/response.go`、`handle/session_manager_polling.go`、session transition/pipe worker dispatch 相关实现。
- 接口：MCP `CallToolResult.IsError` 与现有结构化错误字段的契约对齐；不改变工具名称或请求参数。
- 运行时：SAP GUI COM worker、session registry、debugger handoff 和 scanner polling 的并发与生命周期。
- 验证：使用现有日志中的 request/worker 时间线复核，补充最小自动化或手工可重复证据；不改变 SAP GUI API。
