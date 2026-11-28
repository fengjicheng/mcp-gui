## Requirement

当前 server 已实现 coordinator/worker 进程隔离、session 单飞、Busy 门控、Application watcher 和 named-pipe notification。SAP GUI API 的 `StartRequest`、`EndRequest`、`ProgressIndicator`、`Error`、`AbapScriptingEvent` 属于 Session 级 hook；回调内不能执行会再次触发事件的 GUI 操作。

**Goals：**验证 session 身份；完成同步调用的证据分类；以低开销通知传递 Session 事件；保持单飞和现有响应兼容；让事件缺失可检测并可由现有轮询补偿。

**Non-Goals：**不实现 MCP Tasks、异步响应、per-session FIFO 等待队列、排队取消、Elicitation 或 Passport/RecordFile 扩展。

## Decisions

### 1. 复用现有单飞状态机

不新增 queue/task 抽象。coordinator 在 dispatch 前沿用现有 session manager 和 Busy preflight；若 session 已有在途请求、`dispatched_unknown` 或 Busy 不可确认，直接返回既有 `session_busy`/`unsafe_until_verified` 结果。`EndRequest` 只清理/更新事件和 Busy 相关状态，不触发下一项排队。

### 2. Hook 采用统一、可扩展的 primitive envelope

worker event sink 为每个 Session hook 注册一个轻量回调，将事件参数复制成统一 envelope：`session_id`、`worker_epoch`、`worker_seq`、`event`、`occurred_at`、`payload`。回调只做字段提取和非阻塞发送；不得查找组件、读取额外属性或调用业务方法。新增 hook 只需增加事件映射和 payload 提取器，不复制 pipe 生命周期代码。

coordinator 复用现有 notification 解码入口，按 `session_id + worker_epoch` 丢弃旧事件，按 worker sequence 检测 gap；事件只更新 session manager 的轻量状态和审计，不在事件处理路径执行 COM。buffer 溢出或 gap 触发已有 scanner/Busy reconciliation，而不是伪造完整事件流。

### 3. 身份绑定先验证再使用

通过受控探针比较 `GuiSession.Id`、`Info.SystemSessionId`、`SessionNumber` 和 locator。稳定时保留现有 locator 作为传输地址并记录 tuple；不稳定时以 tuple 作为逻辑身份、每次在 worker 重新解析 locator。任何 mismatch 都关闭 binding 并阻止业务 dispatch，避免索引重排误绑。

### 4. 证据只证明能证明的事

dispatch 前后由 worker helper 采集 RoundTrips、Transaction、Program、ScreenNumber 及操作级后置条件。传输尚未接纳属于 not-dispatched；已接纳但无确定结果属于 `dispatched_unknown` 并保持 unsafe。`Busy=false` 或通用快照未变化不能单独授权写重试；恢复只能依靠声明的幂等策略、明确后置条件或人工 force recovery。

### 5. 保持同步 MCP 契约

所有工具继续同步等待结果；Session 事件通过 response meta 的既有附带路径和 notification pipe 提供，不改变工具返回类型。长耗时仍按当前 timeout/unknown 语义返回，不引入 Task handle。

## Data Flow

```text
SAP Session callback (worker STA)
  -> primitive notification envelope
  -> coordinator decoder -> session state/audit

tool -> Busy gate -> evidence before -> single-flight worker
  -> response/timeout -> evidence after -> synchronous result
```

## Risks / Trade-offs

- [Risk] Session event callback阻塞会影响 SAP -> 只复制 primitive 并使用短路径发送，失败记录计数并交给 reconciliation。
- [Risk] 事件丢失 -> epoch/sequence 检测 gap，触发 scanner/Busy 补偿，不宣称完整。
- [Risk] locator 不稳定 -> P-1 作为启用门槛，mismatch 立即解绑。
- [Risk] 证据不足导致误重试 -> 默认保守保持 `dispatched_unknown`，不依赖通用快照。

## Migration Plan

1. 先上线 identity/evidence 字段，不改变同步工具。
2. 在 watcher 已稳定的前提下启用 Session hooks 与 notification envelope。
3. 观察 epoch/gap/reconciliation 指标后扩大 hook 覆盖面。
4. 任一 hook 异常时可关闭 hook capability，回退到现有 Application watcher、Busy 和 scanner。
