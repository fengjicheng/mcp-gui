---
comet_change: stabilize-debugger-alv-workflows
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-07-stabilize-debugger-alv-workflows
status: final
---

# Debugger、ALV 与导出工作流稳定化设计

## 1. 设计边界

本设计深化 OpenSpec change 的 `proposal.md`、`design.md` 与三份 capability spec，不扩展范围。实现继续遵守：coordinator 不持有 COM 对象；需要 SAP GUI COM 的逻辑只在 pipe worker 的 STA 线程执行；同一 session 同时最多一个实际 COM action；未知副作用结果不得自动重试。

## 2. 现状与故障模型

### 2.1 Debugger continue

`handleDebuggerControl` 在 worker 内发送按钮 `Press()` 或 F8。`callPipeWorker` 在 coordinator 侧维护 `sessionRuntimeState.Pending`、Busy 预检、transition expectation 和 worker final callback。若 `Press()` 阻塞，前台调用可超时，但 worker 仍持有 inflight；source session 恢复或从 registry 消失后，旧 worker 的 final callback 可能晚于新 session 发现，导致 occupied 状态不能收敛。

### 2.2 wait_for_processing

`session/wait_processing` 是安全探测动作，但同一 session 的 debugger action 期间仍会遇到 pending/inflight 状态。它不能向同一 worker 发第二个 COM 调用；需要从 coordinator 纯数据状态返回观察结果。

### 2.3 ALV 参数与类型

GridView action 的 worker 实现已有按行列读取能力，但 handler 路由会把 `get_cell` 语义落到 `get_current_cell`，造成 `row_index` 和 `column` 丢失。Table 读取可能只依据 `GuiShell` 静态类型；SAP GUI 的 `SubType` 才能说明其实际是 GridView 还是其他 shell 子类。

### 2.4 Export 时间与菜单

`gridViewExportPipeResult` 当前将裸整数 `75000` 传给 `time.Duration` 参数，实际 deadline 为 75 微秒，`Milliseconds()` 结果为 0。worker 流程参考 `explore/dbconn.py`，但不同 SAP 系统的菜单项可能不一致，必须先观察 `CurrentContextMenu`。

## 3. 目标状态模型

### 3.1 Execution transition modes

所有可能改变执行职责、活动窗口或 session 拓扑的 execution-capable action 都必须区分两种 transition mode：`new_session_handoff` 表示 session 拓扑出现新的 debugger session；source session 的 Busy 可能变化，也可能始终为 false，不能把 Busy 变化作为必要前提。`in_session_exclusive` 表示 session identity 和拓扑没有迁移，原 session 内的执行/调试动作仍在执行或等待恢复；不得等待 registry 删除 source，也不得创建虚假的 `debug_session_id`。窗口级 Busy 只能作为可选诊断字段，不能作为默认完成条件。

在现有 `sessionTransitionExpectation` 上补充明确的阶段语义，而不新增持久化数据库：

```text
idle
  └─ dispatch accepted → source_pending
       ├─ new_session_handoff + candidate verified → source_routing_suspended/handoff_verified
       ├─ in_session_exclusive + session readiness recovered → same_session/debugger_ready
       ├─ source absent + no candidate → source_routing_suspended/exited
       └─ timeout without evidence → source_pending/dispatched_unknown
```

每次 transition 绑定 `RequestID`、`SourceSessionID`、`BaselineLifecycleEpoch`、`DispatchStarted`、`TransitionMode`、`CandidateSessionID`、`ResultSessionID` 和 session Busy/拓扑证据。`new_session_handoff` 确认迁移后只暂停 source 的普通路由（`RoutingSuspended=true`），不把仍存在的 source 从 registry 生命周期中删除；`in_session_exclusive` 保留原 session identity。

#### `new_session_handoff` 完成证据

- 完整 session scan 发现新 session；
- 新 session Busy 可验证为 false/可操作，或窗口标题/程序签名确认 debugger；
- source Busy 变化作为诊断证据记录，但不是完成必要条件；
- response 返回经验证的 `debug_session_id`，后续请求不得路由到 source 的普通 GUI 操作。

#### `in_session_exclusive` 完成证据

- session 数量与 identity 未新增/迁移；
- 原 session 的 Busy/readiness 证据已记录并恢复为可操作，或 execution state 为 `debugger_ready`/`exited`；
- 窗口级 Busy 若能可靠读取则作为附加诊断，不可读取时不阻塞状态收敛；
- response 保留原 `session_id`，不返回新的 handoff session。

只观察到 Busy 变化但无法分类时，状态保持 `dispatched_unknown`，不得清 pending。

### 3.2 迟到回调规则

`completeWorkerDispatch`、Busy successor 和 debugger handoff finalizer 写回 session state 前，必须校验 request id 与 lifecycle epoch。若 session 已退役、epoch 不匹配或 transition 已完成，回调只记录 diagnostic，不得重新设置 `Pending`、`Occupied` 或清除新 session 的状态。

### 3.3 Wait 查询规则

在 `wait_for_processing` 入口先读取 session snapshot：

- `Pending` 存在且 action 属于 debugger control：返回 `wait_state=debugger_action_pending`、request id、dispatch accepted、execution state 和最近 Busy/registry 证据。
- `new_session_handoff` 已暂停 source 普通路由且存在 handoff/result：返回 `wait_state=debugger_handoff_verified` 或 `debugger_exited`。
- `in_session_exclusive`：返回 `wait_state=debugger_exclusive_pending`，附带 session Busy/readiness 证据，不等待新 session。
- 无 pending：继续现有单 worker Busy/processing probe。

此分支只读 `sessionManager`，不调用 COM，不改变 gate bypass 的安全含义。

## 4. 组件与代码职责

### 4.1 `handle/session_manager.go` 与 polling

- 增加 debugger transition 的阶段/证据字段或集中 helper，避免各 handler 手动拼状态。
- 增加“安全退役 source session”的原子操作：校验 request/epoch、标记 retire、生成最终 snapshot、唤醒 `dispatchChanged`。
- 复用 `refreshRegistryFromWorkers` 的 topology 完整性判断；只有完整扫描确认 source 缺失时才允许从 pending 转到 retired。
- 保持 Busy=false 只能清除安全标志，不能单独完成有副作用 debugger action。

### 4.2 `handle/worker_dispatch.go`

- 在 execution intent 识别为可能改变执行职责或拓扑的 action 时注册/更新 expectation；不能只识别 debugger control。
- final callback 统一走 epoch 校验；source retired 后的 worker terminal completion 仍要 settle pending channel，但不能复活 session。
- handoff response 直接返回已验证 `debug_session_id`；未验证时返回 pending/unknown 证据。

### 4.3 `handle/debugger_worker_actions.go` 与相关 handler

- 保持 SAP 控件按文档的按钮/VKey/菜单调用，不在 worker 内增加第二个 COM 线程。
- 响应统一输出 `dispatch_accepted`、`execution_state`、`wait_state`、`request_id` 和 `session_id`。
- 变量名入口、visible row 查找、watch 添加后校验全部调用同一个 `EqualFold` 规范化 helper；显示值/显示名称使用 SAP 原文。

### 4.4 Grid/Table handler

- 为 `grid_view get_cell` 建立显式 action 分支，调用 `GuiGridView.CellValue(row, column)`，回显 row/column。
- `table_read` 找到组件后先读取 `GuiShell.SubType()`；对 `GridView` 使用 `CreateComponent(..., "GuiGridView")`，对 `TableControl` 使用现有 table 路径；SubType 失败时返回阶段化错误。
- coordinator 只传 payload，所有 COM 类型转换留在 worker。

### 4.5 Export worker

- coordinator 使用 `75*time.Second`，确保 `DeadlineMS=75000`。
- worker 在 `PressToolbarContextButton("&MB_EXPORT")` 后以短轮询读取 `CurrentContextMenu()`；枚举 id/text/position，写入诊断字段。
- 目标项优先使用配置/既有流程中的 `&PC`，但仅当枚举证据确认存在；不存在时返回 `export_menu_item_unavailable`，不尝试其他功能码。
- 保存对话框控件仍按现有 `DY_PATH`、`DY_FILENAME`、`DY_FILE_ENCODING`、`btn[0]` 和 `btn[11]` 流程执行；每个阶段错误都带 `stage`。

## 5. 关键时序

### 5.1 Execution transition handoff（以 Continue 为例）

```text
handler
  → callPipeWorker registers transition/request
  → source worker marks sap_action_dispatched
  → execution action may block; foreground returns timeout or handoff wait
  → polling records source Busy evidence and complete topology/session readiness evidence
  → new session found? suspend source routing + verify candidate
  → no new session? wait for in-session exclusive session readiness recovery
  → candidate verified? return debug_session_id; same-session recovery returns original session_id
  → late source callback settles worker pending, epoch mismatch cannot mutate new state
```

### 5.2 Export

```text
coordinator deadline = 75*time.Second
  → worker find GuiGridView
  → PressToolbarContextButton("&MB_EXPORT")
  → observe CurrentContextMenu and enumerate items
  → verified &PC item? select it : return menu diagnostic
  → fill DY_* fields and confirm
  → return file_path + stage evidence
```

## 6. 错误与可观测性

必须区分以下情况，禁止统一成 `worker_dispatch_failed`：

- `action_not_dispatched`：deadline 到期前 SAP action 未发送。
- `dispatched_unknown`：已发送但 COM/拓扑没有最终证据。
- `debugger_action_pending`：仍有可查询的 inflight action。
- `debugger_handoff_verified`：新 debugger session 已验证。
- `export_menu_not_ready` / `export_menu_item_unavailable`：菜单阶段失败。
- `subtype_unavailable` / `unsupported_runtime_subtype`：ALV 运行时类型阶段失败。

日志字段至少包含 `request_id`、`session_id`、`worker_pid`、`dispatch_accepted`、`lifecycle_epoch`、`transition_mode`、`source_busy_before`、`source_busy_after`、`topology_count_before`、`topology_count_after`、`execution_state`、`wait_state`、`stage` 和 `error_code`。窗口级 Busy 字段仅在 API 可可靠读取时作为可选诊断字段。不得把 `timeout_ms=0` 当作正常配置。

## 7. 实施顺序与回滚

1. 先改 export duration、grid cell action、SubType 分派和变量比较；这些改动不改变 session 状态机。
2. 增加 debugger lifecycle helper 和 wait snapshot 分支。
3. 将 worker final callback 接入 epoch/retire 校验，再补 handoff 响应。
4. 逐步运行 fmt/vet/build；任何阶段失败只回滚对应实现提交，不回滚已确认的 OpenSpec 产物。

## 8. 验证策略

- 静态验证：`go fmt ./...`、`go vet ./...`、`go build ./...`。
- 代码检查：确认 `get_cell` 不再调用 `CurrentCell*`，export `DeadlineMS=75000`，SubType 失败有明确 error code，迟到 callback 有 epoch guard。
- SAP GUI 手工验证：`gt_item`/`GT_ITEM` watch；指定 row/column cell；GuiShell subtype GridView table read；打开 export 菜单并记录 id/text；分别验证 F8 新 session handoff（完整拓扑发现新 session + 新 session Busy/readiness 可验证，source Busy 可保持 false）和同一 session 内 F8 独占（拓扑不变 + 原 session Busy/readiness 恢复）；窗口级 Busy 如不可可靠读取不作为验收条件；再检查 `check_gui_busy scope=all_sessions`、`session_manage action=list` 和对应 session response；在 action pending 时调用 `wait_for_processing` 并确认返回 `debugger_action_pending`。

## 9. 设计限制

本设计不承诺在没有 SAP GUI 拓扑证据时判断 `Press()` 最终是否成功；此时必须保留 `dispatched_unknown` 并阻止副作用重试。`&PC` 若经真实菜单枚举证明不适用，另开针对性 spec/implementation 调整，不在本 change 中猜测。

## 10. 泛化的 Session 状态模型（已确认）

本节覆盖并取代仅以 F8 描述触发条件的表述。调试迁移由“动作意图 + Busy 证据 + 拓扑事件 + worker 生命周期”共同决定，而不是由某一个功能键决定。

### 10.1 四层状态

`sessionRuntimeState` 的设计语义分为四层，禁止用单一 `state` 字段推断所有含义：

```text
transport_state: idle | occupied | pending | retired
readiness_state: busy_false | busy_true | busy_unknown
execution_state: none | dispatching | dispatched_unknown
                 | in_session_exclusive | new_session_handoff
                 | execution_exited | completed
routing_state:   normal | suspended | debugger_candidate
                 | debugger_verified | retired
```

`Busy=false` 只证明目标 session 在该次探测时可以继续发 COM；它不能证明动作已完成、没有进入 debugger，或没有创建新 session。

### 10.2 Execution intent

请求在派发前获得结构化 intent：

```text
may_create_session | may_enter_debugger | may_change_activity
ordinary_write     | read_only
```

`may_enter_debugger` / `may_change_activity` 至少覆盖 `debug/control` 的 step/continue/stop、F5-F8 相关 `session/send_vkey`、Execute/Debug 按钮、`abap_editor/execute`/debug actions，以及能够执行 OKCode 的菜单或 toolbar action。断点设置是 ordinary_write，但后续执行动作必须保留观察窗口。

### 10.3 统一触发链

```text
classify intent
  -> register transition expectation
  -> require worker idle and Busy=false
  -> dispatch action and record dispatch_accepted
  -> observe worker final, Busy/readiness, topology and debugger signature
  -> resolve new_session_handoff, in_session_exclusive,
     execution_exited, no_session_transition or dispatched_unknown
```

同一 worker 存在 inflight action 时不得并发发送 Busy probe；此时 readiness 必须保持 `busy_unknown`，直到 worker final 或安全 successor probe 提供新证据。

### 10.4 Request-bound 与外部观察

transition expectation 同时支持：

- `requested`：绑定 `request_id`，由当前 action 创建；
- `externally_observed`：没有 request id，由 watcher/topology 发现延迟断点或外部 session 切换。

新 session 只有在 candidate Busy/readiness 可验证且 debugger signature 匹配时才能返回 `debug_session_id`。source Busy 可以始终为 false；确认 handoff 后只暂停 source 的普通路由，不删除仍存在的 source 生命周期。

### 10.5 收敛不变量

1. 未取得 Busy=false 且 worker idle 证据，不得派发普通 COM action。
2. 已 dispatch 但证据不足时必须保持 `dispatched_unknown`，禁止自动重试。
3. `Busy=false` 只能清除安全锁，不能单独清除有副作用 action 的 transition。
4. 所有 final callback、Busy successor 和 candidate verification 必须校验 request/lifecycle/candidate token。
5. session 被销毁后保留 tombstone 直到 pending、Busy probe 和 verification 全部收口；迟到回调不得复活旧状态。

### 10.6 逻辑验收矩阵

设计必须覆盖：F5/F6/F7/F8 同 session 独占、新 debugger session handoff、source Busy 不变、execute 后延迟断点、worker timeout、Busy probe 失败、candidate 非 debugger、candidate 被销毁、同一 connection 的并发 execution action，以及旧 callback 晚于 session_destroyed 的场景。

## 11. Verify 反馈：ActiveSession 与 Busy 双证据退出

### 11.1 观测来源

scanner worker 在现有 STA COM 边界内读取文档化 `GuiApplication.ActiveSession`，将其 `Id` 规范化为 `con[n]/ses[n]`，并在读取完成时记录 `active_session_observed_at`。coordinator 不直接读取 COM，只保存 scanner 返回的最新有效观测。

### 11.2 收敛条件

对统一 `debug/control` expectation，只有以下条件全部成立才产生 `execution_exited`：

1. expectation 已 `DispatchStarted=true`；
2. ActiveSession 观测时间严格晚于 `DispatchStartedAt`；
3. ActiveSession 等于 debugger target 所关联的 source；
4. source `BusyKnown=true && Busy=false`、`Pending=nil`、`UnsafeUntilVerified=false` 且未 retire；
5. expectation 仍为 pending，防止迟到观测覆盖已收敛 transition。

### 11.3 状态写回

收敛后 expectation 的 result 为 `execution_exited`、result session 为真实 source；source execution 改为 completed、routing 恢复 normal，并清除旧 handoff 关联。debugger target 的 transport/pending 不被强制清理，其迟到 worker final 继续走现有 request/lifecycle guard。

同步 debugger handler 和 `wait_for_processing` 都必须回显 `source_session_id`/`result_session_id`，让调用方直接切回主窗口。continue 或 step 命中下一断点时 ActiveSession 仍为 debugger，不满足本规则。
