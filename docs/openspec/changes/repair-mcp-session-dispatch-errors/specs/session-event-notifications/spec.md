## ADDED Requirements

### Requirement: Handoff source worker lifecycle is observable
当事件确认 debugger handoff 已验证新 session 时，协调器 MUST 对源 session 的在途 worker 做可观测的安全收敛；源 worker 不得无限期占用，也不得被当作普通可并发目标。若结果无法确认，系统 MUST 保留 `dispatched_unknown` 及对应 request、epoch 和证据。

#### Scenario: Verified debugger session appears while source write is pending
- **WHEN** 新 debugger session 已通过身份和 Busy/readiness 验证，而源 session 的写请求仍在途
- **THEN** 系统 MUST 记录源请求的 handoff 收敛状态，并在有限时间内完成、取消或终止源 worker

#### Scenario: Source worker terminates without a final business result
- **WHEN** 源 worker 在 handoff 后退出且未返回业务结果
- **THEN** 系统 MUST 记录 `dispatched_unknown` 和 `unsafe_until_verified=true`，并拒绝自动重试该写操作

### Requirement: Partial scan events do not masquerade as complete topology
扫描事件声明拓扑不完整时，事件处理 MUST 不得用索引推断替换已验证 session identity，也不得反复产生新的伪 session 注册事件。

#### Scenario: Repeated partial scans report changing connection indexes
- **WHEN** 连续扫描对同一连接返回不同的失败 connection index
- **THEN** registry MUST 保持稳定 session 集合，直到完整扫描或明确身份事件到达

