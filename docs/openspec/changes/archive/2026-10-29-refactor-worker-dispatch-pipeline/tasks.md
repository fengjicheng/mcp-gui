## 0. 设计阶段

- [x] 0.1 读取 proposal、design、tasks、handoff 和历史重构记录，确认现有文件与依赖边界。
- [x] 0.2 评估可视化伴随工具；本次为纯代码结构设计，不需要视觉产物。
- [x] 0.3 确认重构目标、非目标、行为保持边界和无测试约束。
- [x] 0.4 比较“多处拆分”和“仅提取收口对象”两种方案，用户选择完整拆分方案。
- [x] 0.5 分段确认文件架构、控制流/错误处理和验证策略。
- [x] 0.6 编写并提交技术设计 `docs/superpowers/specs/2026-10-28-refactor-worker-dispatch-pipeline-design.md`。
- [x] 0.7 完成占位符、内部一致性、范围和歧义自检。
- [x] 0.8 用户审阅并批准书面 Design Doc。

## 1. 建立重构基线

- [x] 1.1 记录 `handle/worker_dispatch.go` 的函数/符号清单、调用方和当前 `go vet ./...`、`go build ./...` 基线结果。基线：两条命令均退出 0；39 个顶层符号已按 Design Doc §4 分组核对。
- [x] 1.2 标记 `repair-mcp-session-dispatch-errors` 涉及的行为边界，确认本次只移动调度辅助代码，不修改 session-manager 和 worker 协议。

## 2. 提取调度最终收口

- [x] 2.1 在 `handle/worker_dispatch.go` 中新增包内 `workerDispatchFinalization`，持有 Server、请求、role、lifecycle epoch 和 `finalDone`；Busy verification 继续由 callback 参数传入。
- [x] 2.2 将 `callPipeWorker` 的 `onFinal` 闭包逐行迁移为 `workerDispatchFinalization.finish`，保持 successor、generation、`completeWorkerDispatch`、channel 收口和异步验证顺序不变。
- [x] 2.3 将 `callPipeWorker` 改为创建一次收口对象并绑定其方法，然后运行 `gofmt`、`go vet ./...` 和 `go build ./...`。

## 3. 按职责拆分调度文件

- [x] 3.1 将 Busy verification 类型、预检、idle probe、debugger 候选验证和 idle 判定移入 `handle/worker_dispatch_busy.go`。
- [x] 3.2 将超时/preflight/debugger handoff 响应、session transition、安全字段和结果转换移入 `handle/worker_dispatch_response.go`。
- [x] 3.3 将 all-session 可用性筛选、session 信息补充和 worker 预热移入 `handle/worker_dispatch_sessions.go`。
- [x] 3.4 检查拆分后的 import、函数名和符号归属，确保没有重复定义、未导出 API 变化或跨包依赖变化。`go build ./...` 与 `go vet ./...` 均通过。

## 4. 收敛等价结果收口

- [x] 4.1 对 `managedPipeWorker.call`、`callWithFinalCallback` 和 `callShutdown` 的超时分支建立逐项行为对照，确认输出裁剪和 `pipeWorkerTimeoutError` 构造完全一致。
- [x] 4.2 仅对完全一致的结果构造提取包内 helper，更新三个调用点且不合并三条等待主循环。
- [x] 4.3 三个分支的 result 传递、timeout 字段和输出裁剪时机一致，未发现需要保留的差异。

## 5. 验证与交付

- [x] 5.1 运行 `go fmt ./...`、`go vet ./...`、`go build ./...` 和 `git diff --check`，四条命令均退出 0。
- [x] 5.2 对比重构前后的函数/符号清单与关键响应字段，确认仅文件布局、收口对象和等价 helper 调用发生变化。
- [x] 5.3 审查最终 diff，确认未修改 MCP 工具名、参数、响应字段、错误码、SAP GUI API 行为，也未新增测试文件；结论见 `review-log.md`。
- [x] 5.4 更新本 change 的任务状态和验证证据，提交并推送到 GitHub。

## 6. 纳入依赖升级

- [x] 6.1 确认并保留 `go.mod`/`go.sum` 中用户选择的 `mcp-go v1.4.0`、`x/sys v0.49.0`、`x/text v0.43.0` 升级。
- [x] 6.2 运行 `go mod tidy`，依赖图未新增直接依赖，仅保留升级所需的直接和传递模块。
- [x] 6.3 重新运行 `go fmt ./...`、`go vet ./...`、`go build ./...` 和 `git diff --check`，均退出 0。
- [x] 6.4 审查依赖 diff 与 MCP handler 编译契约，未发现 shim 或接口迁移；review-log 和验证报告已更新。
