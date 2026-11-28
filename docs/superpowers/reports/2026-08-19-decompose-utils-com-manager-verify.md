# 验证报告：utils COM 层职责拆解

- Change: `decompose-utils-com-manager`
- 日期：2026-08-19
- 验证模式：`full`（任务数 55 > 3，变更文件 30 > 8）
- 提交区间：`2da87eb997cd7d13c83984dc74e742830e62b2cb...HEAD`（16 个 commit）
- 审查模式：`review_mode: thorough`（3 次分段审查 + 1 次最终完整审查，见 `review-log.md`）

**本报告的每一项结论都由本阶段重新运行的命令输出确认，不采信 build 阶段的既有陈述。**

---

## 一、门禁（实测）

项目门禁按 `CLAUDE.md — Verification` 定义，**不含测试**（项目明确规定不添加测试文件、不以测试作为交付门禁）。

| 命令 | 输出 | 退出码 |
|---|---|---|
| `go build ./...` | 无输出 | 0 |
| `go vet ./...` | 无输出 | 0 |
| `gofmt -l .` | 无输出 | 0 |

**结论：PASS**

---

## 二、导出面冻结（实测）

```
声明行计数：before 59 → now 59
```

实测差异**恰为三类，无第四类**：

| 类别 | 内容 | 来源 |
|---|---|---|
| 删除 | `func (m *ComManager) ToBool(value interface{}) (bool, error)` | Task 1（方法转发外壳，已核验全仓零方法形态调用点） |
| 删除 | `func (m *ComManager) ToInt32(value interface{}) (int32, error)` | Task 1（同上） |
| 新增 | `type ComTuning struct` | Task 3（配置注入入口，Design Doc §D7 允许的最小新增） |
| 新增 | `func ApplyComTuning(t ComTuning)` | Task 3（同上） |

同名包级函数 `ToBool` / `ToInt32` 保留，`sapgui/` 的 129 处 `utils.ToBool` / `utils.ToInt32` 调用不受影响。

**结论：PASS** — 既有导出签名逐行冻结。

---

## 三、调用点范围（实测）

```
sapgui/ 改动文件数：0
handle/ 改动：pipe_worker_windows.go | 6 ++++++
```

源码改动共 20 个文件：`utils/`（16）、`config/`（2）、`main.go`、`handle/pipe_worker_windows.go`。

**`sapgui/`（88 文件、1500+ 调用点）零改动**，`handle/`（66 文件）仅 1 文件 6 行配置注入接线。

**结论：PASS** — 导出面冻结的目标在调用点侧得到实证。

---

## 四、引用计数正确性（实测）

Design Doc §6.1 的核心验收方式是 **diff 形状论证**，而非重新推导引用计数。

对 `utils/com_request_scope.go` 提取重构前后的全部可执行引用计数语句序列并逐条比对：

```
diff <(git show <base>:utils/com_request_scope.go | grep -oE "AddRef\(\)|\.Release\(\)|delete\(...\)|clear\(...\)") \
     <(grep -oE ... utils/com_request_scope.go)
→ 无差异
```

8 条语句（`AddRef` ×3、`Release` ×1、`delete` ×3、`clear` ×1）**序列完全相同**。

**结论：PASS** — 作用域缓存的引用计数逻辑未被触碰，改动仅为 state 获取方式与接收者。

---

## 五、非目标合规（实测）

| 非目标 | 实测 | 结果 |
|---|---|---|
| 不合并两个探针函数 | `ProbeSessionBusyByID` / `ReadIdleSessionIdentityByID` 仍各自独立（计数 2） | PASS |
| 不合并 `busy_guard.go` 与 `com_busy_guard.go` | 两文件均存在（计数 2） | PASS |
| 不改动 `staEventSinkRegistration` 聚合语义 | 结构体三字段与 `disconnect()` 方法体与基线 **diff 无差异** | PASS |
| Busy TTL 默认值不变 | `defaultBusyGuardReadTTL = 200 * time.Millisecond`、`defaultBusyGuardUncertainTTL = 10 * time.Second` | PASS |
| `utils` 不 import `config` | 匹配文件数 0 | PASS |
| 七步管道顺序与 defer 注册顺序不变 | Step 1–8 顺序完整；`defer releaseTarget`(175) → `defer releaseParams`(186) → `defer res.Clear`(222) 顺序未变 | PASS |
| 不新增测试文件 | 改动文件清单中无 `*_test.go` | PASS |

**结论：PASS**

---

## 六、核心设计目标（实测）

### 6.1 能力令牌化

```
stateOnSTA 残留：0
令牌产出点 `state := e.sta`：全仓 1 处（sta_executor.go:347）
```

`e.sta` 的全部 5 处访问及其锁状态（逐处核对上下文）：

| 行 | 操作 | 锁 |
|---|---|---|
| 198 | 写（worker 启动绑定） | `e.mu.Lock()` / `Unlock()` 包裹 |
| 203–204 | 读 + 写（worker 退出解绑） | `e.mu.Lock()` / `Unlock()` 包裹 |
| 347 | 读（派发时快照，令牌产出点） | `e.mu.Lock()` 临界区内 |
| 422 | 写（超时 detach） | `detachStuckWorker` 首行 `e.mu.Lock()` + `defer Unlock()` |

**无锁读取点已不存在。** Design Doc §1.3 记录的两个缺陷（形式数据竞争 + 「孤儿任务始终操作原 state」的语义矛盾）同时消除。

### 6.2 多 sink 演进路径保留

```
eventSink 触碰文件：utils/sta_executor.go、utils/com_event_sink_windows.go
com_busy_guard.go：0 处
com_methods.go：0 处
```

拆解未使多 sink 接线变难——改动面被收窄到 2 个文件内，`busyBinding` 与 `callPipeline` 完全不触碰。这是下一个已规划 change（session 级事件多 sink 共存）的前置条件。

**结论：PASS**

---

## 七、安全检查（实测）

对提交区间内全部 `*.go` 新增行扫描硬编码凭据与 `unsafe` 新增用法：**无命中**。

`unsafe` 的既有用法（`com_helpers.go` 的 `ReadProcessMemory` 缓冲、`sap.go` 的 `Sizeof`、`com_event_pump_windows.go` 的 MSG 指针）均为改动前既有，本次未新增。

**结论：PASS**

---

## 八、任务完成度（实测）

| 产物 | 已勾 | 未勾 |
|---|---|---|
| `tasks.md` | 55 | 0 |
| 实施计划 | 95 | 0 |

**结论：PASS**

---

## 九、如实记录的三项事实

### 9.1 净行数为 +163（先前记录的 +152 已过时）

```
before: 3291 行 / 18 文件
after:  3454 行 / 20 文件
净变化: +163 行
```

**更正说明**：build 阶段 Task 8 记录的 +152 是在最终审查修复（`onTaskTimeout` 显式回调，commit `8623696`）之前统计的，已过时。本报告采用 verify 阶段实测值 **+163**。`tasks.md` 9.5 的数字同步更正。

本 change **不以减行数为目标**。增量构成：新增配置注入能力（`com_tuning.go` 72 行）、`sta_executor.go` 的设计依据注释、把隐含约束写成显式注释（令牌语义、引用计数契约、nil channel 论证、快照行为等价性论证）。死代码删除净减 61 行。

### 9.2 数据竞争的消除是结构性论证，非 `-race` 实测

项目禁止测试文件、无法运行测试二进制，因此「竞争已消除」依据的是**编译期事实**——无锁读取点已不存在（`stateOnSTA` 残留 0，`e.sta` 全部访问在锁内）——而非运行时检测器输出。

### 9.3 能力令牌不证明 goroutine 亲和性

`*comSTAState` 令牌证明「调用方持有某次 STA 任务的 state」，**不证明「调用方位于该 OS 线程上」**。真正的线程亲和性无法由 Go 类型系统表达。

缓解手段是收窄产出点：令牌只能经 `staExecutor` 的任务闭包获得，`state := e.sta` 全仓仅 1 处，且该 state 由 `runtime.LockOSThread()` 的 goroutine 创建。这把「可能在任何地方违规」收窄为「只可能在故意把 state 传出闭包时违规」，是可审查的有限面。

---

## 十、待验债务

COM 层行为的**真机 SAP 确认未纳入门禁**，与 `2026-08-15-refactor-utils-com-layer`、`2026-08-17-fix-event-sink-com-safety` 两个归档 change 的做法一致。

本 change 涉及四条真机路径，均未实测：

1. **STA 派发** —— 令牌化后的任务派发与超时 detach 重建
2. **Busy 门控** —— TTL 配置化后的探测节奏（默认值未变，行为应等价）
3. **请求作用域缓存** —— AddRef/Release 配平（静态已证语句序列不变）
4. **事件 sink** —— nil channel 主循环合并后的消息泵投递

其中第 4 项风险相对最高：主循环是唯一被改动的热路径调度代码。静态论证为「无 sink 时 `pump == nil`，该 case 等价于不存在」，但事件投递延迟需真机确认。

---

## 十点五、真机 SAP 验证（待验债务已清）

用户于 2026-08-19 10:29–13:18 在真机 SAP 环境执行，日志位于 `logs/`（4 个 session worker + 1 个 event watcher + 协调进程 + MCP 审计）。**第十节列出的四条待验路径全部获得实证。**

### 全局健康

| 项 | 实测 |
|---|---|
| `panic` / `fatal error` / `DATA RACE` / 空指针 | **0** |
| 协调进程 `level=ERROR` | **0** |
| worker 侧 `level=ERROR` | 9（全部为同一类 COM 超时，见下） |
| `COM manager is not running` | **0** |
| `COM STA worker is not initialized` | **0** |

后两项是令牌化前孤儿任务会产生的失败症状，真机零出现。

### 路径 1：STA 派发 + 超时 detach 重建 — 通过

9 次 `CallMethod(ElementAt)` 卡满 20s 触发 detach。取 `task_id=84`（worker-19692）完整生命周期：

| 时刻 | 事件 |
|---|---|
| 10:30:17.119 | 入队、开始执行 |
| 10:30:37.119 | 20s 超时，`orphaned_task=true`，detach |
| 10:30:37.119 | `BusyGuard marked session uncertain` ← **`onTaskTimeout` 显式回调生效** |
| 10:30:37.119 | `starting STA worker` → `STA worker started` ← 惰性重建 |
| 10:30:37.142 | `bound SAPGUI/ScriptingEngine roots` ← 新 state 重绑 |
| 10:30:37.157 | 同一 `CallMethod(ElementAt)` **1.01ms 完成**，error=nil |
| 10:30:37.159 | `released request COM scope count=4` |
| 10:31:52.057 | **孤儿任务耗时 1m34.94s 后 `completed`（非 `failed`，err==nil）** |

**恢复耗时 40 毫秒。** 孤儿任务在 detach 之后仍能正常完成，证明它操作的是派发时快照的原 state（能力令牌）而非被置 nil 的字段——这正是 Design Doc §1.3 所修语义矛盾的真机确认。重构前该路径会返回 "COM STA worker is not initialized"。

4 个被 detach 的孤儿 worker 在任务返回后经 `case <-stop` 自然退出（10:31:52.053–.057），各自 `releaseAll` 释放了 SAPGUI + ScriptingEngine 根对象，**无泄漏、无 sink 隔离（quarantine 0 次）**。

**超时根因归因**：1341 次 `ElementAt` 调用中 9 次超时（0.67%），全部落在调试器活动时段（该时段 179 条调试相关日志）。与项目已知的「调试器激活期 COM 冻结」条件吻合，属既有 SAP 侧行为，非本次重构引入。本次重构的贡献是**恢复机制正确处理了它**。

### 路径 2：Busy 门控 — 通过

`marked session uncertain` 58 次 / `session recovered` 44 次。差值为运行结束时尚未探测的会话，符合「未证明空闲即保持不确定」的既定语义。1 次 MCP 调用返回 `session is busy`，是 `checkBusyGuardOnCOMThread` 的既定拒绝路径。TTL 默认值未改，行为与重构前一致。

### 路径 3：请求作用域缓存 — 通过

`released request COM scope` 51 次、`invalidated request COM scope` 44 次（两者是不同操作，非配对关系）。worker 退出时根对象全部释放。无悬空指针或释放异常迹象。

### 路径 4：事件 sink（先前标记风险最高）— 通过

- 10:29:06.486 `GuiEventSink advised` cookie=1
- 10:30:11.427 **实际收到 `ApplicationCreateSession`**（dispid=2002，携带 `session_id=/app/con[1]/ses[1]`）

事件在 advise 后 65 秒被成功投递，证明 nil channel 主循环的消息泵工作正常：`eventSink != nil` 分支被走到、`peekMessage`/`dispatchMessage` 排空队列、10ms 回泵生效。**若合并破坏了泵，该事件永不会到达。** 无 quarantine 记录。

### 配置注入

`timeout=20s` 在 worker 日志中出现 11126 次，确认 `comTaskTimeoutSeconds` 经 `ApplyComTuning` 相邻的 `sapgui.Init` 链路注入并贯穿全程。

### MCP 工具调用结果

33 成功 / 7 失败。7 次失败逐条归因，**无一指向本次重构**：

| 失败 | 次数 | 归因 |
|---|---|---|
| `variable X is not safely observable` | 4 | ABAP 调试器领域层的变量可观测性守卫，与 COM 层无关 |
| `session is busy` | 1 | Busy 门控正常工作 |
| `Pipe worker foreground wait timed out...result is unknown` | 1 | 写超时 → `unsafe_until_verified` 既定处理，对应 ElementAt 卡死 |
| `target SAP session is not safe to operate now` | 1 | 上一条导致的派发门控拒绝，符合设计 |

### 真机验证结论

**第十节的四条待验债务全部清除。** 剩余局限：数据竞争的消除仍是结构性论证而非 `-race` 实测（项目无法运行测试二进制），但真机运行中「令牌化前会失败的孤儿任务路径」零次出现，构成了强的行为侧佐证。

---

## 十一、验证结论

| 检查项 | 结果 |
|---|---|
| 门禁（build / vet / fmt） | PASS |
| 导出面冻结 | PASS |
| 调用点范围（`sapgui/` 零改动） | PASS |
| 引用计数正确性 | PASS |
| 非目标合规（7 项） | PASS |
| 能力令牌化与竞争消除 | PASS |
| 多 sink 演进路径保留 | PASS |
| 安全检查 | PASS |
| 任务完成度 | PASS |

**CRITICAL 0 / IMPORTANT 0 / WARNING 0 / SUGGESTION 0**

代码审查已在 build 阶段按 `review_mode: thorough` 完成（3 次分段 + 1 次最终完整），其中最终审查发现并修复了 1 项设计退化（`staExecutor` 绕过全局单例调用兄弟协作者 → 改为显式 `onTaskTimeout` 回调）。verify 阶段复核该修复已落地且未引入新问题。

**验证通过。**
