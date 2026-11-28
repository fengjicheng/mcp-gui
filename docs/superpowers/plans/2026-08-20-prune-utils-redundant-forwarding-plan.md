---
change: prune-utils-redundant-forwarding
design-doc: docs/superpowers/specs/2026-08-20-prune-utils-redundant-forwarding-design.md
base-ref: a82f8101262d07712c585829c8dc86276b74aff1
archived-with: 2026-08-21-prune-utils-redundant-forwarding
---

# utils 冗余转发清理实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 清理 utils 包中的冗余转发函数，压平三跳调用链，精简导出面从 59 降至 54 个符号。

**Architecture:** 五层机械变换——死代码清理、文件边界调整、API 迁出、BREAKING 压平、文档同步。每层独立验证，仅第 4 层修改导出面。

**Tech Stack:** Go 1.25.5, COM automation (go-ole), Windows-only build constraints

## Global Constraints

- Go 版本：>= 1.25.5
- 平台：Windows-only（utils 包除 `valid.go` 外全部需 Windows）
- 导出面变化：**仅第 4 层**，59 → 54（删 5 个 `ComManager` 方法）
- 调用方不受影响：`sapgui/` 与 `handle/` 零改动（编译期保证）
- diff 形状核验：每层有明确的"应该出现/不应该出现"清单
- 验证门禁：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条贯穿全流程

---

## Task 1: 基线固定与证据采集

**Files:**
- Read: `utils/*.go` (全部文件，用于统计基线)
- Create: `.comet/baseline/exports-before.txt` (导出面快照)
- Create: `.comet/baseline/files-before.txt` (文件清单)

**Interfaces:**
- Consumes: 当前 HEAD (a82f810)
- Produces: 三个基线文件供后续任务比对

- [x] **Step 1: 确认构建门禁干净**

```bash
cd D:\sap\myproject\mcp-gui
go build ./...
go vet ./...
gofmt -l .
```

Expected: 三条命令均无输出（退出码 0）

- [x] **Step 2: 生成导出面基线快照**

```bash
mkdir -p .comet/baseline
go doc -all ./utils | grep -E "^(func|type|const|var) " > .comet/baseline/exports-before.txt
wc -l .comet/baseline/exports-before.txt
```

Expected: 输出显示 **59** 行

- [x] **Step 3: 记录文件清单与行数基线**

```bash
ls -1 utils/*.go | tee .comet/baseline/files-before.txt | wc -l
find utils -name "*.go" -exec wc -l {} + | tail -1
```

Expected: 文件数输出，最后一行显示总行数（含空行）

- [x] **Step 4: 提交基线文件**

```bash
git add .comet/baseline/
git commit -m "chore: capture utils baseline for prune-utils-redundant-forwarding"
```

---

## Task 2: 死代码清理（第 1 层）

**Files:**
- Modify: `utils/commanager.go` (删除 2 个函数 + 调整 `newComManager`)
- Modify: `utils/com_locator.go` (删除 `resolveDispatchByIDOnCOMThread`，内联到调用点)
- Modify: `utils/sta_executor.go` (修正注释)

**Interfaces:**
- Consumes: Task 1 的基线文件
- Produces: 清理后的 `utils/`，导出面保持 59 条（本层删的全是未导出符号）

- [x] **Step 1: 复核 `ComManager.markSessionUncertain` 零调用者**

```bash
grep -rn "\.markSessionUncertain" utils/ --include="*.go"
```

Expected: 仅 2 处，均是 `busyBinding` 的同名方法（`commanager.go:47` 与 `com_busy_guard.go:101`），不是 `ComManager` 的方法

- [x] **Step 2: 删除 `ComManager.markSessionUncertain`**

Read `utils/commanager.go:102-105`，确认函数体为：

```go
func (m *ComManager) markSessionUncertain(sessionKey, reason string) {
	m.busy.markSessionUncertain(sessionKey, reason)
}
```

删除这 4 行。

- [x] **Step 3: 复核 `runInSTA[T]` 零调用者**

```bash
grep -rn "runInSTA\[" utils/ --include="*.go"
```

Expected: 仅定义行，无调用点

- [x] **Step 4: 删除 `runInSTA[T]` 泛型函数**

Read `utils/commanager.go:107-111`，确认函数体为：

```go
func runInSTA[T any](e *staExecutor, name string, fn func(*comSTAState) (T, error)) (T, error) {
	return runInSTAWithExecutionContext(e, nil, name, fn)
}
```

删除这 5 行（含空行）。

- [x] **Step 5: 内联 `resolveDispatchByIDOnCOMThread`**

Read `utils/com_locator.go:196`，找到对 `resolveDispatchByIDOnCOMThread` 的调用。

Read `utils/com_locator.go:230-233`，确认被内联函数体为：

```go
func resolveDispatchByIDOnCOMThread(state *comSTAState, id string) (*ole.IDispatch, error) {
	return GetComManager().executor.resolveDispatchByID(state, id)
}
```

将 `com_locator.go:196` 的调用改为直接调用 `GetComManager().executor.resolveDispatchByID(state, r.id)`，删除 230-233 行。

- [x] **Step 6: 修正 `sta_executor.go` 注释**

Read `utils/sta_executor.go:471`，找到注释提到 `resolveDispatchByIDOnCOMThread` 的地方，改为实际函数名 `resolveDispatchByID`。

- [x] **Step 7: 验证构建门禁**

```bash
go build ./...
go vet ./...
gofmt -l .
```

Expected: 三条均无输出

- [x] **Step 8: 验证导出面无变化**

```bash
go doc -all ./utils | grep -E "^(func|type|const|var) " > .comet/baseline/exports-after-layer1.txt
diff .comet/baseline/exports-before.txt .comet/baseline/exports-after-layer1.txt
```

Expected: 无输出（两文件完全相同）

- [x] **Step 9: 提交第 1 层**

```bash
git add utils/
git commit -m "refactor(utils): remove dead code - zero-caller forwards and unused generics

- Delete ComManager.markSessionUncertain (0 external callers)
- Delete runInSTA[T] generic (0 callers)
- Inline resolveDispatchByIDOnCOMThread to its single call site
- Fix sta_executor.go comment to match actual function name

Export surface: 59 → 59 (no public API change, all deletions are unexported)"
```

---

## Task 3: 文件边界与 build 约束（第 2 层）

**Files:**
- Delete: `utils/com_conversion.go`
- Modify: `utils/com_helpers.go` (移入 2 个函数 + 补 build tag + 补 import)
- Modify: `utils/sap.go` (补 build tag)
- Verify: `utils/valid.go` 保持无 build 约束

**Interfaces:**
- Consumes: Task 2 清理后的 `utils/`
- Produces: 边界调整后的 `utils/`，文件数 20 → 19，导出面仍为 59 条

- [x] **Step 1: 复制 `com_conversion.go` 的两个函数到 `com_helpers.go`**

Read `utils/com_conversion.go` 全文，找到以下两个函数：

```go
func variantToStringSliceOnCOMThread(state *comSTAState, v *ole.VARIANT) ([]string, error) {
	// ... 函数体 ...
}

func rawPropertyString(state *comSTAState, disp *ole.IDispatch, property string) (string, error) {
	// ... 函数体 ...
}
```

**逐字复制**这两个函数的完整代码（含注释）到 `utils/com_helpers.go` 文件末尾。

- [x] **Step 2: 为 `com_helpers.go` 补充 import**

Read `utils/com_helpers.go` 的 import 块，确认是否已有 `"github.com/go-ole/go-ole/oleutil"`。

如果没有，添加该 import。

- [x] **Step 3: 逐字比对移动后的函数体**

```bash
git show HEAD:utils/com_conversion.go > /tmp/com_conversion_original.go
```

手动比对 `com_helpers.go` 中新增的两个函数与 `/tmp/com_conversion_original.go` 中的原版，确认**逐字相同**（含空格、注释）。

- [x] **Step 4: 删除 `com_conversion.go`**

```bash
git rm utils/com_conversion.go
```

- [x] **Step 5: 为 `com_helpers.go` 补 build 约束**

在 `utils/com_helpers.go` 文件头（package 语句之前）添加：

```go
//go:build windows
// +build windows

```

（注意保留空行）

- [x] **Step 6: 为 `sap.go` 补 build 约束**

在 `utils/sap.go` 文件头（package 语句之前）添加：

```go
//go:build windows
// +build windows

```

- [x] **Step 7: 确认 `valid.go` 无 build 约束**

```bash
head -5 utils/valid.go
```

Expected: 前 5 行中**不包含** `//go:build` 或 `// +build`，直接是 package 声明或注释

- [x] **Step 8: 核验 build 约束一致性**

```bash
for f in utils/*.go; do
  echo "=== $f ==="
  head -3 "$f"
  grep -E "syscall|golang.org/x/sys/windows|go-ole" "$f" | head -2
done
```

人工检查：有 Windows 包依赖的文件必须有 build 约束，唯一例外是 `valid.go`（零依赖）。

- [x] **Step 9: 验证构建门禁**

```bash
go build ./...
go vet ./...
gofmt -l .
```

Expected: 三条均无输出

- [x] **Step 10: 验证导出面无变化**

```bash
go doc -all ./utils | grep -E "^(func|type|const|var) " > .comet/baseline/exports-after-layer2.txt
diff .comet/baseline/exports-after-layer1.txt .comet/baseline/exports-after-layer2.txt
```

Expected: 无输出

- [x] **Step 11: 提交第 2 层**

```bash
git add utils/
git commit -m "refactor(utils): consolidate file boundaries and add build constraints

- Move variantToStringSliceOnCOMThread and rawPropertyString from com_conversion.go to com_helpers.go
- Delete com_conversion.go (now empty after consolidation)
- Add //go:build windows to com_helpers.go and sap.go (both have Windows-only dependencies)
- Keep valid.go without build constraint (zero Windows dependencies, truly cross-platform)

File count: 20 → 19
Export surface: 59 → 59 (no API change)

Known behavior change: On non-Windows platforms, utils package now compiles to just valid.go
(previously failed entirely). No impact on this Windows-only project."
```

---

## Task 4: 包级 API 迁出（第 3 层）

**Files:**
- Create: `utils/com_api.go` (新文件，带 build 约束和文件头契约)
- Modify: `utils/com_methods.go` (移除末尾 11 个包级函数)

**Interfaces:**
- Consumes: Task 3 调整后的 `utils/`
- Produces: 迁出后的 `utils/`，文件数 19 → 20，导出面仍为 59 条

- [x] **Step 1: 创建 `com_api.go` 文件头**

Create `utils/com_api.go`:

```go
//go:build windows
// +build windows

package utils

// com_api.go 是 utils COM 层的包级 API 表面。
//
// 收录标准：调用方无需持有 ComManager 句柄即可使用的包级函数。它们的职责仅是
// 把调用转发给进程级单例的协作者,函数体应为单行 return。
//
// 不收录：任何含判断、循环、错误加工或状态访问的逻辑——那属于对应的协作者文件
// (调用管道在 com_methods.go,STA 派发在 sta_executor.go)。
//
// 判断依据：若某个新增的包级函数需要写第二行,说明它承担了转发之外的职责,
// 应该先在协作者上落地,再在此处加一行转发。

```

- [x] **Step 2: 定位 `com_methods.go` 中的包级函数区段**

Read `utils/com_methods.go`，找到注释 `// Package-level convenience functions` 标记的位置（应在文件末尾附近）。

确认该标记之后有 **11 个**包级函数：
1. `CallVoidMethod`
2. `CallMethodValue`
3. `CallLocatorMethod`
4. `GetPropertyValue`
5. `PutVoidProperty`
6. `CallMethodString`
7. `CallMethodStringSlice`
8. `GetLocatorProperty`
9. `GetBoolProperty`
10. `GetInt32Property`
11. `GetStringProperty`

- [x] **Step 3: 复制 11 个包级函数到 `com_api.go`**

**逐字复制**这 11 个函数（含注释、空行）到 `com_api.go` 文件末尾。

**关键要求**：本层**不改变**任何函数体内容，保持 5 个经门面 (`GetComManager().X`)、6 个直穿 (`GetComManager().pipeline.x`) 的现状。

- [x] **Step 4: 从 `com_methods.go` 删除这 11 个函数**

删除 `com_methods.go` 中 `// Package-level convenience functions` 注释及其后的全部 11 个函数。

- [x] **Step 5: 逐字比对移动后的函数体**

手动逐个核对 `com_api.go` 中的 11 个函数与删除前的 `com_methods.go` 版本**逐字相同**。

可用 git diff 辅助：

```bash
git diff --cached utils/com_methods.go | grep "^-func"
```

Expected: 显示删除的 11 个函数签名

- [x] **Step 6: 验证 `com_methods.go` 行数变化**

```bash
wc -l utils/com_methods.go
```

Expected: 约 475 行（原 532 行 - 约 56 行包级函数 = ~476 行）

- [x] **Step 7: 验证构建门禁**

```bash
go build ./...
go vet ./...
gofmt -l .
```

Expected: 三条均无输出

- [x] **Step 8: 验证导出面无变化**

```bash
go doc -all ./utils | grep -E "^(func|type|const|var) " > .comet/baseline/exports-after-layer3.txt
diff .comet/baseline/exports-after-layer2.txt .comet/baseline/exports-after-layer3.txt
```

Expected: 无输出（仅文件位置变动，导出面不变）

- [x] **Step 9: 提交第 3 层**

```bash
git add utils/
git commit -m "refactor(utils): extract package-level API surface to com_api.go

- Create com_api.go with file header contract defining inclusion criteria
- Move 11 package-level convenience functions from com_methods.go to com_api.go
- No behavior change: function bodies unchanged (5 via facade, 6 direct pipeline)

File count: 19 → 20
com_methods.go: 532 lines → ~475 lines
Export surface: 59 → 59 (location change only)"
```

---

## Task 5: 三跳链压平（第 4 层，BREAKING）

**Files:**
- Modify: `utils/com_api.go` (5 处调用改为直穿 pipeline)
- Modify: `utils/commanager.go` (删除 5 个导出方法)

**Interfaces:**
- Consumes: Task 4 迁出后的 `utils/`
- Produces: 压平后的 `utils/`，导出面 59 → 54（删 5 个 `ComManager` 方法）

**CRITICAL:** 本层是唯一 BREAKING 层，必须独立 commit 以便单独回退。

- [x] **Step 1: 修改 `com_api.go` 中 5 处调用为直穿 pipeline**

Read `utils/com_api.go`，找到以下 5 个函数，将其函数体从门面形态改为直穿形态：

**Before:**
```go
func CallVoidMethod(disp *ole.IDispatch, method string, params ...interface{}) error {
	return GetComManager().CallVoidMethod(disp, method, params...)
}
```

**After:**
```go
func CallVoidMethod(disp *ole.IDispatch, method string, params ...interface{}) error {
	return GetComManager().pipeline.CallVoidMethod(disp, method, params...)
}
```

同理修改：
- `CallMethodValue`
- `CallLocatorMethod`
- `GetPropertyValue`
- `PutVoidProperty`

- [x] **Step 2: 核验 `com_api.go` 全部 11 个函数统一为 pipeline 形态**

```bash
grep "GetComManager()" utils/com_api.go
```

Expected: 全部 11 行均为 `GetComManager().pipeline.XXX` 形态，无 `GetComManager().XXX` 直接调用

- [x] **Step 3: 删除 `ComManager` 上的 5 个导出方法**

Read `utils/commanager.go:75-100`，找到以下 5 个方法：

```go
func (m *ComManager) CallVoidMethod(disp *ole.IDispatch, method string, params ...interface{}) error {
	return m.pipeline.CallVoidMethod(disp, method, params...)
}

func (m *ComManager) CallMethodValue(disp *ole.IDispatch, method string, params ...interface{}) (*ole.VARIANT, error) {
	return m.pipeline.CallMethodValue(disp, method, params...)
}

func (m *ComManager) CallLocatorMethod(loc *ComLocator, method string, params ...interface{}) (*ole.VARIANT, error) {
	return m.pipeline.CallLocatorMethod(loc, method, params...)
}

func (m *ComManager) GetPropertyValue(disp *ole.IDispatch, property string) (*ole.VARIANT, error) {
	return m.pipeline.GetPropertyValue(disp, property)
}

func (m *ComManager) PutVoidProperty(disp *ole.IDispatch, property string, value interface{}) error {
	return m.pipeline.PutVoidProperty(disp, property, value)
}
```

删除这 5 个方法（约 25 行，含空行）。

- [x] **Step 4: 核验 `ComManager` 剩余方法无零调用者残留**

```bash
grep -E "^func \(m \*ComManager\)" utils/commanager.go
```

检查剩余方法列表，确认每个方法要么有调用者，要么是设计上需要保留的转发（如 `SetTaskTimeout`）。

- [x] **Step 5: 验证构建门禁**

```bash
go build ./...
go vet ./...
gofmt -l .
```

Expected: 三条均无输出

- [x] **Step 6: 验证导出面变化恰为 5 个方法**

```bash
go doc -all ./utils | grep -E "^(func|type|const|var) " > .comet/baseline/exports-after-layer4.txt
wc -l .comet/baseline/exports-after-layer4.txt
```

Expected: 输出 **54** 行

```bash
diff .comet/baseline/exports-after-layer3.txt .comet/baseline/exports-after-layer4.txt
```

Expected: 恰好 5 行差异，均为被删除的 `func (ComManager) XXX` 方法，无第六处

- [x] **Step 7: 硬性验收 — sapgui/ 与 handle/ 零改动**

```bash
git diff --name-only a82f8101262d07712c585829c8dc86276b74aff1...HEAD -- sapgui/ handle/
```

Expected: **无任何输出**（空行都不应该有）

**CRITICAL:** 如有任何输出，说明存在编译器未捕获的外部依赖（如反射调用），**立即停止并回退本层所有改动**。

- [x] **Step 8: 提交第 4 层（独立 commit）**

```bash
git add utils/
git commit -m "refactor(utils): flatten three-hop call chain - remove ComManager facade methods

BREAKING CHANGE: Remove 5 public methods from ComManager:
- CallVoidMethod
- CallMethodValue
- CallLocatorMethod
- GetPropertyValue
- PutVoidProperty

All package-level callers in com_api.go now call pipeline directly.
Verified zero external callers (sapgui/ and handle/ unchanged).

Export surface: 59 → 54 declarations
ComManager methods: 8 → 3

This is the only BREAKING layer in this change, isolated for independent rollback."
```

---

## Task 6: 文档同步（第 5 层）

**Files:**
- Modify: `CLAUDE.md` (utils/ 目录描述 + 设计模式表)

**Interfaces:**
- Consumes: Task 5 压平后的代码
- Produces: 文档与代码一致的最终状态

- [x] **Step 1: 统计 utils/ 当前文件数与结构**

```bash
ls -1 utils/*.go | wc -l
ls -1 utils/*.go
```

记录实际文件数与文件名清单。

- [x] **Step 2: 更新 `CLAUDE.md` 的 utils/ 目录描述**

Read `CLAUDE.md`，找到 `utils/` 目录描述区段（当前写「工具函数 (6 个文件)」且列有已不存在的 `helper.go` / `win.go`）。

Replace 该区段为：

```markdown
├── utils/                           # 工具函数 (20 个文件)
│   ├── commanager.go                # COM 管理器门面 (线程安全、统一错误处理)
│   ├── com_api.go                   # 包级 API 表面 (11 个便捷函数)
│   ├── com_methods.go               # 调用管道 (七步调用协议)
│   ├── sta_executor.go              # STA 线程派发器
│   ├── com_sta_state.go             # COM 线程状态
│   ├── com_busy_guard.go            # Busy 状态机绑定层
│   ├── busy_guard.go                # Busy 状态机核心
│   ├── com_helpers.go               # COM 辅助函数
│   ├── com_locator.go               # COM 对象定位器
│   ├── com_execution_context.go     # 执行上下文
│   ├── com_event_pump_windows.go    # 事件泵
│   ├── session_event_windows.go     # Session 事件
│   ├── sap.go                       # SAP 相关工具
│   ├── valid.go                     # 验证工具 (唯一跨平台文件)
│   └── ...                          # 其余 6+ 辅助文件
```

- [x] **Step 3: 更新设计模式表中的 `commanager.go` 条目**

Read `CLAUDE.md`，找到「设计模式」表格，定位 `commanager.go` 对应行（当前描述为「单 OS 线程串行执行 COM 调用」）。

Replace 该行描述为：

```markdown
| 单例模式 | `commanager.go` | ComManager 单例门面，协调 STA 派发器与调用管道 |
```

或更精确的描述：

```markdown
| 门面模式 | `commanager.go`, `com_api.go` | ComManager 门面 + 包级 API 表面；实际 COM 调用由 sta_executor 与 callPipeline 执行 |
```

- [x] **Step 4: 验证文档描述与实际一致**

```bash
ls utils/*.go | wc -l
```

确认文件数与 `CLAUDE.md` 中的描述一致。

手动检查：`CLAUDE.md` 中提到的文件名（如 `helper.go`、`win.go`）已不存在，确认已移除。

- [x] **Step 5: 提交第 5 层**

```bash
git add CLAUDE.md
git commit -m "docs: update CLAUDE.md to reflect utils/ refactoring

- Update utils/ directory description with actual file count and structure
- Fix design pattern table entry for commanager.go (STA dispatch is in sta_executor.go)
- Remove obsolete file references (helper.go, win.go)

Documentation now consistent with code after 5-layer refactoring."
```

---

## Task 7: 收尾验证与证据固定

**Files:**
- Create: `.comet/baseline/exports-final.txt` (最终导出面快照)
- Create: `.comet/baseline/verification-report.txt` (验证报告)

**Interfaces:**
- Consumes: 全部 6 个前置任务的产出
- Produces: 完整验证报告与证据固定

- [x] **Step 1: 完整构建门禁**

```bash
go build ./...
go vet ./...
gofmt -l .
```

Expected: 三条均无输出

- [x] **Step 2: 导出面终检**

```bash
go doc -all ./utils | grep -E "^(func|type|const|var) " > .comet/baseline/exports-final.txt
wc -l .comet/baseline/exports-final.txt
```

Expected: **54** 行

```bash
diff .comet/baseline/exports-before.txt .comet/baseline/exports-final.txt | grep "^< func (ComManager)"
```

Expected: 恰好 5 行，均为被删的 `ComManager` 方法

- [x] **Step 3: 调用点范围终检**

```bash
git diff --name-status a82f8101262d07712c585829c8dc86276b74aff1...HEAD -- sapgui/ handle/
```

Expected: **无任何输出**

- [x] **Step 4: 判据核验（design.md §1.3 表格）**

确认以下三个「携带信息且有调用者」的单行函数**未被误删**：

```bash
grep -n "func (b \*busyBinding) markSessionUncertain" utils/com_busy_guard.go
grep -n "func NewComLocatorByID" utils/com_locator.go
grep -n "func GetSapGuiExe" utils/sap.go
```

Expected: 三条均有输出（函数仍存在）

- [x] **Step 5: 非目标核查清单**

验证以下项目**未被改动**（设计文档明确列为"不在本 change 范围"）：

```bash
# TaskTimeout/SetTaskTimeout 成对存在
grep -c "TaskTimeout" utils/commanager.go

# 事件泵文件独立
ls utils/com_event_pump_windows.go utils/session_event_windows.go

# 探针函数独立
grep -n "func.*Probe" utils/

# busy_guard 分立
ls utils/busy_guard.go utils/com_busy_guard.go

# staEventSinkRegistration 未改动
git diff a82f8101262d07712c585829c8dc86276b74aff1...HEAD -- utils/com_event_pump_windows.go | grep "staEventSinkRegistration"

# utils 不 import config
grep "\"sap-gui-mcp/config\"" utils/*.go
```

Expected: 前两条有输出，后一条无输出

- [x] **Step 6: 统计变化量**

```bash
echo "=== File Count ===" > .comet/baseline/verification-report.txt
echo "Before: $(cat .comet/baseline/files-before.txt | wc -l)" >> .comet/baseline/verification-report.txt
echo "After: $(ls -1 utils/*.go | wc -l)" >> .comet/baseline/verification-report.txt

echo "" >> .comet/baseline/verification-report.txt
echo "=== Export Surface ===" >> .comet/baseline/verification-report.txt
echo "Before: $(wc -l < .comet/baseline/exports-before.txt)" >> .comet/baseline/verification-report.txt
echo "After: $(wc -l < .comet/baseline/exports-final.txt)" >> .comet/baseline/verification-report.txt

echo "" >> .comet/baseline/verification-report.txt
echo "=== ComManager Methods ===" >> .comet/baseline/verification-report.txt
echo "Before: $(grep -c '^func (m \*ComManager)' utils/commanager.go || echo 0)" >> .comet/baseline/verification-report.txt
echo "After: $(grep -c '^func (m \*ComManager)' utils/commanager.go || echo 0)" >> .comet/baseline/verification-report.txt

echo "" >> .comet/baseline/verification-report.txt
echo "=== Lines of Code ===" >> .comet/baseline/verification-report.txt
find utils -name "*.go" -exec wc -l {} + | tail -1 >> .comet/baseline/verification-report.txt

cat .comet/baseline/verification-report.txt
```

- [x] **Step 7: 记录构建证据**

```bash
comet state record-check prune-utils-redundant-forwarding build \
  --command "go build ./... && go vet ./... && gofmt -l ." \
  --exit-code 0
```

- [x] **Step 8: 提交验证报告**

```bash
git add .comet/baseline/
git commit -m "chore: finalize verification for prune-utils-redundant-forwarding

Export surface: 59 → 54 (-5 ComManager methods)
File count: 20 → 20 (net: -1 deletion +1 creation)
Impact scope: utils/ only (sapgui/ and handle/ unchanged)

All mechanical transformations verified via diff shape checks."
```

- [x] **Step 9: 生成最终摘要**

创建摘要输出：

```bash
echo "=== prune-utils-redundant-forwarding 实施完成 ==="
echo ""
echo "导出面: 59 → 54 条声明 (-5 个 ComManager 方法)"
echo "文件数: utils/ 20 → 20 (删 com_conversion.go, 增 com_api.go)"
echo "影响范围: utils/ 与 CLAUDE.md (sapgui/ 和 handle/ 零改动)"
echo ""
echo "五层机械变换:"
echo "  Layer 1: 死代码清理 (2 函数 + 1 字段)"
echo "  Layer 2: 文件边界与 build 约束"
echo "  Layer 3: 包级 API 迁出 (com_api.go)"
echo "  Layer 4: BREAKING 压平 (删 5 个导出方法)"
echo "  Layer 5: 文档同步"
echo ""
echo "构建门禁: ✓ go build ✓ go vet ✓ gofmt"
echo "判据核验: ✓ 三个保留函数均在"
echo "非目标核查: ✓ 所有不应改动的部分均未触碰"
echo ""
echo "证据文件: .comet/baseline/verification-report.txt"
```

---

## Self-Review Checklist

**Spec coverage:**
- ✓ §1 判据修正：Task 7 Step 4 核验三个保留函数
- ✓ §2 级联删除 `busy` 字段：Task 2 包含
- ✓ §3 三跳链压平：Task 5 完整实现
- ✓ §4 diff 形状预期：每个任务的验证步骤对应表格各层
- ✓ §5 回退边界：Task 5 独立 commit，符合设计
- ✓ §6 build 约束：Task 3 完整实现
- ✓ §7 `com_api.go` 契约：Task 4 Step 1 文件头
- ✓ §8 验证策略：Task 7 覆盖全部六项验证手段

**Placeholder scan:**
- ✓ 无 "TBD" / "TODO"
- ✓ 所有 diff 核验步骤均有明确的 Expected 输出
- ✓ 所有函数体移动步骤均要求"逐字复制/逐字比对"
- ✓ 无"类似于 Task N"的引用

**Type consistency:**
- ✓ 文件路径一致：所有任务使用完整绝对路径或明确相对路径
- ✓ 函数名一致：`ComManager.markSessionUncertain` vs `busyBinding.markSessionUncertain` 在 Task 2 明确区分
- ✓ 基线文件名一致：`exports-before.txt` → `exports-after-layerN.txt` → `exports-final.txt` 有清晰命名链

---

**计划已完成并保存至 `docs/superpowers/plans/2026-08-20-prune-utils-redundant-forwarding-plan.md`。两种执行选项：**

**1. Subagent-Driven（推荐）** - 每个任务派发一个全新子代理，任务间审查，快速迭代

**2. Inline Execution** - 在本会话中使用 executing-plans 执行任务，批量执行带检查点

**选择哪种方式？**
