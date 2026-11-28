## Why

用户在阅读 `utils` 时提出一个具体观察：「功能 A 函数要调用功能 B 函数，功能 B 函数什么都没做，直接调用功能 C，其实功能 A 直接调用功能 C，这种代码全是冗余代码。」

实测核实后，这个观察成立，且大部分冗余是**上一个 change（`decompose-utils-com-manager`，已于 2026-08-19 归档）留下的收尾债务**：

- **三跳链**：`utils.CallVoidMethod`（包级）→ `ComManager.CallVoidMethod`（纯转发）→ `callPipeline.CallVoidMethod`（实际工作）。同形态 5 个。这 5 个 `ComManager` 导出方法的**外部调用数为 0**，`utils` 内部也各只有一个调用者——就是对应的包级函数。
- **关键旁证**：`com_methods.go` 的 11 个包级便捷函数在同一文件里用了两种写法，**分界线是「方法是否导出」而非职责**：5 个导出的绕经门面，6 个未导出的（`CallMethodString`、`CallMethodStringSlice`、`GetLocatorProperty`、`GetBoolProperty`、`GetInt32Property`、`GetStringProperty`）**已经直接调 `GetComManager().pipeline.xxx`**。门面那一跳的存在理由只是「碰巧有个同名导出方法」，不是功能需要。
- **三处真死代码**：`ComManager.markSessionUncertain`（`onTaskTimeout` 回调改造后失去全部调用者）、`runInSTA[T]` 泛型（令牌化后 `releaseExecutionScope` 改用 `executor.runInSTAState`，失去全部调用者）、`resolveDispatchByIDOnCOMThread`（纯转发，仅 1 个调用者）。
- **文件边界错位**：`com_conversion.go` 的 `variantToStringSliceOnCOMThread` 调用的正是 `com_helpers.go` 里的 `variantToStringSliceWith`——包装器与实现分居两个文件，读者无规则可预判某个 VARIANT helper 在哪个文件。
- **build 约束遗留不一致**：`sap.go`（2 处 Windows 依赖）与 `com_helpers.go`（3 处）实际是 Windows-only 却无 `//go:build windows`，靠「整个项目只在 Windows 构建」掩盖着；`valid.go`（0 处依赖）才是本包唯一真正跨平台的文件。

现在做的理由：这些是上一轮拆解的直接产物，趁上下文尚在时清掉，避免它们沉淀为「看起来有意为之」的结构而被后续改动继承。

**流程背景**：本 change 的第一部分（文件边界与 build 约束）此前曾被直接改在 Comet 之外并推送（commit `baef69e`）；用户指出后已用 `git revert` 回退（commit `641b76e`，已推送到远端）。两部分工作现统一在本 change 内重做。

## What Changes

### 一、判据先行：区分「携带信息的单行函数」与「纯冗余转发」

本 change 不是「删掉所有单语句函数」。独立扫描全包共发现 10 处单语句转发，判据是**该函数是否携带信息**：

| 携带信息 → **保留** | 不携带信息 → **删除** |
|---|---|
| `NewComLocatorByID`：提供默认值 `execution=nil`；外部调用点 `sapgui/GuiComponent.go:23` | `ComManager.CallVoidMethod` 等 5 个：同名转同名，无默认值、无约束、无边界 |
| `GetSapGuiExe`：绑定常量 `"saplogon.exe"`；外部调用点 `handle/session_handlers.go:68` | `ComManager.markSessionUncertain`：零调用者 |
| `busyBinding.markSessionUncertain`：命名层边界，2 个真实调用者（`commanager.go:47` 的 `onTaskTimeout` 接线 + `com_busy_guard.go:101`） | `runInSTA[T]`：零调用者 |

该判据须写入 design.md，作为后续判断同类问题的依据。

### 二、死代码清理（未导出符号，导出面不受影响）

- 删除 `ComManager.markSessionUncertain`（`commanager.go:103`）——零调用者
- 删除 `runInSTA[T]` 泛型（`commanager.go:109`）——零调用者
- 内联 `resolveDispatchByIDOnCOMThread`（`com_locator.go:231`）到其唯一调用者（同文件 `:196`），并修正 `sta_executor.go:471` 的注释名实不符（注释写 `resolveDispatchByIDOnCOMThread`，函数名实为 `resolveDispatchByID`）

### 三、三跳链压平 —— **BREAKING**

- `com_methods.go` 的 5 个包级函数改为直接调 `pipeline`，与同文件另外 6 个统一
- 删除 `ComManager` 上的 `CallVoidMethod`、`CallMethodValue`、`CallLocatorMethod`、`GetPropertyValue`、`PutVoidProperty` 五个导出方法

**导出面：声明行 59 → 54。** 这是有意的 BREAKING，安全性依据：
1. 五个方法的**外部方法形态调用数实测为 0**
2. 全仓 1500+ 处调用点用的都是包级形态（`utils.CallVoidMethod(...)`），不受影响
3. 验收要求 `sapgui/`（88 文件）与 `handle/`（66 文件）**零改动**

### 四、文件边界与 build 约束

- `com_conversion.go`（32 行 / 2 函数）并入 `com_helpers.go`，使包装器与实现同处一文件
- `sap.go` 与 `com_helpers.go` 补 `//go:build windows`；`valid.go` 保持无约束
- `com_methods.go`（532 行）的 11 个包级便捷函数拆到新文件 `com_api.go`——它们是公共 API 表面，与七步调用管道不是一回事

### 五、文档

更新 `CLAUDE.md` 的 `utils/` 目录描述：现写「工具函数 (6 个文件)」且列有已不存在的 `helper.go` / `win.go`，实际为 20 个文件。改为按四协作者结构（`staExecutor` / `comSTAState` / `busyBinding` / `callPipeline` + `ComManager` 门面）的准确描述。

### 明确不做（非目标）

- **不动 `TaskTimeout` / `SetTaskTimeout` 这对**：`SetTaskTimeout` 被 `sapgui/GuiComponent.go:1222` 调用，删 getter 会让公共 API 不对称
- **不为凑数合并 `com_event_pump_windows.go`**（全包唯一直接 syscall `user32` 的地方）**与 `session_event_windows.go`**（事件回调栈内的 no-reenter 约束区）——它们小但独立是对的
- 不合并两个探针函数 `ProbeSessionBusyByID` / `ReadIdleSessionIdentityByID`（单 `comTask` 内原子性，两个归档 change 均列为非目标）
- 不合并 `busy_guard.go` 与 `com_busy_guard.go`（纯状态机 vs 绑定层的既定分层）
- 不改动 `staEventSinkRegistration` 聚合语义
- `utils` 不得 import `config`（叶子包属性）
- 不新增测试文件（项目交付门禁为 `go build ./...` + `go vet ./...` + `gofmt -l .`，见 `CLAUDE.md — Verification`）
- **不改变任何 COM 运行时行为**：本 change 全部是符号删除、文件移动与调用路径缩短，无逻辑改动

## Capabilities

### New Capabilities

无。本次不引入新能力。

### Modified Capabilities

无。现有 4 个 spec（`alv-grid-operations`、`debugger-lifecycle`、`gui-data-export`、`session-state-reporting`）定义的都是 MCP coordinator 的响应契约，均未规定 `utils` 的内部结构或 `ComManager` 的方法集。

本 change 为纯内部清理：调用路径缩短但语义不变，被删除的导出方法外部零调用，MCP 可观测响应不变。因此 `.openspec.yaml` 设置 `skip_specs: true`，不臆造 spec 增量。此处理与三个同类归档 change（`2026-08-15-refactor-utils-com-layer`、`2026-08-17-fix-event-sink-com-safety`、`2026-08-19-decompose-utils-com-manager`）一致。

## Impact

**直接改动**

| 文件 | 改动 |
|---|---|
| `utils/commanager.go`（200 行） | 删 5 个门面方法 + `markSessionUncertain` + `runInSTA[T]` |
| `utils/com_methods.go`（532 行） | 11 个包级函数迁出；5 个改为直调 pipeline |
| `utils/com_api.go` | **新建**，承载迁出的 11 个包级函数 |
| `utils/com_helpers.go`（278 行） | 并入 `com_conversion.go` 的 2 个函数；补 build 约束 |
| `utils/com_conversion.go`（32 行） | **删除** |
| `utils/com_locator.go`（233 行） | 内联包级转发 |
| `utils/sta_executor.go` | 修正注释名实不符 |
| `utils/sap.go` | 补 build 约束 |
| `CLAUDE.md` | 更新 `utils/` 目录描述 |

**不涉及**：`sapgui/`、`handle/` 的任何业务逻辑；`config/`；`main.go`；MCP 工具注册与响应结构。

**风险**

本 change 的改动全是编译器可捕获的机械变换（删符号、移文件、改调用路径），漏改必然构建失败——这是与上一个 change（涉及状态所有权迁移）本质不同的风险等级。

唯一需要人工确认的是**导出面缩小的安全性**：依据是外部方法形态调用实测为 0。缓解手段是把「`sapgui/` 与 `handle/` 零改动」作为硬性验收项——若这两个包出现任何改动，说明删除的方法确有外部依赖，须立即停止。

**验收方式**：`go build ./...` + `go vet ./...` + `gofmt -l .` 全通过；`go doc -all ./utils` 声明行 59 → 54 且差异恰为被删的 5 个 `ComManager` 方法；`git diff --name-only <base>...HEAD -- sapgui/ handle/` 返回空。

**不涉及真机验证**：本 change 无 COM 运行时行为改动，不新增真机待验债务。
