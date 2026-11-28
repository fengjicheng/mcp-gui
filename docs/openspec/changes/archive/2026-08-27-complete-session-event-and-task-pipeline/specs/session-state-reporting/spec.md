## MODIFIED Requirements

### Requirement: Session identity and uncertain execution are explicit

session 状态 SHALL 在既有独立状态轴之外暴露已验证 identity tuple、worker epoch、事件序号和 evidence 状态。worker 已接纳但业务结果未确定的操作 SHALL 保持 `execution_state=dispatched_unknown` 与 `unsafe_until_verified=true`，不得仅因 `Busy=false` 或通用快照未变化而自动安全化。

#### Scenario: identity mismatch

- **WHEN** worker 观察到的 session identity 与 binding tuple 不一致
- **THEN** binding SHALL 失效
- **AND** 新的业务 dispatch SHALL 被拒绝，直到重新验证

#### Scenario: uncertain result

- **WHEN** 已接纳写操作超时或 worker 在结果返回前退出
- **THEN** 响应 SHALL 报告 `dispatched_unknown` 和 `unsafe_until_verified=true`
- **AND** SHALL 附带 evidence 状态与恢复路径
