## Why

当前 SAP GUI worker 在 ABAP 调试器、ALV 读取和导出路径上存在多处“请求已发送但状态不可收敛”或“调用参数与实际动作不一致”的问题。日志已经证明 export 的 75 秒注释对应了 75 微秒运行时值，而调试器生命周期、变量大小写和 ALV 参数/类型问题会让后续请求被错误阻塞或读取错误对象；需要在一个 change 中统一修复并保留可诊断状态。

## What Changes

- 为 debugger continue/step/stop 建立可收敛的 source-session 与 debugger-session 生命周期状态；旧 worker/session 退役后仍可查询最终结果。
- 为 `wait_for_processing` 增加 debugger 状态查询路径，继续遵守单 worker、禁止并发 COM 的安全门禁。
- 修正 debugger 变量查找与结果校验的大小写一致性，避免 `gt_item` 与 SAP 返回的 `GT_ITEM` 被误报为失败。
- 修正 `grid_view get_cell` 的 action 映射，使 `row_index` 与 `column` 原样传递到 worker。
- 修正 `table_read` 对 `GuiShell` 的静态类型判断，读取 `SubType` 后动态识别 `GuiGridView`。
- 修正 export 调度超时为 `75*time.Second`，并在菜单操作前确认 `CurrentContextMenu` 与菜单项就绪；不猜测或强制替换 SAP 功能码。
- 统一返回 `dispatch_accepted`、`execution_state`、`wait_state` 和诊断信息，使超时、未派发和结果未知可区分。

## Capabilities

### New Capabilities

- `debugger-lifecycle`: debugger 控制动作、source/debug session handoff、变量诊断和安全状态查询。
- `alv-grid-operations`: ALV GridView/Table 读取动作的参数保真和运行时控件类型解析。
- `gui-data-export`: ALV 导出超时、菜单就绪检查和可诊断结果返回。

### Modified Capabilities

- 无。仓库当前没有可复用的既有 OpenSpec capability；本 change 将上述行为首次固化为规范。

## Impact

- 代码：`handle/worker_dispatch.go`、`handle/session_manager*.go`、`handle/debugger_*.go`、`handle/worker_grid_direct.go`、`handle/worker_table_direct.go`、`handle/export_handlers.go` 及相关 handler 路由。
- 运行时：pipe worker pending/inflight、session registry、debugger handoff 和 COM 调用时序；不改变 SAP GUI 文档定义的 COM API。
- 用户可见行为：错误状态更准确，`get_cell`/`table_read` 参数生效，export 不再立即因微秒级 deadline 返回 `dispatched_unknown`。
- 成本：中等偏高。预计涉及 6-10 个 Go 文件、一次完整 worker 生命周期设计、静态构建与 vet 验证；需要真实 SAP GUI 场景确认 debugger 退出和导出菜单行为。`&PC` 是否有效保持为运行时证据问题，不在本 change 中臆改。
