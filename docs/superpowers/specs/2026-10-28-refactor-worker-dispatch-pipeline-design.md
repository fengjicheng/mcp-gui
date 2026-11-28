---
comet_change: refactor-worker-dispatch-pipeline
role: technical-design
canonical_spec: openspec
archived-with: 2026-10-29-refactor-worker-dispatch-pipeline
status: final
---

# Worker Dispatch 内部结构重构技术设计

## 1. 文档定位

本文细化 `docs/openspec/changes/refactor-worker-dispatch-pipeline/design.md` 的实施方式。需求与动机以 `proposal.md` 为准；本文只描述如何在不改变行为的前提下拆分调度代码、提取最终收口对象并建立验证边界。

## 2. 当前状态

`handle/worker_dispatch.go` 当前有 1068 行、39 个符号，混合了以下职责：

1. `callReadWorker` 的 MCP 读取响应组装。
2. `callPipeWorker` 的 Busy 预检、worker 派发、前台等待和最终 callback。
3. `workerDispatchBusyVerification` 及其 successor 生命周期。
4. timeout、preflight blocked、debugger handoff 和 session transition 响应。
5. all-session 可用性判断与 session 安全字段摘要。
6. worker/watcher 预热。
7. pipe worker result 到 MCP result 的转换。

同一调度边界还有 active change `repair-mcp-session-dispatch-errors`。本设计禁止修改 `pipe_worker_windows.go` 的整体文件布局、session-manager 状态机、worker 协议和 SAP GUI 封装，以免把可靠性修复与机械移动混在一起。

项目规定不新增测试文件、不运行测试。验证必须依赖格式、静态分析、编译、符号清单对比和最终代码审查。

## 3. 目标与非目标

### 3.1 目标

- 把 `worker_dispatch.go` 拆成四个职责文件。
- 将 `callPipeWorker` 内约 55 行的 `onFinal` 闭包提取为包内 `workerDispatchFinalization`。
- 将 Busy 预检主体提取为命名函数，保留原有早退顺序。
- 只抽取三条 worker 等待路径中完全一致的结果收口小步骤。
- 保持所有现有导出符号、调用方、日志、错误码和 MCP 响应字段不变。

### 3.2 非目标

- 不拆分 `pipe_worker_windows.go`。
- 不合并 `managedPipeWorker.call`、`callWithFinalCallback`、`callShutdown` 的等待主循环。
- 不改变 session manager 的锁顺序、状态字段或 channel 所有权。
- 不修复 Busy、handoff、worker 终止或 scanner 相关的既有可靠性缺陷。
- 不增加配置项、MCP 工具、请求参数、响应字段或兼容分支。
- 不新增或运行测试文件。

## 4. 文件架构

```text
handle/
├── worker_dispatch.go
│   ├── callReadWorker
│   ├── callPipeWorker
│   ├── callPipeWorkerWithFinalCallback
│   ├── managedPipeWorker.callWithFinalCallback
│   ├── pollDebuggerHandoff
│   ├── workerDispatchFinalization
│   └── readWorkerAllowsEmptySession
├── worker_dispatch_busy.go
│   ├── preflightWorkerDispatch
│   ├── workerDispatchBusyVerification
│   ├── prepareWorkerDispatchBusyVerification
│   ├── CallIdleSessionBusyProbe / callIdleSessionBusyProbe
│   ├── CallIdleSessionDebuggerVerification
│   ├── executeDebuggerCandidateVerification
│   └── workerBusyVerificationProvedIdle
├── worker_dispatch_response.go
│   ├── newSessionDiagnosticMap / newDispatchDiagnosticMap
│   ├── pipeWorkerPreflightBlockedCall
│   ├── pipeWorkerTimeoutResponse
│   ├── pipeWorkerDebuggerHandoffResponse
│   ├── applySessionTransitionOutcome
│   ├── enrichSessionStateFields
│   ├── stateFieldBool / mapsFromAny
│   └── convertPipeWorkerCallToToolResult
└── worker_dispatch_sessions.go
    ├── enrichReadWorkerResponse
    ├── enrichAllSessionsSafetyResult
    ├── firstUsableSessionFromDetection
    ├── firstVerifiedDebuggerFromDetection
    ├── sessionStrictlyUsable / sessionSafetyFieldsPresent
    ├── prewarmWorker
    ├── prewarmWatcher
    └── prewarmWorkersFromSessions
```

所有文件仍属于 `handle` 包。除 `workerDispatchFinalization`、`preflightWorkerDispatch` 和用于等价结果构造的 helper 外，不新增业务符号。

## 5. 控制流

```text
callReadWorker
  └─ callPipeWorker
       ├─ normalize request
       ├─ beginWorkerDispatch
       ├─ preflightWorkerDispatch
       │    ├─ bypass check
       │    ├─ idle Busy probe
       │    ├─ mark not accepted / record evidence
       │    └─ return blocked pipeWorkerCallResult or nil
       ├─ create workerDispatchFinalization
       └─ callPipeWorkerWithFinalCallback
            └─ managedPipeWorker.callWithFinalCallback
                 ├─ final result / error / timeout
                 ├─ debugger handoff
                 └─ workerDispatchFinalization.finish
```

`preflightWorkerDispatch` 只在现有 `sessionWorkerGateBypass` 条件允许时进入，并返回以下两种结果之一：

- `nil`：预检成功，继续派发。
- 非 nil blocked result：Busy 无法确认或 session identity mismatch，停止派发。

预检函数不得启动目标 action，不得修改 session manager 中与预检职责无关的状态。

## 6. 最终收口对象

```go
type workerDispatchFinalization struct {
	server           *Server
	req              pipeWorkerRequest
	role             string
	lifecycleEpoch   uint64
	finalDone        chan struct{}
}

func (f *workerDispatchFinalization) finish(
	worker *managedPipeWorker,
	finalCall pipeWorkerCallResult,
	finalErr error,
	foregroundTimedOut bool,
	busyVerification *workerDispatchBusyVerification,
)
```

`finish` 的稳定字段来自创建时快照；callback 参数保持原函数签名，便于直接绑定为 `onFinal`。Busy verification 在 `callPipeWorkerWithFinalCallback` 内创建，因此不提前存储，避免在创建点尚未取得该对象时引入额外状态。执行顺序必须与当前闭包一致：

1. 读取 successor 的 installed/consumed 状态。
2. 在 installed 或 consumed 时注册 Busy verification generation。
3. generation 耗尽且 successor 已安装时，构造 discard result 并尝试完成 discard。
4. 关闭 `registrationDone`。
5. 调用 `completeWorkerDispatch`。
6. 关闭 `finalDone`。
7. cleanup 失败时异步 terminate worker。
8. successor 已安装时启动其验证；否则在 reservation 有效时异步验证 debugger candidate。

禁止改变上述步骤的相对顺序，尤其是 `registrationDone`、`completeWorkerDispatch` 和 `finalDone` 的收口位置。

## 7. 等待路径差异矩阵

| 路径 | 发送失败 | 前台超时标记 | debugger handoff | successor | 结果日志 |
|---|---|---|---|---|---|
| `call` | terminal close | 是 | 否 | 否 | `logCallResult` |
| `callWithFinalCallback` | terminal close | 是 | 是 | 是 | `logCallResult` |
| `callShutdown` | 不额外 close | 否 | 否 | 否 | `logCallResult` |

只允许抽取以下完全一致的小步骤：

- 读取 `w.output` 并 `strings.TrimSpace`。
- 构造 `pipeWorkerTimeoutError{Err, Timeout, RequestID}`。
- 复用现有 `logCallResult`。

如果某个 helper 需要布尔参数才能描述 `call`、handoff 或 shutdown 的差异，则不提取。优先保留三条清晰主循环，禁止用“统一调度器”掩盖语义差异。

## 8. Import 与依赖规则

- 拆分后的文件只导入自身使用的包。
- 不因拆文件改变包级变量初始化顺序。
- 不在新文件中复制共享常量、日志文案或响应字段字符串。
- 不新增对 `sapgui` 的直接依赖；coordinator 仍只通过现有 worker helper 派发。
- 不修改 Windows build tag、worker request/response 结构或 `defaultPipeWorkerManager`。

## 9. 异常与不变量

- `beginWorkerDispatch` 的 block 错误仍在预检前原样返回。
- Busy 无法确认时，目标 action 不派发。
- identity mismatch 仍异步终止对应 session worker。
- `workerDispatchFinalization.finish` 即使 busy verification 为 nil，也保持原有 nil-safe 行为。
- `finalDone` 在 `completeWorkerDispatch` 后关闭，供 timeout watcher 结束等待。
- handoff 返回路径仍在等待 `finalDone` 前返回，不改变现有前台响应时机。
- 所有 response map 的字段名、类型和覆盖顺序保持不变。

## 10. 验证策略

### 10.1 静态门禁

```bash
go fmt ./...
go vet ./...
go build ./...
git diff --check
```

### 10.2 结构对比

- 保存重构前 `handle/worker_dispatch.go` 的顶层符号与调用方清单。
- 重构后确认每个原符号仍存在且位于同一 package。
- 对比 `workerDispatchBusyVerification`、timeout、handoff、prewarm 的关键调用顺序。
- 搜索 `handle` 下直接 COM 调用，确认仍为空。
- 搜索测试文件，确认未新增 `*_test.go`。

### 10.3 人工审查

最终 diff 必须满足：

- 大部分内容是可逐块对应的文件移动。
- 唯一控制流重构是 `onFinal` 闭包到 `finish` 方法的逐行迁移。
- 预检提取没有改变 early-return 条件。
- 等待 helper 只替换完全相同的三步构造。
- 不存在响应文案、日志字段、错误码或 session state key 的差异。

未执行 SAP 真机回归，因此不得把静态构建结果表述为 SAP 行为已验证。

## 11. 实施顺序

1. 保存符号和构建基线。
2. 提取 `workerDispatchFinalization`，立即构建。
3. 提取 `preflightWorkerDispatch`，立即构建。
4. 移动 Busy verification 与 probe 到 `worker_dispatch_busy.go`。
5. 移动响应与 transition 到 `worker_dispatch_response.go`。
6. 移动 session discovery 与 prewarm 到 `worker_dispatch_sessions.go`。
7. 建立等待路径矩阵，只抽取等价 helper。
8. 运行最终门禁并审查完整 diff。

每一步失败时先修复结构移动，不继续下一批。

## 12. 验收标准

- `worker_dispatch.go` 只保留调度编排、最终收口和必要的轻量判据。
- 三个辅助文件分别只承载 Busy、response、session 职责。
- 原 `callPipeWorker` 中的最终 callback 不再以内联长闭包存在。
- 原 worker 等待主循环保持三条且语义差异清晰。
- `go fmt`、`go vet`、`go build`、`git diff --check` 全部通过。
- 无新增测试文件，无 MCP/SAP 对外行为变化。

## 13. 回滚

本 change 无数据、配置或部署迁移。若构建或审查失败，回退本 change 的代码提交即可恢复 `worker_dispatch.go` 单文件布局。由于文件拆分不改变外部接口，无需单独回滚运行时状态。

## 14. 已知债务

- `pipe_worker_windows.go` 仍是 3783 行混合文件，本轮不处理。
- `session_manager.go` 仍承担较大的状态机职责，本轮不处理。
- 项目没有测试门禁，本轮只能证明编译与静态结构等价，不能替代 SAP GUI 真机回归。

## 15. 依赖升级纳入范围

用户明确选择将当前工作区的依赖升级纳入本 change。目标版本为：

| Module | Original | Updated |
|---|---:|---:|
| `github.com/mark3labs/mcp-go` | `v0.58.0` | `v1.4.0` |
| `golang.org/x/sys` | `v0.47.0` | `v0.49.0` |
| `golang.org/x/text` | `v0.41.0` | `v0.43.0` |

实施约束：

- 不额外升级未出现在当前 diff 中的模块。
- 运行 `go mod tidy` 后以实际模块图为准，不在 `go.sum` 保留可直接清理的无关条目。
- 现有 MCP handler 和 worker 协议源码必须在新版本下编译通过；不以强制类型转换或兼容 shim 掩盖 API 差异。
- 若升级导致源码契约变化，停止并重新评估范围，不把 API 迁移混入本轮纯结构重构。
- 验证证据必须同时覆盖重构 diff 和依赖 diff；不运行或新增测试。
