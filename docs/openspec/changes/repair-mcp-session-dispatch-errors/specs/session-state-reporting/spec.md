## ADDED Requirements

### Requirement: Structured failures expose native MCP error state
当工具执行结果的结构化内容明确表示失败时，MCP 响应 MUST 同时将原生 `CallToolResult.IsError` 设为 true；成功结果 MUST 保持 false。结构化的 `error_code`、`wait_state`、`message` 和执行证据仍 SHALL 保留。

#### Scenario: Worker returns a structured failure
- **WHEN** worker 返回 `success=false`、`error_code=variable_not_visible`、`session_busy` 或其他稳定错误码
- **THEN** MCP 客户端收到的响应 MUST 包含 `isError=true`，且结构化错误字段不丢失

#### Scenario: Worker returns a structured success
- **WHEN** worker 返回 `success=true` 且没有业务失败状态
- **THEN** MCP 响应 MUST 包含 `isError=false`

### Requirement: Partial topology cannot create unverified session state
当全 session 扫描返回不完整拓扑时，协调器 MUST 不得仅凭该次扫描新增、重绑定或退休 session；只有完整拓扑或带身份验证的事件证据才能改变 session 注册表。

#### Scenario: Session scan has an ElementAt timeout
- **WHEN** scanner 返回 `topology_complete=false` 且包含 session resolve 超时
- **THEN** 协调器 MUST 保留已验证注册表，并拒绝将扫描中未经验证的索引 session 作为新目标

