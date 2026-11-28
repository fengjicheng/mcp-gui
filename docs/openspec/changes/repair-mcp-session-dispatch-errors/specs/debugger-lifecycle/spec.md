## ADDED Requirements

### Requirement: Handoff completion releases the source request gate
debugger handoff 返回已验证的 `debug_session_id` 后，源 session 的 handoff 请求 gate MUST 进入可观测终态；它不得继续阻塞源 worker 健康检查或永久阻止生命周期清理。新 debugger session MUST 继续遵守其自身的单飞 gate。

#### Scenario: Handoff returns before source worker final completion
- **WHEN** handoff API 已返回 `debug_session_id`，但源 `send_vkey` 尚未返回
- **THEN** 系统 MUST 为源请求记录 pending/converging 状态，并在收敛后释放源 gate，同时保留不确定结果证据

#### Scenario: Concurrent debugger action on the verified session
- **WHEN** 新 debugger session 已验证且已有一个 debugger action 在途
- **THEN** 后续 action MUST 立即返回 `session_busy`，不得并发进入同一 worker

### Requirement: Debugger target identity remains stable during partial topology
只要 debugger session 的 identity、worker epoch 和验证 token 未变化，部分拓扑扫描 MUST 不得把 debugger target 替换为按索引推导的其他 session。

#### Scenario: Scanner reports a phantom index session
- **WHEN** scanner 在拓扑不完整时报告一个未经验证的索引 session
- **THEN** debugger routing MUST 继续使用已验证的 debugger session，且不得切换到该索引 session

