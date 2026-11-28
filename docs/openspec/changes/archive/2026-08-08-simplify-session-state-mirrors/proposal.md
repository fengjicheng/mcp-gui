## Why

`handle/session_manager.go` 的 `sessionRuntimeState` 并列维护 7 条状态轴（`State`、`TransportState`、`ExecutionState`、`RoutingState`、`DispatchState`、`ReadinessState`、`ActionState`），其中 5 条不携带独立信息，只是其他轴的机械镜像。镜像轴散落在约 40 处写入点上，每次新增状态流转都必须记得同步全部镜像，漏改一处就产生自相矛盾的 session 状态，而编译器无法检出这类错误。

真相源不唯一是这里的根本问题，字段数量只是症状。

## What Changes

- 从 `sessionRuntimeState` 删除 5 个派生镜像字段：`DispatchState`、`Occupied`、`ActionState`、`ReadinessState`、`State`
- 保留 5 项 COM 无法直接回答的独立事实：`TransportState`、`ExecutionState`、`RoutingState`、`Busy` + `BusyKnown` 三态、`UnsafeUntilVerified`，以及 `transitionExpectations` 握手机制
- 把 `failed_before_dispatch` 提升为 `ExecutionState` 的合法取值。这是删 `ActionState` 的前置条件：`ExecutionState=none` 当前同时对应 `ActionState=none`（初始）和 `ActionState=failed_before_dispatch`（派发前失败），直接删会丢掉这一位信息
- **BREAKING** MCP 响应移除 5 个键：`dispatch_state`、`occupied`、`action_state`、`readiness_state`、`state`。保留 `transport_state`、`execution_state`、`routing_state`、`busy`、`busy_known`、`unsafe_until_verified`
- `worker_dispatch.go:79` 的派发阻塞判定改读 `transport_state`，不再读 `dispatch_state`。这是唯一一处派生键参与**行为**决策而非仅上报的地方
- `element_handlers.go:806-815` 的 all_sessions 聚合 readiness 改由 `busy` / `busy_known` 表达

## Capabilities

### New Capabilities

- `session-state-reporting`: 约束 coordinator 通过 MCP 工具上报 session 运行时状态的字段集与语义——哪些状态轴对外可见、每条轴的取值域、以及派生信息为何不出现在响应中。本次首次固化该契约，同时收窄它。

### Modified Capabilities

无。已核验 `debugger-lifecycle` spec 只约束 `execution_state` 及 `debugger_ready` / `exited` / `pending` / `dispatched_unknown` 的可区分性，这些取值全部保留；新增 `failed_before_dispatch` 取值不削弱既有区分要求。`alv-grid-operations` 与 `gui-data-export` 不涉及 session 状态字段。

## Impact

**对外契约面（MCP 客户端可见）**

- `KnownSessionInfo`（`session_manager.go:245-270`）的 json tag：删 `state`、`readiness_state`
- `snapshotLocked`（2565-2597）与 `sessionStateSnapshot` 空 session 默认值（1858-1869）的 map 键：删 `dispatch_state`、`action_state`、`readiness_state`、`state`、`occupied`
- `enrichSessionStateFields`（`worker_dispatch.go:764-789`）拷贝清单同步收窄，该函数把状态键注入几乎所有工具响应
- 受影响工具：`session_manage list`、`check_gui_busy all_sessions`、`worker_diagnostics`，以及所有经 `enrichSessionStateFields` 富化的响应

**代码改动面**

- `handle/session_manager.go` 为主：`setTransportStateLocked`（2505-2518）与 `setExecutionStateLocked`（2520-2531）的镜像赋值整体移除；`compatStateLocked`（2735-2756）和 `effectiveState`（2539-2563）当前都**读** `ReadinessState`，须改读 `Busy` / `BusyKnown`；1838 `st.State = "busy"`、2337 `st.State = "retired"` 是绕过 compat 函数的字面量直写点，须一并处理
- `handle/worker_dispatch.go`：行为判定 + 拷贝清单
- `handle/element_handlers.go`：760-768 条目构造、806-815 聚合推导
- `handle/worker_diagnostics_handlers.go`：49-53 条目构造

**非目标**

- 不收敛为「COM 枚举 session list + `Busy()`」最小模型。仓库既有结论已否决该方向：COM 枚举对调试 session 返回空，而 event sink 的 `CreateSession` 回调能捕获到，这正是 registry 需要三个来源（`auto_login` / `com_enumeration` / `event_watcher`）的原因；且调试器激活时 COM 调用会挂起（`comTaskTimeoutSeconds` 因此从 120 降到 20），`Busy()` 不是可靠的同步 bool，`BusyKnown` 三态必须保留
- 不改 `transitionExpectations` 握手机制、busy 轮询频率、worker 生命周期

**验证方式**

按 CLAUDE.md，本项目禁止新增测试文件，交付门禁为 `go build ./...`、`go fmt ./...`、`go vet ./...`。删字段的收益之一是编译器会直接定位全部残留引用。

**已知邻接风险（本次不扩范围，仅记录）**

`enrichSessionStateFields` 会用 coordinator 的 `execution_state` 覆盖 worker 在 `debugger_worker_actions.go:140-144` 写入的 `exited` / `debugger_ready` / `pending`。这是既有行为，非本次引入；因本次要改该函数的拷贝清单，故在此登记，供 design 阶段判断是否需要单独 change。
