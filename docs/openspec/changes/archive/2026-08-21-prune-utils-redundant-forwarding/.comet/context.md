# Comet Design Handoff

- Change: prune-utils-redundant-forwarding
- Phase: design
- Mode: compact
- Context hash: 9b9cc6eae02e89f4b6e1969c15fb0e0ac0d7bf1806945bf87f3f54f063a83236

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## docs/openspec/changes/prune-utils-redundant-forwarding/proposal.md

- Source: docs/openspec/changes/prune-utils-redundant-forwarding/proposal.md
- Lines: 1-106
- SHA256: e9a9f64b5542c5e443c51f9d25cbb13deec87f24e1097a071fa2a70e2cd6c393

[TRUNCATED]

```md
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

```

Full source: docs/openspec/changes/prune-utils-redundant-forwarding/proposal.md

## docs/openspec/changes/prune-utils-redundant-forwarding/design.md

- Source: docs/openspec/changes/prune-utils-redundant-forwarding/design.md
- Lines: 1-109
- SHA256: 47fcafefc3546e57662ababb5cac7f73eaa777eb14b9469479bf95f55ce86b01

[TRUNCATED]

```md
## Context

动机与实测证据见 `proposal.md — Why`，此处只列约束边界。

**上一个 change 的产物形态**：`decompose-utils-com-manager` 把 `ComManager` 拆成 `staExecutor` / `comSTAState` / `busyBinding` / `callPipeline` 四个协作者，`ComManager` 降为门面。当时的硬约束是**导出面既有签名冻结**，因此 5 个 `Call*`/`Get*`/`Put*` 导出方法被原样保留在门面上并逐一转发。

**本 change 与该约束的关系**：冻结是上一轮为控制风险采用的手段，不是永久契约。实测确认这 5 个方法外部零调用后，冻结已无保护对象——继续保留只是让转发链多一跳。本 change 有意解除该约束，并以「外部零调用 + `sapgui/`/`handle/` 零改动」作为替代的安全依据。

**风险等级与上一轮不同**：上一轮涉及状态所有权迁移，编译器无法捕获「所有权划分是否仍满足 STA 亲和性」。本轮全部是删符号、移文件、改调用路径——**漏改必然构建失败**。

## Goals / Non-Goals

**Goals（设计层面）：**

- 建立一条可复用的判据，区分「携带信息的单行函数」与「纯冗余转发」，使本次清理不退化为「删掉所有短函数」
- 让 `com_api.go` 的 11 个包级函数**写法统一**——当前 5 个经门面、6 个直穿 pipeline 的分裂是本 change 要消除的核心不一致
- build 约束与实际依赖对齐，使「哪些文件是 Windows-only」可由文件头直接读出，而非靠全局假设

**Non-Goals（设计层面）：**

- 不追求减少文件数。20 个文件、平均 173 行对 Go 是健康区间；问题在边界不齐，不在数量
- 不引入任何抽象来「统一」转发。本 change 的方向是**移除中间层**，不是替换中间层
- 不改变 `GetComManager()` 单例语义与 `sapgui.Init()` 调用链

## Decisions

### D1 — 判据：单语句函数是否携带信息

**决定**：以「该函数是否携带调用方无法从被调方直接获得的信息」为唯一判据。

| 携带的信息类型 | 实例 | 处置 |
|---|---|---|
| 默认值 | `NewComLocatorByID` → `NewComLocatorByIDWithContext(id, nil)` | 保留 |
| 绑定常量 | `GetSapGuiExe` → `getSapExe("saplogon.exe")` | 保留 |
| 命名层边界 + 多调用者 | `busyBinding.markSessionUncertain` → `b.guard.markUncertain(...)`（2 个调用者：`commanager.go:47` 的 `onTaskTimeout` 接线、`com_busy_guard.go:101`） | 保留 |
| **无**（同名转同名） | `ComManager.CallVoidMethod` → `m.pipeline.CallVoidMethod(...)` | 删除 |
| **无**（零调用者） | `ComManager.markSessionUncertain`、`runInSTA[T]` | 删除 |

**为什么需要显式判据**：不写下来的话，「消除代理方法」这个目标会被后续改动误读为「短函数即冗余」，从而误删 `NewComLocatorByID` 这类真正有价值的重载。独立扫描发现的 10 处转发中有 3 处属于「携带信息」——比例不低，判据不是多余的形式。

### D2 — 三跳链的压平方向：向下对齐，而非向上

**决定**：把 5 个包级函数改为直调 `pipeline`（与同文件另外 6 个一致），删除门面上的 5 个方法。

**否决的替代**：把 6 个直穿的改回经门面（即为 `callMethodString` 等补 6 个 `ComManager` 导出方法）。否决理由：

1. 会**新增 6 个导出符号**，扩大公共面，与「消除冗余」的目标相反
2. 门面方法的存在理由是「让调用方能持句柄调用」，但实测外部 100% 使用包级形态、0% 使用方法形态——为不存在的用法保留 API 是投机
3. 上一轮归档 change 的记录显示，`sapgui/` 的 879 处句柄形态调用已在更早一轮被系统性转为包级形态，方法形态是被主动淘汰的路径

**分界线的本质**：当前 5 vs 6 的分裂，判据是「被调方法是否导出」——导出的走门面，未导出的直穿。这是**实现细节泄漏成了调用约定**，不是设计。压平后 11 个统一直穿，判据消失。

### D3 — 导出面缩小的安全依据

**决定**：接受导出面 59 → 54，以三重证据替代「签名冻结」这一原有保护：

1. **外部方法形态调用实测为 0**（5 个方法逐一 grep 核验）
2. **调用点形态分布**：全仓 1500+ 处用的是包级形态 `utils.CallVoidMethod(...)`，与被删方法无关
3. **硬性验收**：`sapgui/` 与 `handle/` 必须零改动。若这两个包出现任何改动，即证明存在未被 grep 发现的外部依赖，须立即停止并回退

第 3 条是关键——它把「我相信没有外部调用」变成「编译器与 diff 共同证明没有外部调用」。

### D4 — 文件边界：按「包装器与实现同处」判断，而非按行数

**决定**：合并 `com_conversion.go` 到 `com_helpers.go`；保留 `com_event_pump_windows.go`（48 行）与 `session_event_windows.go`（30 行）。

**判据不是行数，是内聚**：

- `com_conversion.go` 的 `variantToStringSliceOnCOMThread` 调用的正是 `com_helpers.go` 的 `variantToStringSliceWith`——**包装器与实现分居两文件**，读者无规则可预判某个 VARIANT helper 的位置。这是真实的导航成本，合并有实质收益。
- `com_event_pump_windows.go` 是全包唯一直接 syscall `user32` 的地方；`session_event_windows.go` 是事件回调栈内的 no-reenter 约束区。两者虽小，但各自是**语义上自洽的独立单元**，合并只会稀释这两个约束的可见性。

**推论**：文件数从 20 变为 20（减 `com_conversion.go`、增 `com_api.go`）。本 change 不以减少文件数为目标。

### D5 — build 约束对齐

**决定**：`sap.go` 与 `com_helpers.go` 补 `//go:build windows`；`valid.go` 保持无约束。

**依据**：实测 Windows 专有包依赖行数——`sap.go` 2 处、`com_helpers.go` 3 处、`valid.go` 0 处。前两者是遗留不一致，靠「整个项目只在 Windows 构建」掩盖。

**须记录的行为变化**：补约束后，非 Windows 平台上 `utils` 包会变为「只含 `valid.go` 且可编译」，而此前是编译失败。对本项目（COM 决定只能 Windows）无实际影响；但若将来要让 `valid.go` 被跨平台复用，这是必要前提。此变化应在 tasks 的验收项中显式记录，不作为隐藏副作用。

```

Full source: docs/openspec/changes/prune-utils-redundant-forwarding/design.md

## docs/openspec/changes/prune-utils-redundant-forwarding/tasks.md

- Source: docs/openspec/changes/prune-utils-redundant-forwarding/tasks.md
- Lines: 1-55
- SHA256: f7fbf5e2abbd663ff4b04255f28a34a41186038b16334178a651e4f5586bb90e

```md
## 1. 基线与证据固定

- [ ] 1.1 确认起点干净：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条均无输出
- [ ] 1.2 生成导出面基线快照：`go doc -all ./utils | grep -E "^(func|type|const|var) " > .comet/baseline/exports-before.txt`，确认为 **59 条声明**
- [ ] 1.3 记录 `utils/` 文件数与行数基线（当前 20 文件），供收尾比对

## 2. 死代码清理（迁移第 1 层）

- [ ] 2.1 删除 `ComManager.markSessionUncertain`（`utils/commanager.go:102-105`）。删除前用 grep 复核零调用者：`commanager.go:47` 与 `com_busy_guard.go:101` 调的是 `busyBinding` 的同名方法，不是它
- [ ] 2.2 删除 `runInSTA[T]` 泛型（`utils/commanager.go:107-111`）。删除前复核零调用者
- [ ] 2.3 内联 `resolveDispatchByIDOnCOMThread`（`utils/com_locator.go:230-233`）到其唯一调用者 `utils/com_locator.go:196`，改为直接调用 `GetComManager().executor.resolveDispatchByID(state, r.id)`
- [ ] 2.4 修正 `utils/sta_executor.go:471` 的注释名实不符（注释写 `resolveDispatchByIDOnCOMThread`，函数名实为 `resolveDispatchByID`）
- [ ] 2.5 本层验证：三条门禁均无输出；导出面与 1.2 基线比对**应无任何变化**（本层删的全是未导出符号）；提交

## 3. 文件边界与 build 约束（迁移第 2 层）

- [ ] 3.1 把 `utils/com_conversion.go` 的两个函数（`variantToStringSliceOnCOMThread`、`rawPropertyString`）移入 `utils/com_helpers.go`，使 `variantToStringSliceOnCOMThread` 与其调用的 `variantToStringSliceWith` 同处一文件；为 `com_helpers.go` 补 `oleutil` 导入
- [ ] 3.2 删除 `utils/com_conversion.go`
- [ ] 3.3 为 `utils/com_helpers.go` 补 `//go:build windows` + `// +build windows`（实测 3 处 Windows 专有包依赖）
- [ ] 3.4 为 `utils/sap.go` 补 `//go:build windows` + `// +build windows`（实测 2 处 Windows 专有包依赖）
- [ ] 3.5 确认 `utils/valid.go` **保持无 build 约束**（实测 0 处 Windows 依赖，是本包唯一真正跨平台的文件）
- [ ] 3.6 核验 build 约束一致性：遍历 `utils/*.go`，确认「有 Windows 依赖 ⟺ 有 build 约束（tag 或 `_windows.go` 文件名）」，唯一例外是零依赖的 `valid.go`
- [ ] 3.7 本层验证：三条门禁均无输出；导出面无变化；提交。**在提交信息中记录已知行为变化**：补约束后非 Windows 平台上 `utils` 变为「只含 `valid.go` 且可编译」（此前编译失败），对本项目无影响

## 4. 包级 API 迁出（迁移第 3 层）

- [ ] 4.1 新建 `utils/com_api.go`（带 `//go:build windows` 约束），文件头注释说明：本文件是包级 API 表面，与 `com_methods.go` 的七步调用管道是两件事
- [ ] 4.2 把 `com_methods.go` 中 `// Package-level convenience functions` 标记之后的 11 个包级函数整体迁入 `com_api.go`，**本层不改变它们的调用路径**（保持 5 个经门面、6 个直穿的现状）
- [ ] 4.3 本层验证：三条门禁均无输出；导出面无变化（仅文件位置变动）；`com_methods.go` 行数由 532 降至约 475；提交

## 5. 三跳链压平（迁移第 4 层，**唯一 BREAKING 层**）

- [ ] 5.1 把 `com_api.go` 中 5 个经门面的函数改为直接调 pipeline，与同文件另外 6 个统一：`GetComManager().CallVoidMethod(...)` → `GetComManager().pipeline.CallVoidMethod(...)`；`CallMethodValue`、`CallLocatorMethod`、`GetPropertyValue`、`PutVoidProperty` 同理
- [ ] 5.2 核验 `com_api.go` 全部 11 个函数均为 `GetComManager().pipeline.xxx` 形态，无一经门面
- [ ] 5.3 删除 `ComManager` 上的 5 个导出方法：`CallVoidMethod`、`CallMethodValue`、`CallLocatorMethod`、`GetPropertyValue`、`PutVoidProperty`（`utils/commanager.go:75-100` 区段）
- [ ] 5.4 核验 `ComManager` 剩余方法均为有实际去向的转发或本身有逻辑，无零调用者残留
- [ ] 5.5 导出面核验：声明行 **59 → 54**，diff 差异**恰为被删的 5 个 `ComManager` 方法，无第六处**
- [ ] 5.6 **硬性验收**：`git diff --name-only <base-ref>...HEAD -- sapgui/ handle/` 返回**空**。若有任何输出，说明存在未被 grep 发现的外部依赖，**立即停止并回退本层**
- [ ] 5.7 本层验证：三条门禁均无输出；独立成 commit（便于单独回退）

## 6. 文档更新（迁移第 5 层）

- [ ] 6.1 更新 `CLAUDE.md` 的 `utils/` 目录描述：现写「工具函数 (6 个文件)」且列有已不存在的 `helper.go` / `win.go`，改为按四协作者结构（`staExecutor` / `comSTAState` / `busyBinding` / `callPipeline` + `ComManager` 门面）的准确描述，文件数为实际值
- [ ] 6.2 更新 `CLAUDE.md` 设计模式表中已过时的 `utils/commanager.go` 条目（现描述为「单 OS 线程串行执行 COM 调用」，实际该职责已在 `sta_executor.go`）
- [ ] 6.3 本层验证：文档描述与 `ls utils/*.go` 实际结果一致；提交

## 7. 收尾验证

- [ ] 7.1 完整门禁：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条均无输出
- [ ] 7.2 导出面终检：声明行 59 → 54，差异**恰为 5 个 `ComManager` 方法**，无其他增减
- [ ] 7.3 调用点范围终检：`sapgui/` 与 `handle/` 改动文件数均为 **0**；全部改动落在 `utils/` 与 `CLAUDE.md`
- [ ] 7.4 判据核验（`design.md — D1`）：确认 `NewComLocatorByID`、`GetSapGuiExe`、`busyBinding.markSessionUncertain` 三个「携带信息」的单行函数**未被误删**
- [ ] 7.5 非目标核查：`TaskTimeout`/`SetTaskTimeout` 仍成对存在；`com_event_pump_windows.go` 与 `session_event_windows.go` 仍独立；两个探针函数仍独立；`busy_guard.go`/`com_busy_guard.go` 仍分立；`staEventSinkRegistration` 未改动；`utils` 不 import `config`
- [ ] 7.6 统计并记录：`utils/` 文件数与净行数变化、`ComManager` 方法数变化
- [ ] 7.7 记录构建证据：`comet state record-check prune-utils-redundant-forwarding build --command "go build ./... && go vet ./... && gofmt -l ." --exit-code 0`

```
