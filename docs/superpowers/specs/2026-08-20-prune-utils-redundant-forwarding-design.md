---
comet_change: prune-utils-redundant-forwarding
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-21-prune-utils-redundant-forwarding
status: final
---

# utils 冗余转发清理 — 深度技术设计

本文档是 `docs/openspec/changes/prune-utils-redundant-forwarding/design.md`（D1–D5 高层决策）的技术细化。动机见 `proposal.md — Why`，不在此重复。

高层 design.md 的 Open Questions 为空，因此本文档的价值不在「回答未决问题」，而在把机械变换的**执行细节与核对手段**写到可逐条对照的程度。

---

## 1. 判据修正：从一维到二维

### 1.1 原表述的漏洞

高层 D1 把判据表述为「该函数是否携带调用方无法从被调方直接获得的信息」。核对全部 10 处单语句转发时，`runInSTA[T]` 暴露了这个表述的不完备：

```go
// commanager.go:109
func runInSTA[T any](e *staExecutor, name string, fn func(*comSTAState) (T, error)) (T, error) {
	return runInSTAWithExecutionContext(e, nil, name, fn)
}
```

它**确实携带信息**——提供默认值 `execution=nil`，形态与被判为「保留」的 `NewComLocatorByID` 完全相同：

```go
// com_locator.go:29
func NewComLocatorByID(id string) *ComLocator {
	return NewComLocatorByIDWithContext(id, nil)
}
```

两者的唯一区别是**调用者数**：`NewComLocatorByID` 有 1 个外部调用者，`runInSTA[T]` 有 0 个。按原表述，`runInSTA[T]` 会被误判为应保留。

### 1.2 修正后的判据

```
保留 ⟺ (携带信息) ∧ (调用者数 > 0)

携带信息 = 0             → 删除（纯转发，中间层无贡献）
携带信息 > 0, 调用者 = 0  → 删除（死代码，无论形态多合理）
携带信息 > 0, 调用者 > 0  → 保留
```

两个维度缺一不可：只看「携带信息」会漏掉死代码；只看「调用者数」会误删有价值的默认值重载与命名边界。

### 1.3 全量对照表

独立扫描 `utils/*.go` 得到全部 10 处「函数体为单语句转发」的位置：

| # | 符号 | 位置 | 函数体 | 携带的信息 | 调用者 | 处置 |
|---|---|---|---|---|---|---|
| 1 | `busyBinding.markSessionUncertain` | `com_busy_guard.go:34` | `b.guard.markUncertain(…)` | 命名层边界（`busyBinding` → 纯状态机 `busyGuard`） | **2**：`commanager.go:47`（`onTaskTimeout` 接线）、`com_busy_guard.go:101` | **保留** |
| 2 | `NewComLocatorByID` | `com_locator.go:29` | `NewComLocatorByIDWithContext(id, nil)` | 默认值 `execution=nil` | 1 外部：`sapgui/GuiComponent.go:23` | **保留** |
| 3 | `GetSapGuiExe` | `sap.go:53` | `getSapExe("saplogon.exe")` | 绑定常量 | 1 外部：`handle/session_handlers.go:68` | **保留** |
| 4 | `ComManager.CallVoidMethod` | `commanager.go:78` | `m.pipeline.CallVoidMethod(…)` | 无（同名转同名） | 1 内部，外部 **0** | 删除 |
| 5 | `ComManager.CallMethodValue` | `commanager.go:83` | 同上形态 | 无 | 1 内部，外部 **0** | 删除 |
| 6 | `ComManager.CallLocatorMethod` | `commanager.go:88` | 同上形态 | 无 | 1 内部，外部 **0** | 删除 |
| 7 | `ComManager.GetPropertyValue` | `commanager.go:93` | 同上形态 | 无 | 1 内部，外部 **0** | 删除 |
| 8 | `ComManager.PutVoidProperty` | `commanager.go:98` | 同上形态 | 无 | 1 内部，外部 **0** | 删除 |
| 9 | `ComManager.markSessionUncertain` | `commanager.go:103` | `m.busy.markSessionUncertain(…)` | 无 | **0** | 删除 |
| 10 | `runInSTA[T]` | `commanager.go:109` | `runInSTAWithExecutionContext(e, nil, …)` | **有**（默认值） | **0** | 删除 |

第 4–8 项的「1 内部调用者」全部是 `com_methods.go` 中对应的包级便捷函数——即本 change 要压平的那一跳。

---

## 2. 级联：`busy` 字段随之死亡

删除第 9 项（`ComManager.markSessionUncertain`）会产生一个不在原计划内的连带效果。

`m.busy` 的**唯一**读取点就是该方法体：

```go
// commanager.go:103-105
func (m *ComManager) markSessionUncertain(sessionKey, reason string) {
	m.busy.markSessionUncertain(sessionKey, reason)   // ← m.busy 的唯一使用点
}
```

删除后 `ComManager.busy` 成为只写不读的死字段。

**处置**：一并删除。`busyBinding` 改由 `newComManager()` 的局部变量持有：

```go
func newComManager() *ComManager {
	executor := newSTAExecutor()
	busy := newBusyBinding()
	executor.onTaskTimeout = func(reason string) { busy.markSessionUncertain("", reason) }
	return &ComManager{
		executor: executor,
		pipeline: newCallPipeline(executor, busy),
	}
}
```

`busy` 只在构造期被需要——接线给 `executor.onTaskTimeout` 与 `newCallPipeline`，此后由 `callPipeline` 持有引用。`ComManager` 字段数 3 → 2。

**`pipeline` 字段必须保留**：虽然它当前的 5 处使用点也全在待删的第 4–8 项方法内，但 `com_api.go` 会经 `GetComManager().pipeline.xxx` 访问它。这是本 change 后 `pipeline` 字段的唯一存在理由，需在字段注释中写明，避免后续被误判为死字段。

---

## 3. 三跳链压平的方向

### 3.1 现状：分界线是实现细节的泄漏

`com_methods.go` 的 11 个包级便捷函数分成两派：

```
经门面（5 个）                          直穿 pipeline（6 个）
─────────────────────────────           ────────────────────────────────
CallVoidMethod                          CallMethodString
CallMethodValue                         CallMethodStringSlice
CallLocatorMethod                       GetLocatorProperty
GetPropertyValue                        GetBoolProperty
PutVoidProperty                         GetInt32Property
                                        GetStringProperty
GetComManager().X(…)                    GetComManager().pipeline.x(…)
```

分界线不是职责，而是**被调方法是否导出**——`callPipeline` 上导出的走门面，未导出的直穿。这是实现细节泄漏成了调用约定。

### 3.2 压平方向：向下对齐

**决定**：5 个改为直调 `pipeline`，与另外 6 个统一；删除门面上的 5 个方法。

**否决的替代**：为 6 个未导出方法补 6 个 `ComManager` 导出方法，让 11 个统一经门面。否决理由：

1. 会**新增 6 个导出符号**，扩大公共面，与本 change 目标相反
2. 门面方法的存在理由是「让调用方持句柄调用」，但实测外部 100% 使用包级形态、0% 使用方法形态
3. 归档 change 的记录显示 `sapgui/` 的 879 处句柄形态调用已在更早一轮被系统性转为包级形态——方法形态是被主动淘汰的路径

压平后 11 个统一为 `GetComManager().pipeline.xxx`，分界线消失。

---

## 4. 逐层 diff 形状预期

本 change 全部是机械变换，**diff 形状核验是主要的正确性手段**——类比上一个 change 用 diff 形状证明引用计数未被触碰。

| 层 | diff 中**应该**出现 | diff 中**不应该**出现 | 核验命令 |
|---|---|---|---|
| **1** 死代码 | `commanager.go`：删 2 个函数 + `busy` 字段 + `newComManager` 调整；`com_locator.go`：删 4 行、改 1 行；`sta_executor.go`：改 1 行注释 | 任何新增函数；任何导出符号变化 | 声明行 **59 → 59** |
| **2** 文件边界 | `com_conversion.go` 删除；`com_helpers.go` +2 函数 +1 import +2 行 build tag；`sap.go` +2 行 build tag | **被移动的两个函数的函数体内容变化** | 移动函数体与 `git show HEAD:utils/com_conversion.go` 逐字比对 |
| **3** API 迁出 | `com_methods.go` 删末尾 11 函数（约 56 行）；`com_api.go` 新建含相同 11 函数 | **函数体变化**——本层只移动，不改调用路径 | 11 个函数体与迁移前逐字相同 |
| **4** BREAKING | `com_api.go` 5 处 `GetComManager().X(` → `GetComManager().pipeline.X(`；`commanager.go` 删 5 个方法 | **`sapgui/` 或 `handle/` 的任何改动** | 声明行 **59 → 54**，差异恰为 5 个 `ComManager` 方法 |
| **5** 文档 | 仅 `CLAUDE.md` | 任何 `.go` 文件改动 | — |

第 2、3 层的「函数体逐字相同」是关键设计：它把「移动过程没改坏东西」从主观判断变成可机械核验的命题。

---

## 5. 回退边界

### 5.1 层间依赖

```
层1 ──┐
层2 ──┼─→ 互不依赖，可独立回退
层3 ──┘        ↑
               │ 第 4 层依赖第 3 层
层4 ───────────┘（com_api.go 须先存在）
层5 ── 仅文档，无代码依赖
```

### 5.2 回退第 4 层（唯一 BREAKING 层）需恢复

1. `commanager.go`：5 个导出方法、`busy` 字段、`newComManager` 中的 busy 接线
2. `com_api.go`：5 处调用改回 `GetComManager().X(…)` 门面形态

**第 1–3 层不受牵连**，其收益（死代码清理、文件边界、API 迁出）全部保留。

### 5.3 反向约束

若需回退第 3 层（`com_api.go` 的建立），**必须先回退第 4 层**——否则第 4 层修改的 5 处调用会失去载体文件。

---

## 6. build 约束变更的影响面

### 6.1 现状实测

| 文件 | Windows 专有包依赖 | build 约束 | 判定 |
|---|---|---|---|
| `sap.go` | 2 处 | 无 | 遗留不一致 |
| `com_helpers.go` | 3 处 | 无 | 遗留不一致 |
| `valid.go` | **0 处** | 无 | **正确** |

前两者是 Windows-only 却无标注，靠「整个项目只在 Windows 构建」这一全局假设掩盖。

### 6.2 影响面查证

- `examples/` 4 个文件均 import utils，使用 3 个符号：`ComTaskPolicyBounded`、`NewComExecutionContext`（均来自已有 windows 约束的 `com_execution_context.go`）、`IsSAPConnectionStringValid`（来自 `valid.go`）
- **examples 不使用 `sap.go` 或 `com_helpers.go` 的任何符号**
- 无 CI 配置（无 `.github/workflows`、`.gitlab-ci.yml`、`Makefile`）

### 6.3 行为变化

| 平台 | 改动前 | 改动后 |
|---|---|---|
| Windows | 正常构建 | **零变化** |
| 非 Windows | `utils` 整包编译失败 | `utils` 只含 `valid.go` 可编译；`examples/` 仍失败（需 `com_execution_context.go` 的符号） |

**结论：对任何现有构建路径零影响。** 副产品是 `utils` 在非 Windows 上变为**部分可导入**（仅 `IsSAPConnectionStringValid`），属精度提升而非回归。若将来要让 `valid.go` 被跨平台复用，这是必要前提。

该行为变化须在实施时记入 commit body，不作为隐藏副作用。

---

## 7. `com_api.go` 的文件头契约

新文件需要一条**可执行的**收录判断，而非原则性描述——否则后续改动仍会把包级函数塞回管道文件。

```go
// com_api.go 是 utils COM 层的包级 API 表面。
//
// 收录标准：调用方无需持有 ComManager 句柄即可使用的包级函数。它们的职责仅是
// 把调用转发给进程级单例的协作者，函数体应为单行 return。
//
// 不收录：任何含判断、循环、错误加工或状态访问的逻辑——那属于对应的协作者文件
// （调用管道在 com_methods.go，STA 派发在 sta_executor.go）。
//
// 判断依据：若某个新增的包级函数需要写第二行，说明它承担了转发之外的职责，
// 应该先在协作者上落地，再在此处加一行转发。
```

最后一句是本契约的可执行部分：**函数体超过一行，就说明放错了文件**。

---

## 8. 验证策略

### 8.1 风险等级与上一轮的差异

上一个 change（`decompose-utils-com-manager`）涉及**状态所有权迁移**，编译器无法捕获「所有权划分是否仍满足 STA 亲和性」，因此需要引用计数流对照表、能力令牌等设计手段来补偿。

本 change 全部是删符号、移文件、改调用路径——**漏改必然构建失败**。风险等级本质不同，验证手段也应随之简化，不必套用上一轮的重型核验。

### 8.2 手段清单

| 手段 | 证明什么 | 强度 |
|---|---|---|
| `go build ./...` | 删除符号与移动文件后无遗漏引用 | **编译期** |
| `go doc -all ./utils` 声明行 diff | 导出面变化恰如预期，无第六处 | 确定性 diff |
| 移动函数体逐字比对（层 2、3） | 移动过程未改坏内容 | 确定性 diff |
| `git diff --name-only <base>...HEAD -- sapgui/ handle/` 为空 | 删除的导出方法确无外部依赖 | 确定性 diff |
| `go vet ./...` / `gofmt -l .` | 格式与常见错误 | 静态 |
| 判据对照表逐项核对（§1.3） | 三个「携带信息且有调用者」的单行函数未被误删 | 人工，但对照表可逐条勾验 |

### 8.3 无法机械证明的部分（如实标注）

「`sapgui/` 与 `handle/` 零改动」只能证明**编译期无引用**，不能排除**反射或字符串拼接的动态调用**。

已核查：该项目不使用反射调用 COM 方法——`sapgui/` 与 `handle/` 中对 utils 的调用全部是直接函数调用（`utils.CallVoidMethod(...)` 形态），无 `reflect.Value.MethodByName` 之类的动态派发。

但这是**人工核查结论，不是编译器保证**。它是本 change 唯一非机械可证的环节，须在验证报告中显式记录。

---

## 9. 未决事项

无。高层 design.md 的 Open Questions 为空；本文档在 brainstorming 中发现的两项（判据一维不完备、`busy` 字段级联）均已在 §1.2 与 §2 解决并经用户确认。
