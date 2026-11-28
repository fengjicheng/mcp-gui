## 1. Identity 与单飞门控

- [x] 1.1 在 Busy preflight 中读取并记录 `Id`、`SystemSessionId`、`SessionNumber`、RoundTrips 与 locator，形成运行时 P-1 探针。
- [x] 1.2 实现 identity tuple 与 binding epoch；mismatch 时标记 unsafe、关闭 worker binding 并阻止业务 dispatch。
- [x] 1.3 复用现有 single-flight gate；在途请求直接返回 `session_busy`，不启用队列或异步 Tasks。

## 2. Phase 1 证据链

- [x] 2.1 定义紧凑的 before/after evidence 数据结构，通过 worker helper 获取，不保存 COM 对象。
- [x] 2.2 将 before/after 接入 Busy preflight、超时、worker 退出和响应状态，保留 `dispatched_unknown`。
- [x] 2.3 保留显式 force recovery 入口；通用 Busy/快照不再自动清除未知写结果。
- [x] 2.4 复用现有 heartbeat/worker hang 状态机，未知结果继续阻断 single-flight dispatch。

## 3. Session Hooks 与 notification

- [x] 3.1 在 worker STA event sink 订阅五类文档 Session hooks。
- [x] 3.2 增加统一 primitive notification envelope、worker epoch/sequence 和 payload 限制；复用现有 pipe 生命周期。
- [x] 3.3 在 coordinator notification 入口增加 epoch 过滤、sequence gap 计数和轻量 session 状态更新。
- [x] 3.4 将 `EndRequest`、`ProgressIndicator` 接入同步 session 状态与审计；不触发出队。
- [x] 3.5 事件 gap/overflow 标记 reconciliation required，继续由现有 scanner/Busy 机制补偿。

## 4. 兼容性与验证

- [x] 4.1 验证 Application watcher、现有 notification、Busy 三态和 session state 轴没有重复镜像。
- [x] 4.2 完成 identity mismatch、事件 gap、hook 失败、worker restart、Busy unknown、超时写和 `dispatched_unknown` 的代码路径。
- [x] 4.3 执行 `go fmt ./...`、`go vet ./...`、`go build ./...`，并完成 Windows 交叉构建验证。
- [x] 4.4 通过 worker event sink 的启动失败降级回现有同步路径；不新增 Tasks/队列 capability flag。
- [x] 5.1 修复验证发现的 3 个 CRITICAL 问题：clearUnsafe 参数反转、后台轮询绕过证据要求、Identity 不匹配处理缺少 Pending 检查。

## 5. 日志增强（归档前补充）

- [x] 5.2 为 Identity 验证失败路径添加详细日志（session_id, expected vs actual identity）。
- [x] 5.3 为证据链关键状态变化添加日志（before/after evidence, dispatched_unknown 进入/退出）。
- [x] 5.4 为事件订阅失败和 Pending 清空路径添加日志（已有充分日志）。
- [x] 5.5 恢复后台轮询清除 unsafe 的日志（已存在于 clearUnsafeIfBusyFalseLocked）。

## 6. 修复登录超时问题（验证后发现）

- [x] 6.1 恢复登录会话等待超时为 10 秒（原 commit e26f129 将其改为 25 秒导致无余量返回响应）。
