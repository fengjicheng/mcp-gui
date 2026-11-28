## Why

v1.3 的核心目标是完善现有同步、单飞 session 架构：验证 session 身份、补齐写操作证据链，并把 SAP GUI 的 Session 级事件高效地从 worker 推送到 coordinator。当前不引入异步 MCP Tasks、等待队列或 Elicitation。

## What Changes

- 验证 `con[N]/ses[M]` locator 与 `GuiSession.Id`、`SystemSessionId`、`SessionNumber` 的关系，身份不匹配时立即解绑。
- 完成 operation evidence before/after，并严格区分未派发、已派发且结果确定、`dispatched_unknown`。
- 保持单飞：同一 session 存在在途请求时立即返回 `session_busy` 或 `unsafe_until_verified`，不排队、不重试。
- 为每个 session worker 订阅 `StartRequest`、`EndRequest`、`ProgressIndicator`、`Error`、`AbapScriptingEvent`，通过现有 notification pipe 投递 primitive payload。
- coordinator 对事件做轻量序列化、epoch/gap 检测和状态更新；回调不重入 COM，事件丢失时由 Busy/scanner reconciliation 兜底。
- 保持同步 MCP 响应、现有 Application watcher、COM STA、heartbeat 和 server mode 行为兼容。

## Capabilities

### New Capabilities

- `session-event-notifications`：高效、有序、可检测丢失的 Session 级事件通知。
- `operation-evidence-and-recovery`：证据驱动的操作结果分类与安全恢复。

### Modified Capabilities

- `session-state-reporting`：增加 identity、事件序号/epoch、证据状态，并保持独立状态轴。

## Impact

- 影响 `handle/` 的 worker pipe notification、session manager、事件 registry 和响应组装。
- 影响 `utils/` 的 COM event sink 与证据 helper；不新增外部依赖。
- 不增加 MCP Tasks、FIFO 队列、Elicitation 或异步结果 API。
