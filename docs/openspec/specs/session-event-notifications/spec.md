# session-event-notifications Specification

## Purpose
通过现有 worker notification pipe 高效传递 SAP GUI Session 级 hook，并让事件顺序、丢失和 worker 重启可被 coordinator 识别。
## Requirements
### Requirement: Session hook 使用统一通知封装

系统 SHALL 订阅 `StartRequest`、`EndRequest`、`ProgressIndicator`、`Error` 和 `AbapScriptingEvent`，并通过 notification pipe 发送统一 envelope。envelope SHALL 包含 `session_id`、`worker_epoch`、`worker_seq`、`event`、时间戳和受限的 primitive payload。

#### Scenario: EndRequest 通知

- **WHEN** SAP 为已绑定 session 触发 `EndRequest`
- **THEN** coordinator SHALL 收到一次对应 session 的事件
- **AND** 事件 SHALL 更新 session 状态与审计信息
- **AND** 事件 SHALL NOT 触发队列出队或新的 COM 调用

#### Scenario: 回调保持轻量

- **WHEN** worker 执行 Session event callback
- **THEN** callback SHALL 只复制 primitive 参数并投递通知
- **AND** SHALL NOT 查找组件、读取额外属性或调用业务方法

### Requirement: 事件丢失必须可检测

coordinator SHALL 按 `worker_epoch` 丢弃旧事件，并按 `worker_seq` 检测 gap；buffer overflow、发送失败和 worker 重启 SHALL 形成诊断并触发 scanner/Busy reconciliation。

#### Scenario: worker 重启

- **WHEN** worker 重启并重新订阅事件
- **THEN** coordinator SHALL 开始新的 `worker_epoch`
- **AND** 旧 epoch 的迟到事件 SHALL NOT 修改当前 session 状态

#### Scenario: 事件序号出现 gap

- **WHEN** 收到的 `worker_seq` 跳过了一个或多个值
- **THEN** 系统 SHALL 记录事件丢失诊断
- **AND** SHALL 触发已有状态探测，而不是假定事件流完整

