---
change: refactor-worker-dispatch-pipeline
design-doc: docs/superpowers/specs/2026-10-28-refactor-worker-dispatch-pipeline-design.md
base-ref: cd2003f
archived-with: 2026-10-29-refactor-worker-dispatch-pipeline
---

# Worker Dispatch 内部结构重构实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** 在不改变 MCP 与 SAP GUI 可观察行为的前提下，将 worker dispatch 热点拆成职责明确的文件，并提取最终回调收口对象。

**Architecture:** `worker_dispatch.go` 保留调度入口和最终收口；Busy、response、session 辅助逻辑分别移入三个同包文件。最终 callback 从内联长闭包迁移为 `workerDispatchFinalization.finish`，执行顺序保持不变。

**Tech Stack:** Go 1.25、`github.com/mark3labs/mcp-go`、Windows named-pipe worker、Comet/OpenSpec。

## Global Constraints

- 语言：`zh-CN`。
- 项目禁止新增测试文件，也禁止运行测试作为交付门禁。
- 不改变 MCP 工具名、参数、结构化响应字段、错误码或 `IsError` 语义。
- 不改变 worker 协议、session-manager 状态机、SAP GUI API 或 COM 边界。
- 不拆分 `pipe_worker_windows.go`，不修复 active repair change 已覆盖的缺陷。
- 不新增配置项、兼容分支、导出 API 或跨包抽象。
- 每批改动后执行 `go build ./...` 并提交；最终执行完整门禁。
- 所有文件编辑使用 `apply_patch`。

---

## 文件结构

- Maintain: `handle/worker_dispatch.go` — 调度入口、最终收口和少量核心判据。
- Create: `handle/worker_dispatch_busy.go` — Busy verification、idle probe 和 dispatch preflight。
- Create: `handle/worker_dispatch_response.go` — timeout、blocked、handoff、transition 响应。
- Create: `handle/worker_dispatch_sessions.go` — all-session 筛选、摘要和 worker 预热。
- Modify: `handle/pipe_worker_windows.go` — 仅提取完全等价的 timeout result 构造。
- Modify: `docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md` — 记录完成证据。

---

## Task 1: 建立重构基线与符号快照

**Files:**
- Read: `handle/worker_dispatch.go`
- Modify: `docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md`

**Interfaces:**
- Consumes: 已批准 Design Doc。
- Produces: 重构前构建结果与函数/符号清单。

- [x] **Step 1: 记录顶层符号**

Run:

```powershell
rg -n '^(func|type|const|var) ' 'handle\worker_dispatch.go'
```

Expected: 输出包含 `callReadWorker`、`callPipeWorker`、`workerDispatchBusyVerification`、`pipeWorkerTimeoutResponse`、`prewarmWorker` 等现有符号。

- [x] **Step 2: 运行基线构建与静态检查**

```powershell
go build ./...
go vet ./...
```

Expected: 退出码均为 0。

- [x] **Step 3: 勾选 tasks 1.1、1.2 并提交**

```powershell
git add -- docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md
git commit -m "chore: record worker dispatch refactor baseline"
```

---

## Task 2: 提取 `workerDispatchFinalization`

**Files:**
- Modify: `handle/worker_dispatch.go`
- Modify: `docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md`

**Interfaces:**
- Consumes: `Server`、`pipeWorkerRequest`、`managedPipeWorker`。
- Produces:

```go
type workerDispatchFinalization struct {
	server         *Server
	req            pipeWorkerRequest
	role           string
	lifecycleEpoch uint64
	finalDone      chan struct{}
}

func (f *workerDispatchFinalization) finish(
	worker *managedPipeWorker,
	finalCall pipeWorkerCallResult,
	finalErr error,
	foregroundTimedOut bool,
	busyVerification *workerDispatchBusyVerification,
)
```

- [x] **Step 1: 把原 `onFinal` 闭包原样迁移到 `finish`**

新方法从原闭包的 `successorInstalled := false` 开始，到 successor/reservation 验证启动结束，逐行保留：

```go
func (f *workerDispatchFinalization) finish(
	worker *managedPipeWorker,
	finalCall pipeWorkerCallResult,
	finalErr error,
	foregroundTimedOut bool,
	busyVerification *workerDispatchBusyVerification,
) {
	successorInstalled := false
	successorConsumed := false
	if busyVerification != nil {
		successorInstalled, successorConsumed = busyVerification.successorState()
	}
	busyProbeCleanupFailed := false
	discardSuccessor := false
	if successorInstalled || successorConsumed {
		busyVerification.generation = f.server.sessionManager.beginWorkerBusyVerification(f.req.SessionID, busyVerification.request.RequestID)
		if busyVerification.generation == 0 && successorInstalled {
			discardSuccessor = true
		}
	}
	if busyVerification != nil {
		close(busyVerification.registrationDone)
	}
	if discardSuccessor {
		discardErr := errors.New("busy probe generation exhausted before successor dispatch")
		discardCall := pipeWorkerCallResult{
			PID:    worker.pid,
			Output: strings.TrimSpace(worker.output.String()),
			Response: pipeWorkerResponse{
				Version:   pipeWorkerVersion,
				Kind:      "response",
				RequestID: busyVerification.request.RequestID,
				Success:   false,
				WaitState: "busy_probe_generation_exhausted",
				ErrorCode: "busy_probe_generation_exhausted",
				Message:   discardErr.Error(),
				Data: map[string]interface{}{
					"action_result_unknown": false,
					"dispatch_accepted":     false,
				},
				Worker: pipeWorkerInfo{PID: worker.pid, Role: worker.role, SessionID: worker.sessionID},
			},
		}
		if !worker.completeDiscardedPending(busyVerification.successor.entry, discardCall, discardErr) {
			_, consumed := busyVerification.successorState()
			successorConsumed = successorConsumed || consumed
			busyProbeCleanupFailed = !successorConsumed
		}
		successorInstalled = false
	}
	reservation, reserved := f.server.sessionManager.completeWorkerDispatch(
		f.req.SessionID,
		f.role,
		f.req,
		f.lifecycleEpoch,
		finalCall,
		finalErr,
		foregroundTimedOut,
	)
	close(f.finalDone)
	if busyProbeCleanupFailed {
		go worker.terminalClose("busy_probe_generation_exhausted_cleanup_failed", errors.New("failed to discard unsent Busy probe successor after generation exhaustion"))
	}
	if successorInstalled {
		busyVerification.start()
	} else if !successorConsumed && reserved {
		go executeDebuggerCandidateVerification(reservation)
	}
}
```

- [x] **Step 2: 替换调用点**

```go
finalDone := make(chan struct{})
finalization := &workerDispatchFinalization{
	server:         s,
	req:            req,
	role:           role,
	lifecycleEpoch: lifecycleEpoch,
	finalDone:      finalDone,
}
onFinal := finalization.finish
```

- [x] **Step 3: 格式化并编译**

```powershell
gofmt -w handle/worker_dispatch.go
go build ./...
go vet ./...
```

Expected: 退出码均为 0；callback 仍然收到同一个 `finalDone`。

- [x] **Step 4: 勾选 tasks 2.1-2.3 并提交**

```powershell
git add -- handle/worker_dispatch.go docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md
git commit -m "refactor: extract worker dispatch finalization"
```

---

## Task 3: 提取 Busy dispatch preflight

**Files:**
- Modify: `handle/worker_dispatch.go`
- Modify: `docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md`

**Interfaces:**
- Consumes: `pipeWorkerRequest`、`Server.sessionManager`、`defaultPipeWorkerManager`。
- Produces: `func (s *Server) preflightWorkerDispatch(ctx context.Context, role string, req pipeWorkerRequest, lifecycleEpoch uint64) *pipeWorkerCallResult`。

- [x] **Step 1: 新增 preflight 函数**

将原 `callPipeWorker` 中 `if req.SessionID != "" && !sessionWorkerGateBypass(...)` 到 `recordDispatchEvidenceBefore` 结束的整块原样移入新函数。函数开头只保留：

```go
if req.SessionID == "" || sessionWorkerGateBypass(role, req) {
	return nil
}
```

每个原 blocked 返回改为局部变量并返回指针：

```go
blocked := pipeWorkerPreflightBlockedCall(/* 原参数 */)
return &blocked
```

- [x] **Step 2: 替换 `callPipeWorker` 预检块**

```go
if blocked := s.preflightWorkerDispatch(ctx, role, req, lifecycleEpoch); blocked != nil {
	return *blocked, nil
}
```

- [x] **Step 3: 格式化、编译并核对 early-return**

```powershell
gofmt -w handle/worker_dispatch.go
go build ./...
go vet ./...
```

Expected: 空 session 和 bypass 仍在任何 probe 前返回。

- [x] **Step 4: 提交**

```powershell
git add -- handle/worker_dispatch.go docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md
git commit -m "refactor: extract worker dispatch preflight"
```

---

## Task 4: 拆分 Busy 验证文件

**Files:**
- Modify: `handle/worker_dispatch.go`
- Create: `handle/worker_dispatch_busy.go`
- Modify: `docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md`

**Interfaces:**
- Consumes: Task 2、Task 3 产物。
- Produces: 同包 Busy 验证符号，包外接口不变。

- [x] **Step 1: 创建 `worker_dispatch_busy.go`**

```go
package handle
```

将以下定义从 `worker_dispatch.go` 原样移入，不改注释和函数体：

```text
preflightWorkerDispatch
workerDispatchBusyVerification
prepareWorkerDispatchBusyVerification
workerDispatchBusyVerification.transportSuccessor
workerDispatchBusyVerification.successorState
workerDispatchBusyVerification.start
busyProbeTransportMargin
pipeWorkerBusyProbeDeadline
pipeWorkerManager.CallIdleSessionBusyProbe
pipeWorkerManager.callIdleSessionBusyProbe
pipeWorkerManager.CallIdleSessionDebuggerVerification
executeDebuggerCandidateVerification
workerBusyVerificationProvedIdle
```

按实际引用添加 import；禁止复制共享类型定义。

- [x] **Step 2: 格式化、编译并核对符号**

```powershell
gofmt -w handle/worker_dispatch.go handle/worker_dispatch_busy.go
go build ./...
go vet ./...
rg -n 'workerDispatchBusyVerification|preflightWorkerDispatch|CallIdleSessionBusyProbe' handle/worker_dispatch*.go
```

Expected: build/vet 通过；Busy 定义只位于新文件。

- [x] **Step 3: 提交**

```powershell
git add -- handle/worker_dispatch.go handle/worker_dispatch_busy.go docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md
git commit -m "refactor: split worker dispatch busy logic"
```

---

## Task 5: 拆分响应与 transition 文件

**Files:**
- Modify: `handle/worker_dispatch.go`
- Create: `handle/worker_dispatch_response.go`

**Interfaces:**
- Consumes: 现有 response/state/transition 类型。
- Produces: 同包响应 helper，MCP 字段和类型不变。

- [x] **Step 1: 创建 `worker_dispatch_response.go`**

```go
package handle
```

原样移动：

```text
newSessionDiagnosticMap
newDispatchDiagnosticMap
pipeWorkerPreflightBlockedCall
sessionDispatchBlock.Error
pipeWorkerTimeoutResponse
timeoutSAPActionDispatchState
pipeWorkerDebuggerHandoffResponse
enrichSessionStateFields
applySessionTransitionOutcome
stateFieldBool
mapsFromAny
Server.convertPipeWorkerCallToToolResult
```

不改变任何响应字符串、字段名、类型或覆盖顺序。

- [x] **Step 2: 格式化、编译并核对字段**

```powershell
gofmt -w handle/worker_dispatch.go handle/worker_dispatch_response.go
go build ./...
go vet ./...
rg -n 'success|dispatch_method|wait_state|error_code|session_state|debug_session_id' handle/worker_dispatch_response.go
```

- [x] **Step 3: 提交**

```powershell
git add -- handle/worker_dispatch.go handle/worker_dispatch_response.go docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md
git commit -m "refactor: split worker dispatch responses"
```

---

## Task 6: 拆分 session 发现与预热文件

**Files:**
- Modify: `handle/worker_dispatch.go`
- Create: `handle/worker_dispatch_sessions.go`

**Interfaces:**
- Consumes: `defaultPipeWorkerManager`、现有 session map 字段。
- Produces: 同包 session discovery/prewarm helper，调用签名不变。

- [x] **Step 1: 创建 `worker_dispatch_sessions.go`**

```go
package handle
```

原样移动：

```text
Server.enrichReadWorkerResponse
Server.enrichAllSessionsSafetyResult
firstUsableSessionFromDetection
firstVerifiedDebuggerFromDetection
sessionStrictlyUsable
sessionSafetyFieldsPresent
prewarmWorker
prewarmWatcher
prewarmWorkersFromSessions
```

保持所有 goroutine、recover、日志字段和 session 字段名不变。

- [x] **Step 2: 格式化、编译并核对调用点**

```powershell
gofmt -w handle/worker_dispatch.go handle/worker_dispatch_sessions.go
go build ./...
go vet ./...
rg -n 'prewarmWorker|prewarmWatcher|prewarmWorkersFromSessions|enrichAllSessionsSafetyResult' handle
```

- [x] **Step 3: 提交**

```powershell
git add -- handle/worker_dispatch.go handle/worker_dispatch_sessions.go docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md
git commit -m "refactor: split worker dispatch session helpers"
```

---

## Task 7: 收敛完全等价的 timeout result

**Files:**
- Modify: `handle/pipe_worker_windows.go`

**Interfaces:**
- Produces: `func (w *managedPipeWorker) foregroundTimeoutResult(result pipeWorkerCallResult, req pipeWorkerRequest, err error) (pipeWorkerCallResult, error)`。

- [x] **Step 1: 建立三路对照**

确认 `call`、`callWithFinalCallback`、`callShutdown` 的 timeout 尾部是否都只执行输出裁剪和 `pipeWorkerTimeoutError` 构造。任何 result 状态或返回时机差异都必须保留。

- [x] **Step 2: 添加 helper**

```go
func (w *managedPipeWorker) foregroundTimeoutResult(result pipeWorkerCallResult, req pipeWorkerRequest, err error) (pipeWorkerCallResult, error) {
	result.Output = strings.TrimSpace(w.output.String())
	return result, &pipeWorkerTimeoutError{
		Err:       err,
		Timeout:   time.Duration(req.DeadlineMS) * time.Millisecond,
		RequestID: req.RequestID,
	}
}
```

- [x] **Step 3: 只替换完全等价调用点**

等价分支改为：

```go
return w.foregroundTimeoutResult(result, req, ctx.Err())
```

若 `callShutdown` 的前置 result 状态不同，保留原实现并记录原因。

- [x] **Step 4: 格式化、编译并审查 diff**

```powershell
gofmt -w handle/pipe_worker_windows.go
go build ./...
go vet ./...
git diff -- handle/pipe_worker_windows.go
```

- [x] **Step 5: 勾选 tasks 4.1-4.3 并提交**

```powershell
git add -- handle/pipe_worker_windows.go docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md
git commit -m "refactor: share worker foreground timeout result"
```

---

## Task 8: 完整验证与最终审查

**Files:**
- Modify: `docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md`
- Review: 本 change 全部 Go diff

- [x] **Step 1: 运行完整门禁**

```powershell
go fmt ./...
go vet ./...
go build ./...
git diff --check
```

Expected: 全部退出码为 0。

- [x] **Step 2: 检查边界**

```powershell
rg -n --glob '*.go' 'GetSapApplication\(|GetObject\(|ole\.CallMethod|ole\.GetProperty|ole\.PutProperty' handle
rg --files -g '*_test.go'
rg -n '^func |^type ' handle/worker_dispatch*.go
```

Expected: 第一条无输出；第二条无新增测试文件；第三条中各原符号均存在。

- [x] **Step 3: 审查响应和顺序**

人工确认以下字段名及覆盖顺序未变：

```text
dispatch_method=pipe_worker
wait_state
error_code
session_state
debug_session_id
operation_state
retry_safe
verification_required
```

确认 `finish` 顺序仍为 successor → generation → registration channel → discard → `completeWorkerDispatch` → `finalDone` → cleanup → successor/reservation 验证。

- [x] **Step 4: 勾选 tasks 5.1-5.4**

只在门禁和人工审查全部通过后勾选，不得用登录或真机结果冒充。

- [x] **Step 5: 最终提交**

```powershell
git add -- handle/worker_dispatch.go handle/worker_dispatch_busy.go handle/worker_dispatch_response.go handle/worker_dispatch_sessions.go handle/pipe_worker_windows.go docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md
git commit -m "refactor: simplify worker dispatch pipeline"
```

---

## Task 9: 验证并提交依赖升级

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`
- Modify: `docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md`
- Modify: `docs/openspec/changes/refactor-worker-dispatch-pipeline/review-log.md`
- Modify: `docs/superpowers/reports/2026-10-28-refactor-worker-dispatch-pipeline-verify.md`

**Interfaces:**
- Consumes: 用户确认的模块升级 diff。
- Produces: 可验证的依赖图与重新运行的门禁证据。

- [x] **Step 1: 核对依赖 diff**

```powershell
git diff -- go.mod go.sum
go list -m all
```

确认 `mcp-go v1.4.0`、`x/sys v0.49.0`、`x/text v0.43.0` 生效，且没有额外直接依赖。

- [x] **Step 2: 整理模块文件**

```powershell
go mod tidy
git diff -- go.mod go.sum
```

Expected: 只保留升级所需的直接和传递依赖。

- [x] **Step 3: 重新运行完整门禁**

```powershell
go fmt ./...
go vet ./...
go build ./...
git diff --check
```

Expected: 全部退出码为 0。

- [x] **Step 4: 审查依赖升级**

确认现有 MCP handler、`mcp.CallToolResult`、`mcp.CallToolRequest` 和注册 API 在新版本下直接编译，没有新增 shim；确认未修改工具名、参数或响应字段。

- [x] **Step 5: 更新审查与验证记录**

在 `review-log.md` 增加依赖 diff 审查结论；在验证报告中记录新版本、`go mod tidy` 和新鲜门禁输出。

- [x] **Step 6: 提交**

```powershell
git add -- go.mod go.sum docs/openspec/changes/refactor-worker-dispatch-pipeline/tasks.md docs/openspec/changes/refactor-worker-dispatch-pipeline/review-log.md docs/superpowers/reports/2026-10-28-refactor-worker-dispatch-pipeline-verify.md
git commit -m "chore: update MCP dependencies"
```
