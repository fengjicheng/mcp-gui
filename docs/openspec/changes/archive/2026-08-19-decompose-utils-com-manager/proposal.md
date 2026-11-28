## Why

`utils/` 是 18 个文件、3291 行的 SAP GUI COM 层底座，被 `sapgui/`（88 文件）与 `handle/`（66 文件）以 1500+ 处调用消费。2026-08-15 的 `refactor-utils-com-layer` 已经合并了 4 份重复的 STA 调用脚手架、删除死常量、收窄导出面并修了 3 个缺陷；那一轮解决的是**同层内的横向重复**。本轮针对的是它**明确未触及的纵向问题**：职责归属与可配置性。

- **`ComManager` 是 God Object，上一轮只做了文件级拆分而非职责拆分。** `commanager.go:6-18` 的文件头注释列出 5 个"已拆分到专门模块"，但 `com_methods.go`、`com_busy_guard.go`、`com_errors.go`、`com_request_scope.go` 中的函数**仍全部是 `*ComManager` 的方法**——文件分了，类型没分。单一类型同时承担：STA 线程生命周期、任务队列、超时配置、ScriptingEngine 缓存、Busy 守卫、请求作用域缓存、事件 sink 所有权、错误格式化、类型转换、COM 调用管道。其中 `isOleError`（`com_errors.go:19`）、`ToBool`/`ToInt32`（`commanager.go:628-631`）根本不使用接收者 `m`，是纯函数披着方法外壳。

- **COM 任务超时是全局可变状态，而承载它的参数对象早已存在却没用上。** `m.taskTimeout`（`commanager.go:61`）与 STA channel 共用同一把 `m.mu`，每次派发要取三次锁读它（`commanager.go:391 / 417 / 478`）；且它是进程级可变的——`SetTaskTimeout` 可在任意时刻改写，正在排队的任务与其超时判据之间没有绑定关系。与此同时 `ComExecutionContext`（`com_execution_context.go:25`）**已经是每次 COM 调用随目标传递的执行策略参数对象**，它携带了 `TaskPolicy`，唯独没携带 timeout。策略的两半被拆在了两个所有权层级上。

- **时间与边界常量无配置入口，与已配置化的超时形成不一致。** `comTaskTimeoutSeconds` 有完整的 config → `sapgui.Init` → `SetTaskTimeout` 注入链路，但同为运行时调优参数的 Busy 守卫 TTL（`busy_guard.go:18-19`，200ms / 10s）只是包级常量；消息泵 tick（`commanager.go:239`，10ms）、父链遍历深度（`com_dispatch.go:30`，16）、BSTR 长度上限（`com_helpers.go:83,91`，65536 / 4096）连常量都不是，是内联字面量。同一层内两套待遇。

- **上一轮只审计了导出面，遗漏了非导出死代码。** 其 proposal 原话是"66 个导出名中 20 个零外部引用，但**无一是真死代码**"——该结论对导出面成立，但 `containsAny`（`com_errors.go:31`）与 `isApplicationTreeMutation`（`com_busy_guard.go:108`）是**非导出且全仓零调用者**的真死函数，未被覆盖。

现在做的理由：下一个已规划的 change 要接入 session 级事件（StartRequest / EndRequest / ProgressIndicator / AbapScriptingEvent）并需要**多个 sink 共存**（见 `2026-08-17-fix-event-sink-com-safety` 的 Why 与 `commanager.go:121-123` 的字段注释）。多 sink 会同时触碰 STA 生命周期、事件订阅所有权和消息泵三块职责——正是当前全部糊在 `ComManager` 上的那三块。先完成职责拆分，后续接线才不会在 God Object 上继续叠加。

## What Changes

**职责拆解（本 change 的定义性工作）**

- 把 `ComManager` 按职责拆为独立协作类型：STA 执行器（线程生命周期 + 任务队列 + 消息泵）、Busy 守卫绑定层、请求作用域缓存、COM 调用管道。`ComManager` 保留为**门面（Facade）**，`GetComManager()` 的进程级单例语义与 `sapgui.Init()` 调用链（`sapgui/GuiComponent.go:1219-1225`）不变。
- 不使用接收者的伪方法降为包级纯函数：`isOleError`、`ToBool`/`ToInt32` 的方法转发外壳（`commanager.go:628-631`）。

**超时参数化**

- 把 COM 任务超时并入 `ComExecutionContext`，与既有的 `TaskPolicy` 合为同一个执行策略参数对象。`execution == nil` 的默认路径仍取配置值，行为与重构前一致。
- `SetTaskTimeout` / `TaskTimeout()` / `COMTaskTimeout()` 的导出签名保持不变（`COMTaskTimeout()` 有外部调用点 `handle/worker_dispatch.go:584`）。

**常量配置化 — 配置化 ≠ 改默认值**

- 新增 config 项承载 Busy 守卫 TTL，字段风格对齐既有 `comTaskTimeoutSeconds`。**默认值保持 200ms / 10s 不变**。
- 消息泵 tick、父链遍历深度、BSTR 长度上限从内联字面量提升为具名常量（是否进一步配置化在 design 阶段定夺）。

**死代码与残留样板清理**

- 删除真死代码：`containsAny`（`com_errors.go:31`）、`isApplicationTreeMutation`（`com_busy_guard.go:108`）、`sapProcessInfo.ParentPID`（`sap.go:60`，只写不读）。
- 删除 `busyGuard` 懒初始化的 3 份死分支（`com_busy_guard.go:24 / 33 / 82`）——单例构造 `commanager.go:126` 已保证其非 nil。
- 收敛写了 3 遍的反向释放循环（`com_locator_target.go:63-66 / 70-73 / 87-89`）。

**`staCallPolicy` 增量打磨（打磨上一轮的成果，非推翻）**

- `staCallPolicy`（`com_methods.go:15-33`）是上一轮合并 4 份脚手架的产物，方向正确但落地形态有毛刺：4 个 bool 标志 + `logVerbosity int` 魔数（0/1/2）在管道内散成 10 处 `>= 1` / `>= 2` 判断，还需要 `init()`（`com_methods.go:92-103`）用 panic 兜"防零值陷阱"。改为构造器/选项模式，把零值约束移到编译期。

**明确不做（非目标）**

前三条是对既有归档决策的尊重，不因本轮范围更深而推翻：

- **不合并两个探针函数** `ProbeSessionBusyByID` / `ReadIdleSessionIdentityByID`。`2026-08-15-refactor-utils-com-layer` 已明确列为非目标：一次 `runInSTAWithExecutionContext` = 一个排队 `comTask`，"先读 Busy 再读身份"在单 task 内原子；拆开会让 Busy 在两次读取间翻转，违反 `debugger-lifecycle` 的「禁止并发 Busy probe 和普通 COM action」，并丢失 MCP 可观测的 `probe_phase` 字段。`wrapProbeError` 是该轮的"窄去重"成果，保留。
- **不合并 `busy_guard.go` 与 `com_busy_guard.go`**。同一归档 change 明确其为"纯状态机 vs ComManager 绑定"的干净分层。
- **不改动 `staEventSinkRegistration` 的聚合语义**。`2026-08-17-fix-event-sink-com-safety`（缺陷 E）刚落地；`commanager.go:121-123` 注明"单 sink 语义是有意的；多 sink 只需把该字段换为 registration map"。本次拆解必须**保留该演进路径**，不得使多 sink 接线变难。
- **不改变 Busy 门控判定语义**：TTL 默认取值、uncertain 语义、bypass 清单均不变。
- **不改变 utils 任何导出 API 签名**。1500+ 调用点零改动（`CallVoidMethod` 265、`CallMethodValue` 228、`GetPropertyValue` 161、`VariantAs` 137、`GetInt32Property` 135…）。
- 不改动 `sapgui/` 与 `handle/` 的业务逻辑。
- 不改变 STA 单线程串行模型、进程隔离模型、COM 引用计数策略。
- 不新增测试文件（项目交付门禁为 build + 静态检查，见 `CLAUDE.md` "Verification" 节）。
- 不做真机 SAP 抽验作为门禁（与既有归档 change 做法一致，记为待验债务）。

**不拆分为多个 change 的理由**：单包重构，各部分强耦合——职责拆解依赖死代码清理与常量收敛先行，否则要在移动中的目标上做手术；导出面冻结意味着不存在可独立设计、构建、验证、归档的对外能力切片。

## Capabilities

### New Capabilities

无。本次不引入新能力。

### Modified Capabilities

无。现有 4 个 spec（`alv-grid-operations`、`debugger-lifecycle`、`gui-data-export`、`session-state-reporting`）定义的都是 MCP coordinator 的响应契约，均未规定 utils COM 层的内部类型结构、超时所有权或常量取值来源。

本 change 为纯内部重构：导出面签名冻结、Busy 门控判定语义不变、TTL 默认值不变、MCP 可观测响应不变。因此 `.openspec.yaml` 设置 `skip_specs: true`，不臆造 spec 增量来满足校验。此处理与两个同类归档 change（`2026-08-15-refactor-utils-com-layer`、`2026-08-17-fix-event-sink-com-safety`）一致。

## Impact

**直接改动**

| 范围 | 内容 |
|------|------|
| `utils/`（18 文件 3291 行） | 职责拆解主体。核心集中在 `commanager.go`(631)、`com_methods.go`(489)、`com_session_probe.go`(288)、`com_helpers.go`(269)、`busy_guard.go`(247)、`com_locator.go`(230)、`com_request_scope.go`(175) |
| `config/` | 新增 Busy 守卫 TTL 配置项（`ConfigType.go` + `config.go` 默认值），风格对齐 `comTaskTimeoutSeconds` |
| `ComExecutionContext` 构造点 | 4 处（`NewComExecutionContext` 3 处 + `NewScopedComExecutionContext` 1 处），承载 timeout 并入 |

**不涉及**：`sapgui/` 业务逻辑、`handle/` 业务处理器、`tools_register.go`、MCP 响应结构与错误文案。

**依赖**：`github.com/go-ole/go-ole v1.3.0`、`golang.org/x/sys/windows`。均不升级。

**风险**

`utils/` 是全部 36 个 MCP 工具的公共底座，回归会同时影响所有工具；项目禁止测试文件，无自动化回归网。与上一轮"改名、删句柄、降可见性"的机械变换不同，**本轮的职责拆解涉及状态所有权迁移**（`comSTAState` 的 engine 缓存 / requestScopes / eventSink 归属重划），编译器无法捕获所有权划分是否保持了"只有 STA worker 可访问缓存根对象"的既有约束。

缓解措施：

1. 导出面冻结 —— 用 `go doc -all ./utils` 重构前后对比作为硬证据，口径为「既有符号逐行一致 + 新增符号显式列举并单独审查」（配置注入入口是必要的新增导出，见 `design.md — D7`），任何既有签名漂移立即暴露
2. 分层提交 —— 死代码清理、常量收敛、超时参数化、职责拆解各自独立成 commit，可逐层回退
3. 所有权约束逐点核对 —— `cacheRequestDispatchOnSTA` / `retainRequestDispatchOnSTA` / `invalidateExecutionScopeOnSTA` / `releaseExecutionScope` / `releaseRequestScopes` 的 AddRef/Release 配平与 STA 亲和性在 design 阶段列表核对
4. 多 sink 演进路径保留 —— 拆解方案须显式论证 `eventSink` 字段能平滑升级为 registration map

**验收方式**：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过，外加 `go doc -all ./utils` 导出符号的重构前后对比（既有符号逐行一致 + 新增符号显式列举）。不依赖真机 SAP 测试作为门禁。

**已知待验债务**：COM 层行为的真机确认继续记为待验债务，与项目现有做法一致。
