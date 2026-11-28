## 1. MCP 响应语义

- [ ] 1.1 在公共响应边界根据结构化失败结果统一设置 `CallToolResult.IsError`。
- [ ] 1.2 验证成功、业务失败、worker 失败和 `dispatched_unknown` 的响应形状仍可区分。

## 2. 拓扑安全

- [ ] 2.1 禁止不完整 scanner 结果按索引新增或退休 session registry 条目。
- [ ] 2.2 在重复 partial scan 中保留已验证 watcher debugger session，并记录有界诊断。

## 3. Handoff 生命周期

- [ ] 3.1 新 debugger session 验证成功后收敛源 handoff worker，并只释放一次请求 gate。
- [ ] 3.2 保留 `dispatched_unknown` 证据，拒绝源清理后的迟到 callback。

## 4. 验证

- [ ] 4.1 执行仓库要求的格式化和构建检查。
- [ ] 4.2 验证日志对应的原生错误标记、部分拓扑、handoff 清理和 single-flight 场景。
