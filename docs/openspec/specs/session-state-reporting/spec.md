# session-state-reporting Specification

## Purpose
定义 MCP coordinator 向客户端上报 SAP GUI session 运行时状态的契约：哪些状态轴是独立事实、必须出现在响应中，以及客户端应据此如何判断某个 session 现在能不能安全操作。
## Requirements
### Requirement: 会话状态响应只暴露独立状态轴

暴露 session 运行时状态的 MCP 工具响应 SHALL 只包含彼此独立、不可由其他字段推导的状态轴：`transport_state`、`execution_state`、`routing_state`、`busy`、`busy_known`、`unsafe_until_verified`。

响应 SHALL NOT 包含以下派生镜像字段，因为它们的取值可由上述独立轴完全确定，同时出现会让客户端面对互相矛盾的状态描述：`dispatch_state`、`occupied`、`action_state`、`readiness_state`、`state`。

#### Scenario: 查询已知 session 列表

- **WHEN** 客户端调用 `session_manage action=list`
- **THEN** 每个 session 条目 SHALL 包含 `transport_state`、`execution_state`、`routing_state`、`busy_known` 和 `unsafe_until_verified`
- **AND** 条目 SHALL NOT 包含 `dispatch_state`、`occupied`、`action_state`、`readiness_state` 或 `state`

#### Scenario: 读取 worker 诊断信息

- **WHEN** 客户端调用 `worker_diagnostics`
- **THEN** 每个 session 条目 SHALL 只使用上述独立状态轴描述会话状态
- **AND** 条目 SHALL NOT 包含任何派生镜像字段

#### Scenario: 业务动作响应携带会话状态

- **WHEN** 任一携带 `session_id` 的业务工具返回响应，且该响应附带会话状态字段
- **THEN** 附带的状态字段 SHALL 只包含独立状态轴
- **AND** SHALL NOT 包含任何派生镜像字段

### Requirement: Busy 必须以三态表达

会话的 SAP GUI 忙碌状态 SHALL 通过 `busy_known` 与 `busy` 两个字段联合表达，覆盖「已知空闲」、「已知忙碌」和「未知」三种情形。

`busy_known=false` 时响应 SHALL 省略 `busy`，MUST NOT 用 `busy=false` 表示「未知」。协调进程在调试器激活等场景下调用 COM 可能挂起并失败，因此「未知」是一个必须能被如实表达的正常结果，而不是错误。

#### Scenario: Busy 状态已确认为空闲

- **WHEN** 某 session 的 Busy 属性最近一次探测成功且返回 false
- **THEN** 响应 SHALL 包含 `busy_known=true` 与 `busy=false`

#### Scenario: Busy 状态无法确认

- **WHEN** 某 session 的 Busy 探测失败、超时，或该 session 仅由事件推送发现而尚未被探测
- **THEN** 响应 SHALL 包含 `busy_known=false`
- **AND** 响应 SHALL NOT 包含 `busy`

### Requirement: 全会话忙碌查询以三态聚合

`check_gui_busy` 的全会话查询 SHALL 使用 `busy_known` 与 `busy` 聚合上报，MUST NOT 使用单一枚举字符串字段表达聚合忙碌状态。

只有当全部已知 session 的 Busy 状态都已确认时，聚合结果才 SHALL 报告 `busy_known=true`；只要存在任一状态未确认的 session，聚合结果 SHALL 报告 `busy_known=false` 并省略 `busy`，以免把「有会话状态未知」误报为「全部空闲」。

#### Scenario: 全部会话状态已确认且均空闲

- **WHEN** 客户端查询全会话忙碌状态，且所有已知 session 的 Busy 均已确认为 false
- **THEN** 响应 SHALL 包含 `busy_known=true` 与 `busy=false`

#### Scenario: 存在忙碌会话

- **WHEN** 客户端查询全会话忙碌状态，且所有 session 状态均已确认、其中至少一个 Busy 为 true
- **THEN** 响应 SHALL 包含 `busy_known=true` 与 `busy=true`

#### Scenario: 存在状态未知的会话

- **WHEN** 客户端查询全会话忙碌状态，且至少一个已知 session 的 Busy 状态尚未确认
- **THEN** 响应 SHALL 包含 `busy_known=false`
- **AND** 响应 SHALL NOT 包含 `busy`

### Requirement: 动作未派发必须与结果未知可区分

响应 SHALL 能区分「动作根本没有派发到 SAP」与「动作已派发但结果未知」两种结局，因为前者可安全重试、后者不可。

动作在到达 SAP GUI 之前即失败时，`wait_state` 与 `error_code` SHALL 表达该未派发结局，且响应 SHALL 报告 `unsafe_until_verified=false`；动作已派发但结果无法确认时，`execution_state` SHALL 报告 `dispatched_unknown`，且响应 SHALL 同时报告 `unsafe_until_verified=true`。

`execution_state` 的取值集合 SHALL NOT 为表达「未派发」而扩充。未派发是传输层结局，由 `wait_state` / `error_code` 承载；`execution_state` 只描述已进入执行流程的会话状态。

#### Scenario: 动作在派发前失败

- **WHEN** 某业务动作因参数非法或传输在派发前失败而未到达 SAP GUI
- **THEN** 响应的 `wait_state` 与 `error_code` SHALL 表达未派发结局
- **AND** 响应 SHALL 报告 `unsafe_until_verified=false`
- **AND** 响应 SHALL NOT 依赖 `execution_state` 区分该结局

#### Scenario: 写操作已派发但结果未知

- **WHEN** 某写操作已派发到 SAP GUI，随后前台等待超时或响应失败
- **THEN** 响应的 `execution_state` SHALL 报告 `dispatched_unknown`
- **AND** 响应 SHALL 报告 `unsafe_until_verified=true`

### Requirement: 派发门控依据独立状态轴

协调进程在派发业务动作前 SHALL 依据独立状态轴判断目标 session 是否可安全操作，MUST NOT 依赖派生镜像字段做该判断。

目标 session 正被占用或处于 `unsafe_until_verified=true` 时，协调进程 SHALL 拒绝派发并返回可识别的会话不可用结果，而不是把请求发给 worker。

#### Scenario: 目标会话正被占用

- **WHEN** 客户端对一个已有动作在执行中的 session 发起新的业务动作
- **THEN** 协调进程 SHALL 拒绝派发并返回会话不可用结果

#### Scenario: 目标会话状态待验证

- **WHEN** 客户端对一个 `unsafe_until_verified=true` 的 session 发起非豁免业务动作
- **THEN** 协调进程 SHALL 拒绝派发并返回会话不可用结果

#### Scenario: Busy 查询不受门控阻塞

- **WHEN** 客户端对一个 `unsafe_until_verified=true` 的 session 调用 `check_gui_busy` 或 `session_manage action=list`
- **THEN** 该查询 SHALL 正常执行
- **AND** 查询确认 Busy 为 false 时 SHALL 清除该 session 的 `unsafe_until_verified`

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

