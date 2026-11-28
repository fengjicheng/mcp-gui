---
change: simplify-session-state-mirrors
phase: verify
verify_mode: full
base-ref: e99554e32e3f4ed4eab932e9c23de183422c8811
head: fbd5940
date: 2026-08-08
---

# 验证报告：收敛 sessionRuntimeState 派生镜像字段

## 结论

**通过。** 7 项完整验证全部 PASS，0 个 CRITICAL、0 个 IMPORTANT。

改动规模：`comet state scale` 判定 **full**（43 个任务、1 个 delta spec capability、24 个变更文件，任务数与文件数均超阈值）。源码净变化 5 个文件、+10 / −185 行，全部在 `handle/` 内。

## 门禁证据（本次验证现场重跑）

| 命令 | 结果 |
|---|---|
| `go build ./...` | exit 0 |
| `gofmt -l handle/` | 空输出（clean） |
| `go vet ./...` | exit 0 |

本项目禁止新增测试文件，交付门槛只有上述三项；无测试环节。

## 7 项完整验证

### 1. tasks.md 全部任务已完成 — PASS

43 项全部 `[x]`，0 项未完成。实施计划 `docs/superpowers/plans/2026-08-08-simplify-session-state-mirrors.md` 的 49 个步骤同样全部勾选。

### 2. 实现符合 design.md 的 D1–D6 — PASS

| 决策 | 核验方式 | 结果 |
|---|---|---|
| D1 删存储字段并同时删 wire 键 | 5 个字段声明逐条检查 | 全部不存在 |
| D2 直接删 `ActionState`，不扩充 `execution_state` | `.ActionState` 引用数 = 0；`executionState*` 常量仍为 7 个，未新增 `failed_before_dispatch` | 符合 |
| D3 `ReadinessState` 行为读取点改读 `Busy`/`BusyKnown` | 三处改写逐字确认；`.ReadinessState` 残留引用 = 0 | 符合 |
| D4 `State` 与两个 compat 函数一并退出 | `effectiveState` / `compatStateLocked` 引用数均为 0 | 符合 |
| D5 派发门控改读 `transport_state` | 门控行逐字确认含 `transportStateOccupied` 与 `transportStatePending` 两个变参 | 符合 |
| D6 `recordWorkerBusyProbe` 保留语义，只删镜像写入 | 函数声明在位、守卫子句在位、`busy_probe_failed` 诊断串在位、`ReadinessProbeRequired` 写入 4 处在位 | 符合 |

### 3. 实现符合 Design Doc — PASS

`docs/superpowers/specs/2026-08-08-simplify-session-state-mirrors-design.md`（22549 字节）第 1–8 节的实现层细化全部落地。实施期新发现与审查结论已分别追加为第 9 节与第 10 节，Design Doc 与实际实现之间无未记录的偏差。

### 4. delta spec 场景全部通过 — PASS（13/13）

| Requirement | 场景 | 核验结果 |
|---|---|---|
| 只暴露独立状态轴 | 查询已知 session 列表 | `KnownSessionInfo` json tag 含 5 条保留轴，5 个禁止键 NONE |
| | 读取 worker 诊断信息 | `worker_diagnostics` entry 同上，禁止键 NONE |
| | 业务动作响应携带会话状态 | `enrichSessionStateFields` copyKeys 含保留轴，禁止键 NONE |
| Busy 三态 | Busy 已确认为空闲 | `busy_known=true` 且 `busy` 在位 |
| | Busy 无法确认 | `snapshotLocked` 无条件发 `busy_known`；nil 分支 `busy_known=false` 且不发 `busy` |
| 全会话三态聚合 | 全部已确认且均空闲 | 聚合 `busy` 仅在 `allBusyKnown` 为真时发出，值为 `anyBusy` |
| | 存在忙碌会话 | 同上，值为 true |
| | 存在状态未知的会话 | `allBusyKnown=false`，聚合省略 `busy`；无聚合 `readiness_state` |
| 未派发 vs 结果未知 | 动作在派发前失败 | 由 `wait_state`/`error_code` 承载，`unsafe_until_verified=false` |
| | 写操作已派发但结果未知 | `execution_state=dispatched_unknown` 且 `unsafe_until_verified=true` |
| 派发门控依据独立轴 | 目标会话正被占用 | 门控读 `transport_state`（occupied\|pending），不读任何被删键 |
| | 目标会话状态待验证 | 门控读 `unsafe_until_verified` |
| | Busy 查询不受门控阻塞 | `sessionWorkerGateBypass` 与 `pipeWorkerBusyPreflightBypass` 均在位 |

### 5. proposal.md 目标已满足 — PASS

- 5 个派生镜像字段引用数全部为 0
- 三条枚举轴与三项独立事实全部保留（`TransportState` 48 / `ExecutionState` 71 / `RoutingState` 27 / `BusyKnown` 32 / `UnsafeUntilVerified` 45 / `transitionExpectations` 26 处引用）
- 5 个 wire 键全仓消失（详见下方假阳性说明）

### 6. delta spec 与 design doc 无矛盾 — PASS

`git diff e99554e..HEAD -- specs/` 为空：delta spec 自 design 阶段起未被修改，因此不存在 build 期增量改 spec 导致的漂移。无需触发 Spec 漂移决策点。

### 7. Design Doc 可定位 — PASS

文件存在，frontmatter 三项齐备：`comet_change: simplify-session-state-mirrors`、`role: technical-design`、`canonical_spec: openspec`。

## 代码审查（review_mode: standard）

build 阶段已对 `e99554e..2e0b11d` 全区间请求独立代码审查，返回 0 CRITICAL、1 IMPORTANT、4 Minor。

**IMPORTANT 已修复**（commit `7d0f353`）：`snapshotLocked` 在 `BusyKnown=false` 时既不发 `busy_known` 也不发 `busy`。base-ref 曾经由无条件的 `readiness_state: busy_unknown` 承载「busy 未知」信号，删键后该出口对 busy 三态完全失声，违反本 change 自己的 spec。修正为无条件发 `busy_known`、`busy` 受 `BusyKnown` 守卫，三个出口自此对称。

这是我自己 6.5 核验的真实缺口：当时只确认保留键「在位」，未走 `BusyKnown=false` 分支。

**Minor 处置**：`busy_known` 赋值位置的排列风格（无行为影响，不改以免制造 diff 噪声）；`snapshotLocked` 空置 `now` 参数与两个 `actionState*` 常量改名（均为纯风格/纯重命名，已记入 Design Doc 作为后续项）。

## 三个已确认假阳性（不得删除）

1. `handle/sen_command_handlers.go:178` `"state": outcome.State` — 属 `sessionTransitionOutcome`（取值 `pending|verifying|resolved|dispatch_failed|unresolved`），是 transition 状态机字段，与 `sessionRuntimeState.State` 仅同名，删除会破坏 `session_transition` 对外结构与 debugger handoff。
2. `handle/debugger_snapshot_worker.go:505` `{name: "state", tokens: [...]}` — debugger 字段名启发式匹配表，与 session 运行时状态无关。
3. `handle/session_manager.go:27` `transportStateOccupied = "occupied"` — 常量的**取值**，不是 wire 键；D5 门控依赖它。

## 已知待验债务

三个出口在真机 SAP 下的实际响应形状从未验证（开发环境无 SAP GUI，且项目禁新增测试文件，门禁只覆盖编译与静态检查）。已按本仓库既有同类债务方式记录到项目记忆 `simplify-session-state-mirrors-runtime-pending`，并在 MEMORY.md 索引。

两个最高危隐蔽点：

1. **派发门控变参**必须同时含 `occupied` 与 `pending`。已逐字确认两值在位。补充事实：`transportStatePending` 在当前代码中**从未被写入**，只出现在比较里（`setTransportStateLocked` 的 5 个调用点分别传 occupied/idle/retired），故 `pending` 分支当前不可达——保留它是保守且与 base-ref 映射严格等价的做法，但 design.md D5 声称它「是活取值」不成立。
2. **`occupied` 键语义损失**：原为 `Pending != nil || dispatchState == running || Occupied` 三者析取，其中「有在飞 pending」信号需消费者从 `transport_state` 加仍然发出的 `pending` 对象重建。已跨语言全仓核验：无任何消费者读取该键（命中项全为 `com_thread_occupied`、`session_worker_occupied` 等不同概念，或归档文档散文）。

## 移交观察

design 阶段 3 项 + 实施期新发现 6 项，共 9 条已写入 Design Doc 第 9/10 节与 change `design.md`。其中影响后续改动的三条：

1. `Busy` 在前台写超时后保留过期值（`BusyKnown=false` 但不写 `st.Busy`）。任何新增 `st.Busy` 读取点必须先查 `BusyKnown`。当前所有读取点均已守卫。
2. 三个命名陷阱：`actionStateUnsafeUntilVerified`、`actionStateDispatchedUnknown`（均为 `wait_state`/`error_code` 字面值来源，前缀误导）、`timeoutSAPActionDispatchState`（函数名含 `DispatchState` 子串但无关）。
3. design 文档 3 处事实错误已更正记录：遗漏第五个 `ReadinessState` 读取点（`pollInterval`）；`markSessionReadinessProbeFailed` 在 base-ref 与 HEAD 均不存在；tasks.md 4.4 要求删除 `actionStateDispatchedUnknown` 是错的。
