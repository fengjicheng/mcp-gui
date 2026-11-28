## Why

全仓审查显示 worker 调度是当前维护成本最高的内部热点：`handle/worker_dispatch.go` 同时承担预检、调度、最终回调、超时诊断、状态装饰和预热；`handle/pipe_worker_windows.go` 达到 3783 行、140 个符号，混合了 worker 启动、IPC、请求路由与 SAP GUI 操作。现有 `repair-mcp-session-dispatch-errors` 正在修改同一可靠性边界，若不先整理职责和重复等待路径，后续修复更容易产生语义漂移。

## What Changes

- 按职责拆分 `worker_dispatch.go`，让调度编排、Busy 预检、最终回调、诊断响应和会话发现各自位于边界明确的位置。
- 将 `callPipeWorker` 中的预检和最终收口步骤提取为命名函数，缩短主调度路径，同时保持现有调用顺序和错误语义。
- 只抽取 `managedPipeWorker.call`、`callWithFinalCallback` 和 `callShutdown` 中可逐行证明等价的少量结果收口步骤；保留三套等待主循环以及 debugger handoff、successor 和 shutdown 的既有差异。
- 将现有工作区中的依赖升级纳入本 change：`github.com/mark3labs/mcp-go` 从 `v0.58.0` 升级到 `v1.4.0`，`golang.org/x/sys` 升级到 `v0.49.0`，`golang.org/x/text` 升级到 `v0.43.0`。用户已明确选择在本 change 内完成该升级。
- **非目标**：不修复 `repair-mcp-session-dispatch-errors` 已覆盖的可靠性缺陷，不改变 MCP 工具、参数、响应字段或 SAP GUI 调用语义，不新增功能或配置项，不新增测试文件。`pipe_worker_windows.go` 的整体拆分与当前活跃的可靠性修复存在交叠，留待独立 change，避免一次重构同时移动大量工人生命周期代码。

## Capabilities

### New Capabilities

无。本次为纯内部重构，不引入新的用户可见能力。

### Modified Capabilities

无。本次不改变任何 spec 级行为；`.openspec.yaml` 使用 `skip_specs: true`。

## Impact

- 代码：`handle/worker_dispatch.go` 及拆分后新增的调度辅助文件；仅在重复等待逻辑可精确等价时小范围调整 `handle/pipe_worker_windows.go`。`go.mod`、`go.sum` 纳入用户确认的依赖升级。
- 接口：MCP 工具名称、参数、结构化响应字段、错误码和 `IsError` 语义保持不变。
- 运行环境：仍由 Windows worker 子进程调用 SAP GUI COM；coordinator 不新增或绕过 worker 的直连路径。
- 验证：按项目规则执行 `go fmt ./...`、`go vet ./...`、`go build ./...`，并通过函数/路由静态对照与最终代码审查确认行为保持；不运行或新增测试。
