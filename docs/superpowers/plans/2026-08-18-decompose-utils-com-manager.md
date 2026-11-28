---
change: decompose-utils-com-manager
design-doc: docs/superpowers/specs/2026-08-18-decompose-utils-com-manager-design.md
base-ref: 2da87eb997cd7d13c83984dc74e742830e62b2cb
archived-with: 2026-08-19-decompose-utils-com-manager
---

# utils COM 层职责拆解 实施计划

> **给自动化执行者：** 必需子技能：使用 `superpowers:subagent-driven-development`（推荐）或 `superpowers:executing-plans` 逐任务实施本计划。步骤使用复选框（`- [ ]`）语法追踪。

**目标：** 把 `utils` 包的 God Object `ComManager` 按职责拆为四个协作者，用 `*comSTAState` 作为 STA 能力令牌消除一类数据竞争，并把超时与 Busy TTL 从硬编码转为参数化——全程保持 1500+ 处调用点的导出签名冻结。

**架构：** 分 7 层递进，每层独立可构建、可回退、独立成 commit。前 6 层是编译器可全覆盖的机械变换（删减、提取、改形式），第 7 层是唯一的结构性手术（状态所有权迁移）。核心机制是令牌化：删除 `stateOnSTA()` 后，"重新读取 `m.sta`"这一操作在代码中**不可表达**。

**技术栈：** Go 1.25.5、`github.com/go-ole/go-ole v1.3.0`、`golang.org/x/sys/windows`。全部文件带 `//go:build windows` 约束（`sap.go`、`valid.go`、`com_helpers.go` 除外）。

## Global Constraints

这些是项目级要求，**每个任务的验收条件都隐含包含本节全部内容**：

- **禁止新增测试文件。** 项目交付门禁为 `go build ./...` + `go vet ./...` + `gofmt -l .`（`CLAUDE.md — Verification`）。不要创建 `*_test.go`。
- **导出面既有签名冻结。** `utils` 的既有导出符号签名逐字不变。1500+ 处调用点（`CallVoidMethod` 265、`CallMethodValue` 228、`GetPropertyValue` 161、`VariantAs` 137、`GetInt32Property` 135…）零改动。**唯一允许的新增导出**是 Task 3 的配置注入入口。
- **`utils` 不得 import `config`。** `utils` 与 `config` 都是叶子包、互不依赖，这是 `utils` 能被 `sapgui`(88 文件) 与 `handle`(66 文件) 双向消费而不产生循环的原因。
- **不拆分 `utils` 为多个子包**（会改导入路径并引入循环依赖）。
- **不引入接口抽象层**（每个职责只有一个实现）。
- **不合并两个探针函数** `ProbeSessionBusyByID` / `ReadIdleSessionIdentityByID`（单 `comTask` 内"先读 Busy 再读身份"原子性，`2026-08-15-refactor-utils-com-layer` 明确非目标）。
- **不合并 `busy_guard.go` 与 `com_busy_guard.go`**（纯状态机 vs ComManager 绑定的既定分层）。
- **不改动 `staEventSinkRegistration` 的聚合语义**（`2026-08-17-fix-event-sink-com-safety` 缺陷 E）。
- **Busy 门控判定语义不变**：TTL 默认值保持 `200ms` / `10s`。**配置化 ≠ 改默认值。**
- **`runSTACallWithPolicy` 七步管道的步骤顺序与 defer 注册顺序逐字不变。**
- **不退回四份脚手架**（会重新引入上一轮修复的策略漂移）。
- **`GetComManager()` 单例语义与 `sapgui.Init()` 调用链**（`sapgui/GuiComponent.go:1219-1225`）**不变**。
- **提交约定**：commit message 用英文，格式 `type: 描述`。每个任务验收后在 `docs/openspec/changes/decompose-utils-com-manager/tasks.md` 打勾并单独提交，不累积。

### 本项目的验证循环（替代 TDD 循环）

本项目禁止测试文件，因此每个任务的验证步骤是：

```bash
go build ./...        # 必须无输出
go vet ./...          # 必须无输出
gofmt -l .       # 必须无输出（有输出表示格式未规范）
```

加上任务特有的**确定性 diff 核验**（见各任务的验证步骤）。

---

## File Structure

**新建文件（2 个）**

| 文件 | 职责 |
|---|---|
| `utils/com_tuning.go` | 调优参数聚合类型 + 单个 setter。承载 Busy TTL 的配置注入，保持 `utils` 不 import `config` |
| `utils/sta_executor.go` | `staExecutor` 类型：STA 线程生命周期、任务队列与派发、消息泵、超时 detach 与惰性重建 |

**修改文件（按层次）**

| 文件 | 层 | 改动 |
|---|---|---|
| `utils/com_errors.go` | 1 | 删 `containsAny`；`isOleError` 降为包级函数 |
| `utils/com_busy_guard.go` | 1, 7 | 删 3 份 `busyGuard` 懒初始化死分支；后期迁入 `busyBinding` |
| `utils/sap.go` | 1 | 删 `sapProcessInfo.ParentPID`；`sapProcessInfo` 退化 |
| `utils/commanager.go` | 1,2,4,5,7 | 删 `ToBool`/`ToInt32` 方法转发；泵 tick 具名化；主循环合并；字段迁出到 `staExecutor`；`ComManager` 降为 Facade |
| `utils/com_locator_target.go` | 1, 7 | 收敛 3 遍反向释放循环；加令牌参数 |
| `utils/com_dispatch.go` | 2 | 父链深度具名化 |
| `utils/com_helpers.go` | 2 | BSTR 上限具名化 |
| `utils/busy_guard.go` | 3 | TTL 从聚合类型读取 |
| `config/ConfigType.go` | 3 | 新增 2 个配置字段 |
| `config/config.go` | 3 | 新增 2 个默认值常量 + 回填逻辑 |
| `main.go` | 3 | 注入接线 |
| `handle/pipe_worker_windows.go` | 3 | 注入接线 |
| `utils/com_execution_context.go` | 4 | 新增未导出 `timeout` 字段 + 构造时快照 |
| `utils/com_methods.go` | 6, 7 | `staCallPolicy` 构造器化；管道加令牌 |
| `utils/com_request_scope.go` | 7 | 作用域操作移为 `comSTAState` 方法 |
| `utils/com_locator.go` | 7 | 加令牌参数 |
| `utils/com_session_probe.go` | 7 | `resolveProbeSessionOnSTA` 加令牌 |
| `utils/com_event_sink_windows.go` | 7 | 适配 `staExecutor` |

---

## Task 0：固定基线证据

**Files:**
- Create: `docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/exports-before.txt`
- Create: `docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/loc-before.txt`

**Interfaces:**
- Consumes: 无
- Produces: `exports-before.txt`（Task 8 用于导出面逐行对比的基准）、`loc-before.txt`（Task 8 用于净行数统计）

- [x] **Step 1: 确认基线门禁干净**

```bash
go build ./... && go vet ./... && gofmt -l .
```

预期：三条命令均无任何输出。若有输出，**停止**并先修复，不要在脏基线上开始重构。

- [x] **Step 2: 生成导出面基线快照**

```bash
mkdir -p docs/openspec/changes/decompose-utils-com-manager/.comet/baseline
go doc -all ./utils > docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/exports-before.txt
```

**导出面对比判据（实施中修正）**：`go doc -all` 的输出含**文档注释正文**，注释措辞变化会污染 diff。签名冻结的判据只看声明行：

```bash
grep -E "^(func|type|const|var) " <快照文件>
```

基线为 **59 条声明**。后续每个任务用该提取结果对比，而非全文对比。

- [x] **Step 3: 生成行数基线**

```bash
wc -l utils/*.go > docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/loc-before.txt
```

- [x] **Step 4: 勾选任务并提交**

在 `tasks.md` 勾选 1.1、1.2、1.3。

```bash
git add docs/openspec/changes/decompose-utils-com-manager/.comet/baseline docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "chore: capture utils refactor baseline evidence"
```

---

## Task 1：死代码与死分支清理（迁移第 1 层）

**Files:**
- Modify: `utils/com_errors.go:19-42`（删 `containsAny`，`isOleError` 降级）
- Modify: `utils/com_busy_guard.go:23-28, 32-35, 82-84`（删 3 份懒初始化）
- Modify: `utils/sap.go:57-102`（`sapProcessInfo` 退化）
- Modify: `utils/commanager.go:627-631`（删方法转发）
- Modify: `utils/com_locator_target.go:52-91`（收敛释放循环）

**Interfaces:**
- Consumes: 无
- Produces: `isOleError(err error) (*ole.OleError, bool)`（包级函数，供 `formatError` 使用）

- [x] **Step 1: 删除 `containsAny`**

删除 `utils/com_errors.go:30-42` 整个函数（含其上方注释）：

```go
// containsAny 判断错误文本是否包含任一小写化关键字。
func containsAny(err error, needles ...string) bool {
	...
}
```

全仓零调用者（已核实：`grep -rn "\bcontainsAny\b" --include=*.go .` 只返回定义与注释两行）。删除后 `strings` 是否仍被 `com_errors.go` 使用需检查——`describeCOMTarget` 不用 `strings`，`formatError` 不用，所以**必须同时删除 `strings` 导入**，否则编译失败。

- [x] **Step 2: 把 `isOleError` 降为包级函数**

`utils/com_errors.go:19` 的接收者 `m *ComManager` 完全未被使用。改为：

```go
// isOleError 判断错误链中是否包含 go-ole 的 OleError。
func isOleError(err error) (*ole.OleError, bool) {
	if err == nil {
		return nil, false
	}
	var oleErr *ole.OleError
	if errors.As(err, &oleErr) {
		return oleErr, true
	}
	return nil, false
}
```

同步更新唯一调用点 `utils/com_errors.go:49`：`m.isOleError(err)` → `isOleError(err)`。

- [x] **Step 3: 删除 `busyGuard` 的 3 份懒初始化死分支**

`utils/commanager.go:126` 的单例构造 `var manager = &ComManager{busyGuard: newBusyGuard()}` 已保证 `busyGuard` 非 nil。删除以下三处（每处 3 行）：

- `utils/com_busy_guard.go:24-26`（在 `markSessionUncertain` 内）
- `utils/com_busy_guard.go:33-35`（在 `checkBusyGuardOnCOMThread` 内）
- `utils/com_busy_guard.go:82-84`（在 `recordBusyProbeResultOnCOMThread` 内）

每处形如：

```go
	if m.busyGuard == nil {
		m.busyGuard = newBusyGuard()
	}
```

- [x] **Step 4: 删除 `isApplicationTreeMutation`**

删除 `utils/com_busy_guard.go:106-115` 整个函数（含注释）。全仓零调用者。检查删除后 `strings` 是否仍被该文件使用——`recordBusyProbeResultOnCOMThread:74` 用 `strings.EqualFold` 和 `strings.TrimSpace`，所以 `strings` 导入**保留**。

- [x] **Step 5: 退化 `sapProcessInfo`**

`utils/sap.go` 的 `sapProcessInfo.ParentPID`（`:60`）只写不读；`getSapLogonProcessInfo` 的唯一消费者 `IsSapGuiRunning`（`:64-67`）只判断 `!= nil`。把整个结构体与函数退化为布尔查询：

```go
// IsSapGuiRunning 判断 saplogon.exe 是否正在运行。
// 进程快照句柄会在函数内关闭；枚举失败时按"未运行"处理并记录 debug 日志。
func IsSapGuiRunning() bool {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		slog.Debug("failed to create process snapshot", "error", err)
		return false
	}
	defer windows.CloseHandle(snapshot)

	var procEntry windows.ProcessEntry32
	procEntry.Size = uint32(unsafe.Sizeof(procEntry))

	if err := windows.Process32First(snapshot, &procEntry); err != nil {
		slog.Debug("failed to enumerate processes", "error", err)
		return false
	}

	for {
		if strings.EqualFold(windows.UTF16ToString(procEntry.ExeFile[:]), "saplogon.exe") {
			return true
		}
		if err := windows.Process32Next(snapshot, &procEntry); err != nil {
			return false
		}
	}
}
```

删除 `sapProcessInfo` 结构体（`:57-61`）与 `getSapLogonProcessInfo` 函数（`:69-102`）。

- [x] **Step 6: 删除 `ToBool` / `ToInt32` 的方法转发外壳**

删除 `utils/commanager.go:627-631`：

```go
// ToBool 转发到包级实现，保留既有方法形态调用点。
func (m *ComManager) ToBool(value interface{}) (bool, error) { return ToBool(value) }

// ToInt32 转发到包级实现，保留既有方法形态调用点。
func (m *ComManager) ToInt32(value interface{}) (int32, error) { return ToInt32(value) }
```

**注意**：这两个是**导出方法**。删除前先确认全仓无 `.ToBool(` / `.ToInt32(` 的方法形态调用：

```bash
grep -rn "\.ToBool(\|\.ToInt32(" --include=*.go .
```

若有命中（应为零，上一轮已把 `sapgui/` 转为包级调用），**停止并报告**——这属于导出面变更，需回到决策点。包级函数 `ToBool` / `ToInt32`（`:608-625`）保留不动。

- [x] **Step 7: 收敛反向释放循环**

`utils/com_locator_target.go` 中同一段反向释放逻辑写了 3 遍（`:63-66`、`:70-73`、`:87-89`）。提取为文件内辅助：

```go
// releaseAllReverse 按注册的反向顺序释放临时 COM proxy。
func releaseAllReverse(releases []func()) {
	for i := len(releases) - 1; i >= 0; i-- {
		releases[i]()
	}
}
```

改写 `resolveCOMParams` 的三处使用点为 `releaseAllReverse(releases)`，返回的 release 闭包改为 `func() { releaseAllReverse(releases) }`。

- [x] **Step 8: 运行门禁**

```bash
go build ./... && go vet ./... && gofmt -l .
```

预期：三条均无输出。

- [x] **Step 9: 核验导出面无变化**

```bash
go doc -all ./utils > /tmp/exports-t1.txt
diff docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/exports-before.txt /tmp/exports-t1.txt
```

预期：**仅** `func (m *ComManager) ToBool` 与 `func (m *ComManager) ToInt32` 两行消失（Step 6 的有意删除），其余逐行一致。若有其他差异，**停止**并排查。

- [x] **Step 10: 勾选任务并提交**

在 `tasks.md` 勾选 2.1–2.8。

```bash
git add utils/com_errors.go utils/com_busy_guard.go utils/sap.go utils/commanager.go utils/com_locator_target.go docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "refactor: remove dead code and duplicate release loops in utils"
```

---

## Task 2：常量收敛（迁移第 2 层）

**Files:**
- Modify: `utils/commanager.go:239`（泵 tick）
- Modify: `utils/com_dispatch.go:30`（父链深度）
- Modify: `utils/com_helpers.go:83, 91`（BSTR 上限）

**Interfaces:**
- Consumes: 无
- Produces: `staPumpInterval`（Task 5 的主循环合并会引用）

**设计依据**：Design Doc §5 判定这三项为**防御性上限/实现细节**，止于具名常量，**不进配置**（与 Busy TTL 的"策略参数"性质相反）。

- [x] **Step 1: 泵 tick 具名化**

在 `utils/commanager.go` 的常量块（`:35-46` 附近）新增：

```go
// staPumpInterval 是事件 sink 已 Advise 时，STA 主循环回泵 Windows 消息的最大间隔。
// 它是事件投递的延迟上限：调大会延迟事件回调，调小会空耗 CPU。属实现细节，不做配置项。
const staPumpInterval = 10 * time.Millisecond
```

把 `:239` 的 `case <-time.After(10 * time.Millisecond):` 改为 `case <-time.After(staPumpInterval):`。

- [x] **Step 2: 父链深度具名化**

在 `utils/com_dispatch.go` 的 import 块下方新增：

```go
// maxSessionParentWalkDepth 是沿 Parent 链向上寻找 GuiSession 的深度上限。
// SAP GUI 组件树的实际深度远小于该值；触达上限意味着遇到畸形树，属防御性上限而非可调参数。
const maxSessionParentWalkDepth = 16
```

把 `:30` 的 `for depth := 0; depth < 16 && current != nil; depth++ {` 改为使用该常量。

- [x] **Step 3: BSTR 上限具名化**

在 `utils/com_helpers.go` 的 `procSysStringLen`（`:13`）下方新增：

```go
const (
	// maxBSTRLength 是接受 SysStringLen 结果的上限；超出视为长度字段已损坏。
	maxBSTRLength = 65536
	// bstrFallbackScanLength 是 SysStringLen 不可用时，按 NUL 结尾扫描的缓冲上限。
	bstrFallbackScanLength = 4096
)
```

把 `:83` 的 `if length > 0 && length < 65536 {` 与 `:91` 的 `a := make([]uint16, 4096)` 改为使用这两个常量。

- [x] **Step 4: 核验取值逐字未变**

```bash
git diff -U0 utils/ | grep -E "^[+-].*(10 \* time\.Millisecond|65536|4096|< 16|staPumpInterval|maxBSTRLength|bstrFallbackScanLength|maxSessionParentWalkDepth)"
```

人工确认：删除行的字面量与新增常量的取值一一对应（`10ms`↔`staPumpInterval`、`16`↔`maxSessionParentWalkDepth`、`65536`↔`maxBSTRLength`、`4096`↔`bstrFallbackScanLength`）。**任何取值变化都是错误。**

- [x] **Step 5: 运行门禁**

```bash
go build ./... && go vet ./... && gofmt -l .
```

- [x] **Step 6: 勾选任务并提交**

在 `tasks.md` 勾选 3.1–3.4。

```bash
git add utils/commanager.go utils/com_dispatch.go utils/com_helpers.go docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "refactor: extract inline magic numbers into named constants"
```

---

## Task 3：配置注入通道（迁移第 3 层）

**Files:**
- Create: `utils/com_tuning.go`
- Modify: `utils/busy_guard.go:17-21`（TTL 改为从聚合类型读取）
- Modify: `config/ConfigType.go:11` 附近（新增 2 字段）
- Modify: `config/config.go:25` 附近（新增 2 默认值常量）与 `:281` 附近（回填）
- Modify: `main.go:44` 附近（注入接线）
- Modify: `handle/pipe_worker_windows.go:3704-3710`（注入接线）

**Interfaces:**
- Consumes: 无
- Produces:
  - `utils.ComTuning{BusyGuardReadTTL, BusyGuardUncertainTTL time.Duration}` — **本 change 唯一允许新增的导出**
  - `utils.ApplyComTuning(t ComTuning)` — 单个 setter
  - `busyGuardReadTTL() time.Duration` / `busyGuardUncertainTTL() time.Duration` — 包内读取器（替代原常量）

**设计依据**：Design Doc §5.1。`utils` 与 `config` 都是叶子包，**不得让 `utils` import `config`**；由 `main.go` / `pipe_worker` 在现有 `sapgui.Init()` 附近接线。

- [x] **Step 1: 创建 `utils/com_tuning.go`**

```go
//go:build windows

package utils

import (
	"sync"
	"time"
)

// 默认值与重构前的包级常量逐字一致。配置化不改变默认行为：
// 未调用 ApplyComTuning 时，读取器返回的就是这两个值。
const (
	defaultBusyGuardReadTTL      = 200 * time.Millisecond
	defaultBusyGuardUncertainTTL = 10 * time.Second
)

// ComTuning 聚合 utils 层可由宿主进程注入的运行时策略参数。
//
// 只收录真正的策略参数——取值权衡有运维意义的那些。防御性上限
// （staPumpInterval、maxSessionParentWalkDepth、maxBSTRLength 等）不在此列：
// 需要调整它们意味着遇到了缺陷，而不是配置不当。
//
// 零值字段表示"未设置"，读取时回退到包级默认值。
type ComTuning struct {
	// BusyGuardReadTTL 是只读操作复用上次 Busy 探测结果的有效期。
	BusyGuardReadTTL time.Duration
	// BusyGuardUncertainTTL 是写操作后强制重新探测 Busy 的持续时间。
	BusyGuardUncertainTTL time.Duration
}

var (
	tuningMu sync.RWMutex
	tuning   ComTuning
)

// ApplyComTuning 注入运行时策略参数。
//
// 由宿主进程在启动期调用（与 sapgui.Init 相邻）。utils 不 import config，
// 因此配置值必须由调用方转换为 time.Duration 后传入——这保持了 utils 的叶子包属性。
// 非正值字段被忽略，对应参数继续使用默认值。
func ApplyComTuning(t ComTuning) {
	tuningMu.Lock()
	defer tuningMu.Unlock()
	if t.BusyGuardReadTTL > 0 {
		tuning.BusyGuardReadTTL = t.BusyGuardReadTTL
	}
	if t.BusyGuardUncertainTTL > 0 {
		tuning.BusyGuardUncertainTTL = t.BusyGuardUncertainTTL
	}
}

func busyGuardReadTTL() time.Duration {
	tuningMu.RLock()
	defer tuningMu.RUnlock()
	if tuning.BusyGuardReadTTL > 0 {
		return tuning.BusyGuardReadTTL
	}
	return defaultBusyGuardReadTTL
}

func busyGuardUncertainTTL() time.Duration {
	tuningMu.RLock()
	defer tuningMu.RUnlock()
	if tuning.BusyGuardUncertainTTL > 0 {
		return tuning.BusyGuardUncertainTTL
	}
	return defaultBusyGuardUncertainTTL
}
```

- [x] **Step 2: 把 `busy_guard.go` 的常量改为读取器调用**

删除 `utils/busy_guard.go:18-19` 两行常量（保留 `busyGuardGlobalKey`）：

```go
const (
	busyGuardGlobalKey = "*"
)
```

更新两处使用点：
- `:63` `until := time.Now().Add(busyGuardUncertainTTL)` → `time.Now().Add(busyGuardUncertainTTL())`
- `:103` `now.Sub(state.lastChecked) <= busyGuardReadTTL` → `<= busyGuardReadTTL()`

- [x] **Step 3: 新增 config 字段**

在 `config/ConfigType.go` 的 `ComTaskTimeoutSeconds`（`:11`）下方新增两行，保持既有对齐风格：

```go
	BusyGuardReadTTLMillis       int                 `yaml:"busyGuardReadTtlMillis"`
	BusyGuardUncertainTTLSeconds int                 `yaml:"busyGuardUncertainTtlSeconds"`
```

- [x] **Step 4: 新增 config 默认值与回填**

在 `config/config.go` 的常量块（`:25` 附近，`defaultComTaskTimeoutSeconds` 旁）新增：

```go
	defaultBusyGuardReadTTLMillis      = 200
	defaultBusyGuardUncertainTTLSecond = 10
```

在回填区（`:281` 的 `ComTaskTimeoutSeconds` 回填之后）新增，沿用既有 `<= 0` 模式：

```go
	if cfg.BusyGuardReadTTLMillis <= 0 {
		cfg.BusyGuardReadTTLMillis = defaultBusyGuardReadTTLMillis
	}
	if cfg.BusyGuardUncertainTTLSeconds <= 0 {
		cfg.BusyGuardUncertainTTLSeconds = defaultBusyGuardUncertainTTLSecond
	}
```

- [x] **Step 5: `main.go` 接线**

在 `main.go:44` 的 `sapgui.Init(...)` 调用**之前**插入（`cfg` 已在作用域内）：

```go
	utils.ApplyComTuning(utils.ComTuning{
		BusyGuardReadTTL:      time.Duration(cfg.BusyGuardReadTTLMillis) * time.Millisecond,
		BusyGuardUncertainTTL: time.Duration(cfg.BusyGuardUncertainTTLSeconds) * time.Second,
	})
```

检查 `main.go` 是否已 import `sap-gui-mcp/utils`；未 import 则添加。

- [x] **Step 6: pipe worker 接线**

把 `handle/pipe_worker_windows.go:3704-3710` 的 `initPipeWorkerSapgui` 改为：

```go
func initPipeWorkerSapgui() error {
	cfg, err := loadRuntimeConfig()
	if err != nil {
		return err
	}
	utils.ApplyComTuning(utils.ComTuning{
		BusyGuardReadTTL:      time.Duration(cfg.BusyGuardReadTTLMillis) * time.Millisecond,
		BusyGuardUncertainTTL: time.Duration(cfg.BusyGuardUncertainTTLSeconds) * time.Second,
	})
	return sapgui.Init(time.Duration(cfg.ComTaskTimeoutSeconds) * time.Second)
}
```

该文件已 import `utils`（大量使用），无需新增导入。

- [x] **Step 7: 核验默认值路径行为不变**

```bash
grep -n "defaultBusyGuardReadTTL\|defaultBusyGuardUncertainTTL" utils/com_tuning.go
grep -n "defaultBusyGuardReadTTLMillis\|defaultBusyGuardUncertainTTLSecond" config/config.go
```

人工确认：`utils` 侧默认 `200 * time.Millisecond` / `10 * time.Second`，`config` 侧默认 `200` 毫秒 / `10` 秒，**四个值与重构前的包级常量完全一致**。

- [x] **Step 8: 运行门禁**

```bash
go build ./... && go vet ./... && gofmt -l .
```

- [x] **Step 9: 核验导出面新增项**

```bash
go doc -all ./utils > /tmp/exports-t3.txt
diff /tmp/exports-t1.txt /tmp/exports-t3.txt
```

预期：**仅**新增 `type ComTuning`、其两个字段与 `func ApplyComTuning`。无其他差异。这是 Design Doc §D7 允许的"最小新增"。

- [x] **Step 10: 勾选任务并提交**

在 `tasks.md` 勾选 4.1–4.4、4.5（Design Doc §5 已定"止于具名常量"，Task 2 已完成，此项标注为"按 Design Doc §5 定夺：不进配置"）、4.6。

```bash
git add utils/com_tuning.go utils/busy_guard.go config/ConfigType.go config/config.go main.go handle/pipe_worker_windows.go docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "feat: make busy guard TTLs configurable without utils importing config"
```

---

## Task 4：超时参数化（迁移第 4 层）

**Files:**
- Modify: `utils/com_execution_context.go:25-29`（新增字段）、`:41-46`、`:50-60`（构造时快照）、`:72-81`（snapshot 复制）
- Modify: `utils/commanager.go:460-493`（`runInSTAWithExecutionContext` 读取字段）
- Modify: `main.go:39-43`（修正过时注释）

**Interfaces:**
- Consumes: `COMTaskTimeout()`（既有导出，`utils/commanager.go:133`）
- Produces: `(*ComExecutionContext).taskTimeout() time.Duration` — 未导出读取器，`nil` 接收者返回进程默认值

**设计依据**：Design Doc §4。已验证外部**从不**用复合字面量构造 `ComExecutionContext`（全仓仅 `com_execution_context.go:45` 与 `:76` 两处，均在包内），构造器是唯一入口。

- [x] **Step 1: 新增未导出字段**

`utils/com_execution_context.go:25-29`：

```go
// ComExecutionContext carries the immutable execution policy for a COM target.
type ComExecutionContext struct {
	context.Context
	TaskPolicy ComTaskPolicy
	// timeout 是构造时对进程级 COM 任务超时的快照。把它绑定到 execution 上
	// 消除了派发路径上对 ComManager.mu 的三次锁读，并使一次调用的超时判据
	// 在其生命周期内不可变。
	//
	// 仅对 ComTaskPolicyBounded 有意义：ComTaskPolicyWaitForCompletion 走
	// context.WithoutCancel、不设 deadline，根本不读该字段。两者是互斥维度。
	timeout time.Duration
	scope   *comExecutionScope
}
```

添加 `"time"` 导入。

- [x] **Step 2: 构造时快照**

`utils/com_execution_context.go:41-46`：

```go
// NewComExecutionContext creates an execution context for a root COM locator.
// 构造时快照进程级超时；后续 SetTaskTimeout 不影响已构造的 context。
func NewComExecutionContext(ctx context.Context, policy ComTaskPolicy) *ComExecutionContext {
	if ctx == nil {
		ctx = context.Background()
	}
	return &ComExecutionContext{Context: ctx, TaskPolicy: policy, timeout: COMTaskTimeout()}
}
```

`NewScopedComExecutionContext`（`:50`）内部调用 `NewComExecutionContext`，自动继承快照，无需改动其快照逻辑。

- [x] **Step 3: `snapshotComExecutionContext` 复制新字段**

`utils/com_execution_context.go:72-81`：

```go
func snapshotComExecutionContext(execution *ComExecutionContext) *ComExecutionContext {
	if execution == nil {
		return nil
	}
	return &ComExecutionContext{
		Context:    execution.Context,
		TaskPolicy: execution.TaskPolicy,
		timeout:    execution.timeout,
		scope:      execution.scope,
	}
}
```

**遗漏此字段会导致 locator 派生链上的超时静默归零**——这是本任务最容易出错的一步。

- [x] **Step 4: 新增读取器**

在 `utils/com_execution_context.go` 的 `scopeID()`（`:83`）附近新增：

```go
// taskTimeout 返回本次执行应使用的 COM 任务超时。
// execution 为 nil 或未快照到值时回退到进程级默认值，与重构前逐字一致。
func (e *ComExecutionContext) taskTimeout() time.Duration {
	if e == nil || e.timeout <= 0 {
		return COMTaskTimeout()
	}
	return e.timeout
}
```

- [x] **Step 5: 派发路径改读 execution**

`utils/commanager.go:460-480`，把 `m.TaskTimeout()` 改为 `execution.taskTimeout()`：

```go
func runInSTAWithExecutionContext[T any](m *ComManager, execution *ComExecutionContext, name string, fn func() (T, error)) (T, error) {
	var zero T
	base := context.Background()
	policy := ComTaskPolicyBounded
	if execution != nil {
		base = execution.Context
		policy = execution.TaskPolicy
	}
	if base == nil {
		base = context.Background()
	}

	var taskContext context.Context
	var cancel context.CancelFunc
	if policy == ComTaskPolicyWaitForCompletion {
		taskContext = context.WithoutCancel(base)
		cancel = func() {}
	} else {
		taskContext, cancel = context.WithTimeout(base, execution.taskTimeout())
	}
	defer cancel()
	...
```

`execution.taskTimeout()` 对 `nil` 接收者安全（Step 4 已处理），因此 `execution == nil` 路径自动回退全局值。

- [x] **Step 6: 修正 `main.go` 的过时注释**

`main.go:39-43` 的注释写"the coordinator falls back to the hardcoded 2m default"。该默认值已在上一轮 change 对齐为 20s（`utils/commanager.go:46`）。把 `2m` 改为 `20s`，避免误导后续读者。

- [x] **Step 7: 核验互斥关系**

```bash
grep -n "WithoutCancel\|taskTimeout()\|WithTimeout" utils/commanager.go
```

人工确认：`ComTaskPolicyWaitForCompletion` 分支只有 `context.WithoutCancel`，**不出现** `taskTimeout()`；`taskTimeout()` 只出现在 `else`（Bounded）分支。

- [x] **Step 8: 运行门禁**

```bash
go build ./... && go vet ./... && gofmt -l .
```

- [x] **Step 9: 核验导出面无新增**

```bash
go doc -all ./utils > /tmp/exports-t4.txt
diff /tmp/exports-t3.txt /tmp/exports-t4.txt
```

预期：**无差异**。`timeout` 与 `taskTimeout()` 均未导出，`ComTaskPolicy` 及两个常量未改动。

- [x] **Step 10: 勾选任务并提交**

在 `tasks.md` 勾选 5.1–5.7。

```bash
git add utils/com_execution_context.go utils/commanager.go main.go docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "refactor: bind COM task timeout to execution context snapshot"
```

---

## Task 5：STA 主循环 nil channel 合并（迁移第 5 层）

**Files:**
- Modify: `utils/commanager.go:220-255`

**Interfaces:**
- Consumes: `staPumpInterval`（Task 2 定义）
- Produces: 无（内部改动）

**设计依据**：Design Doc §8。本层是唯一触及热路径调度的改动，独立成 commit 便于单独回退。

- [x] **Step 1: 合并双分支**

把 `utils/commanager.go:220-255` 的整个 `for` 循环体替换为：

```go
	for {
		// 事件 sink 已 Advise 时：先排空 Windows 消息（COM Invoke 经 dispatchMessage
		// 投递），再让 select 带一个回泵超时。无 sink 时 pump 保持 nil——从 nil channel
		// 接收永久阻塞，该 case 等价于不存在，因此无 sink 路径与合并前的纯阻塞 select
		// 逐字等价，零空转唤醒。
		//
		// msg 用 x64MSG（非 ole.Msg）——ole.Msg 28B vs x64 MSG 48B 会栈溢出。
		//
		// pump 必须每轮重建：eventSink 可在循环运行期间由 ReplaceSTAEventSink /
		// ClearSTAEventSink 任务设置或清除，一次性创建的 Ticker 无法响应该变化。
		var pump <-chan time.Time
		if state.eventSink != nil {
			var msg x64MSG
			for peekMessage(&msg) {
				dispatchMessage(&msg)
			}
			pump = time.After(staPumpInterval)
		}

		select {
		case <-stop:
			slog.Info("ComManager STA worker stopped")
			return
		case task := <-tasks:
			if m.rejectStoppedSTATask(task, stop) {
				return
			}
			m.runSTATask(task)
		case <-pump:
			// 回循环顶继续排空消息
		}
	}
```

- [x] **Step 2: 核验派发语义未变**

```bash
git diff utils/commanager.go | grep -E "^[+-].*(rejectStoppedSTATask|runSTATask|<-stop|<-tasks)"
```

人工确认：`<-stop` → `return`、`<-tasks` → `rejectStoppedSTATask` 守卫 + `runSTATask` 的调用顺序与守卫语义与合并前一致；合并后每个分支只出现**一次**（合并前各出现两次）。

- [x] **Step 3: 核验 nil channel 语义**

人工确认代码中：
- `pump` 声明为 `var pump <-chan time.Time`（零值 `nil`）
- 只在 `state.eventSink != nil` 分支内被赋值
- `case <-pump:` 分支体为空（仅回循环顶）

这三点共同保证：无 sink 时 `select` 只在 `stop` / `tasks` 上阻塞，**不产生任何定时器**。

- [x] **Step 4: 运行门禁**

```bash
go build ./... && go vet ./... && gofmt -l .
```

- [x] **Step 5: 勾选任务并提交**

在 `tasks.md` 勾选 6.1–6.5。

```bash
git add utils/commanager.go docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "refactor: merge STA worker loop branches with nil pump channel"
```

---

## Task 6：`staCallPolicy` 构造器化（迁移第 6 层）

**Files:**
- Modify: `utils/com_methods.go:14-103`（类型、字面量、`init`）
- Modify: `utils/com_methods.go:122, 127, 135, 140, 158, 165, 170, 189, 194, 199`（判定点）

**Interfaces:**
- Consumes: 无
- Produces:
  - `type comLogVerbosity uint8`，取值 `logErrorOnly`（零值）/ `logAllPhases`
  - `newSTACallPolicy(baseKind comOperationKind, invoke staCallInvoker, opts staCallOptions) staCallPolicy`
  - `type staCallInvoker func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error)`

**设计依据**：Design Doc §9。`logSilent = 0` 是**死取值**（四份策略实取 1,1,1,2），删除后 `>= 1` 恒真，5 处判定直接消除。

- [x] **Step 1: 定义日志级别类型**

替换 `utils/com_methods.go:26-27` 的 `logVerbosity int` 字段声明所依赖的语义，先在文件顶部新增：

```go
// comLogVerbosity 控制 STA 调用管道的日志详细度。
//
// 零值是 logErrorOnly 而非"静默"：遗漏该选项会退化为记录失败阶段，而不是
// 悄悄丢掉全部诊断。重构前的 int 型有第三个取值 0=silent，但四份策略从未
// 使用它，因此该取值随本次改动删除。
type comLogVerbosity uint8

const (
	// logErrorOnly 只记录失败阶段。
	logErrorOnly comLogVerbosity = iota
	// logAllPhases 记录全部阶段，含 start 与 success。
	logAllPhases
)

// logsAllPhases 报告本策略是否记录成功阶段。
func (p staCallPolicy) logsAllPhases() bool { return p.logVerbosity == logAllPhases }
```

- [x] **Step 2: 定义 invoker 类型与选项结构体**

```go
// staCallInvoker 是一次具体 COM 成员调用的执行闭包。
type staCallInvoker func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error)

// staCallOptions 承载策略的可选维度。必填维度（baseKind、invoke）是
// newSTACallPolicy 的形参，遗漏它们是编译错误——这取代了重构前 init() 的
// 运行时 panic 守卫。
type staCallOptions struct {
	// retainResult 决定是否在 convert 前对 res AddRef（仅 locator 需要）。
	retainResult bool
	// markMutating 决定是否调用 markMutatingOperationOnCOMThread。
	markMutating bool
	// memberKindOverride 决定成员名特征是否可以覆盖 baseKind。
	// put 为 false：属性写入恒为 mutating，不允许 Is*/Get* 前缀降级为 readOnly。
	memberKindOverride bool
	// checkScopeInvalid 决定 scope 失效判定口径：
	// true=按属性名白名单（put），false=按精化后的 kind（call）。
	checkScopeInvalid bool
	// logVerbosity 控制日志详细度，零值为 logErrorOnly。
	logVerbosity comLogVerbosity
}

// newSTACallPolicy 构造策略描述符。baseKind 与 invoke 是必填形参。
func newSTACallPolicy(baseKind comOperationKind, invoke staCallInvoker, opts staCallOptions) staCallPolicy {
	return staCallPolicy{
		baseKind:           baseKind,
		invoke:             invoke,
		retainResult:       opts.retainResult,
		markMutating:       opts.markMutating,
		memberKindOverride: opts.memberKindOverride,
		checkScopeInvalid:  opts.checkScopeInvalid,
		logVerbosity:       opts.logVerbosity,
	}
}
```

把 `staCallPolicy` 结构体的 `logVerbosity int` 改为 `logVerbosity comLogVerbosity`，`invoke` 字段类型改为 `staCallInvoker`。

- [x] **Step 3: 四份策略改用构造器**

替换 `utils/com_methods.go:41-90` 的四份字面量。**逐字段核对 Design Doc 的差异表，取值必须与重构前完全一致**：

```go
var (
	policyCallMethod = newSTACallPolicy(
		comOperationMutating, // call 默认 mutating（除非成员名特征覆盖）
		func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error) {
			return oleutil.CallMethod(disp, name, params...)
		},
		staCallOptions{
			markMutating:       true,
			memberKindOverride: true,
			// checkScopeInvalid 保持零值 false：call 按精化后的 kind 判定 scope 失效
			// logVerbosity 保持零值 logErrorOnly
		},
	)

	policyGetProperty = newSTACallPolicy(
		comOperationReadOnly,
		func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error) {
			return oleutil.GetProperty(disp, name, params...)
		},
		staCallOptions{
			memberKindOverride: true,
		},
	)

	policyPutProperty = newSTACallPolicy(
		comOperationMutating,
		func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error) {
			return oleutil.PutProperty(disp, name, params...)
		},
		staCallOptions{
			markMutating: true,
			// memberKindOverride 保持零值 false：put 恒为 mutating
			checkScopeInvalid: true, // put 按属性名白名单判定 scope 失效
		},
	)

	policyGetLocatorProperty = newSTACallPolicy(
		comOperationReadOnly,
		func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error) {
			return oleutil.GetProperty(disp, name, params...)
		},
		staCallOptions{
			retainResult:       true, // 唯一需要 AddRef 的策略
			memberKindOverride: true,
			logVerbosity:       logAllPhases, // 显式保留全阶段日志含 success
		},
	)
)
```

- [x] **Step 4: 删除 `init()` panic 守卫**

删除 `utils/com_methods.go:92-103` 整个 `init` 函数。它的两项约束现已由构造器的必填形参在编译期保证。

- [x] **Step 5: 消除 5 处恒真判定**

`logSilent` 已删除，`logVerbosity >= 1` 恒真。把以下 5 处的条件包裹**去掉**，保留其内部的 `m.logCOMPhase(...)` 调用为无条件语句：

- `:127`（resolve_target failed）
- `:140`（resolve_params failed）
- `:158`（busy_guard failed）
- `:170`（invoke failed）
- `:194`（convert failed）

例如 `:126-130` 由：

```go
				if err != nil {
					if policy.logVerbosity >= 1 {
						m.logCOMPhase(operationLabel, memberName, targetSummary, "resolve_target", "failed", err)
					}
					return nil, err
				}
```

改为：

```go
				if err != nil {
					m.logCOMPhase(operationLabel, memberName, targetSummary, "resolve_target", "failed", err)
					return nil, err
				}
```

- [x] **Step 6: 语义化剩余 5 处判定**

把 `:122`、`:135`、`:165`、`:189`、`:199` 的 `if policy.logVerbosity >= 2 {` 改为 `if policy.logsAllPhases() {`。

- [x] **Step 7: 核验策略取值逐字段未变**

```bash
git diff utils/com_methods.go
```

人工逐字段核对四份策略的 5 个维度（`baseKind`、`retainResult`、`markMutating`、`memberKindOverride`、`checkScopeInvalid`）与重构前一致：

| 策略 | baseKind | retainResult | markMutating | memberKindOverride | checkScopeInvalid | 日志 |
|---|---|---|---|---|---|---|
| `policyCallMethod` | Mutating | false | true | true | false | ErrorOnly |
| `policyGetProperty` | ReadOnly | false | false | true | false | ErrorOnly |
| `policyPutProperty` | Mutating | false | true | **false** | **true** | ErrorOnly |
| `policyGetLocatorProperty` | ReadOnly | **true** | false | true | false | **AllPhases** |

- [x] **Step 8: 核验七步管道顺序未变**

```bash
git diff utils/com_methods.go | grep -E "^[+-].*(Step [1-8]|defer )"
```

人工确认：`Step 1`–`Step 8` 的注释顺序不变，`defer releaseTarget()` / `defer releaseParams()` / `defer res.Clear()` 三处的**注册顺序**不变。

- [x] **Step 9: 运行门禁**

```bash
go build ./... && go vet ./... && gofmt -l .
```

- [x] **Step 10: 勾选任务并提交**

在 `tasks.md` 勾选 7.1–7.6。

```bash
git add utils/com_methods.go docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "refactor: build sta call policies through constructor with typed verbosity"
```

---

## Task 7a：`comSTAState` 能力令牌化（迁移第 7 层 · 第 1 步）

**这是本计划风险最高的任务。** 它把状态获取从"任务内重读 `m.sta`"改为"沿调用链显式传递"，从而删除 `stateOnSTA()`。

**Files:**
- Modify: `utils/com_request_scope.go`（全部作用域操作改为 `comSTAState` 方法）
- Modify: `utils/commanager.go:497-502`（删 `stateOnSTA`）、`:506-512`（删 `scriptingEngineOnSTA`）、`:554-580`（`resolveDispatchByIDOnCOMThread` 加令牌）、`:452-493`（派发闭包传 state）
- Modify: `utils/com_locator.go:186-230`（解析链加令牌）
- Modify: `utils/com_locator_target.go:25-91`（目标与参数解析加令牌）
- Modify: `utils/com_methods.go:108-223, 322-344`（管道传令牌）
- Modify: `utils/com_busy_guard.go:32-104`（Busy 绑定加令牌）
- Modify: `utils/com_session_probe.go:87-106, 131-160, 207-222`（探针加令牌）

**Interfaces:**
- Consumes: `runInSTAState`（`utils/commanager.go:355`，既有）、`scriptingEngineOnState`（`:515`，既有）
- Produces（全部未导出）：
  - `(s *comSTAState) cacheDispatch(execution *ComExecutionContext, key string, resolve func() (*ole.IDispatch, error)) (*ole.IDispatch, error)`
  - `(s *comSTAState) retainDispatch(execution *ComExecutionContext, key string, dispatch *ole.IDispatch)`
  - `(s *comSTAState) invalidateScope(execution *ComExecutionContext, reason string)`
  - `(s *comSTAState) scopeBusyChecked(execution *ComExecutionContext, sessionKey string) bool`
  - `(s *comSTAState) markScopeBusyChecked(execution *ComExecutionContext, sessionKey string)`
  - `runInSTAWithExecutionContext[T any](m *ComManager, execution *ComExecutionContext, name string, fn func(*comSTAState) (T, error)) (T, error)` — 闭包签名新增 state 形参
  - `(r *ComLocator) resolveOnCOMThread(state *comSTAState) (*ole.IDispatch, error)`
  - `resolveCOMTargetOnCOMThread(state *comSTAState, target interface{}) (*ole.IDispatch, func(), error)`
  - `resolveCOMParams(state *comSTAState, params []interface{}) ([]interface{}, func(), error)`

**A/B 分类边界（Design Doc §2）**：只给触碰 `sap`/`engine`/`requestScopes`/`eventSink` 的 A 类函数加令牌。**以下 B 类函数不得改动签名**：`checkSessionBusyOnCOMThread`、`readProbeBusyOnSTA`、`readIdleSessionIdentityOnSTA`、`readInt32PropertyOnSTA`、`variantToStringSliceOnCOMThread`、`variantValueOnCOMThread`、`rawPropertyString`、`variantToStringSliceWith`、`variantElemToStringWith`。

- [x] **Step 1: 把作用域操作改为 `comSTAState` 方法**

`utils/com_request_scope.go` 的 5 个 `ComManager` 方法改为 `comSTAState` 方法。**函数体除删除 state 获取行外逐字不变**。以 `cacheRequestDispatchOnSTA` 为例：

```go
// cacheDispatch 在请求作用域内复用已解析的 COM proxy。
//
// 引用计数契约（与重构前一致）：
//   - 无作用域时直接 resolve()，返回值调用方持 1
//   - 命中缓存时 AddRef 后返回：调用方持 1，scope 持 1
//   - 未命中时 resolve() +1 给调用方，AddRef +1 给 scope
func (s *comSTAState) cacheDispatch(execution *ComExecutionContext, key string, resolve func() (*ole.IDispatch, error)) (*ole.IDispatch, error) {
	scopeID := execution.scopeID()
	key = strings.TrimSpace(key)
	if scopeID == "" || key == "" {
		return resolve()
	}
	scope := s.requestScope(scopeID)
	if cached := scope.dispatches[key]; cached != nil {
		cached.AddRef()
		return cached, nil
	}
	dispatch, err := resolve()
	if err != nil {
		return nil, err
	}
	if dispatch == nil {
		return nil, errors.New(ErrComObjNil)
	}
	scope.dispatches[key] = dispatch
	dispatch.AddRef()
	return dispatch, nil
}
```

同样处理 `retainRequestDispatchOnSTA` → `retainDispatch`、`invalidateExecutionScopeOnSTA` → `invalidateScope`、`executionScopeBusyCheckedOnSTA` → `scopeBusyChecked`、`markExecutionScopeBusyCheckedOnSTA` → `markScopeBusyChecked`。

`releaseRequestScopes`（`:170`）**已经是 `comSTAState` 方法，不动**。

- [x] **Step 2: 为 `retainDispatch` 补写 AddRef 必要性注释**

该 `AddRef` 的必要性不在函数内部，必须显式记录（Design Doc §6.3）：

```go
// retainDispatch 把已解析的 COM proxy 登记到请求作用域。
//
// 不转移所有权给调用方；key 未被占用时 scope AddRef 持 1。
//
// 此处的 AddRef 是必需的，原因在调用点而非本函数内部：com_methods.go 的管道
// 传入的是 result.ToIDispatch()，此时 VARIANT 仍持有该 dispatch，而管道 Step 6
// 的 defer res.Clear() 会释放 VARIANT 那一份。省略 AddRef 会在 scope 中留下悬空指针。
func (s *comSTAState) retainDispatch(execution *ComExecutionContext, key string, dispatch *ole.IDispatch) {
```

- [x] **Step 3: `releaseExecutionScope` 改用 `runInSTAState`**

`utils/com_request_scope.go:143-168` 当前用 `runInSTA` 派发再在任务内 `m.stateOnSTA()`。改为从派发快照取 state：

```go
func (m *ComManager) releaseExecutionScope(scopeID string) error {
	scopeID = strings.TrimSpace(scopeID)
	if scopeID == "" {
		return nil
	}
	m.mu.Lock()
	running := m.running
	m.mu.Unlock()
	if !running {
		return nil
	}
	_, err := m.runInSTAState("ReleaseCOMExecutionScope", func(state *comSTAState) (interface{}, error) {
		scope := state.requestScopes[scopeID]
		count := releaseRequestScopeDispatches(scope)
		delete(state.requestScopes, scopeID)
		if count > 0 {
			slog.Debug("ComManager released request COM scope", "scope_id", scopeID, "count", count)
		}
		return struct{}{}, nil
	})
	return err
}
```

- [x] **Step 4: 派发入口下发 state**

`utils/commanager.go:452-493`，把闭包签名从 `func() (T, error)` 改为 `func(*comSTAState) (T, error)`：

```go
func runInSTA[T any](m *ComManager, name string, fn func(*comSTAState) (T, error)) (T, error) {
	return runInSTAWithExecutionContext(m, nil, name, fn)
}

func runInSTAWithExecutionContext[T any](m *ComManager, execution *ComExecutionContext, name string, fn func(*comSTAState) (T, error)) (T, error) {
	// ...（context/policy 逻辑与 Task 4 后一致）
	value, err := m.runInSTAStateContext(taskContext, name, func(state *comSTAState) (interface{}, error) {
		return fn(state)
	})
	// ...
}
```

`runInSTAStateContext`（`:363`）本就把捕获的 `state` 传给闭包，无需改动。

- [x] **Step 5: 删除 `stateOnSTA` 与 `scriptingEngineOnSTA`**

删除 `utils/commanager.go:495-512` 的两个函数：

```go
func (m *ComManager) stateOnSTA() (*comSTAState, error) { ... }
func (m *ComManager) scriptingEngineOnSTA() (*ole.IDispatch, error) { ... }
```

`scriptingEngineOnState(state)`（`:515`）保留，成为唯一的 engine 绑定入口。

**这一步是本 change 的核心**：删除后，"重新读取 `m.sta`"在代码中不再存在，Design Doc §1.3 的数据竞争与语义矛盾同时消失。

- [x] **Step 6: `resolveDispatchByIDOnCOMThread` 加令牌**

`utils/commanager.go:554`：

```go
func (m *ComManager) resolveDispatchByIDOnCOMThread(state *comSTAState, id string) (*ole.IDispatch, error) {
	id = strings.TrimSpace(id)
	engine, err := m.scriptingEngineOnState(state)
	if err != nil {
		return nil, err
	}

	if id == "SAPGUI" {
		return detachIDispatch(state.sap), nil
	}
	if id == "/app" || id == "app" {
		return detachIDispatch(engine), nil
	}
	res, err := oleutil.CallMethod(engine, "FindById", id)
	if err != nil {
		return nil, err
	}
	dispatch := detachDispatch(res)
	if dispatch == nil {
		return nil, errors.New(ErrComObjNil)
	}
	return dispatch, nil
}
```

同步更新 `utils/com_locator.go:228-230` 的包级转发：

```go
func resolveDispatchByIDOnCOMThread(state *comSTAState, id string) (*ole.IDispatch, error) {
	return GetComManager().resolveDispatchByIDOnCOMThread(state, id)
}
```

- [x] **Step 7: locator 解析链加令牌**

`utils/com_locator.go:186`：

```go
func (r *ComLocator) resolveOnCOMThread(state *comSTAState) (*ole.IDispatch, error) {
	if r == nil {
		return nil, errors.New(ErrComObjNil)
	}
	execution := r.ExecutionContext()
	return state.cacheDispatch(execution, r.cacheKey(), func() (*ole.IDispatch, error) {
		if r.id != "" {
			return resolveDispatchByIDOnCOMThread(state, r.id)
		}
		parent, err := r.parent.resolveOnCOMThread(state)
		if err != nil {
			return nil, err
		}
		defer parent.Release()

		var res *ole.VARIANT
		if r.property != "" {
			res, err = oleutil.GetProperty(parent, r.property)
		} else {
			resolvedArgs, releaseArgs, resolveErr := resolveCOMParams(state, r.args)
			if resolveErr != nil {
				return nil, resolveErr
			}
			defer releaseArgs()
			res, err = oleutil.CallMethod(parent, r.method, resolvedArgs...)
		}
		if err != nil {
			return nil, err
		}
		dispatch := detachDispatch(res)
		if dispatch == nil {
			return nil, errors.New(ErrComObjNil)
		}
		if err := r.replayAddItems(state, dispatch); err != nil {
			dispatch.Release()
			return nil, err
		}
		return dispatch, nil
	})
}
```

`replayAddItems`（`:166`）加 `state` 首参并透传给 `resolveCOMParams`。

- [x] **Step 8: 目标与参数解析加令牌**

`utils/com_locator_target.go`：`resolveCOMTargetOnCOMThread(state, target)` 与 `resolveCOMParams(state, params)`，内部调用 `typed.resolveOnCOMThread(state)`。其余逻辑（含 Task 1 提取的 `releaseAllReverse`）不变。

- [x] **Step 9: 管道传令牌**

`utils/com_methods.go:119-217`，`runInSTAWithExecutionContext` 的闭包接收 `state`，并把它传给：`resolveCOMTargetOnCOMThread(state, target)`、`resolveCOMParams(state, params)`、`m.checkBusyGuardOnCOMThread(state, target, disp, memberName, finalKind)`、`m.markMutatingOperationOnCOMThread(state, target, disp, memberName, finalKind, scopeInvalid)`。

`staCallContext`（`:35-39`）增加 `state *comSTAState` 字段，使 convert 闭包（`callMethodConverted`、`getPropertyConverted`、`getLocatorProperty`）能拿到令牌调用 `m.retainCOMResultOnSTA(state, ...)` 与 `m.resolveRequestLocatorIDOnSTA(state, ...)`。

`retainCOMResultOnSTA`（`:322`）与 `resolveRequestLocatorIDOnSTA`（`:329`）加 `state` 首参，内部改调 `state.retainDispatch(...)`。

- [x] **Step 10: Busy 绑定加令牌**

`utils/com_busy_guard.go`：`checkBusyGuardOnCOMThread`、`recordBusyProbeResultOnCOMThread`、`markMutatingOperationOnCOMThread` 加 `state *comSTAState` 首参，内部把 `m.executionScopeBusyCheckedOnSTA(...)` 改为 `state.scopeBusyChecked(...)`、`m.markExecutionScopeBusyCheckedOnSTA(...)` 改为 `state.markScopeBusyChecked(...)`、`m.invalidateExecutionScopeOnSTA(...)` 改为 `state.invalidateScope(...)`。

`sessionFromCOMTargetOnThread`（`utils/busy_guard.go:197`）内部调用 `sessionLocator.resolveOnCOMThread()`，需加 `state` 首参并透传。`sessionKeyFromCOMTargetOnThread`（`:217`）同理。

**注意**：`checkSessionBusyOnCOMThread`（`utils/busy_guard.go:233`）是 B 类，**不加令牌**。

- [x] **Step 11: 探针加令牌**

`utils/com_session_probe.go`：`resolveProbeSessionOnSTA(state, sessionID)` 改用 `manager.scriptingEngineOnState(state)`；两个探针的 `runInSTAWithExecutionContext` 闭包接收 `state` 并透传。

**注意**：`readProbeBusyOnSTA`、`readIdleSessionIdentityOnSTA`、`readInt32PropertyOnSTA` 是 B 类，**不加令牌**。两个探针函数本身**不合并**（硬约束）。

- [x] **Step 12: 适配 event sink**

`utils/com_event_sink_windows.go:17, 52` 的 `m.runInSTAState(...)` 闭包已经接收 `state`，无需改动；确认其内部 `m.scriptingEngineOnState(state)` 调用仍有效。

- [x] **Step 13: 核验 `stateOnSTA` 已彻底消失**

```bash
grep -rn "stateOnSTA\|scriptingEngineOnSTA" utils/
```

预期：**零命中**。有任何命中说明迁移未完成。

- [x] **Step 14: 核验引用计数逻辑未被触碰（Design Doc §6.1 的 diff 形状论证）**

```bash
git diff utils/com_request_scope.go
```

人工确认该文件的 diff **只包含**两类修改：
1. 删除 `state, err := m.stateOnSTA()` 及其 error 处理
2. 接收者从 `(m *ComManager)` 改为 `(s *comSTAState)`，`state.` 改为 `s.`，函数改名

**任何触及 `AddRef` / `Release` / `delete` / `scope.dispatches[...]` 的行出现在 diff 中即为红旗**——停止并排查。Step 2 新增的注释是唯一允许的额外内容。

- [x] **Step 15: 核验 B 类函数签名未变**

```bash
grep -n "func checkSessionBusyOnCOMThread\|func readProbeBusyOnSTA\|func readIdleSessionIdentityOnSTA\|func readInt32PropertyOnSTA\|func variantToStringSliceOnCOMThread\|func variantValueOnCOMThread\|func rawPropertyString" utils/*.go
```

人工确认这 7 个函数的签名与重构前**逐字一致**（无 `*comSTAState` 参数）。

- [x] **Step 16: 运行门禁**

```bash
go build ./... && go vet ./... && gofmt -l .
```

- [x] **Step 17: 核验导出面无变化**

```bash
go doc -all ./utils > /tmp/exports-t7a.txt
diff /tmp/exports-t4.txt /tmp/exports-t7a.txt
```

预期：**无差异**。本任务改动的全部符号均未导出。

- [x] **Step 18: 勾选任务并提交**

在 `tasks.md` 勾选 8.5、8.7。

```bash
git add utils/ docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "refactor: thread comSTAState as an STA capability token"
```

---

## Task 7b：提取 `staExecutor`

**Files:**
- Create: `utils/sta_executor.go`
- Modify: `utils/commanager.go`（字段与方法迁出）

**Interfaces:**
- Consumes: Task 7a 的令牌化调用链
- Produces: `staExecutor` 类型，持有 `mu`、`tasks`、`stop`、`done`、`running`、`sta`、`nextTaskID`、`eventSinkQuarantine`；方法 `start()`、`runWorker(...)`、`runTask(...)`、`rejectStoppedTask(...)`、`runInSTAStateContext(...)`、`detachStuckWorker(...)`、`releaseAll(...)`、`quarantineEventSink(...)`、`taskTimeout()`/`setTaskTimeout()`

- [x] **Step 1: 创建 `utils/sta_executor.go` 并迁入字段**

把 `ComManager` 的 `mu`、`tasks`、`stop`、`done`、`running`、`sta`、`nextTaskID`、`taskTimeout`、`eventSinkQuarantine` 全部迁入新类型 `staExecutor`。`comTask`、`comResult`、`comSTAState`、`staEventSinkRegistration` 类型定义一并迁入（它们只被执行器使用）。

- [x] **Step 2: 迁入方法**

把 `Start`、`runSTAWorker`、`rejectStoppedSTATask`、`runSTATask`、`quarantineEventSink`、`releaseAll`、`runInSTA*` 系列、`detachStuckSTAWorker`、`scriptingEngineOnState`、`resolveDispatchByIDOnCOMThread`、`TaskTimeout`/`SetTaskTimeout` 的实现迁入 `staExecutor`（改接收者为 `e *staExecutor`）。

- [x] **Step 3: `ComManager` 保留 Facade 转发**

`ComManager` 改为持有 `executor *staExecutor`，导出方法保持签名不变、转发到执行器：

```go
type ComManager struct {
	executor  *staExecutor
	busyGuard *busyGuard
}

var manager = &ComManager{executor: newSTAExecutor(), busyGuard: newBusyGuard()}

func GetComManager() *ComManager { return manager }

func (m *ComManager) Start() error { return m.executor.start() }
func (m *ComManager) TaskTimeout() time.Duration { return m.executor.taskTimeout() }
func (m *ComManager) SetTaskTimeout(timeout time.Duration) { m.executor.setTaskTimeout(timeout) }
```

- [x] **Step 4: 核验 `detachStuckSTAWorker` 原子性（Design Doc §3.3）**

```bash
grep -n "mu.Lock\|m.tasks\|m.stop\|m.done\|m.sta\b" utils/sta_executor.go
```

人工确认：`tasks` / `stop` / `done` / `sta` 四个字段**全部且仅**在 `staExecutor` 内被读写；`detachStuckWorker` 的幂等守卫（`if e.tasks != stuckTasks { return }`）与整组替换语义逐字保留。

- [x] **Step 5: 核验 `eventSink` 归属（Design Doc §7）**

```bash
grep -rn "eventSink" utils/ | grep -v "^utils/sta_executor.go\|^utils/com_event_sink_windows.go"
```

预期：**零命中**。`eventSink` 必须只被 `staExecutor` 与 `com_event_sink_windows.go` 触碰——这是多 sink 演进路径不被阻碍的证明。

- [x] **Step 6: 运行门禁 + 导出面核验**

```bash
go build ./... && go vet ./... && gofmt -l .
go doc -all ./utils > /tmp/exports-t7b.txt && diff /tmp/exports-t7a.txt /tmp/exports-t7b.txt
```

预期：门禁三条无输出，导出面 diff 无差异。

- [x] **Step 7: 勾选任务并提交**

在 `tasks.md` 勾选 8.1、8.2、8.9。

```bash
git add utils/ docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "refactor: extract staExecutor from ComManager"
```

---

## Task 7c：提取 `busyBinding` 与 `callPipeline`，`ComManager` 降为 Facade

**Files:**
- Modify: `utils/com_busy_guard.go`（改接收者为 `busyBinding`）
- Modify: `utils/com_methods.go`（改接收者为 `callPipeline`）
- Modify: `utils/commanager.go`（Facade 转发面收口）

**Interfaces:**
- Consumes: Task 7b 的 `staExecutor`
- Produces: `busyBinding`（持 `*busyGuard`）、`callPipeline`（持 `*staExecutor` 与 `*busyBinding` 引用）

- [x] **Step 1: 提取 `busyBinding`**

```go
// busyBinding 把纯状态机 busyGuard 绑定到 COM 线程上的实际探测与标记动作。
// busy_guard.go 保持为不依赖 ComManager 的纯状态机（既定分层，不合并）。
type busyBinding struct {
	guard *busyGuard
}
```

把 `com_busy_guard.go` 的 4 个方法接收者从 `m *ComManager` 改为 `b *busyBinding`，内部 `m.busyGuard` 改为 `b.guard`。

- [x] **Step 2: 提取 `callPipeline`**

```go
// callPipeline 承载七步 STA 调用管道与四份策略描述符。
// 自身无状态，只持协作者引用。
type callPipeline struct {
	executor *staExecutor
	busy     *busyBinding
}
```

把 `com_methods.go` 的 `runSTACallWithPolicy`、`callMethodConverted`、`getPropertyConverted`、`retainCOMResultOnSTA`、`resolveRequestLocatorIDOnSTA` 与各 `Call*`/`Get*`/`Put*` 方法的接收者改为 `p *callPipeline`。

- [x] **Step 3: `ComManager` 收口为纯 Facade**

```go
// ComManager 是 utils COM 层的门面。它不持有任何 COM 状态，只把既有的
// 导出方法集转发给四个协作者，从而在拆解职责的同时保持 1500+ 处调用点零改动。
type ComManager struct {
	executor *staExecutor
	busy     *busyBinding
	pipeline *callPipeline
}
```

全部**导出方法**（`CallVoidMethod`、`CallMethodValue`、`GetPropertyValue`、`PutVoidProperty`、`CallLocatorMethod`、`Start`、`TaskTimeout`、`SetTaskTimeout`、`ReplaceSTAEventSink`、`ClearSTAEventSink` 等）保持签名不变，方法体改为单行转发。

包级便捷函数（`com_methods.go:434-489`）不动——它们已经是 `GetComManager().xxx(...)` 形态。

- [x] **Step 4: 核验单例与 Init 链路**

```bash
grep -n "func GetComManager\|^var manager" utils/*.go
sed -n '1219,1226p' sapgui/GuiComponent.go
```

人工确认：`GetComManager()` 仍返回进程级单例 `manager`；`sapgui.Init` 的 `manager.SetTaskTimeout(...)` + `manager.Start()` 调用链**未改动**。

- [x] **Step 5: 运行门禁 + 导出面核验**

```bash
go build ./... && go vet ./... && gofmt -l .
go doc -all ./utils > /tmp/exports-t7c.txt && diff /tmp/exports-t7a.txt /tmp/exports-t7c.txt
```

预期：门禁三条无输出，导出面 diff **无差异**。

- [x] **Step 6: 核验 `eventSink` 未被新协作者触碰**

```bash
grep -n "eventSink" utils/com_busy_guard.go utils/com_methods.go
```

预期：**零命中**（Design Doc §7.2 的论证依据）。

- [x] **Step 7: 勾选任务并提交**

在 `tasks.md` 勾选 8.3、8.4、8.6、8.8、8.10。8.8 的多 sink 升级路径核验由 Task 7b Step 5 与本任务 Step 6 共同提供证据，在 commit body 中引用 Design Doc §7.1 的 5 点触碰表；8.10（本层验证）由本任务 Step 5 的门禁与导出面核验满足。

```bash
git add utils/ docs/openspec/changes/decompose-utils-com-manager/tasks.md
git commit -m "refactor: reduce ComManager to a facade over four collaborators"
```

---

## Task 8：收尾验证

**Files:**
- Create: `docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/exports-after.txt`
- Modify: `docs/openspec/changes/decompose-utils-com-manager/tasks.md`

**Interfaces:**
- Consumes: Task 0 的 `exports-before.txt` 与 `loc-before.txt`
- Produces: 导出面对比结论、范围核查结论、待验债务记录

- [x] **Step 1: 完整门禁**

```bash
go build ./... && go vet ./... && gofmt -l .
```

预期：三条均无输出。

- [x] **Step 2: 导出面终检**

```bash
go doc -all ./utils > docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/exports-after.txt
diff docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/exports-before.txt \
     docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/exports-after.txt
```

预期差异**恰好三类，无第四类**：
1. 删除 `func (m *ComManager) ToBool` 与 `func (m *ComManager) ToInt32`（Task 1 Step 6）
2. 新增 `type ComTuning` 及其两个字段（Task 3）
3. 新增 `func ApplyComTuning`（Task 3）

任何其他差异都是导出面破坏，**必须修复**。

- [x] **Step 3: 非目标核查**

```bash
grep -n "func ProbeSessionBusyByID\|func ReadIdleSessionIdentityByID" utils/com_session_probe.go
ls utils/busy_guard.go utils/com_busy_guard.go
grep -n "type staEventSinkRegistration" utils/*.go
grep -n "defaultBusyGuardReadTTL\|defaultBusyGuardUncertainTTL" utils/com_tuning.go
```

人工确认：两个探针函数仍独立存在；两个 busy guard 文件仍分立；`staEventSinkRegistration` 聚合语义未变；TTL 默认值仍为 `200 * time.Millisecond` / `10 * time.Second`。

- [x] **Step 4: 调用点范围核查**

```bash
git diff --stat 2da87eb997cd7d13c83984dc74e742830e62b2cb HEAD
```

人工确认改动**仅**落在：`utils/`、`config/`、`main.go`、`handle/pipe_worker_windows.go`（仅注入接线）、`docs/`。

`sapgui/` 必须**零改动**：

```bash
git diff --stat 2da87eb997cd7d13c83984dc74e742830e62b2cb HEAD -- sapgui/
```

预期：**无输出**。有输出说明导出面发生了破坏并波及调用点。

- [x] **Step 5: 统计净变化**

```bash
wc -l utils/*.go
diff docs/openspec/changes/decompose-utils-com-manager/.comet/baseline/loc-before.txt <(wc -l utils/*.go)
```

在 `tasks.md` 的 9.5 记录：`utils/` 净行数变化、职责拆解后的类型清单（`staExecutor`、`comSTAState`、`busyBinding`、`callPipeline`、`ComManager` Facade）。

- [x] **Step 6: 记录待验债务**

在 `tasks.md` 的 9.6 记录：COM 层行为的真机 SAP 确认未纳入门禁，与 `2026-08-15-refactor-utils-com-layer`、`2026-08-17-fix-event-sink-com-safety` 两个归档 change 做法一致。同时记录 Design Doc §10.2 的三项局限：令牌不证明 goroutine 亲和性、COM 运行时行为无法离线验证、数据竞争的消除是结构性论证而非 `-race` 实测。

- [x] **Step 7: 记录构建证据**

```bash
comet state record-check decompose-utils-com-manager build --command "go build ./... && go vet ./... && gofmt -l ." --exit-code 0
```

- [x] **Step 8: 勾选任务并提交**

在 `tasks.md` 勾选 9.1–9.6。

```bash
git add docs/openspec/changes/decompose-utils-com-manager/ docs/superpowers/
git commit -m "chore: record utils decomposition verification evidence"
```

---

## 回退边界

| 层 | Task | 回退影响 |
|---|---|---|
| 1 | Task 1 | 独立；回退只恢复死代码 |
| 2 | Task 2 | 独立；回退只恢复内联字面量 |
| 3 | Task 3 | 独立；回退后 TTL 变回硬编码常量（默认值本就相同，行为无变化） |
| 4 | Task 4 | 依赖 Task 3 的 `utils/com_tuning.go` 存在与否无关；可独立回退 |
| 5 | Task 5 | 完全独立；唯一触及热路径调度，优先怀疑对象 |
| 6 | Task 6 | 完全独立 |
| 7a | Task 7a | **回退 7a 必须同时回退 7b、7c**（后两者建立在令牌化之上） |
| 7b | Task 7b | 回退 7b 必须同时回退 7c |
| 7c | Task 7c | 可独立回退，退回"令牌化已完成但未拆类型"的中间态 |

第 7 层整体回退不牵连第 1–6 层已落地的收益，这是 Design Doc §11 分层的目的。
