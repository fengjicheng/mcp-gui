# operation-evidence-and-recovery Specification

## Purpose
定义同步 SAP GUI 操作的证据和结果分类，避免在写操作超时或 worker 异常后进行无法证明安全的重试。
## Requirements
### Requirement: 结果必须区分派发与业务确定性

系统 SHALL 在派发前后记录紧凑 evidence，包括 RoundTrips、Transaction、Program、ScreenNumber 和可用的操作级后置条件。响应 SHALL 区分未派发、已派发且结果确定、`dispatched_unknown`。

#### Scenario: 派发前失败

- **WHEN** 参数校验、Busy 门控或 pipe 建立在 worker 接纳前失败
- **THEN** 响应 SHALL 表达未派发
- **AND** session SHALL NOT 仅因该失败被标记 unsafe

#### Scenario: 写操作超时

- **WHEN** worker 已接纳写操作但 coordinator 未收到确定结果
- **THEN** 响应 SHALL 报告 `execution_state=dispatched_unknown`
- **AND** SHALL 报告 `unsafe_until_verified=true`
- **AND** `Busy=false` 或通用快照未变化 SHALL NOT 证明写操作未执行

### Requirement: 恢复必须有明确依据

系统 SHALL 只在操作级幂等策略或已验证后置条件证明安全时自动恢复；否则 SHALL 保持 unsafe 并要求既有 force recovery/人工路径。

#### Scenario: 有后置条件

- **WHEN** 超时后观察到声明的操作级后置条件
- **THEN** 系统 MAY 将结果分类为已完成或可安全恢复
- **AND** SHALL 记录使用的后置条件

#### Scenario: 没有充分证据

- **WHEN** 没有后置条件或幂等策略证明结果
- **THEN** 系统 SHALL NOT 自动重试写操作
- **AND** SHALL 保持 `dispatched_unknown`

