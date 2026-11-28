# Brainstorm Summary

- Change: simplify-session-state-mirrors
- Date: 2026-08-08

## 确认的技术方案

删除 `sessionRuntimeState` 的 5 个派生镜像字段，同时删除对应 MCP 响应键（BREAKING）：
`DispatchState`/`dispatch_state`、`Occupied`/`occupied`、`ActionState`/`action_state`、
`ReadinessState`/`readiness_state`、`State`/`state`。

保留：`TransportState`、`ExecutionState`、`RoutingState`、`Busy`+`BusyKnown` 三态、
`UnsafeUntilVerified`、`transitionExpectations`、`LastWaitState`/`LastErrorCode` 诊断轴。

**不在序列化边界重算**（D1 选 b）：让这些概念在系统里彻底不存在，是结构性保证而非纪律性保证。

### design 阶段推翻的三项 open 阶段判断

1. **`ActionState` 不提升，直接删**（推翻 open 阶段 D2）。open 阶段声称 `ActionState`
   多携带的一位信息是 `retry_safe` 的依据——已证伪：`retry_safe` 由 transition expectation
   推导（session_manager.go:1968-1974），与 `ActionState` 无关；`ActionState` 全仓无行为读取点，
   唯一消费者是即将删除的 `action_state` 键。`ExecutionState` 取值集合保持不变。

2. **`ReadinessState` 有 4 个行为读取点，不是 2 个；「双射」表述不成立**（修正 open 阶段 D3）。
   活代码有两处把任意 wait-state 串写入 `ReadinessState`（`markSessionReadinessProbeFailed`、
   `recordWorkerBusyProbe:262/271`）。改写安全性依据改为不变式而非双射：
   `BusyKnown=true` ⟺ `ReadinessState ∈ {busy_true, busy_false}` 且与 `Busy` 一致；
   其余任意值恒伴随 `BusyKnown=false`（两文件逐行配对已核）。4 个读取点都只区分
   `busy_true` / `busy_false` / 其余，故改读 `BusyKnown`/`Busy` 后判定等价。

3. **spec 的「未派发」载体从 `execution_state` 改为 `wait_state`/`error_code`**。
   revised D2 与 open 阶段 spec 的 Requirement「动作未派发必须与结果未知可区分」冲突
   （该 requirement 要求 `execution_state` 报告未派发取值）。已确认 wire 上信息不丢：
   普通动作有 worker 直出的 `wait_state`/`error_code`（worker_dispatch.go:120-131、218-226），
   执行类动作另有 `retry_safe=true` + `wait_state=action_not_dispatched`。
   该修改超出 Spec Patch 允许范围，已按 skill 规则作为设计发现回到 brainstorming 并获用户确认。

### 撤回的两项误判（工具输出损坏所致，已用 bash grep 交叉验证）

- `recordWorkerBusyProbe` **是活代码**，由 worker_dispatch.go:219 调用，且仅在 busy 预检被拒分支
  （`probeErr != nil || !Success || waitState != "busy_false"`）进入。我一度误判为死代码并差点删除。
- `snapshotLocked:2647` 的 `last_wait_state` guard **正确**，先前「疑似 bug」为损坏输出的伪影，已撤回。

## 关键取舍与风险

- **最高风险**：`worker_dispatch.go:79` 改读 `transport_state` 时变参必须同时含
  `transportStateOccupied` 与 `transportStatePending`。遗漏 `pending` 会**放宽**派发门控，
  且 build/fmt/vet 检不出。这是全部改动中唯一影响运行时行为分支的一处。
- **删除顺序约束**：`State` 轴必须先于 `ReadinessState` 删除。`compatStateLocked` 与
  `effectiveState` 既是 `ReadinessState` 的读取点、又将被整体删除，反序会做无用改写。
- **`actionStateUnsafeUntilVerified` 必须保留**：前缀与 `ActionState` 同族但用途不同，
  它是 `WaitState`/`ErrorCode` 的字面值来源（sessionDispatchBlockLocked:2431-2432 等），
  误删会改变对外 `wait_state`/`error_code` 取值。
- **`sessionDispatchBlockLocked`（2373-2433）是真正的派发门控，不读任何待删字段**，本次不改。
- **`recordWorkerBusyProbe` 的不对称保持不修**：该函数只在探针被判不可信时进入，
  用被拒证据清除 `UnsafeUntilVerified` 会削弱写超时保护；可信路径由
  `recordWorkerBusyVerificationLocked:1842-1844` 单独处理。字面量漂移随字段删除自然消失。
  → 本 change 保持纯结构收敛，零运行时语义变更。

## 测试策略

项目禁新增测试文件（CLAUDE.md — Verification）。三层验证：

1. **门禁**：`go build ./...`、`go fmt ./...`、`go vet ./...`
2. **零残留机械核验**：`DispatchState` / `Occupied` / `ReadinessState` / `ActionState`
   在 `handle/` 下零出现（`actionStateUnsafeUntilVerified` 为唯一例外）
3. **逐条对齐 spec 场景**：核对三个出口的响应键集合

等价性依赖静态论证（不变式 + 全量映射），而非运行时验证。分阶段实现，每阶段独立跑
`go build ./...`，使失败可定位到最小改动集合。真机 SAP 抽验列为已知待验债务。

## Spec Patch

修改 Requirement「动作未派发必须与结果未知可区分」：把「未派发」的载体从 `execution_state`
改为 `wait_state`/`error_code`，并相应调整其 Scenario「动作在派发前失败」。
`execution_state` 仍须报告 `dispatched_unknown` + `unsafe_until_verified=true` 的已派发结局。

## 记入 handoff 的观察项（本 change 不修）

- `enrichSessionStateFields` 把 coordinator 的 `execution_state` 拷入响应，
  可能覆盖 worker 侧 debugger 语义（`exited` / `debugger_ready`）——既有隐患，
  因本次要改该函数的 copyKeys，须确认未加重。
- `logStaleSessionWrite` 疑似把 `callback` 当 `session_id` 记日志——仅影响日志，需独立核验。
