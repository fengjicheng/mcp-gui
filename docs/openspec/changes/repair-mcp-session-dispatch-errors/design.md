---
comet_change: repair-mcp-session-dispatch-errors
role: technical-design
canonical_spec: openspec
---

## Context

详见 `proposal.md` 与四份 delta spec。运行时由 coordinator、session-manager、scanner 和 pipe-worker 分层组成，日志中的失败都发生在这些边界。修复必须保持现有 session identity 与不确定执行契约。

## Goals / Non-Goals

**Goals:**

- 让 MCP 原生错误状态与客户端使用的结构化结果来自同一判定。
- 防止不完整 scanner 结果修改已验证的 session registry。
- debugger handoff 验证新 session 后收敛源 worker，但绝不把未知写结果宣称为成功。
- 保留 single-flight 拒绝和现有恢复证据。

**Non-Goals:**

- 不新增 MCP 工具、请求参数、SAP GUI 封装或隐式请求队列。
- 不自动重试已经派发的写操作。
- 不改变 SAP debugger 变量可见性语义。

## Decisions

1. `JSONResponse` 根据明确的结构化失败字段（`success=false`、`error_code` 或业务失败标记）统一设置 `IsError`，成功结果保持 false，避免逐个 handler 打补丁。
2. 部分扫描只作为诊断证据。registry 保留已验证 session，并接受带明确身份的 watcher 事件；不完整扫描不得按索引新增或退休 session。
3. 新 debugger session 验证成功后，沿用 session-manager transition 路径收敛源请求。源请求只允许一次终态清理或取消；新 debugger session 保持独立 gate。
4. 清理操作以 request id、lifecycle epoch 和 session identity 幂等匹配，迟到 callback 只能被忽略，不能改写新状态。

## Risks / Trade-offs

- [风险] 部分扫描可能延迟发现真实新 session。-> watcher 事件和下一次完整扫描仍负责发现，未经验证的索引不参与路由。
- [风险] 终止源 worker 会使 SAP 写结果保持未知。-> 保留 `dispatched_unknown` 与 `unsafe_until_verified`，禁止自动重试。
- [风险] 旧 handler 可能构造自定义失败 map。-> 只按显式失败标记归一化，保留原有错误字段。

## Migration Plan

coordinator 与 worker 必须一起部署。重启后只从完整拓扑或已验证事件重建 registry，不恢复旧进程的在途请求。回滚使用上一版本二进制，无持久数据迁移。
