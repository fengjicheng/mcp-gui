## Context

本次动机与非目标见 `proposal.md`。当前 `handle/worker_dispatch.go` 有 1068 行、39 个符号，`callPipeWorker` 自身跨越约 180 行，并在内部定义一个约 55 行的最终回调闭包。该文件同时会被 `session_manager.go`、`session_manager_polling.go` 和 `pipe_worker_windows.go` 依赖。

`repair-mcp-session-dispatch-errors` 是另一个 active change，目标包含同一调度边界上的可靠性修复。本 change 必须保持函数名、调用顺序和可观测字段不变，避免把行为修复与结构移动混在一起。

## Goals / Non-Goals

**Goals:**

- 把 `worker_dispatch.go` 按调度编排、Busy 验证、诊断响应、会话发现与预热拆成单一职责文件。
- 将 `callPipeWorker` 中的最终回调闭包提取为一个小型协调对象，保留原有执行顺序、channel 收口和 goroutine 启动时机。
- 只删除能够逐行证明等价的重复结果构造代码；不为三条复杂等待路径强行引入统一状态机。
- 保持全部既有函数签名和 MCP 可观察结果不变。

**Non-Goals:**

- 不拆分 `pipe_worker_windows.go`。该文件同时包含 worker 启停、IPC 与 SAP 操作，风险高于本轮收益，且会与 active repair change 冲突。
- 不合并 `call`、`callWithFinalCallback`、`callShutdown` 三套等待主循环。它们分别在发送失败关闭、debugger handoff/successor 和 shutdown 超时语义上不同。
- 不修改 `session_manager` 的状态机、Busy 判定、worker 协议或 SAP GUI 封装。

## Decisions

### D1：按职责拆文件，而不是引入新抽象层

拆分目标：

- `handle/worker_dispatch.go`：只保留 `callReadWorker`、`callPipeWorker`、`callPipeWorkerWithFinalCallback` 及最终调度收口对象。
- `handle/worker_dispatch_busy.go`：`workerDispatchBusyVerification`、Busy 预检、候选调试 session 验证和重复 worker 探针入口。
- `handle/worker_dispatch_response.go`：超时、preflight blocked、debugger handoff、session transition、安全字段和结果转换。
- `handle/worker_dispatch_sessions.go`：all-session 可用性筛选、session 信息补充与 worker 预热。

这些都是同包文件移动，不新增导出 API。相比创建新 service 或接口，文件边界足以改善定位和审查成本，也不会改变依赖方向。

### D2：最终回调提取为 `workerDispatchFinalization`

`callPipeWorker` 中的闭包依赖 Server、请求、role、lifecycle epoch 和 `finalDone`；busy verification 在 `callPipeWorkerWithFinalCallback` 内创建，因此继续通过 callback 参数传给 `finish`。把稳定字段收拢到包内对象，并提供 `finish` 方法，保持以下顺序完全不变：

1. 读取 successor 状态。
2. 注册 Busy verification generation。
3. 关闭 registration channel，必要时丢弃已安装的 successor。
4. 调用 `completeWorkerDispatch` 并关闭 `finalDone`。
5. 启动 successor 验证或异步候选 session 验证。

不使用函数选项或布尔开关，因为这些字段在创建时已经确定，显式结构体更容易审查。

### D3：等待路径只做无歧义抽取

保留三条等待主循环及其分支结构。只抽取结果日志、输出裁剪和 `pipeWorkerTimeoutError` 构造等完全相同的小步骤；任何需要布尔参数才能表达的差异都不合并。该策略优先保护 handoff、successor 和 shutdown 的既有语义。

### D4：文件移动保持符号和初始化顺序不变

不修改包级变量、`sync.Once`、channel 所有权或调用方导入。拆分后的文件全部属于 `handle` 包，不改变 go build 标签或运行时初始化。禁止在移动过程中顺手修改错误文案、响应字段、日志字段或注释中的行为约定。

### D5：依赖升级与结构重构一同验证

用户明确选择将工作区已有的 `mcp-go v0.58.0 → v1.4.0` 和关联 `x/sys`、`x/text` 升级纳入本 change。保留升级版本，不额外扩大模块组合；运行 `go mod tidy` 后重新执行格式化、静态分析、构建和依赖差异审查。依赖升级必须保持现有 MCP handler 编译契约，且不主动修改工具名、参数或响应字段。

## Risks / Trade-offs

- [文件移动造成遗漏或重复定义] → 使用函数/符号清单对比、`go vet ./...` 和 `go build ./...` 验证；每个移动批次只处理一个职责组。
- [提取闭包改变生命周期时序] → 按 D2 的固定顺序逐行迁移，`finalDone`、`registrationDone` 和 successor 仍由原创建点持有。
- [与 active repair change 冲突] → 不修改 `pipe_worker_windows.go` 和 session-manager 状态机；调度文件只做结构移动和等价提取。
- [无测试门禁导致行为回归不易发现] → 项目禁止新增/运行测试，因此以 `go fmt`、`go vet`、`go build`、函数清单对照和最终代码审查为门禁，并明确记录未做 SAP 真机回归。
- [`mcp-go` 跨版本升级可能改变运行时行为] → 保留现有源码调用面，先运行 `go mod tidy`、`go vet ./...` 和 `go build ./...`，再审查 handler 编译契约和依赖 diff；不宣称依赖库内部行为已由测试覆盖。

## Migration Plan

改动仅限源码文件边界，没有数据迁移或部署顺序要求。合并后重新构建单个 `sap-gui-mcp.exe`；若验证失败，回退本 change 的提交即可恢复原文件布局。
