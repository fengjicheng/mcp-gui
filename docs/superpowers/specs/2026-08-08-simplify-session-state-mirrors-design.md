---
comet_change: simplify-session-state-mirrors
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-08-simplify-session-state-mirrors
status: final
---

# 深度技术设计：收敛 sessionRuntimeState 的派生镜像状态字段

上游事实源是 OpenSpec 产物，本文不重复需求：

- 动机与范围：`docs/openspec/changes/simplify-session-state-mirrors/proposal.md`
- 行为契约：`docs/openspec/changes/simplify-session-state-mirrors/specs/session-state-reporting/spec.md`
- 高层决策 D1–D6：`docs/openspec/changes/simplify-session-state-mirrors/design.md`

本文只做实现层细化：收敛后的状态模型、等价性论证、编译器驱动的实现顺序、逐文件编辑清单、技术风险与验证策略。

## 1. 证据强度声明（本设计的前提条件）

本 change 无自动化测试兜底（项目禁新增测试文件），因此设计正确性依赖静态论证。本节如实标注每类论证的证据强度，build 阶段必须按标注重新核验，不得因本文已写下结论就跳过。

| 论证 | 证据来源 | 强度 | build 阶段义务 |
|---|---|---|---|
| `setTransportStateLocked` 是 `DispatchState`/`Occupied` 的唯一写入点 | 完整读取该函数体 | 强 | 删除后由编译器复核 |
| `ActionState` 无行为读取点 | 两次独立检索 + 完整读取 `retry_safe` 推导处 | 强 | 删除后由编译器复核 |
| `sessionDispatchBlockLocked` 不读任何待删字段 | 完整读取该函数体（2373-2433） | 强 | 不改该函数 |
| `recordWorkerBusyProbe` 是活代码、仅在预检被拒分支调用 | 带调用点检索 + 完整读取调用处（worker_dispatch.go:199-228） | 强 | 保留该函数，不改其语义 |
| **`ReadinessState` 与 `BusyKnown` 的配对不变式** | **行序检索输出比对，未逐点读取全部写入点的完整控制流** | **弱** | **必须逐点读取每个写入点所在函数，按控制流确认配对** |
| 对外出口仅有三处（`KnownSessionInfo` / `snapshotLocked` 系 / `enrichSessionStateFields`）+ 两处 handler 构造 | 按符号与键名检索 | **弱** | **必须按键名字面量全仓复核，确认无第四出口** |
| `st.State` 赋值约 20 处 | 检索计数（输出曾出现重复行号） | 弱 | 以编译器暴露为准，不以该计数为完成判据 |

本会话检索输出多次出现重复行号、路径错位等异常。凡标注为「弱」的论证，其结论方向可信但计数与完备性不可信。

## 2. 收敛后的状态模型

每项事实只有一个存储位置。

**三条枚举轴：**

```
TransportState  idle | occupied | pending | retired      pipe 传输占用
ExecutionState  none | dispatching | dispatched_unknown
                | in_session_exclusive | new_session_handoff
                | execution_exited | completed            动作执行结局
RoutingState    normal | suspended | debugger_candidate
                | debugger_verified | retired             路由可用性
```

**三项独立事实（COM 无法直接回答）：**

```
Busy + BusyKnown        三态：已知忙 / 已知闲 / 未知
UnsafeUntilVerified     写超时后「是否落地」未知
transitionExpectations  动作是否派生了新 session
```

**诊断（不参与判定）：** `LastWaitState` / `LastErrorCode` / `LastWorkerError` → `last_wait_state` / `last_error_code`。

**五个被删概念的信息归属：**

| 删除 | 信息去处 |
|---|---|
| `DispatchState` | `TransportState ∈ {occupied, pending}` |
| `Occupied` | 同上 |
| `ActionState` | 无消费者；「未派发」由 `wait_state`/`error_code` 承载（spec 已改） |
| `ReadinessState` | `Busy` + `BusyKnown`；任意串部分归 `LastWaitState` |
| `State` | 按 design.md D4 的对应关系由保留轴恢复 |

## 3. 等价性论证

### 3.1 `ReadinessState` 四个读取点（证据强度：弱，build 阶段须重核）

拟依赖的不变式：

```
BusyKnown=true   ⟹  ReadinessState ∈ {busy_true, busy_false} 且与 Busy 一致
BusyKnown=false  ⟹  ReadinessState 为任意值（含 wait-state 串）
```

活代码中有两处写入任意串：`markSessionReadinessProbeFailed`、`recordWorkerBusyProbe`（polling.go:262/271）。行序比对显示两者都先置 `BusyKnown=false`。**但行序相邻不等于控制流相邻**——某个写入点可能位于 `BusyKnown` 在别处赋值的分支中。build 阶段必须逐点读取每个写入点所在函数完整控制流后才可依赖该不变式。

四个读取点全部只做「busy_true / busy_false / 其余」三分，改写方案：

| 读取点 | 原判定 | 改写后 |
|---|---|---|
| `resolveTransitionAfterBusyLocked`(932) | `!= busy_false` 提前返回 | `!st.BusyKnown \|\| st.Busy` |
| `registerExternallyObservedDebuggerExpectationLocked`(1085) | `== busy_true` 加分 | `st.BusyKnown && st.Busy` |
| `effectiveState`(2553-2556) | 三分 | **随 D4 整体删除，无需改写** |
| `compatStateLocked`(2749-2753) | 三分 | **随 D4 整体删除，无需改写** |

因此实际只需改写两处。无读取点消费任意串内容，诊断信息保留在 `last_wait_state`。

### 3.2 `dispatch_state` → `transport_state`（证据强度：强）

`setTransportStateLocked` 的映射为全量且无旁路：

```go
case transportStateOccupied, transportStatePending: DispatchState = running; Occupied = true
default:                                            DispatchState = idle;    Occupied = false
```

故 `dispatch_state == running` ⟺ `TransportState ∈ {occupied, pending}`。改写：

```go
// worker_dispatch.go:79
stateFieldBool(state, "transport_state", transportStateOccupied, transportStatePending)
```

**关键边界条件：变参必须同时含两个取值。** `transportStatePending` 是活取值（polling.go:247 等多处）。遗漏 `pending` 会使 pending 态不再触发 `sessionBlocked`，放宽派发门控——build/fmt/vet 均检不出。

`snapshotLocked` 的 `occupied` 键由 `Pending != nil || dispatchState == running || Occupied` 三个等价来源推出，随字段删除一并消失；其两个消费者（`enrichSessionStateFields`、worker_dispatch.go:79）均改用 `transport_state`。

### 3.3 「未派发」的对外表达（spec 已改，证据强度：强）

原 spec 要求 `execution_state` 携带未派发取值；已按 design.md D2 改为由 `wait_state`/`error_code` 承载，`ExecutionState` 取值集合不变。已验证 wire 事实：

- 普通动作：worker 直出 `wait_state`/`error_code`（worker_dispatch.go:120-131）
- 预检被拒：`markWorkerDispatchNotAccepted` + `pipeWorkerPreflightBlockedCall` 显式带两者（218-226）
- 执行类动作：`retry_safe=true` + `wait_state=action_not_dispatched`（session_manager.go:1968-1974）
- 普通写操作 `retry_safe` 恒为 `false`

## 4. 实现顺序（编译器驱动，五阶段）

每阶段结束时工作树必须可编译，`go build ./...` 是逐阶段验收手段。

```
阶段 1  保行为改写（不删任何东西）
        3.1 的两处读取点 + 3.2 的 worker_dispatch.go:79
        → go build 通过，行为等价
阶段 2  删 State 轴 + compatStateLocked + effectiveState
        （必须先于阶段 3）
阶段 3  删 ReadinessState
阶段 4  删 ActionState、DispatchState、Occupied
阶段 5  零残留核验 + 门禁 + 逐条对齐 spec
```

**两条顺序约束：**

1. **阶段 1 必须最先**：先删字段会让「需语义改写的引用」与「纯机械删除的引用」混在同一批编译错误里，无法区分。
2. **阶段 2 必须先于阶段 3**：`compatStateLocked`/`effectiveState` 既是 `ReadinessState` 的读取点又将被整体删除。反序会先改写两个即将消失的函数，做无用功。

**字段与其 wire 键必须同阶段删除**：只删字段而 `snapshotLocked` 仍引用其键会导致工作树不可编译，破坏「逐阶段 go build」这一验收手段。

## 5. 逐文件编辑清单

### `handle/session_manager.go`（主战场）

| 位置 | 动作 |
|---|---|
| `sessionRuntimeState` 结构体 | 删 `State` / `DispatchState` / `ReadinessState` / `ActionState` / `Occupied` |
| 常量区 26-56 | 删 `dispatchState*`、`readinessState*`、`actionState*`；**保留 `actionStateUnsafeUntilVerified`** |
| `KnownSessionInfo` 246-270 | 删 `ReadinessState` / `State` 字段及 json tag |
| `listKnownSessions` 415-440 | 删对应构造项 |
| `setTransportStateLocked` 2505-2518 | 简化为只赋 `TransportState` |
| `setExecutionStateLocked` 2520-2531 | 删派生 switch，只赋 `ExecutionState` |
| `effectiveState` 2539-2563 | 整体删除 |
| `compatStateLocked` 2735-2756 | 整体删除 |
| `snapshotLocked` 2565-2597 | 删 `state`/`dispatch_state`/`readiness_state`/`action_state`/`occupied` 五键及局部变量 |
| `sessionStateSnapshot` nil 分支 1858-1869 | 删同五键 |
| `markSessionReadinessProbeFailed` 2262 附近 | 删 `ReadinessState` 赋值，保留 `LastWaitState` |
| 全文 | 删 `st.State = ...` 全部赋值（含 1838 `"busy"`、2337 `"retired"`）；删 5 处 `ActionState = failed_before_dispatch`（1540/1544/1573/1578/2472） |
| 932 / 1085 | 按 3.1 改写 |

### 其余文件

| 文件 | 动作 |
|---|---|
| `handle/session_manager_polling.go` | **保留 `recordWorkerBusyProbe` 函数与其语义**；仅删其中 262/271/279/283 的 `ReadinessState` 写入与 280 的 `State` 写入；保留 260 的 `LastWaitState = "busy_probe_failed"` |
| `handle/worker_dispatch.go` | 79 按 3.2 改写；`enrichSessionStateFields` copyKeys(768-783) 删 `dispatch_state`/`readiness_state`/`action_state` |
| `handle/element_handlers.go` | 删 entry 的 `readiness_state`(761)、`state`(768)；删聚合 `readiness_state`(806-815) 及其 `readinessState` 局部变量，保留 `busy_known`/`busy` 聚合 |
| `handle/worker_diagnostics_handlers.go` | 删 `readiness_state`(51) |

**两个同族命名陷阱（不得误删）：**

- `actionStateUnsafeUntilVerified` — 名字带 `actionState` 前缀，但实际是 `WaitState`/`ErrorCode` 的字面值来源（如 `sessionDispatchBlockLocked` 2431-2432）。误删会改变对外 `wait_state`/`error_code` 取值。
- `ReadinessProbeRequired` — 名字带 `Readiness` 前缀，但是独立布尔事实，供 `verification_required` 使用，**不是**镜像字段。

## 6. 技术风险

| 风险 | 缓解 |
|---|---|
| **3.2 遗漏 `pending`，放宽派发门控**（最高危：编译与门禁均检不出） | 单列任务，逐字复核变参含两个取值 |
| **3.1 不变式实为弱证据，若某写入点未配对，读取点可能翻转判定** | build 阶段逐点读取完整控制流后才可依赖；不得直接采信本文结论 |
| 对外出口清单可能不完备，存在直接以字面量构造 `"state"`/`"readiness_state"` 的 handler | 按键名字面量全仓复核（不止 `handle/`）；仅靠删字段+编译通过不足以证明 wire 无残留 |
| 误删 `actionStateUnsafeUntilVerified` 或 `ReadinessProbeRequired` | 清单已显式标注保留；零残留核验须把两者列为预期例外 |
| 阶段顺序错乱 | 第 4 节两条约束写入任务描述 |
| `enrichSessionStateFields` 既有覆盖隐患（coordinator `execution_state` 覆盖 worker 侧 `exited`/`debugger_ready`） | 本 change 不修。改 copyKeys 时确认未加重：删除的三键均非 `execution_state`，故覆盖面不变。结论记入 handoff |

## 7. 验证策略（全静态）

1. **逐阶段编译**：五个阶段各自独立跑 `go build ./...`，任何失败可定位到最小改动集合。
2. **门禁**：`go build ./...`、`go fmt ./...`、`go vet ./...` 全通过。
3. **零残留核验**：`DispatchState`、`Occupied`、`ActionState`、`ReadinessState`、`compatStateLocked`、`effectiveState` 在仓库内无残留；预期例外仅 `actionStateUnsafeUntilVerified` 与 `ReadinessProbeRequired`。以编译器暴露为主证据，检索仅作辅助。
4. **wire 形状核验**：按 spec 的场景逐条比对三处出口 + 两处 handler 构造的键集合；额外按键名字面量全仓搜一遍，确认无第四出口。
5. **保留键在位**：`transport_state`/`execution_state`/`routing_state`/`busy`/`busy_known`/`unsafe_until_verified`/`last_wait_state` 仍输出。
6. **未改动确认**：`sessionDispatchBlockLocked` 与 `recordWorkerBusyProbe` 的语义未变。

**已知待验债务**：三处出口在真机 SAP 下的实际响应形状未验证。项目禁新增测试文件，门禁无法覆盖 wire 形状，按本仓库既有同类债务方式记录。

## 8. 移交观察项（本 change 不处理）

1. `enrichSessionStateFields` 把 coordinator 的 `execution_state` 拷入响应，可能覆盖 worker 侧 debugger 语义（`exited`/`debugger_ready`）。本次仅确认未加重。
2. `recordWorkerBusyProbe` 与 `recordWorkerBusyVerificationLocked` 在 `busy=false` 时的不对称（前者不调 `clearUnsafeIfBusyFalseLocked`）。design.md D6 判定为可辩护：该函数仅在探针被判不可信的分支被调用，用被拒证据解除写超时保护会削弱独占保护。若后续要统一，必须先确认这一点。
3. `logStaleSessionWrite` 疑似把 `callback` 当 `session_id` 记日志。仅影响日志，无行为影响，需独立核验——本会话检索输出不可靠，该疑点未确证。

## 9. Build 阶段实施发现（本节由 build 阶段回填，纠正本文前述结论）

本节记录实施过程中由编译器与控制流核验推翻或补充的前述结论。凡与第 3 节冲突处，以本节为准。

### 9.1 `Busy` 在写超时后保留过期值（新发现）

`completeWorkerDispatch` 的前台写超时分支（`pending.ForegroundTimedOut && writeRequest && actionMayHaveDispatched`）设置 `UnsafeUntilVerified=true`、`ReadinessProbeRequired=true`、`BusyKnown=false`，但**不写 `st.Busy`**，因此 `st.Busy` 保留上一次探测的过期值。

本 change 已消除该不一致对 `ReadinessState` 的影响（该字段已删），但 `st.Busy` 自身的过期值仍然存在。**任何新增的 `st.Busy` 读取点都必须先检查 `BusyKnown`。** 三态语义只有在成对读取时才成立。

### 9.2 第 3.1 节的等价性论断有一处不成立

design 3.1 声称四个 `ReadinessState` 读取点的改写都等价。按控制流逐点核验后：

- `resolveTransitionAfterBusyLocked` — **等价，且理由比 3.1 更强**。该函数唯一调用点位于 `recordWorkerBusyFinalLocked` 的 `if provedIdle` 分支内；`workerBusyVerificationProvedIdle` 要求 `err==nil && Success && busy_known && !busy`，这强制上一行的 `recordWorkerBusyVerificationLocked` 走 `Busy=false / BusyKnown=true / ReadinessState=busy_false` 的原子写入路径。论证是**局部**的，完全不依赖全局配对不变式。
- `registerExternallyObservedDebuggerExpectationLocked` — **不等价，是有意接受的行为变更**。该函数遍历全部 session 打分，依赖全局不变式，而 9.1 的写超时分支破坏了它：session 可停在 `ReadinessState=busy_true, Busy=true, BusyKnown=false`，旧代码给 +2、改写后给 0。接受理由：该分支已清除 `BusyKnown` 并置 `ReadinessProbeRequired`，语义正是「busy 证据已过期」；且同分支通过 `executionStateDispatchedUnknown` 已给 +4，仅在其余项完全打平时才可能改变选择。已记入 commit body。

### 9.3 design 与 tasks 漏掉第五个 `ReadinessState` 读取点

`session_manager_polling.go` 的 `pollInterval()` 读 `ReadinessState == readinessStateBusyTrue` 决定轮询频率（2s vs 10s）。design 只列了四个读取点，tasks.md 组 1 亦未覆盖；若不处理，组 3 会撞上无指引的编译错误。

已在阶段 1 改写为 `st.BusyKnown && st.Busy`，**等价**：唯一能产生 `ReadinessState=busy_true` 且 `BusyKnown=false` 的路径是 9.1 的写超时分支，而该分支同时置 `UnsafeUntilVerified` 与 `ReadinessProbeRequired`，两者都被同函数前一个条件命中并已返回 2s。

### 9.4 `actionStateDispatchedUnknown` 是第二个同族命名陷阱

tasks.md 4.4 要求删除该常量，**该指令有误，未执行**。其 7 处引用中只有 2 处是 `ActionState` 赋值，其余 5 处是对外 wire 值来源：`session_manager.go:1401/1402`（`last_wait_state`/`last_error_code`）、`:2442`（`last_error_code`）、`worker_dispatch.go:681/682`（`wait_state`/`error_code`）。

结构与 design 已标注的 `actionStateUnsafeUntilVerified` 完全相同——design 抓到一个、漏掉其孪生。删除会改变五处对外取值（编译器会报未定义，非静默）。已保留，并按 design 对其孪生的同一处理方式（保留误导性名称、不扩大改动范围）记录。

其字面值与 `executionStateDispatchedUnknown` 相同（均为 `"dispatched_unknown"`）。曾考虑改指后者再删除，但那只是把同类混淆换个前缀；新增正名的 `waitStateDispatchedUnknown` 超出本 change 范围。

### 9.5 第三个命名陷阱：`timeoutSAPActionDispatchState`

`worker_dispatch.go` 的 `timeoutSAPActionDispatchState` 含子串 `DispatchState`，但与 `sessionRuntimeState.DispatchState` 无关（判定 SAP 动作是否被追踪/已派发）。零残留核验按子串搜索时必须排除。同类：`element_handlers.go` 的 `com_thread_occupied` 与 `"occupied"` 键无关；`session_manager.go` 的 `session_worker_occupied` 是 `wait_state` 串。

### 9.6 第二个 `"state"` 字面量假阳性

除 design 已标注的 `sen_command_handlers.go` 的 `"state": outcome.State` 外，`debugger_snapshot_worker.go:505` 的 `{name: "state", tokens: []string{...}}` 是 debugger 字段名启发式匹配表，与 `sessionRuntimeState` 无关，同样不得删。

### 9.7 `sessionStateSnapshot` nil 分支曾丢失 busy 三态信号

base-ref 在该分支输出 `readiness_state: busy_unknown`，即「该 session 的 busy 未知」。删除该键后，该出口一度不含任何 busy 三态信号，而 `enrichSessionStateFields` 会把 `busy_known` 透传到响应——键整体缺失比 `false` 更易被误读。

spec 的「Busy 状态无法确认」场景要求响应 SHALL 含 `busy_known=false` 且 SHALL NOT 含 `busy`。已在验收阶段补出 `"busy_known": false`，该分支不输出 `busy`，符合 spec。

### 9.8 计数类结论的实测值（供后续参考）

编译器暴露的实际处数与 design 第 1 节标注为「弱」的估值对比：`State` 赋值 28 处（估约 20，且 grep 会漏 `debugSession.State` 这一接收者）；五字段合计赋值点 57 处。design 把计数标为弱证据是正确的判断。

### 9.9 范围外既有状况：`.gitignore` 裸 `config.yaml` 模式

`.gitignore:13` 的裸 `config.yaml` 用于保护根目录含真实 SAP 凭据的配置，但该模式在任意层级生效，因此也吞掉了 `.comet/config.yaml`（用户文档标注为应跟踪且不含凭据）。本 change 未改动忽略语义以免影响凭据保护。如需修复，应改为 `/config.yaml`。

## 10. 代码审查结果与修补（review_mode: standard）

审查范围 e99554e..2e0b11d，六个提交逐一在独立 worktree 构建通过。零 Critical。

### 10.1 已修（Important）：snapshotLocked 在 BusyKnown=false 时缺 busy 三态信号

审查发现并经本人独立复核：base-ref 的 snapshotLocked 基础 map **无条件**输出
readiness_state: firstNonEmpty(st.ReadinessState, readinessStateBusyUnknown)，
这是一个永远在位的「busy 未知」信号。删除该键后，该出口在 BusyKnown=false 时
既无 busy_known 也无 busy，违反本 change 自己的 spec（busy_known=false 时
SHALL 包含 busy_known 且 SHALL NOT 包含 busy）。

影响面比 9.9 修的 nil 分支大得多：snapshotLocked 是活 session 路径，经
sessionStateSnapshot → enrichSessionStateFields 进入每个业务动作响应，且
BusyKnown=false 并非罕见态（beginWorkerDispatch 每次派发都会置位）。
enrichSessionStateFields 只在  时拷贝，
故键整体缺失会一路缺到响应。

修法（三出口对称）：

    out[busy_known] = st.BusyKnown
    if st.BusyKnown {
        out[busy] = st.Busy
    }

**这是 6.5「逐条对齐 spec」的真实漏检**：当时只核验了保留键「在位」，
未按 BusyKnown=false 分支走查，因此漏掉本项。

### 10.2 已闭环：occupied 跨语言消费者普查

6.2 遗留的全仓跨语言普查已完成（全文件类型，非仅 Go、非仅 handle/）：
**无任何消费者读取 occupied 键**。命中全是异类概念——com_thread_occupied
（独立诊断字段）、session_worker_occupied（wait_state 串）、
transportStateOccupied 的字面值、以及归档文档正文。仓库内不存在 SDK/client
目录，README.md 与 SDK_README.md 只引用 execution_state。

### 10.3 design 文档第四、第五处事实错误（审查发现）

延续 9.3 / 9.4 已记录的错误，审查又查出两处：

1. **D5 关于 pending 的论证不成立（结论仍对）**：design.md 称
   transportStatePending「是活取值，经 setTransportStateLocked 写入」。
   实测两个 ref 下 setTransportStateLocked 的全部调用点只传
   occupied / idle / retired，**从未传 pending**；pending 只出现在 == 比较
   与常量声明中。故派发门控变参里的 pending 目前是不可达分支。
   保留它仍然正确——理由应是「逐字保持 base-ref 映射」，而非「pending 是活取值」。
   这一点重要，因为最高危决策的**论证依据**不成立，只是结论恰好更强。

2. **markSessionReadinessProbeFailed 函数不存在**：design.md 与本文 3.1/5
   都把它列为写入任意串的两个函数之一。两个 ref 全文搜索均无此函数。
   故「两个任意串写入者」实际只有一个（recordWorkerBusyProbe）。

design 第 1 节的证据强度表如实预测了这类错误，事后看该自评是准确的。

### 10.4 接受为债务（Minor，不在本 change 修）

1. snapshotLocked 的  形参留下一条死 now 链（9 个调用点仍在
   计算/传递被丢弃的 now，其中 sessionStateSnapshot 的 now := time.Now()
   唯一消费者就是这个被忽略的形参）。删形参才能让编译器暴露整条死链。
2. 两个保留常量的 actionState* 前缀已指向不存在的概念，应改名为 waitState*
   （纯改名，wire 输出逐字节不变）。
3. check_gui_busy 零 session 时报 busy_known=false 并省略 busy，可辩护但不属
   spec 三场景之一，宜在 spec 补一句。
