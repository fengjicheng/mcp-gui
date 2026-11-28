# Brainstorm Summary

- Change: prune-utils-redundant-forwarding
- Date: 2026-08-20
- 状态：**已定稿**（用户已确认设计方案）

## 确认的技术方案

### F1 — 删除 `markSessionUncertain` 会级联出死字段

`m.busy` 的**唯一**使用点是 `commanager.go:104`，即将被删除的 `ComManager.markSessionUncertain` 方法体内。删掉该方法后 `ComManager.busy` 成为只写不读的死字段。

**决定**：一并删除 `busy` 字段。`busyBinding` 改由 `newComManager()` 的局部变量持有——它只需在构造期接线给 `executor.onTaskTimeout` 与 `newCallPipeline(executor, busy)`，此后不再需要从 `ComManager` 访问。字段数 3 → 2（`executor`、`pipeline`）。

`m.pipeline` 不同：虽然它当前的 5 处使用点也全在待删方法内，但 `com_api.go` 会经 `GetComManager().pipeline.xxx` 访问它，**字段必须保留**。

### F2 — D1 判据修正为二维

open 阶段 design.md 的 D1 把判据表述为「是否携带信息」，核对全部 10 处转发时发现不完备：

`runInSTA[T]`（`commanager.go:109`）**确实携带信息**——提供默认值 `execution=nil`，形态与保留项 `NewComLocatorByID` 完全相同。但调用者数为 **0**。按原表述会被误判为应保留。

**修正后的判据**：

```
保留 ⟺ (携带信息) ∧ (调用者数 > 0)

携带信息 = 0             → 删除（纯转发）
携带信息 > 0, 调用者 = 0  → 删除（死代码）
携带信息 > 0, 调用者 > 0  → 保留
```

全部 10 处逐项对照：

| # | 符号 | 函数体 | 携带信息 | 调用者 | 处置 |
|---|---|---|---|---|---|
| 1 | `busyBinding.markSessionUncertain` | `b.guard.markUncertain(…)` | 命名层边界 | 2（`commanager.go:47`、`com_busy_guard.go:101`） | 保留 |
| 2 | `NewComLocatorByID` | `…WithContext(id, nil)` | 默认值 | 1 外部（`sapgui/GuiComponent.go:23`） | 保留 |
| 3 | `GetSapGuiExe` | `getSapExe("saplogon.exe")` | 绑定常量 | 1 外部（`handle/session_handlers.go:68`） | 保留 |
| 4–8 | `ComManager` 的 5 个 `Call*`/`Get*`/`Put*` | `m.pipeline.X(…)` | 无（同名转同名） | 各 1 内部，外部 0 | 删除 |
| 9 | `ComManager.markSessionUncertain` | `m.busy.markSessionUncertain(…)` | 无 | 0 | 删除 |
| 10 | `runInSTA[T]` | `runInSTAWithExecutionContext(e, nil, …)` | 有（默认值） | 0 | 删除 |

### F3 — build 约束变更对现有构建路径零影响（已实地查证）

- `examples/` 4 个文件均 import utils，使用 3 个符号：`ComTaskPolicyBounded`、`NewComExecutionContext`（均来自已有 windows 约束的 `com_execution_context.go`）、`IsSAPConnectionStringValid`（来自 `valid.go`）
- **examples 不使用 `sap.go` 或 `com_helpers.go` 的任何符号**
- 无 CI 配置（无 `.github/workflows`、`.gitlab-ci.yml`、`Makefile`）
- Windows 上零变化；非 Windows 上改动前整包编译失败，改动后只含 `valid.go` 可编译但 examples 仍失败

**结论**：对任何现有构建路径零影响。副产品是 utils 在非 Windows 上变为部分可导入（仅 `IsSAPConnectionStringValid`），属精度提升。

### F4 — 逐层 diff 形状预期

| 层 | diff 应出现 | diff **不应**出现 | 核验 |
|---|---|---|---|
| 1 死代码 | `commanager.go` 删 2 函数 + `busy` 字段；`com_locator.go` 删 4 行改 1 行；`sta_executor.go` 改 1 行注释 | 任何新增函数；任何导出符号变化 | 声明行 59 → 59 |
| 2 文件边界 | `com_conversion.go` 删除；`com_helpers.go` +2 函数 +1 import +2 行 tag；`sap.go` +2 行 tag | 移动的两个函数体内容变化 | 移动函数体与原文逐字相同 |
| 3 API 迁出 | `com_methods.go` 删末尾 11 函数；`com_api.go` 新建含相同 11 函数 | 函数体变化（本层不改调用路径） | 11 个函数体逐字相同 |
| 4 BREAKING | `com_api.go` 5 处改直调 pipeline；`commanager.go` 删 5 方法 | `sapgui/` 或 `handle/` 任何改动 | 声明行 59 → 54，差异恰为 5 方法 |
| 5 文档 | 仅 `CLAUDE.md` | 任何 `.go` 改动 | — |

### F5 — 第 4 层回退边界

依赖方向：第 4 层依赖第 3 层（`com_api.go` 须先存在），反之不然。

- 回退第 4 层需恢复：`commanager.go` 的 5 方法 + `busy` 字段 + `newComManager` 的 busy 接线；`com_api.go` 的 5 处调用改回门面形态
- 第 1–3 层不受牵连，收益全部保留
- 若要回退第 3 层，须先回退第 4 层

### F6 — `com_api.go` 文件头契约

契约须给出可执行判断而非原则：

```
收录标准：调用方无需持有 ComManager 句柄即可使用的包级函数。职责仅是把调用
转发给进程级单例的协作者，函数体应为单行 return。

不收录：任何含判断、循环、错误加工或状态访问的逻辑——那属于对应的协作者文件
（调用管道在 com_methods.go，STA 派发在 sta_executor.go）。

判断依据：若某个新增的包级函数需要写第二行，说明它承担了转发之外的职责，
应该先在协作者上落地，再在此处加一行转发。
```

## 关键取舍与风险

- **主动解除上一轮的导出面冻结**。冻结在上一轮是必要的（状态所有权迁移，风险面须压到最小）；本轮全部是编译器可捕获的机械变换，且实测后冻结已无保护对象。替代保护是「`sapgui/`+`handle/` 零改动」硬性验收
- **第 4 层是唯一 BREAKING 层**，独立成 commit
- `com_helpers.go` 合并后约 305 行，仍在健康区间；合并的是同类内容，不引入新职责
- 补 build 约束会改变非 Windows 平台行为（F3 已证零影响，作为已知变化记录）
- 「消除代理方法」可能被后续改动误读为「短函数即冗余」——F2 的二维判据写入 Design Doc 作为防线

## 测试策略

项目禁止测试文件，门禁仅 `go build` / `go vet` / `gofmt -l`。本 change 把正确性尽量转为编译器或确定性 diff 可证：

| 手段 | 证明什么 | 强度 |
|---|---|---|
| `go build ./...` | 删符号/移文件无遗漏引用 | 编译期 |
| `go doc` 声明行 diff | 导出面变化恰如预期 | 确定性 diff |
| 移动函数体逐字比对 | 第 2、3 层未改坏内容 | 确定性 diff |
| `git diff --name-only -- sapgui/ handle/` 为空 | 删除的导出方法确无外部依赖 | 确定性 diff |
| `go vet` / `gofmt -l` | 格式与常见错误 | 静态 |

**无法这样证明的部分（须如实标注）**：`sapgui/`+`handle/` 零改动只能证明「编译期无引用」，不能排除反射或字符串拼接的动态调用。已核查该项目不使用反射调用 COM 方法（调用点全是直接函数调用），但这是**人工核查结论，不是编译器保证**——是本 change 唯一非机械可证的环节。

## Spec Patch

无。`.openspec.yaml` 设 `skip_specs: true`（纯内部清理）。设计过程中未发现任何 spec 级行为变更：调用路径缩短但语义不变，被删的导出方法外部零调用，MCP 可观测响应不变。
