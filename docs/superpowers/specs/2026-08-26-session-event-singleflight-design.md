---
comet_change: complete-session-event-and-task-pipeline
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-27-complete-session-event-and-task-pipeline
status: final
---

# Session Event 与 Single-flight 深度设计

## 目标

在不改变同步 MCP 契约和单飞门控的前提下，补齐 Session 级 hook、事件丢失检测、identity binding 和 evidence 结果分类。

## 关键实现

1. worker STA 上注册五类 Session event callback。callback 只将 primitive 参数写入统一 notification envelope，不执行任何 COM 业务操作。
2. envelope 复用现有 event pipe，增加 `worker_epoch`、`worker_seq`、`event` 和受限 `payload`。coordinator 只做解码、epoch 过滤、gap 计数和 session 状态更新。
3. session manager 保持现有 single-flight：活动请求、Busy 未知或 unsafe 状态直接拒绝新业务请求，不创建等待队列。
4. dispatch 前后通过 worker helper 采集 evidence；超时写操作默认 `dispatched_unknown`，只有操作级后置条件或幂等策略才可恢复。
5. identity probe 同时记录 locator 和 `SystemSessionId`/`SessionNumber`；mismatch 时关闭 binding，后续请求必须重新验证。

## 性能与扩展性

- callback 路径为固定字段复制和一次 pipe 写入，不做查找和轮询。
- 新 hook 只需增加事件映射与 payload 提取器，复用 envelope、序列和发送生命周期。
- coordinator 不在事件路径调用 COM；事件丢失时复用已有 scanner/Busy reconciliation。

## 验证

- identity mismatch、worker restart、epoch stale event、sequence gap、pipe send failure。
- 同一 session 在途请求返回 `session_busy`，不排队。
- 超时写保持 `dispatched_unknown`，通用 Busy/屏幕快照不能自动清除 unsafe。
- 现有 Application watcher、同步工具和状态轴保持兼容。
