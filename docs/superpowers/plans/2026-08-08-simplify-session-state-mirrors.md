---
change: simplify-session-state-mirrors
design-doc: docs/superpowers/specs/2026-08-08-simplify-session-state-mirrors-design.md
base-ref: e99554e32e3f4ed4eab932e9c23de183422c8811
archived-with: 2026-08-08-simplify-session-state-mirrors
---

# 收敛 sessionRuntimeState 派生镜像字段 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** 删除 `sessionRuntimeState` 的 5 个派生镜像字段及其对外 MCP wire key，使每项 session 事实只有一个存储位置。

**Architecture:** 保留三条枚举轴（`TransportState` / `ExecutionState` / `RoutingState`）与三项 COM 无法直接回答的独立事实（`Busy`+`BusyKnown` 三态、`UnsafeUntilVerified`、`transitionExpectations`）。删除的 5 个字段全部是这些轴的函数，可无损重建。实施顺序由编译器驱动：先做保行为改写，再逐字段删除，每阶段结束工作树必须可编译。

**Tech Stack:** Go 1.25.5，`handle/` 包内 5 个文件。无测试框架介入（本项目禁新增测试文件），验收全靠编译器与静态检查。

## Global Constraints

- 上游事实源：需求见 `docs/openspec/changes/simplify-session-state-mirrors/proposal.md`，行为契约见 `docs/openspec/changes/simplify-session-state-mirrors/specs/session-state-reporting/spec.md`，高层决策 D1–D6 见同目录 `design.md`，实现层细化见 `docs/superpowers/specs/2026-08-08-simplify-session-state-mirrors-design.md`。
- **禁止新增任何测试文件。** 交付门槛只有 `go build ./...`、`go fmt ./...`、`go vet ./...`。
- **编译器是零残留的首要判据，grep 仅作辅助。** 本次会话的检索输出已多次出现重复行号与路径错位，凡计数类结论均以编译器暴露为准。
- 改动范围 = 5 个 Go 文件，全部在 `handle/` 内。`handle/` 之外无源码改动（已工具核验）。
- 行号是改动前锚点，随编辑漂移；定位一律以符号名为准。
- 本变更对外 BREAKING：5 个 wire key 从 MCP 响应中消失。`logs/audit-results/*.json` 中的历史响应已确认这些键真实出现过。
- 每个任务结束都要 `go build ./...` 通过并提交；不得累积多任务再提交。
- SAP GUI COM 只能在 pipe worker 进程初始化和调用；本变更不触碰该边界。

**删除清单（字段 → wire key）：**

| Go 字段 | wire key | 信息去处 |
|---|---|---|
| `DispatchState` | `dispatch_state` | `TransportState ∈ {occupied, pending}` |
| `Occupied` | `occupied` | 同上（另见任务 5 的语义损失声明） |
| `ActionState` | `action_state` | 无消费者；「未派发」由 `wait_state`/`error_code` 承载 |
| `ReadinessState` | `readiness_state` | `Busy` + `BusyKnown`；任意串归 `LastWaitState` |
| `State` | `state` | 由保留轴按 D4 对应关系恢复 |

**两个同族命名陷阱（绝不可删）：**

- `actionStateUnsafeUntilVerified` — 名字带 `actionState` 前缀，实际是 `WaitState`/`ErrorCode` 的字面值来源（`sessionDispatchBlockLocked`、`markSessionUnsafeLocked`）。误删会改变对外 `wait_state`/`error_code` 取值。
- `ReadinessProbeRequired` — 名字带 `Readiness` 前缀，实际是独立布尔事实，供 `verification_required` 使用，**不是**镜像字段。

**一个跨文件假阳性（绝不可删）：** `handle/sen_command_handlers.go` 中 `transitionOutcomeMap` 的 `"state": outcome.State`，属于 `sessionTransitionOutcome`（取值 `pending|verifying|resolved|dispatch_failed|unresolved`），与 `sessionRuntimeState.State` 只是同名，是 debugger handoff 的承重字段。

**两处不在本变更范围内的既有问题（只记录，不修）：** `recordWorkerBusyProbe` 缺失 `clearUnsafeIfBusyFalseLocked`（用户明确排除）；`enrichSessionStateFields` 覆盖 worker 侧 `execution_state`。

---

## 文件结构

| 文件 | 职责 | 本变更中的角色 |
|---|---|---|
| `handle/session_manager.go` | session 运行时状态与注册表 | 主战场：结构体、常量、快照、compat 函数 |
| `handle/session_manager_polling.go` | busy 轮询与探针记录 | 只删 `ReadinessState`/`State` 写入，函数本身保留 |
| `handle/worker_dispatch.go` | worker 派发与响应装配 | 派发门控改写 + `enrichSessionStateFields` copyKeys |
| `handle/element_handlers.go` | `check_gui_busy` 等只读工具 | 删 entry 与聚合的两个键 |
| `handle/worker_diagnostics_handlers.go` | worker 健康诊断 | 删 entry 的两个键 |

**不得改动：** `sessionDispatchBlockLocked`（真正的派发门控，不读任何待删字段）、`recordWorkerBusyProbe` 的函数体语义（LIVE 代码，被 `worker_dispatch.go` 的预检拒绝分支调用）。

---

### Task 1: 保行为改写（不删任何字段）

先做语义改写再删字段。反序会让「需语义改写的引用」和「纯机械删除的引用」混在同一批编译错误里，无法区分。

**Files:**
- Modify: `handle/session_manager.go`（`resolveTransitionAfterBusyLocked`、`registerExternallyObservedDebuggerExpectationLocked`）
- Modify: `handle/worker_dispatch.go`（派发门控 `sessionBlocked`）

**Interfaces:**
- Consumes: 无（首个任务）
- Produces: `ReadinessState` 在活代码中不再有行为读取点（余下两个读取点 `effectiveState`/`compatStateLocked` 由 Task 2 整体删除）；`dispatch_state` 不再有行为读取点

- [x] **Step 1: 改写 `resolveTransitionAfterBusyLocked` 的守卫**

`handle/session_manager.go`，`resolveTransitionAfterBusyLocked` 函数开头。改前：

```go
	st := m.sessionStates[sessionID]
	if st == nil || st.ReadinessState != readinessStateBusyFalse {
		return
	}
```

改后：

```go
	st := m.sessionStates[sessionID]
	if st == nil || !st.BusyKnown || st.Busy {
		return
	}
```

**等价性论证（强证据，已按控制流核验）：** 该函数只有一个调用点，位于 `recordWorkerBusyFinalLocked` 的 `if provedIdle` 分支内。`provedIdle` 来自 `workerBusyVerificationProvedIdle`，要求 `err == nil && Response.Success && busy_known == true && busy == false`。同一分支在调用前一行刚执行过 `recordWorkerBusyVerificationLocked`，该函数在这一路径上**原子地**写入 `Busy=false`、`BusyKnown=true`、`ReadinessState=busy_false`。因此进入本函数时三者必然一致，两种谓词形式取值相同。

注意此论证是**局部**的，不依赖全局配对不变式——这比 design doc 给出的理由更强。

- [x] **Step 2: 改写 `registerExternallyObservedDebuggerExpectationLocked` 的评分项**

`handle/session_manager.go`，该函数内的 source 打分循环。改前：

```go
		if st.ReadinessState == readinessStateBusyTrue {
			score += 2
		}
```

改后：

```go
		if st.BusyKnown && st.Busy {
			score += 2
		}
```

**这一处不是严格等价，是有意接受的行为变更。必须在 commit body 中记录。**

该函数遍历**全部** session 打分，因此依赖全局配对不变式，而该不变式有一个已核验的破例：`recordWorkerFinalLocked` 的前台写超时分支（`pending.ForegroundTimedOut && writeRequest && actionMayHaveDispatched`）设置 `BusyKnown = false` 却**不写** `ReadinessState`，也不改 `st.Busy`。于是「先被观测为 busy、随后前台写超时」的 session 会停在 `ReadinessState=busy_true, Busy=true, BusyKnown=false`：旧代码给 +2，改写后给 0。

接受理由：该分支同时设置 `ReadinessProbeRequired = true` 并清除 `BusyKnown`，语义上正是「busy 证据已过期、需重新探测」。写超时后不再采信陈旧 busy 证据更符合意图。实际影响有限——同一分支通过 `setExecutionStateLocked(executionStateDispatchedUnknown)` 已给该 session +4，仍是强候选；只在两个候选其余项完全打平时才可能改变选择。

- [x] **Step 2b: 改写 `pollInterval` 的 busy 判定（实施期新发现，design/tasks 均未列出）**

`handle/session_manager_polling.go`，`pollInterval` 函数。改前：

```go
		if st.ReadinessState == readinessStateBusyTrue {
			return 2 * time.Second
		}
```

改后：

```go
		if st.BusyKnown && st.Busy {
			return 2 * time.Second
		}
```

**这是 design doc 遗漏的第五个读取点。** design 3.1 声称 `ReadinessState` 只有四个读取点（932、1085、`effectiveState`、`compatStateLocked`），但 `pollInterval` 是第五个，且位于两个待删函数之外，不会随 Task 2 自动消失。若不在本任务改写，Task 3 删字段时会在此处产生一个无指引的编译错误。

**等价性论证（强证据，已按控制流核验）：** 唯一能产生 `ReadinessState=busy_true` 且 `BusyKnown=false` 的路径是 `recordWorkerFinalLocked` 的前台写超时分支，而该分支同时设置 `ReadinessProbeRequired = true` 与 `UnsafeUntilVerified = true`——两者都被本函数上一行（`st.UnsafeUntilVerified || st.ReadinessProbeRequired`）捕获并提前返回 2s。因此改写前后返回值恒等。

该函数控制 busy 轮询自适应频率（有 busy/unsafe 时 2s、全 idle 时 10s），是活代码。

- [x] **Step 3: 改写派发门控读取 `dispatch_state` 处**

`handle/worker_dispatch.go`，`sessionBlocked` 计算处。改前：

```go
		sessionBlocked := errors.As(err, &block) || stateFieldBool(state, "dispatch_state", dispatchStateRunning) || unsafeUntilVerified
```

改后：

```go
		sessionBlocked := errors.As(err, &block) || stateFieldBool(state, "transport_state", transportStateOccupied, transportStatePending) || unsafeUntilVerified
```

**这是本计划最高危的一步。** `stateFieldBool` 签名为 `func stateFieldBool(data map[string]interface{}, key string, values ...string) bool`，string 变参，可编译。

**逐字确认变参同时含 `transportStateOccupied` 与 `transportStatePending`。** 遗漏 `pending` 会使 pending 态不再触发 `sessionBlocked`，放宽派发门控，而 `go build`/`go vet` 都检不出。`transportStatePending` 是活取值。

等价性（强证据）：`setTransportStateLocked` 是 `DispatchState`/`Occupied` 的唯一写入者，映射为全量且无旁路——`occupied`/`pending` → `running`+`true`，其余 → `idle`+`false`。故 `dispatch_state == running` ⟺ `TransportState ∈ {occupied, pending}`。

此步骤**非装饰性**：Task 5 删除 `dispatch_state` 键后，若本调用未改写，`stateFieldBool` 会静默返回 false 并削弱门控。

- [x] **Step 4: 编译验证**

```bash
go build ./...
```

预期：通过。本任务不删任何字段，纯语义改写。

- [x] **Step 5: 提交**

```bash
git add handle/session_manager.go handle/worker_dispatch.go
git commit -m "refactor: 收敛 session 状态读取点为 BusyKnown/Busy 与 transport_state

- resolveTransitionAfterBusyLocked / registerExternallyObservedDebuggerExpectationLocked 改读 BusyKnown+Busy
- 派发门控改读 transport_state (occupied|pending)，为删除 dispatch_state 键做准备
- 已知行为变更：写超时后 ReadinessState 陈旧的 session 在 debugger source 打分中不再获得 +2；
  该分支已清除 BusyKnown 并置 ReadinessProbeRequired，不采信过期 busy 证据更符合意图"
```

---

### Task 2: 删 `State` 轴（连带 compat 函数）

必须先于 Task 3。`effectiveState`/`compatStateLocked` 既是 `ReadinessState` 的读取点、又是本任务的删除目标；反序会先改写两个即将消失的函数，做无用功。

**Files:**
- Modify: `handle/session_manager.go`（`sessionRuntimeState`、`KnownSessionInfo`、`listKnownSessions`、`snapshotLocked`、`sessionStateSnapshot`、`lifecycleEpochExhaustedBlockLocked`、`effectiveState`、`compatStateLocked`，及全部 `st.State =` 赋值）
- Modify: `handle/session_manager_polling.go`（`recordWorkerBusyProbe` 内的 `State` 赋值）
- Modify: `handle/element_handlers.go`
- Modify: `handle/worker_diagnostics_handlers.go`

**Interfaces:**
- Consumes: Task 1 已完成的读取点改写
- Produces: `state` 键从三个出口消失；`effectiveState`/`compatStateLocked` 不再存在，`ReadinessState` 读取点归零

- [x] **Step 1: 删 `sessionRuntimeState.State` 字段与全部赋值**

从 `sessionRuntimeState` 结构体删除 `State string` 字段，然后删除所有 `st.State = ...` 赋值。已知含两处字面量直写：`recordWorkerBusyVerificationLocked` 中的 `st.State = "busy"`，以及 retire 路径的 `st.State = "retired"`。另有多处形如 `st.State = st.compatStateLocked(now)`，以及 `recordWorkerFinalLocked` 写超时分支的 `st.State = actionStateUnsafeUntilVerified`（**注意：只删这一行赋值，`actionStateUnsafeUntilVerified` 常量本身保留**）。

`handle/session_manager_polling.go` 的 `recordWorkerBusyProbe` 中有 4 处 `st.State = ...`（三处 `compatStateLocked(now)` + 一处 `"busy"`），一并删除；**该函数其余语义与 `LastWaitState = "busy_probe_failed"` 诊断串保留**。

实际处数以编译器报错为准，不以任何预估计数为完成判据。

- [x] **Step 2: 删 `KnownSessionInfo.State` 与构造项**

`KnownSessionInfo` 结构体删除：

```go
	State                        string                 `json:"state"`
```

`listKnownSessions` 的构造删除对应行：

```go
			State:                        st.effectiveState(time.Now()),
```

- [x] **Step 3: 删 `snapshotLocked` 与 `sessionStateSnapshot` nil 分支的 `state` 键**

`snapshotLocked` 中删除局部变量与键：

```go
	state := st.effectiveState(now)
```
```go
		"state":                 state,
```

`snapshotLocked` 的 `now` 参数在 `state` 键删除后将变为未使用（其唯一用途是 `effectiveState(now)`）。**本步骤先不动签名**——`now` 在 Task 3/5 删除其余键前仍可能被其他行引用；到 Task 6 统一确认。若此时 `go build` 报 `now` 未使用，改为 `_ time.Time` 或删参数并同步更新调用点。

`sessionStateSnapshot` 的 nil 分支删除：

```go
			"state":                 "unknown",
```

- [x] **Step 4: 删 `lifecycleEpochExhaustedBlockLocked` 的字面量 `state` 键**

`handle/session_manager.go`，`lifecycleEpochExhaustedBlockLocked` 内联 map。改前：

```go
	state := map[string]interface{}{
		"session_id": sessionID,
		"state":      "unavailable",
		"error_code": "session_lifecycle_epoch_exhausted",
	}
```

改后：

```go
	state := map[string]interface{}{
		"session_id": sessionID,
		"error_code": "session_lifecycle_epoch_exhausted",
	}
```

**这是编译器不可见的 wire 出口。** 该处不读 `sessionRuntimeState`，删字段后编译器不会报错，但键仍会经 `sessionDispatchBlock.State` → 响应 `session_state` 出现在 wire 上，违反 spec。不可用语义已由同 map 的 `error_code` 表达。

- [x] **Step 5: 删两个 handler 的 `state` 键**

`handle/element_handlers.go` 的 `check_gui_busy all_sessions` entry 中删除：

```go
			"state":                 sess.State,
```

`handle/worker_diagnostics_handlers.go` entry 中删除：

```go
			"state":                 sess.State,
```

（design 阶段预扫遗漏了 worker_diagnostics 这一处，只列了它的 `readiness_state`。）

- [x] **Step 6: 删 `effectiveState` 与 `compatStateLocked`**

两个函数已无消费者（唯一消费者是 `KnownSessionInfo.State` 与 `snapshotLocked` 的 `state` 键，均已在前序步骤删除），整体删除。

删 `State` 字段后 `effectiveState` 末尾的 `return st.State` 兜底塌缩为 `return "unknown"`，此时它与 `compatStateLocked` 仅差一个 `routingStateRetired` 判断——两者都是删除目标，无需先合并。

- [x] **Step 7: 编译验证**

```bash
go build ./...
```

预期：通过。若报 `readinessState*` 常量未使用，说明 Task 3 的删除范围已被本任务提前触及，按编译器提示处理。

- [x] **Step 8: 提交**

```bash
git add handle/
git commit -m "refactor!: 删除 sessionRuntimeState.State 与 state wire key

BREAKING: MCP 响应不再包含 state 键，消费者改用 transport_state/execution_state/routing_state
- 删 State 字段、KnownSessionInfo.State、三个出口的 state 键
- 删已无消费者的 effectiveState / compatStateLocked
- 删 lifecycleEpochExhaustedBlockLocked 的字面量 state 键（编译器不可见出口）"
```

---

### Task 3: 删 `ReadinessState`

**Files:**
- Modify: `handle/session_manager.go`（结构体、常量、`KnownSessionInfo`、`listKnownSessions`、`snapshotLocked`、`sessionStateSnapshot`、全部写入点）
- Modify: `handle/session_manager_polling.go`（`recordWorkerBusyProbe` 内 4 处写入）
- Modify: `handle/element_handlers.go`（entry 键 + 聚合逻辑）
- Modify: `handle/worker_diagnostics_handlers.go`

**Interfaces:**
- Consumes: Task 1 的读取点改写、Task 2 删除的两个 compat 函数
- Produces: `readiness_state` 键从三个出口消失；`Busy`+`BusyKnown` 成为 busy 事实的唯一存储

- [x] **Step 1: 删字段与 json tag**

`sessionRuntimeState` 删 `ReadinessState string`。`KnownSessionInfo` 删：

```go
	ReadinessState               string                 `json:"readiness_state"`
```

`listKnownSessions` 构造删：

```go
			ReadinessState:               firstNonEmpty(st.ReadinessState, readinessStateBusyUnknown),
```

- [x] **Step 2: 删全部写入点**

`handle/session_manager.go` 中删除所有 `st.ReadinessState = ...` 与结构体字面量中的 `ReadinessState:` 初始化。**删除写入时不要连带删除同一分支内相邻的 `st.BusyKnown` / `st.Busy` 赋值**——那些是保留的事实源。

例如 `registerSession` 的 metadata 分支，改前：

```go
		if busy, ok := metadata["busy"].(bool); ok {
			st.Busy = busy
			st.BusyKnown = true
			if busy {
				st.ReadinessState = readinessStateBusyTrue
			} else {
				st.ReadinessState = readinessStateBusyFalse
			}
		}
```

改后：

```go
		if busy, ok := metadata["busy"].(bool); ok {
			st.Busy = busy
			st.BusyKnown = true
		}
```

`recordWorkerBusyVerificationLocked` 的 `busy == false` 分支须保留 `clearUnsafeIfBusyFalseLocked` 调用；`verify_debugger_session` 分支同理。

`handle/session_manager_polling.go` 的 `recordWorkerBusyProbe` 删 4 处 `ReadinessState` 写入（含 `st.ReadinessState = st.LastWaitState` 这一任意串写入，以及 `"busy_probe_failed"`/`"busy_true"`/`"busy_false"` 三处字面量）。**保留 `st.LastWaitState = "busy_probe_failed"` 诊断串、`ReadinessProbeRequired` 的全部赋值、以及函数末尾 `if !st.UnsafeUntilVerified && !st.DeleteAfterFinal` 的探针清除逻辑。**

- [x] **Step 3: 删三个常量**

```go
	readinessStateBusyFalse   = "busy_false"
	readinessStateBusyTrue    = "busy_true"
	readinessStateBusyUnknown = "busy_unknown"
```

- [x] **Step 4: 删两个快照出口的键**

`snapshotLocked` 删局部变量与键：

```go
	readinessState := firstNonEmpty(st.ReadinessState, readinessStateBusyUnknown)
```
```go
		"readiness_state":       readinessState,
```

`sessionStateSnapshot` nil 分支删：

```go
			"readiness_state":       readinessStateBusyUnknown,
```

- [x] **Step 5: 改 `element_handlers.go` 的 entry 与聚合**

entry 中删：

```go
			"readiness_state":       sess.ReadinessState,
```

聚合处删除整段计算与结果键。改前：

```go
	readinessState := readinessStateBusyUnknown
	if allBusyKnown {
		readinessState = readinessStateBusyFalse
		if anyBusy {
			readinessState = readinessStateBusyTrue
		}
	}
	result := map[string]interface{}{
		"busy_known":          allBusyKnown,
		"readiness_state":     readinessState,
```

改后：

```go
	result := map[string]interface{}{
		"busy_known":          allBusyKnown,
```

**保留 `allBusyKnown` 与 `anyBusy` 的计算**——`allBusyKnown` 仍用于 `busy_known` 结果键。若删除聚合后 `anyBusy` 变为未使用，编译器会报错：此时检查 result 中是否应补出 `"busy": anyBusy`（`allBusyKnown` 为真时才有意义），或删除 `anyBusy` 累加。**按 spec 的 `check_gui_busy all_sessions` 场景决定，不要凭直觉二选一。**

- [x] **Step 6: 删 `worker_diagnostics_handlers.go` 的键**

```go
			"readiness_state":       sess.ReadinessState,
```

- [x] **Step 7: 确认未误删 `ReadinessProbeRequired`**

```bash
grep -n "ReadinessProbeRequired" handle/*.go
```

预期：仍有多处（写入点 + `snapshotLocked` 的 `verification_required` 与 `readiness_probe_required`）。该字段是独立布尔事实，同族名但非镜像字段。

- [x] **Step 8: 编译验证**

```bash
go build ./...
```

- [x] **Step 9: 提交**

```bash
git add handle/
git commit -m "refactor!: 删除 ReadinessState 与 readiness_state wire key

BREAKING: MCP 响应不再包含 readiness_state（含 check_gui_busy 的聚合项），
消费者改用 busy + busy_known 三态
- busy 事实收敛到 Busy+BusyKnown 单一存储
- 保留 ReadinessProbeRequired（独立事实，非镜像）与 recordWorkerBusyProbe 语义"
```

---

### Task 4: 删 `ActionState`

**Files:**
- Modify: `handle/session_manager.go`（结构体、常量、`setExecutionStateLocked`、直写点、两个快照出口）
- Modify: `handle/worker_dispatch.go`（`enrichSessionStateFields` copyKeys 中的 `action_state`）

**Interfaces:**
- Consumes: Task 2/3 已清理的快照出口
- Produces: `action_state` 键消失；`ExecutionState` 取值集合**不变**

- [x] **Step 1: 删字段**

`sessionRuntimeState` 删 `ActionState string`。

- [x] **Step 2: 简化 `setExecutionStateLocked`**

改前：

```go
func (st *sessionRuntimeState) setExecutionStateLocked(state string) {
	if st == nil {
		return
	}
	st.ExecutionState = state
	switch state {
	case executionStateDispatchedUnknown:
		st.ActionState = actionStateDispatchedUnknown
	case executionStateCompleted:
		st.ActionState = actionStateCompleted
	}
}
```

改后：

```go
func (st *sessionRuntimeState) setExecutionStateLocked(state string) {
	if st == nil {
		return
	}
	st.ExecutionState = state
}
```

- [x] **Step 3: 删全部直写点**

删除所有 `st.ActionState = ...`（含多处 `actionStateFailedBeforeDispatch` 与 `source.ActionState = actionStateDispatchedUnknown`）。**同一分支内的 `setExecutionStateLocked(...)` 调用必须保留**——那是保留轴的写入。

例如：

```go
				case pending.ForegroundTimedOut && !actionMayHaveDispatched:
					st.ActionState = actionStateFailedBeforeDispatch
					st.setExecutionStateLocked(executionStateNone)
```

改为：

```go
				case pending.ForegroundTimedOut && !actionMayHaveDispatched:
					st.setExecutionStateLocked(executionStateNone)
```

处数以编译器报错为准。

- [x] **Step 4: 删四个常量，保留第五个**

删除：

```go
	actionStateNone                 = "none"
	actionStateCompleted            = "completed"
	actionStateFailedBeforeDispatch = "failed_before_dispatch"
	actionStateDispatchedUnknown    = "dispatched_unknown"
```

**保留：**

```go
	actionStateUnsafeUntilVerified  = "unsafe_until_verified"
```

该常量是 `WaitState`/`ErrorCode` 的字面值来源（`sessionDispatchBlockLocked`、`markSessionUnsafeLocked`），误删会改变对外 `wait_state`/`error_code` 取值。

- [x] **Step 5: 删两个快照出口的键**

`snapshotLocked` 删局部变量与键：

```go
	actionState := firstNonEmpty(st.ActionState, actionStateNone)
```
```go
		"action_state":          actionState,
```

`sessionStateSnapshot` nil 分支删：

```go
			"action_state":          actionStateNone,
```

- [x] **Step 6: 从 copyKeys 删 `action_state`**

`handle/worker_dispatch.go` 的 `enrichSessionStateFields`，从 `copyKeys` 切片删除 `"action_state"` 条目。（`dispatch_state`/`readiness_state` 留到 Task 5 一并处理，或此处一次删完三个——两种都可，但**必须确认 `execution_state` 仍在 copyKeys 中**。）

- [x] **Step 7: 确认 `ExecutionState` 取值集合未变**

```bash
grep -n "executionState" handle/session_manager.go | head -20
```

预期：7 个 `executionState*` 常量全部保留，**未新增 `failed_before_dispatch`**。按修订后的 D2，「动作在派发前失败」由 `wait_state`/`error_code` 承载，不进 `execution_state`。

- [x] **Step 8: 编译验证**

```bash
go build ./...
```

- [x] **Step 9: 提交**

```bash
git add handle/
git commit -m "refactor!: 删除 ActionState 与 action_state wire key

BREAKING: MCP 响应不再包含 action_state。该字段无行为读取点，
'动作未派发' 语义由 wait_state/error_code 承载（spec 已同步修订）
- 保留 actionStateUnsafeUntilVerified：它是 wait_state/error_code 的字面值来源
- ExecutionState 取值集合不变"
```

---

### Task 5: 删 `DispatchState` 与 `Occupied`

两者由 `setTransportStateLocked` 同一 switch 写入，同生共死，合并为一个任务。

**Files:**
- Modify: `handle/session_manager.go`（结构体、常量、`setTransportStateLocked`、`snapshotLocked`、`sessionStateSnapshot`）
- Modify: `handle/worker_dispatch.go`（`enrichSessionStateFields` copyKeys 余下两键）

**Interfaces:**
- Consumes: Task 1 Step 3 已把派发门控改读 `transport_state`
- Produces: `dispatch_state` 与 `occupied` 键消失；`TransportState` 成为传输占用的唯一存储

- [x] **Step 1: 删两个字段**

`sessionRuntimeState` 删 `DispatchState string` 与 `Occupied bool`。

- [x] **Step 2: 简化 `setTransportStateLocked`**

改前：

```go
func (st *sessionRuntimeState) setTransportStateLocked(state string) {
	if st == nil {
		return
	}
	st.TransportState = state
	switch state {
	case transportStateOccupied, transportStatePending:
		st.DispatchState = dispatchStateRunning
		st.Occupied = true
	default:
		st.DispatchState = dispatchStateIdle
		st.Occupied = false
	}
}
```

改后：

```go
func (st *sessionRuntimeState) setTransportStateLocked(state string) {
	if st == nil {
		return
	}
	st.TransportState = state
}
```

- [x] **Step 3: 删两个常量**

```go
	dispatchStateIdle    = "idle"
	dispatchStateRunning = "running"
```

- [x] **Step 4: 删快照出口的 `dispatch_state` 与 `occupied`**

`snapshotLocked` 删局部变量与键：

```go
	dispatchState := firstNonEmpty(st.DispatchState, dispatchStateIdle)
```
```go
		"dispatch_state":        dispatchState,
```

并删除整个 `occupied` 条件块：

```go
	if st.Pending != nil || dispatchState == dispatchStateRunning || st.Occupied {
		out["occupied"] = true
	}
```

**必须记录的语义损失：** `occupied` 键**不是** `st.Occupied` 的纯镜像，它是 `st.Pending != nil || dispatchState == running || st.Occupied` 三者的析取。删除该键同时丢掉了「有在飞 pending」这一信号。消费者可从保留的 `transport_state`（`occupied`/`pending`）加上仍然发出的 `pending` 对象重建等价信息——`snapshotLocked` 的 `if st.Pending != nil` 块继续输出完整 `pending` 映射。此结论须写入 commit body 与 handoff。

`sessionStateSnapshot` nil 分支删：

```go
			"dispatch_state":        dispatchStateIdle,
```

（nil 分支原本不输出 `occupied`，无需处理。）

- [x] **Step 5: 从 copyKeys 删余下两键**

`enrichSessionStateFields` 的 `copyKeys` 删除 `"dispatch_state"` 与 `"readiness_state"`（若 Task 4 Step 6 已一并删除则跳过）。改完后 copyKeys 应为：

```go
	copyKeys := []string{
		"lifecycle_epoch",
		"busy_known",
		"busy",
		"transport_state",
		"execution_state",
		"routing_state",
		"unsafe_until_verified",
		"verification_required",
		"readiness_probe_required",
		"pending",
		"transition",
	}
```

`copyKeys` 中不含 `occupied`（原本就没有），无需处理。

- [x] **Step 6: 处理 `snapshotLocked` 的 `now` 参数**

此时 `now` 的最后一个用途（`effectiveState(now)`）已在 Task 2 消失。检查函数体内是否仍有 `now` 引用（如 `UpdatedAt` 格式化用的是 `st.UpdatedAt`，非 `now`）。若编译器报未使用，改签名为：

```go
func (st *sessionRuntimeState) snapshotLocked(_ time.Time) map[string]interface{} {
```

保留参数位可避免改动全部调用点。若选择彻底删参，须同步更新 `sessionStateSnapshot` 等调用点。

- [x] **Step 7: 编译验证**

```bash
go build ./...
```

- [x] **Step 8: 提交**

```bash
git add handle/
git commit -m "refactor!: 删除 DispatchState/Occupied 与 dispatch_state/occupied wire key

BREAKING: MCP 响应不再包含 dispatch_state 与 occupied
- 传输占用收敛到 TransportState 单一存储
- 语义损失：occupied 原为 (Pending!=nil || running || Occupied) 的析取，
  其中'有在飞 pending'信号需由消费者从 transport_state + pending 对象重建"
```

---

### Task 6: 验收

前五个任务只保证编译干净。本任务处理「编译干净但仍违反 spec」的风险面——这是本变更唯一无法靠编译器兜底的部分。

**Files:**
- 只读核验，不改源码（除核验发现残留时的修补）

**Interfaces:**
- Consumes: Task 1–5 的全部改动
- Produces: 门禁证据 + handoff 记录

- [x] **Step 1: 零残留核验（编译器为主，grep 为辅）**

```bash
go build ./... && grep -rn "DispatchState\|\.Occupied\|ActionState\|ReadinessState" handle/ --include="*.go"
```

预期输出**仅**两类例外：
- `actionStateUnsafeUntilVerified` 常量定义与其使用点
- `ReadinessProbeRequired` 字段定义与其使用点

其余任何命中都是残留。另确认 `effectiveState` 与 `compatStateLocked` 已不存在：

```bash
grep -rn "effectiveState\|compatStateLocked" handle/ --include="*.go"
```

预期：无输出。

- [x] **Step 2: wire 出口完备性核验（本任务核心）**

按**键名字面量**全仓搜索，确认没有 handler 自行构造 map 时直写这些键。该情形能编译通过但违反 spec。

```bash
grep -rn '"state"\|"readiness_state"\|"action_state"\|"dispatch_state"\|"occupied"' --include="*.go" .
```

**已知假阳性，必须排除且不得删除：** `handle/sen_command_handlers.go` 的 `transitionOutcomeMap` 中 `"state": outcome.State`。那是 `sessionTransitionOutcome.State`（取值 `pending|verifying|resolved|dispatch_failed|unresolved`，transition 状态机），与 `sessionRuntimeState.State` 只是同名；删它会破坏 `session_transition` 对外结构与 debugger handoff。

注意搜索范围为**全仓**，不限 `handle/`——design 阶段预扫既未覆盖 `"occupied"` 键，也未扫 `handle/` 之外，本步骤须补齐。`logs/audit-results/*.json` 的命中是历史响应快照，非代码，忽略。

- [x] **Step 3: 确认 `sessionDispatchBlockLocked` 未被改动**

```bash
git diff e99554e32e3f4ed4eab932e9c23de183422c8811 -- handle/session_manager.go | grep -c "sessionDispatchBlockLocked"
```

该函数是真正的派发门控，读 `Retired`/`DeleteAfterFinal`/`BusyProbeRequestID`/`DebuggerVerifyInFlight`/`Pending`/`TransportState`/`ExecutionState`/`RoutingState`/`UnsafeUntilVerified`，不读任何被删字段。本变更不应触碰它。若 diff 中出现该函数体改动，回退该部分。

同样确认 `recordWorkerBusyProbe` 仍存在且语义未变（仅删除了其中的 `ReadinessState`/`State` 写入）。

- [x] **Step 4: 门禁**

```bash
go build ./... && go fmt ./... && go vet ./...
```

三者全通过。`go fmt` 若产生改动，一并提交。本项目禁新增测试文件，无测试环节。

- [x] **Step 5: 逐条对齐 spec**

打开 `docs/openspec/changes/simplify-session-state-mirrors/specs/session-state-reporting/spec.md`，逐条走查全部场景，含本阶段 Spec Patch 后的「动作在派发前失败」新表述（由 `wait_state`/`error_code` 承载）。

确认三个出口（`KnownSessionInfo` / `snapshotLocked` 系 / `enrichSessionStateFields`）的键集合与 spec 一致，且以下键仍在：

```
transport_state  execution_state  routing_state
busy  busy_known  unsafe_until_verified
last_wait_state  last_error_code  verification_required  readiness_probe_required
```

- [x] **Step 6: 把移交观察写入 handoff**

在 change 的 handoff 记录中写入四项（前三项来自 design D6 与预扫，第四项是本次实施新发现）：

1. `enrichSessionStateFields` 把 coordinator 的 `execution_state` 拷入响应，可能覆盖 worker 侧 debugger 语义（`exited`/`debugger_ready`）。本变更仅确认未加重：删除的三键均非 `execution_state`，覆盖面不变。
2. `recordWorkerBusyProbe` 与 `recordWorkerBusyVerificationLocked` 在 `busy=false` 时的不对称（前者不调 `clearUnsafeIfBusyFalseLocked`）。design D6 判定可辩护：该函数仅在探针被判不可信的分支被调用，用被拒证据解除写超时保护会削弱独占保护。用户明确排除本次修复。
3. `logStaleSessionWrite` 疑似把 `callback` 当 `session_id` 记日志。仅影响日志，需独立核验——本会话检索输出不可靠，该疑点未确证。
4. **新增：** `recordWorkerFinalLocked` 的前台写超时分支设 `BusyKnown=false` 但不写 `Busy`，使 `Busy` 保留过期值。本变更已消除该不一致对 `ReadinessState` 的影响，但 `Busy` 自身的过期值仍存在——任何新增的 `st.Busy` 读取点都必须先查 `BusyKnown`。

- [x] **Step 7: 记录真机待验债务**

三个出口在真实 SAP 环境下的实际响应形状未验证。门禁只覆盖编译与静态检查，无法覆盖 wire 形状。按本仓库既有同类债务方式记录（参见 `pipe-dispatch 运行时验收待跑`、`pipe 精简真机待验` 两条既有记录）。

- [x] **Step 8: 记录构建证据并提交**

```bash
comet state record-check simplify-session-state-mirrors build --command "go build ./... && go fmt ./... && go vet ./..." --exit-code 0
git add handle/ docs/
git commit -m "chore: 完成 session 状态镜像收敛的零残留与 wire 出口核验"
```

---

## Self-Review

**1. Spec coverage.** tasks.md 的 6 组 39 项全部落入 Task 1–6：组 1→Task 1、组 2→Task 2、组 3→Task 3、组 4→Task 4、组 5→Task 5、组 6→Task 6。design.md 的五阶段与本计划六任务的差异仅在于 design 把 `ActionState`/`DispatchState`/`Occupied` 合为一阶段，本计划按 tasks.md 拆为 Task 4/5——每个任务仍以 `go build` 独立收口，未违反顺序约束。

**2. 顺序约束覆盖。** design 的两条约束均已写入任务描述：Task 1 必须最先（保行为改写与机械删除分离）；Task 2 必须先于 Task 3（compat 函数既是读取点又是删除目标）。

**3. 与 design.md 的一处偏离（已在 Task 1 Step 2 显式记录）。** design 3.1 声称四个 `ReadinessState` 读取点的改写都是等价的。按控制流核验后：site 932 等价且理由比 design 更强（局部原子写入，不依赖全局不变式）；site 1085 **不等价**，因为写超时分支破坏全局配对不变式。已按「有意接受的行为变更」处理并要求写入 commit body，而非当作等价改写。

**4. 计数类结论一律不作完成判据。** design 第 1 节已标注 `st.State` 约 20 处等计数为弱证据。本计划所有删除步骤均写明「处数以编译器报错为准」。

**5. 类型一致性。** `stateFieldBool` 的 string 变参签名已核实，Task 1 Step 3 的两值调用可编译。`snapshotLocked` 的 `now` 参数生命周期跨 Task 2/5，已在两处分别写明处理方式，不会出现悬空引用。
