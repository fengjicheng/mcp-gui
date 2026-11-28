## Why

`handle/` 同时包含 MCP coordinator 和 pipe worker。coordinator 只负责校验、session 路由与 worker 调度；worker 才会实际调用 SAP GUI。现有实现的问题不是 `handle` 使用了 `utils` 这个包名，而是部分 worker 绕过 `sapgui` 的文档化组件封装，直接执行通用 COM 属性、方法和事件读取：

- `worker_press_direct.go`、`worker_grid_direct.go`、`debugger_worker_context.go` 等直接使用 `utils.Get/Put/Call*` 操作 Text、Tooltip、SetFocus、CaretPosition。
- `pipe_worker_windows.go` 使用 `StrictCollection*` 和 locator primitive 枚举或重建 session，形成两套集合错误语义。
- `pipe_worker_windows.go` 的事件回调直接依赖 `go-ole/oleutil` 读取 Session.Id。
- `worker_dispatch.go` 通过 `GetComManager()` 取得内部单例，只为读取 task timeout。

原方案试图让 `handle` 完全停止 import `utils`，把执行上下文、Busy 探针、进程检测和 Landscape 等能力以类型别名或薄函数“门面”再导出到 `sapgui`。该方案违反项目硬规则：`sapgui/*` 只允许封装 `sap_gui_scripting_api8.00PL08.txt` 中的对象、方法、属性与事件，不能成为通用运行时或环境工具包。

本 change 改为收紧**语义边界**：组件 COM 操作必须走 `sapgui`；非组件运行时基础设施继续由其所有者 `utils` 提供，`handle` 可直接使用高层 API，但不得直接调用低层 COM primitive。

## What Changes

- **保持 `sapgui` 文档边界**：不新增执行上下文、Busy 探针、进程、Landscape、连接串、VARIANT、timeout 或事件参数门面；本 change 新增/修改的 `sapgui` 成员必须能在 SAP GUI Scripting API 8.00 PL08 中找到对应语义。
- **允许 `handle -> utils` 高层基础设施依赖**：执行上下文、session 探针、进程/Landscape、连接串、VARIANT 转换、集中式 locator 组装与事件参数解码仍由 `utils` 提供。
- **禁止 `handle` 低层 COM 直连**：清除通用 Get/Put/Call helper、`GetComManager`、`go-ole`、`oleutil`，以及 `comp.Ref()` 后继续调用低层 COM helper 的路径。
- **控件语义回归 `sapgui`**：Text、Tooltip、SetFocus、CaretPosition、窗口标题等操作改用文档化组件方法。CaretPosition 只允许 GuiTextField、GuiCTextField、GuiPasswordField 和 GuiLabel，不向 GuiVComponent 臆造属性。
- **统一集合错误语义**：`GuiComponentCollection.Count/Length` 返回 `(int32, error)`，`ElementAt/Item` 传播 Count error；迁移调用方后删除冗余的 `StrictCollectionCount/ElementAt`。
- **集中非组件胶水**：两处 session locator 拼装收敛到 `handle` 私有 helper；事件 Session.Id 在 `utils` 的同步 no-reenter helper 中读取；`utils.COMTaskTimeout()` 隐藏 ComManager 单例。
- **保持功能一致**：允许调整 `handle` 内部函数签名和文件组织，但 MCP 工具名称、参数、响应结构、成功路径和外层错误上下文保持一致。

明确不做：

- 不把本 change 扩大为全量审计或清理 `sapgui/` 的历史代码；只约束本次新增和修改内容。
- 不改 `utils` 的 STA、Busy、超时和引用计数算法。
- 不改变 coordinator/worker 进程边界，不让 coordinator 直接访问 SAP GUI COM。
- 不新增或运行测试；项目门禁为格式、静态检查与构建。
- 不以真机 SAP 抽验为交付门禁；相关运行时风险记录为待验债务。
- 不引入第三个 `sapruntime`/`sapcom` 包，也不在 `handle` 再造一层 utils 门面。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

无。现有 MCP 可观测契约不变；本 change 只调整内部依赖和错误传播。

因此 `.openspec.yaml` 继续使用 `skip_specs: true`，不创建虚假的 capability delta。

## Impact

**主要源码范围：**

- `handle/worker_press_direct.go`、`worker_grid_direct.go`、`debugger_worker_context.go`、`debugger_row_control.go`：组件语义迁移。
- `sapgui/GuiComponentCollection.go` 及其全仓调用方：Count/Length error 传播。
- `handle/pipe_worker_windows.go`、`login_session.go`：集合枚举、session locator、事件 sink。
- `utils/com_session_probe.go`：删除失去用途的 StrictCollection workaround。
- `utils/commanager.go`：增加包级 timeout 读取入口。
- `utils/session_event.go`：增加 Windows-only、同步、no-reenter 的事件参数读取 helper。

**依赖规则：**

```text
handle coordinator -> worker dispatch only

handle worker -> sapgui   (文档化组件语义)
handle worker -> utils    (高层运行时基础设施)
sapgui        -> utils    (全部 COM helper 与类型转换)
utils          -X-> sapgui
handle         -X-> go-ole / oleutil
```

**主要稳定性收益：**

- COM Count/Length 失败不再伪装成空 connection/session/child 集合。
- 事件回调不再由 handle 直接操作 borrowed dispatch，降低泄漏和 STA 重入风险。
- 控件成员由文档化类型约束，避免向不支持的组件发送 CaretPosition。
- 删除门面别名和 StrictCollection workaround，减少重复 API 与长期漂移。

静态构建和扫描只能证明结构与编译一致性，不能替代 SAP 长会话、Busy/debugger handoff 和事件压力验证。
