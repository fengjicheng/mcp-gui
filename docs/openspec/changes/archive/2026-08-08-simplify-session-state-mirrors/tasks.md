> 行号均为改动前锚点，随编辑推移会漂移；定位以符号名为准。
> 阶段顺序有约束（见 design.md D4）：`State` 轴必须先于 `ReadinessState` 删除。
> 每个阶段结束时代码树必须可编译，`go build ./...` 是每阶段的独立验收手段。

## 1. 保行为改写（不删任何字段）

- [x] 1.1 改写两个**存活**的 `ReadinessState` 行为读取点为读 `BusyKnown` / `Busy`：`resolveTransitionAfterBusyLocked`（session_manager.go:932，`!= readinessStateBusyFalse` → `!st.BusyKnown || st.Busy`）与 `registerExternallyObservedDebuggerExpectationLocked`（:1085，`== readinessStateBusyTrue` → `st.BusyKnown && st.Busy`）。另两个读取点（`effectiveState` / `compatStateLocked`）随阶段 2 整体删除，不在此改写
- [x] 1.1b **实施期新发现（design 与本清单均遗漏）**：存在**第五个** `ReadinessState` 行为读取点 `pollInterval`（session_manager_polling.go:93），控制 busy 轮询 2s/10s 自适应频率。它不在阶段 2 的删除目标内，若不改写，阶段 3 会撞上无指引的编译错误。已改为 `st.BusyKnown && st.Busy`。等价性（强证据）：唯一能产生 `ReadinessState=busy_true` 且 `BusyKnown=false` 的路径是前台写超时分支，该分支同时置 `ReadinessProbeRequired=true` 与 `UnsafeUntilVerified=true`，二者已被同函数 :90 的前一个判断捕获并提前返回 2s，故两种写法结果相同
- [x] 1.2 D5：`worker_dispatch.go:79` 改为 `stateFieldBool(state, "transport_state", transportStateOccupied, transportStatePending)`。**逐字确认变参同时含 `occupied` 与 `pending`**——遗漏 `pending` 会放宽派发门控，且 build/vet 检不出。已逐字核验两个取值均在位
- [x] 1.3 `go build ./...` 通过，确认保行为改写未破坏编译

## 2. 删 `State` 轴（连带 compat 函数与另两个 ReadinessState 读取点）

- [x] 2.1 `sessionRuntimeState` 删 `State` 字段；删约 20 处 `st.State = ...` 赋值，含 `"busy"`（:1838）与 `"retired"`（:2337）两处字面量直写。实际处数以编译器报错为准，不以此估值为准
- [x] 2.2 `KnownSessionInfo` 删 `State` 字段及 `json:"state"` tag，修正 `listKnownSessions`（:415-440）构造
- [x] 2.3 `snapshotLocked`（:2570-2597）与 `sessionStateSnapshot` nil 分支（:1858-1869）删 `state` 键
- [x] 2.4 `element_handlers.go:768` 删 entry 的 `state`
- [x] 2.5 `worker_diagnostics_handlers.go:50` 删 entry 的 `state`（design 阶段预扫补入；原清单只列了 :51 的 `readiness_state`）
- [x] 2.6 `lifecycleEpochExhaustedBlockLocked`（session_manager.go:2284）删 `"state": "unavailable"` 字面量键。**该处不读 `sessionRuntimeState`，删字段后编译器不会报错，但键仍随 `sessionDispatchBlock.State` → 响应 `session_state` 出现在 wire 上，违反 spec**。不可用语义已由同 map 的 `error_code: session_lifecycle_epoch_exhausted` 表达
- [x] 2.7 删已无消费者的 `effectiveState`（:2539-2563）与 `compatStateLocked`（:2735-2756）
- [x] 2.8 `go build ./...` 通过

## 3. 删 `ReadinessState`

- [x] 3.1 `sessionRuntimeState` 与 `KnownSessionInfo` 删 `ReadinessState` 字段及 `json:"readiness_state"` tag，修正 `listKnownSessions` 构造
- [x] 3.2 删全部 `ReadinessState` 写入点（session_manager.go 约 17 处；session_manager_polling.go 的 :262/:271/:279/:283 —— **`recordWorkerBusyProbe` 函数本身保留，只删其中的 `ReadinessState` 写入**，:260 的 `LastWaitState = "busy_probe_failed"` 诊断串保留）
- [x] 3.3 删 `readinessStateBusyTrue` / `readinessStateBusyFalse` / `readinessStateBusyUnknown` 常量
- [x] 3.4 `snapshotLocked` 与 `sessionStateSnapshot` nil 分支删 `readiness_state` 键。**实施补充**：`readiness_state` 实际有**第三个**出口——`worker_dispatch.go` 的 `enrichSessionStateFields` copyKeys（原清单把该项整体归到组 5）。该项在本组一并删除，否则组 3 结束时 spec 禁止的键名仍留在源码中
- [x] 3.5 `element_handlers.go`：删 entry 的 `readiness_state`（:761）与聚合 `readiness_state`（:806-815），保留 `allBusyKnown` / `anyBusy` 算出的 `busy_known` / `busy`。**实施修正**：预扫所述的「聚合 readiness_state（:806-815）」实为一段 `readinessState` 局部计算 + 一个 result 键；而 spec 要求的条件 `busy` 键（`if allBusyKnown { result["busy"] = anyBusy }`）**改动前已存在**，无需新增，故本项只是删除该局部计算与键，`anyBusy`/`allBusyKnown` 均仍被该既有条件块消费，不产生未使用变量
- [x] 3.6 `worker_diagnostics_handlers.go:51` 删 `readiness_state`
- [x] 3.7 **不要误删 `ReadinessProbeRequired`**——同族名但非镜像字段，是独立事实，须保留
- [x] 3.8 `go build ./...` 通过

## 4. 删 `ActionState`

- [x] 4.1 `sessionRuntimeState` 删 `ActionState` 字段
- [x] 4.2 删 `setExecutionStateLocked`（:2520-2531）中的派生 switch，简化为只赋 `ExecutionState`
- [x] 4.3 删 5 处 `failed_before_dispatch` 直写（:1540 / :1544 / :1573 / :1578 / :2472）与 :661 的 `dispatched_unknown` 直写
- [x] 4.4 删 `actionStateNone` / `actionStateCompleted` / `actionStateFailedBeforeDispatch` / `actionStateDispatchedUnknown` 常量。**`actionStateUnsafeUntilVerified` 必须保留**——它是 `WaitState` / `ErrorCode` 的字面值来源（`sessionDispatchBlockLocked:2431-2432`、`markSessionUnsafeLocked:2500`），误删会改变对外 `wait_state` / `error_code` 取值
- [x] 4.4b **实施发现：计划的 4.4 指令有误，未按字面执行**。4.4 要求删四个常量，实际只删了三个——`actionStateDispatchedUnknown` 是第二个同类命名陷阱：它的 7 处引用里只有 2 处是 `ActionState` 赋值，另 5 处是对外 wire 值来源（`session_manager.go:1401/1402` → `last_wait_state`/`last_error_code`；`:2442` → `last_error_code`；`worker_dispatch.go:681/682` → `wait_state`/`error_code`）。与 `actionStateUnsafeUntilVerified` 结构完全相同，按 4.4 自身的逻辑必须保留。design 文档只识别了一个陷阱、漏掉了它的孪生。删它会改变 5 处对外 `wait_state`/`error_code` 取值（编译器会报未定义，不是静默失败）。另注：它与 `executionStateDispatchedUnknown` 字面值相同，可考虑后续统一为 `waitStateDispatchedUnknown`，但那超出本 change 范围
- [x] 4.5 `snapshotLocked` 与 `sessionStateSnapshot` nil 分支删 `action_state` 键
- [x] 4.6 **确认 `ExecutionState` 取值集合未变**——按修订后 D2，不新增 `failed_before_dispatch`
- [x] 4.7 `go build ./...` 通过

## 5. 删 `DispatchState` 与 `Occupied`

- [x] 5.1 `sessionRuntimeState` 删 `DispatchState` 与 `Occupied` 字段
- [x] 5.2 `setTransportStateLocked`（:2505-2518）简化为只赋 `TransportState`，删整个 switch
- [x] 5.3 删 `dispatchStateIdle` / `dispatchStateRunning` 常量
- [x] 5.4 `snapshotLocked` 删 `dispatch_state` / `occupied` 键及局部变量 `dispatchState`；`sessionStateSnapshot` nil 分支删 `dispatch_state`
- [x] 5.5 `enrichSessionStateFields`（worker_dispatch.go:768-783）从 copyKeys 删 `dispatch_state` / `readiness_state` / `action_state`
- [x] 5.6 `go build ./...` 通过
- [x] 5.7 **实施新发现（第三个同族命名陷阱，不得误删）**：`worker_dispatch.go:672/721` 的 `timeoutSAPActionDispatchState` 含子串 `DispatchState`，但它是 SAP 动作派发追踪函数，与 `sessionRuntimeState.DispatchState` 无关。另 `element_handlers.go` 的 `com_thread_occupied` 含子串 `occupied`，同样与被删 wire key 无关，均须保留
- [x] 5.8 Step 6 `now` 参数处置：`snapshotLocked` 体内 `now` 用量归零（唯一用途 `effectiveState(now)` 已随组 2 消失），签名改为 `_ time.Time` 保留参数位，避免改动全部调用点

## 6. 验收

- [x] 6.1 零残留核验（以**编译器**为主、grep 为辅）：`DispatchState` / `Occupied` / `ActionState` / `ReadinessState` / `sessionRuntimeState.State` 在 `handle/` 下无残留。预期例外仅两个：`actionStateUnsafeUntilVerified` 常量、`ReadinessProbeRequired` 字段
- [x] 6.2 **wire 出口完备性核验**：全 `handle/` 搜字面量键 `"state"` / `"readiness_state"` / `"action_state"` / `"dispatch_state"` / `"occupied"`，确认没有 handler 自行构造 map 时直写这些键（该情形能编译通过但违反 spec，是本 change 唯一"编译干净仍失败"的风险面）。**已知假阳性，必须排除不得删**：`sen_command_handlers.go:178` 的 `"state": outcome.State` —— 那是 `transitionOutcomeMap` 内的 `sessionTransitionOutcome.State`（取值 `pending|verifying|resolved|dispatch_failed|unresolved`，transition 状态机），与 `sessionRuntimeState.State` 只是同名，删它会破坏 `session_transition` 对外结构。design 阶段预扫已确认此判定；另注：预扫未覆盖 `"occupied"` 键，也未扫 `handle/` 之外，本任务须补齐。**组 2 实施时新发现第二个假阳性，同样不得删**：`debugger_snapshot_worker.go:505` 的 `{name: "state", tokens: [...]}`，那是 debugger 字段名启发式匹配表，与 `sessionRuntimeState` 无关
- [x] 6.3 确认 `sessionDispatchBlockLocked` 未被改动——它是真正的派发门控，本 change 不应触碰
- [x] 6.4 门禁：`go build ./...`、`go fmt ./...`、`go vet ./...` 全通过（本项目禁新增测试文件）
- [x] 6.5 逐条对齐 `specs/session-state-reporting/spec.md` 的全部场景（含本阶段 Spec Patch 后的「动作在派发前失败」新表述），确认三个出口键集合与 spec 一致，且 `transport_state` / `execution_state` / `routing_state` / `busy` / `busy_known` / `unsafe_until_verified` / `last_wait_state` 仍在
- [x] 6.6 把三项移交观察写入 change handoff：`enrichSessionStateFields` 覆盖 worker 侧 `execution_state` 的既有隐患；`recordWorkerBusyProbe` 与 `recordWorkerBusyVerificationLocked` 在 `busy=false` 时的不对称（design D6 判定为可辩护，不修）；`logStaleSessionWrite` 疑似把 `callback` 当 `session_id` 记日志
- [x] 6.7 把三个出口的响应形状真机 SAP 抽验标记为已知待验债务（门禁无法覆盖 wire 形状）
