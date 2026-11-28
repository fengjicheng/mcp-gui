## Context

参见 `proposal.md` 的问题背景。当前 coordinator 通过 pipe worker 串行执行 COM，`sessionManager` 保存纯数据状态；这是必须保留的安全边界。问题集中在三个交界处：worker COM 调用可能永久不返回、handler 到 worker 的 action/payload 映射不保真、静态 `GuiShell` 类型不足以确定 ALV 实际子类型。

`explore/dbconn.py` 的导出实现与 Go 路径一致，均使用 `&MB_EXPORT → &PC → btn[0] → DY_* → btn[11]`。因此日志中的 `invalid argument` 只能证明当时菜单状态或该系统菜单项不可用，不能单独证明 `&PC` 永久错误。

## Goals / Non-Goals

**Goals:**

- 让 debugger 控制动作即使在 COM `Press()` 不返回时也能安全收口 coordinator 的生命周期状态。
- 提供不发起并发 COM 的 debugger lifecycle 查询。
- 保证 ALV handler 参数和运行时控件类型正确到达 worker。
- 让 export 使用真实 75 秒超时并输出菜单阶段证据。

**Non-Goals:**

- 不允许对同一 session/worker 并发执行 COM。
- 不改变 `sapgui/*` 的文档 API，不引入非 SAP GUI Scripting API 接口。
- 不根据一次日志错误猜测替换 `&PC`，不增加旧版本兼容或 fallback 功能码。
- 不新增测试文件；按项目规则使用格式化、vet、build 和真实 SAP GUI 场景验证。

## Decisions

### 1. 将 debugger 状态查询与 COM 执行分离

控制动作仍由目标 pipe worker 串行执行；`wait_for_processing` 在检测到 debugger pending/inflight 时，读取 `sessionManager` 的纯数据 snapshot 和 transition expectation，而不是向 occupied worker 再发 COM 请求。这样既能查询状态，也不会破坏 STA/单 worker 约束。

替代方案“让 wait 绕过 inflight gate 并调用同一个 worker”会制造并发 COM 或永久排队，因此拒绝。

### 2. 用模式化生命周期证据退役或恢复 debugger worker

F8 超时分为 `new_session_handoff` 和 `in_session_exclusive`。前者在完整拓扑发现并验证新 debugger session 后暂停 source 的普通 GUI 路由，但不要求 source Busy 必须变化，也不删除仍存在的 source registry 生命周期；后者在拓扑未迁移时保留原 session，等待 session Busy/readiness 与 execution state 恢复。窗口级 Busy 仅在 API 可可靠读取时作为附加诊断，不作为默认完成条件。两种模式都由 `sessionManager` 依据 lifecycle epoch 防止旧回调污染新状态。不会简单清空 pending；每次结束必须携带 request id、dispatch 是否已发生和最终证据。

替代方案“看到任一 Busy=false 就清 pending”无法判断动作是否执行或属于哪种 transition，可能导致重复 F8 或错误 handoff，因此拒绝。

### 3. 在 handler-worker 边界保持 action 语义

`get_cell` 保持为“按指定 row/column 读取”的独立 worker action，payload 显式携带 `row_index` 与 `column`；`get_current_cell` 继续只查询当前焦点。二者不再互相映射。

### 4. 在 worker 内解析 shell 的运行时子类型

`table_read` 找到组件后先读取文档定义的 `GuiShell.SubType`，再使用现有组件工厂构造 `GuiGridView` 或 `GuiTableControl`。类型不可识别时返回静态类型、subtype 和 element id，不新增 coordinator COM 分支。

### 5. export 采用时间单位修正与菜单证据

handler 将裸整数 `75000` 改为 `75*time.Second`。worker 在 `PressToolbarContextButton("&MB_EXPORT")` 后轮询 `CurrentContextMenu` 的短暂就绪窗口，枚举菜单项并记录实际 id/text；仅在目标功能码可观察时选择它。保存对话框仍沿用现有 `DY_PATH`、`DY_FILENAME`、`DY_FILE_ENCODING` 和确认按钮流程。

如果目标菜单项不可观察，返回诊断而不是猜测另一个功能码。若真实系统证明功能码不同，后续依据捕获的 id 另行调整规范或实现。

### 6. 变量名称使用统一规范化比较

watch 添加、行查找和事后校验统一使用 trim + `EqualFold`；响应保存 SAP 实际显示名称，并可附带 requested name。值的比较仍保持原语义，不对 ABAP 值做大小写折叠。

## Risks / Trade-offs

- [暂停 source 路由时 COM 动作实际上仍在 SAP 内继续] → 只有在 topology/lifecycle 证据明确时暂停普通路由，并保留 `dispatched_unknown`，禁止自动重试有副作用动作。
- [scanner 证据延迟导致 pending 多保留数秒] → 状态查询返回 request id 和最近证据，优先安全而非激进清理。
- [不同 SAP 系统的 export 菜单 id 不同] → 输出菜单枚举诊断，不实现未经验证的功能码 fallback。
- [修改 session lifecycle 影响范围较大] → 将路由暂停逻辑限定为 execution-capable transition，使用 lifecycle epoch 防止迟到回调写回。
- [真实 SAP GUI 验证依赖交互环境] → 静态验证保证构建；交付时明确记录需要手工验证的 continue、wait、ALV 和 export 场景。

## Migration Plan

1. 先修复低风险的 timeout、payload、subtype 和变量校验。
2. 再实现 debugger lifecycle snapshot、source 路由暂停与 worker pending 收口。
3. 运行 `go fmt ./...`、`go vet ./...`、`go build ./...`。
4. 在真实 SAP GUI 中依次验证变量 watch、指定 cell 读取、GuiShell/GridView table read、export 和 debugger continue/查询。
5. 若生命周期修复出现回归，回滚本 change 的实现提交；状态字段均为内存态，无持久数据迁移。

## Open Questions

- 当前 SAP 系统中 `&PC` 的菜单项 id/text 需在超时修复后由 `CurrentContextMenu` 诊断确认；该结果只决定是否另行修改功能码，不改变本次“先检查菜单证据”的方案。

## Confirmed Session State Model

本 change 的 debugger lifecycle 不再以 F8 作为唯一触发器。所有可能改变执行职责、活动窗口或 session 拓扑的 action 都先声明 execution intent，再由 Busy、topology、debugger signature 和 worker lifecycle 共同收敛。

### State layers

```text
transport_state: idle | occupied | pending | retired
readiness_state: busy_false | busy_true | busy_unknown
execution_state: none | dispatching | dispatched_unknown
                 | in_session_exclusive | new_session_handoff
                 | execution_exited | completed
routing_state: normal | suspended | debugger_candidate
               | debugger_verified | retired
```

Busy=false is a dispatch/readiness fact only. It is not proof that an execution action completed or that no debugger handoff occurred.

### Execution intent and trigger coverage

`may_enter_debugger` or `may_change_activity` covers `debug/control` step/continue/stop, F5-F8 `session/send_vkey`, Execute/Debug buttons, ABAP editor execute/debug actions, and menu/toolbar/OKCode actions that can execute code. Breakpoint writes remain ordinary writes, but the following execution action keeps the observation window open.

### Resolution rules

```text
intent -> expectation -> Busy=false preflight -> dispatch_accepted
       -> observe worker final + Busy/readiness + topology + signature
       -> new_session_handoff | in_session_exclusive
          | execution_exited | no_session_transition
          | dispatched_unknown
```

The manager supports request-bound expectations and externally observed expectations from the watcher. A new debugger session is returned only after candidate Busy/readiness and debugger identity are verified. Source Busy may remain false; source ordinary routing is suspended without deleting the source lifecycle.

While the worker has an inflight COM action, `wait_for_processing` reads the coordinator snapshot and does not issue a concurrent Busy call. Busy=false may clear an unsafe flag only when no request remains pending; it cannot by itself resolve an execution transition. All late callbacks require request, lifecycle, candidate and verification token checks.

### ActiveSession 驱动的 debugger 退出收敛

真实日志表明，debugger control 已派发后，debugger worker 可能继续阻塞在 COM `Press()`，debugger session 也可能继续存在于拓扑中；与此同时，SAP 已把前台活动窗口切回关联 source，且 source 已恢复 `Busy=false`。因此，“debugger session 从拓扑消失”不能作为退出的必要条件。

scanner 在同一 STA worker 内读取文档化的 `GuiApplication.ActiveSession`，返回规范化 `active_session_id` 及实际观测时间。`sessionManager` 只在以下证据同时成立时将对应 `debug/control` expectation 收敛为 `execution_exited`：

1. control expectation 已记录 dispatch，且 ActiveSession 观测时间严格晚于本次 dispatch；
2. ActiveSession 已切回与 debugger target 关联的 source session；
3. source 当前 `BusyKnown=true && Busy=false`，且无 pending、非 unsafe、未 retire；
4. expectation 仍处于未决状态，避免迟到观测覆盖已完成的新 transition。

收敛时释放 connection transition lease，恢复 source 的 `routing_state=normal` 和 completed execution，并清除旧 handoff 关联；debugger target 的 inflight/pending 保持不变，直到其 worker 自身返回或退役。`wait_for_processing` 与同步 debugger handler 返回真实 `source_session_id`，使调用方可以直接回到已活动的主窗口。

该规则适用于所有统一 `debug/control` action，而不是只识别 F8。若 continue/step 命中下一断点，ActiveSession 仍指向 debugger，因此不会满足退出条件。
