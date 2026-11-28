## Context

动机见 `proposal.md` — Why。本节只记录约束设计的现状事实（均由实读 `handle/session_manager.go`、
`handle/session_manager_polling.go`、`handle/worker_dispatch.go`、`handle/element_handlers.go` 确认）：

- `sessionRuntimeState` 目前有 7 条并行状态轴：`State` / `TransportState` / `ExecutionState` /
  `RoutingState` / `DispatchState` / `ReadinessState` / `ActionState`，外加 `Busy` / `BusyKnown` /
  `Occupied` / `UnsafeUntilVerified` 等布尔位。
- `DispatchState` 与 `Occupied` 只在 `setTransportStateLocked`（session_manager.go:2505-2518）内被
  机械翻转，无任何独立写入点。
- `ReadinessState` **不是三值枚举**。活代码有两处把任意 wait-state 串写入它：
  `markSessionReadinessProbeFailed`（session_manager.go:2262）与 `recordWorkerBusyProbe`
  （session_manager_polling.go:262 / 271）。但存在不变式（两文件逐行配对已核）：
  `BusyKnown=true` ⟺ `ReadinessState ∈ {busy_true, busy_false}` 且与 `Busy` 一致；
  其余任意取值恒伴随 `BusyKnown=false`。
- `ReadinessState` 有 **4 个**行为读取点，全部只区分 `busy_true` / `busy_false` / 其余：
  `resolveTransitionAfterBusyLocked:932`、`registerExternallyObservedDebuggerExpectationLocked:1085`、
  `effectiveState:2553-2556`、`compatStateLocked:2749-2753`。
- `State` 由 `compatStateLocked`（2735-2756）与 `effectiveState`（2539-2563）从其他轴重算，
  另有字面量直写（如 1838 `"busy"`、2337 `"retired"`）。
- `ActionState` **全仓无行为读取点**，唯一消费者是 `snapshotLocked` 的 `action_state` 键。
  `setExecutionStateLocked` 只映射 7 个执行态中的 2 个，`failed_before_dispatch` 由 5 处直写
  （1540 / 1544 / 1573 / 1578 / 2472）。
- `retry_safe` 由 transition expectation 推导（`executionWaitSnapshot`，1968-1974：
  `expectationState == transitionStateDispatchFailed || expectationResult == "action_not_dispatched"`），
  **与 `ActionState` 无关**。
- `sessionDispatchBlockLocked`（2373-2433）是真正的派发门控，只读 `Retired` / `DeleteAfterFinal` /
  `BusyProbeRequestID` / `DebuggerVerifyInFlight` / `Pending` / `TransportState` / `ExecutionState` /
  `RoutingState` / `UnsafeUntilVerified`，**不读任何待删字段**。
- `recordWorkerBusyProbe`（session_manager_polling.go:240-288）是**活代码**，由
  `worker_dispatch.go:219` 调用，且仅在 busy 预检被拒分支进入
  （worker_dispatch.go:206：`probeErr != nil || !Success || waitState != "busy_false"`）。
  它与兄弟函数 `recordWorkerBusyVerificationLocked`（1805-1846）存在两处分歧：
  (a) `busy=false` 时不调用 `clearUnsafeIfBusyFalseLocked`；(b) 用字符串字面量而非枚举常量。
- `actionStateUnsafeUntilVerified` 虽与 `ActionState` 同前缀，但被复用作 `WaitState` / `ErrorCode`
  的字面值来源（如 `sessionDispatchBlockLocked:2431-2432`、`markSessionUnsafeLocked:2500-2501`），
  **不随 `ActionState` 删除**。
- 状态经三个出口对外可见：`KnownSessionInfo` 的 JSON tag（246-270）、`snapshotLocked` /
  `sessionStateSnapshot` 的 map 键（1856-1880、2565-2610）、`enrichSessionStateFields`
  （worker_dispatch.go:764-789）的拷贝清单。`slimSessionResponse` 不过滤这些键，故它们原样出现在
  MCP 响应中。
- 存在一处行为读取（非纯展示）：`worker_dispatch.go:79` 用
  `stateFieldBool(state, "dispatch_state", dispatchStateRunning)` 参与 `sessionBlocked` 判定。
- 诊断细节独立于 `ReadinessState` 存在：`LastWaitState` / `LastErrorCode` 经 `snapshotLocked`
  的 `last_wait_state` / `last_error_code`（2648-2652）出 wire。

约束：本项目禁止新增测试文件，交付门禁为 `go build ./...` / `go fmt ./...` / `go vet ./...`
（CLAUDE.md — Verification）。

## Goals / Non-Goals

**Goals:**

- 让每个状态事实在内存中只有一个存储位置，消除“写入点必须记得同步 N 个镜像”这一类缺陷的
  结构性可能。
- 削减写入点数量：镜像字段消失后，`setTransportStateLocked` / `setExecutionStateLocked` 不再
  承担同步职责。
- 保持 COM 确实无法回答的三项事实不变：Busy 三态、`UnsafeUntilVerified`、
  `transitionExpectations` 握手。
- 保持**零运行时语义变更**：本 change 是纯结构收敛。

**Non-Goals（设计层边界，proposal 已列范围非目标，此处不重复）：**

- 不改变 busy 轮询频率、bypass 名单、独占恢复路径或 worker 生命周期逻辑。
- 不重命名保留字段，不调整 `transport_state` / `execution_state` / `routing_state` 的取值集合。
- 不改 `sessionDispatchBlockLocked`。
- 不修复 `enrichSessionStateFields` 既有覆盖隐患（见 Risks）。

## Decisions

### D1：删存储字段，同时删 wire 键，不在序列化边界重算

镜像字段有两种删法：(a) 删存储、在 `snapshotLocked` / `KnownSessionInfo` 构造处按纯函数重算，
wire 逐字节不变；(b) 删存储也删键。

选 (b)。理由：(a) 虽然零客户端影响，但把“派生关系”从写入点搬到序列化点，派生逻辑仍然存在，
未来仍可能与保留轴产生语义漂移；(b) 让这些概念在系统里彻底不存在，是结构性保证而非纪律性保证。
代价是 MCP 响应契约破坏，已在 proposal 标注 **BREAKING** 并由 `session-state-reporting` spec
固化新契约。

被移除键与替代读法的对应关系由 spec 的场景定义，实现须逐条对齐。

### D2：直接删 `ActionState`，**不**把 `failed_before_dispatch` 提升为 `ExecutionState` 取值

open 阶段曾主张“先提升再删”，理由是 `ActionState` 多携带的一位信息（`ExecutionState=none` 下
区分 `none` 与 `failed_before_dispatch`）是 `retry_safe` 的依据。**该论证已在 design 阶段证伪**：
`retry_safe` 由 transition expectation 推导（见 Context），与 `ActionState` 无关；
`ActionState` 全仓无行为读取点。那一位信息只在即将被删除的 `action_state` 键上可见。

方案：直接删除 `ActionState` 字段、`action_state` 键、5 处 `failed_before_dispatch` 直写，以及
`setExecutionStateLocked` 中的派生 switch。`ExecutionState` 取值集合保持不变。

“派发前失败”的对外表达不依赖 `action_state`：普通动作由 worker 直出的 `wait_state` /
`error_code` 表达（worker_dispatch.go:120-131；预检被拒路径 218-226 显式设置两者）；
执行类动作另有 `retry_safe=true` + `wait_state=action_not_dispatched`。

被否决的备选：向 `ExecutionState` 增加 `failed_before_dispatch` 取值——为一个无人读取的信息
扩大对外契约面，且 `debugger-lifecycle` spec 已约束该键。

**Spec Patch（本决策的必要伴随）**：open 阶段 spec 的 Requirement「动作未派发必须与结果未知可区分」
要求 `execution_state` 报告未派发取值，与本决策冲突。须把该 requirement 的「未派发」载体从
`execution_state` 改为 `wait_state` / `error_code`。该修改属实质性 requirement 变更、超出 Spec Patch
允许范围，已按 skill 规则作为设计发现回到 brainstorming 并获用户确认后执行。

### D3：`ReadinessState` 的 4 个行为读取点改读 `Busy` / `BusyKnown`

open 阶段称“两个读取点”且互为“双射”，两处表述都不准确（见 Context）。修正后的等价性论证不依赖
双射，而依赖不变式：

- `BusyKnown=true` ⟺ `ReadinessState ∈ {busy_true, busy_false}` 且与 `Busy` 一致
- 其余任意取值恒伴随 `BusyKnown=false`

4 个读取点都只区分 `busy_true` / `busy_false` / 其余，而“其余”恰好等于 `BusyKnown=false`，
故改读后判定结果不变。改写映射：

- `== readinessStateBusyTrue` → `st.BusyKnown && st.Busy`
- `== readinessStateBusyFalse` → `st.BusyKnown && !st.Busy`
- `!= readinessStateBusyFalse` → `!st.BusyKnown || st.Busy`

诊断信息不丢：任意 wait-state 串本就独立保存在 `LastWaitState`，经 `last_wait_state` 出 wire。

`element_handlers.go:806-815` 的全会话聚合 `readiness_state` 由 `allBusyKnown` / `anyBusy` 算出，
其信息已完整包含在同一响应的 `busy_known` / `busy` 中，故为纯键移除，不需要替代表达。

### D4：`State` 轴整体移除，`compatStateLocked` 与 `effectiveState` 随之退场

`State` 的全部取值都可由保留轴恢复：`retired` ← `Retired` / `TransportState`；
`occupied` ← `TransportState` + `Pending`；`unsafe_until_verified` ← 同名独立键；
`busy` / `ready` ← `Busy` + `BusyKnown`；`unknown` ← `BusyKnown=false`。

`compatStateLocked` 与 `effectiveState` 的唯一消费者是 `KnownSessionInfo.State` 与 `snapshotLocked`
的 `state` 键。两者移除后这两个函数成为死代码，须一并删除，否则本 change 制造新的孤儿函数债务
（该债务类型在本仓库已有先例记录）。约 20 处 `st.State = ...` 赋值同时消失。

**删除顺序约束**：`State` 轴必须先于 `ReadinessState` 删除。这两个 compat 函数既是 `ReadinessState`
的读取点、又将被整体删除；反序会为即将消失的代码做无用改写。

### D5：`worker_dispatch.go:79` 的行为判定改读 `transport_state`

`dispatch_state == running` 当且仅当 `TransportState ∈ {occupied, pending}`（由
`setTransportStateLocked` 的全量映射保证，`DispatchState` 无其他写入点）。`stateFieldBool` 支持
变参字符串匹配（worker_dispatch.go:840-863），故改写为：

```go
stateFieldBool(state, "transport_state", transportStateOccupied, transportStatePending)
```

`transportStatePending` 是活取值（polling.go:247 等多处匹配，经 `setTransportStateLocked` 写入），
不可省略。这是全部改动中唯一影响运行时行为分支的一处，须单列任务并逐字复核变参列表。

### D6：`recordWorkerBusyProbe` 保留不改，两处分歧只让 (b) 随字段删除自然消失

该函数是活代码，但仅在 busy 预检**被拒**分支进入（见 Context）。

- **(b) 字面量漂移**：262 / 271 / 279 / 283 的 `ReadinessState` 写入与 280 的 `State` 写入随字段
  删除一并消失，无需单独修补。仅保留 260 的诊断串 `LastWaitState = "busy_probe_failed"`。
- **(a) 不补 `clearUnsafeIfBusyFalseLocked`**：调用方在进入该函数前已判定探针不可信
  （waitState 不是 `busy_false`）。凭被拒证据清除 `UnsafeUntilVerified` 会解除写超时保护，
  削弱独占状态的安全属性。可信路径由 `recordWorkerBusyVerificationLocked:1842-1844` 单独处理。
  这是可辩护的不对称，不是缺陷；记入 handoff 供后续独立评估。

结论：本 change 保持纯结构收敛，零运行时语义变更。

## Risks / Trade-offs

- **[MCP 客户端仍读被删键]** → 属预期的破坏性变更。缓解：spec 逐键给出替代读法；
  `transport_state` / `execution_state` / `routing_state` / `busy` / `busy_known` /
  `unsafe_until_verified` / `last_wait_state` 全部保留，语义信息无净损失。
- **[D5 遗漏 `pending`，放宽派发门控]** → 本 change 最高风险，且 build/fmt/vet 检不出。
  缓解：单列任务，逐字确认变参同时含 `occupied` 与 `pending`。
- **[误删 `actionStateUnsafeUntilVerified`]** → 它是对外 `wait_state` / `error_code` 的字面值来源，
  误删会改变响应取值。缓解：删 `actionState*` 常量时按编译器提示逐个判定，该常量显式保留。
- **[D4 反序删除导致无用改写或误删仍被引用的分支]** → 缓解：遵守 D4 的删除顺序约束；
  先删字段与键让编译器暴露全部引用点，再删函数，不靠人工搜索判断。
- **[既有隐患：`enrichSessionStateFields` 把 coordinator 的 `execution_state` 拷入响应，
  可能覆盖 worker 侧 debugger 语义（`exited` / `debugger_ready`）]** → 本 change 不修复，
  但因要改该函数的 copyKeys，须在 build 阶段确认改动未加重该覆盖，并把发现记入 handoff。
- **[无自动化测试兜底]** → 项目禁新增测试文件。缓解：门禁为 build/fmt/vet；等价性依赖 D3 的
  不变式与 D5 的全量映射论证，而非运行时验证。分阶段实现、每阶段独立跑 `go build ./...`，
  使失败可定位到最小改动集合。真机 SAP 抽验列为已知待验债务（与本仓库既有同类债务处理方式一致）。
- **[观察项：`logStaleSessionWrite` 疑似把 `callback` 当 `session_id` 记日志]** → 仅影响日志、
  无行为影响；记入 handoff 供独立核验，本 change 不改。

## Migration Plan

状态全部为进程内内存态，无持久化、无库表、无跨版本状态文件，因此无数据迁移步骤。

部署即生效：coordinator 重启后新契约生效。回滚为 `git revert` 单次提交，无残留状态需清理。

MCP 客户端侧无强制迁移窗口——被删键消失后，读取方按 spec 给出的替代键读取即可；本仓库自身的
`README.md` / `SDK_README.md` 示例只出现 `execution_state`（保留键），无需同步改写。

## 移交观察（build 阶段实施记录）

以下为本 change **不处理**、但后续必须知晓的观察项。前三项来自 design D6 与预扫，其余为 build 阶段实施中新发现。实现层细节见 `docs/superpowers/specs/2026-08-08-simplify-session-state-mirrors-design.md` 第 9 节。

1. `enrichSessionStateFields` 把 coordinator 的 `execution_state` 拷入响应，可能覆盖 worker 侧 debugger 语义（`exited` / `debugger_ready`）。本 change 仅确认未加重：删除的三键均非 `execution_state`，覆盖面不变。
2. `recordWorkerBusyProbe` 与 `recordWorkerBusyVerificationLocked` 在 `busy=false` 时不对称（前者不调 `clearUnsafeIfBusyFalseLocked`）。D6 判定可辩护，用户明确排除本次修复。
3. `logStaleSessionWrite` 疑似把 `callback` 当 `session_id` 记日志。仅影响日志，需独立核验，本次未确证。
4. **`Busy` 在写超时后保留过期值。** `completeWorkerDispatch` 的前台写超时分支设 `BusyKnown=false` / `ReadinessProbeRequired=true`，但**不写** `st.Busy`。本 change 已消除该不一致对 `ReadinessState` 的影响，但 `st.Busy` 自身的过期值仍在。**任何新增的 `st.Busy` 读取点必须先查 `BusyKnown`。**
5. **`actionStateDispatchedUnknown` 是第二个命名陷阱。** 7 处引用中只有 2 处是 `ActionState` 赋值，其余 5 处是对外 `wait_state` / `error_code` 的字面值来源（`session_manager.go` 两处 + `worker_dispatch.go` 两处 + `:2442` 一处）。tasks.md 4.4 要求删除它是错的，已保留。它与 `actionStateUnsafeUntilVerified` 结构完全同类，design 只识别了后者。
6. **`timeoutSAPActionDispatchState` 是第三个命名陷阱。** 含子串 `DispatchState` 但与 `sessionRuntimeState.DispatchState` 无关，零残留核验须排除。
7. **design 漏列第五个 `ReadinessState` 读取点。** `session_manager_polling.go` 的 `pollInterval()` 控制轮询频率（2s/10s）。已在阶段 1 改写为 `st.BusyKnown && st.Busy`，等价——唯一能产生「`busy_true` 且 `BusyKnown=false`」的写超时分支同时设 `UnsafeUntilVerified` / `ReadinessProbeRequired`，被同函数前一个判断拦截。
8. **`registerExternallyObservedDebuggerExpectationLocked` 的改写不是等价。** 该函数遍历全部 session 打分，依赖全局配对不变式，而写超时分支破坏该不变式。「先被观测为 busy、随后前台写超时」的 session 旧代码给 +2、改写后给 0。已按有意接受的行为变更处理并记入 commit body：写超时后不采信过期 busy 证据更符合意图，且同一分支已通过 `dispatched_unknown` 给 +4，仅在其余项完全打平时才可能改变选择。
9. **`sessionStateSnapshot` nil 分支补出 `busy_known: false`。** base-ref 靠 `readiness_state: busy_unknown` 表达「busy 未知」，删键后该出口失去全部 busy 三态信号，而 `enrichSessionStateFields` 会把 `busy_known` 透传给响应——缺键比 `false` 更易被误读。已按 spec「`busy_known=false` 时 SHALL 包含 `busy_known`、SHALL NOT 包含 `busy`」补齐。
10. **`.gitignore` 的裸 `config.yaml` 模式在任意层级生效**，连带忽略了 `.comet/config.yaml`（用户文档标注为应跟踪且不含凭据）。既有状况，与本 change 无关，未改动忽略语义以免影响根目录真实凭据的保护。若要修应改为 `/config.yaml`。

## 代码审查追加（review_mode: standard, e99554e..2e0b11d）

零 Critical。一项 Important 已修，一项遗留普查已闭环，另查出两处 design 事实错误。

**已修（Important）**：snapshotLocked 在 BusyKnown=false 时既不输出 busy_known
也不输出 busy，违反本 change 自己的 spec。base-ref 该 map 无条件输出
readiness_state（永远在位的「busy 未知」信号），删键后该信号消失。已改为
无条件输出 busy_known、仅在为真时输出 busy，使三个出口对称。影响面比
nil 分支大：snapshotLocked 是活 session 路径，经 enrichSessionStateFields
进入每个业务动作响应，而 enrichSessionStateFields 只在键存在时拷贝。
这是「逐条对齐 spec」的真实漏检——当时只核验保留键在位，未走 BusyKnown=false 分支。

**已闭环**：occupied 跨语言消费者全仓普查（全文件类型）确认无任何消费者读该键。
命中全为异类概念：com_thread_occupied、session_worker_occupied（wait_state 串）、
transportStateOccupied 字面值、归档文档正文。仓库无 SDK/client 目录。

**design 第四处事实错误**：D5 称 transportStatePending 是「活取值，经
setTransportStateLocked 写入」。实测两 ref 下该 setter 全部调用点只传
occupied / idle / retired，从未传 pending。保留 pending 变参仍正确，但理由
应是「逐字保持 base-ref 映射」，而非「pending 是活取值」。

**design 第五处事实错误**：markSessionReadinessProbeFailed 函数在两个 ref
下均不存在，故「两个任意串写入者」实际只有 recordWorkerBusyProbe 一个。

**接受为债务**：snapshotLocked 的 _ time.Time 形参留下死 now 链（9 个调用点）；
两个 actionState* 常量宜改名 waitState*（纯改名，wire 不变）；
check_gui_busy 零 session 的三态取值宜在 spec 补一句。
