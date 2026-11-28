## Context

动机与问题清单见 `proposal.md - Why`。本节只补充影响方案选型的现状约束。

`utils/` 的 COM 调用链当前形态：

```
调用方 (handle/ 66 文件, sapgui/ 88 文件)
        │
        ▼  11 个导出方法 + 10 个包级委托
┌───────────────────────────────────────────────────────────┐
│ com_methods.go — 4 份独立手写脚手架                          │
│                                                            │
│  callMethodConverted    getPropertyConverted                │
│  GetLocatorProperty     PutVoidProperty                     │
│                                                            │
│  每份都重复同样 7 步：                                        │
│  resolve-target → resolve-params → busy-guard → invoke      │
│  → retain → clear → convert                                │
└───────────────────────────────────────────────────────────┘
        │
        ▼  runInSTAWithExecutionContext (泛型，单一入口，形态正确)
┌───────────────────────────────────────────────────────────┐
│ commanager.go — STA 单线程串行队列                            │
└───────────────────────────────────────────────────────────┘
```

四份脚手架并非逐字相同，差异是本次合并必须逐项保留的语义：

| 差异维度 | callMethodConverted | getPropertyConverted | GetLocatorProperty | PutVoidProperty |
|---|---|---|---|---|
| 传给分类器的标签 | `CallMethodConverted` | `GetPropertyConverted` | `GetLocatorProperty` | `PutVoidProperty` |
| retain 结果 | 仅 ReadOnly/ResolverMeta 时 | 无条件 | 不 retain（只取 Id） | 不适用 |
| 标记 mutating | 按分类结果 | 不标记 | 不标记 | 硬编码 Mutating |
| 记录 Busy 探测 | 不记录 | 记录（`Busy` 属性） | 不记录 | 不适用 |
| 分阶段日志 | 仅失败阶段 | 仅失败阶段 | 全阶段（含 success） | 仅失败阶段 |
| scope 失效 | 按 kind | 不失效 | 不失效 | 按属性名白名单 |

关键约束：

- COM 引用计数当前是**正确**的。`cacheRequestDispatchOnSTA`、`retainRequestDispatchOnSTA` 均在存入 scope 前 `AddRef`，因此 retain 之后 `res.Clear()` 不会造成 use-after-free。这条纪律不能在合并过程中被破坏。
- STA 串行模型、`ComTaskPolicy` 双策略、`detachStuckSTAWorker` 的超时解绑逻辑都已针对调试器冻结场景专门设计过，本次不动。
- 项目禁止测试文件，交付门禁为 `go build ./...` + `go vet ./...` + `go fmt ./...`。没有自动化回归网，方案必须偏向"编译器可证明"的改法。

## Goals / Non-Goals

**Goals:**

- 四份脚手架收敛为单一调用管道，且上表六个差异维度全部由**显式策略字段**承载，不靠隐式字符串推导。
- 消除 stringly-typed 的操作分类耦合，使调用形态与分类结果在编译期确定。
- 让导出面收敛后的每一处调用点改动都是编译器可捕获的（改名/删除而非改语义），把无测试网的风险压到静态检查可覆盖的范围内。
- 三个已定位缺陷在同一次改动中修掉，并在产物中标注为有意的行为变更。

**Non-Goals（设计级边界，范围级非目标见 proposal）:**

- 不引入代码生成、反射或泛型元编程来压缩那 10 个包级委托函数。它们是 900+ 处调用的稳定公共入口，可读性优先于行数。
- 不重新设计 Busy 门控的判定策略（TTL 取值、uncertain 语义、bypass 清单）。只修分类入口的错误接线。
- 不改变 `ComExecutionContext` / request scope 的生命周期模型。
- 不合并 `busy_guard.go` 与 `com_busy_guard.go`。二者是"纯状态机 vs ComManager 绑定"的干净分层，文件名相似但职责不重叠，合并会降低可测性。

## Decisions

### 决策 1：单一参数化 STA 调用管道 + 显式策略描述符

把 7 步流程抽为一个内部函数，四种调用形态各自提供一份策略描述符（调用形态、分类方式、retain 策略、mutating 标记策略、日志详细度、scope 失效判定）。

**为什么不是"保留四份、只抽公共前缀"**：前 3 步（resolve-target / resolve-params / busy-guard）确实可以只抽前缀，但差异恰好分布在后 4 步。只抽前缀会留下四份后半段，策略漂移的根因不消除。

**为什么不是"用 interface 做多态调用形态"**：Go 里为 4 个固定形态引入接口 + 4 个实现类型，行数不降反升，且把编译期已知的分派推到运行时。结构体字段 + 显式分支更短也更可读。

**替代方案（已否决）**：代码生成。四种形态数量固定且不会增长，生成器本身的维护成本高于它省下的行数。

### 决策 2：操作分类改为调用点显式传入，不再靠操作标签字符串匹配

现状是 `classifyCOMOperation(operation, member)` 先匹配 `operation` 字符串，未命中再退化到 `member` 名称启发式。四个调用点传入的标签有三个不在匹配表内（详见 proposal 缺陷 3），导致 GetProperty 路径被误分类为 Mutating，200ms 读缓存在最热路径上失效。

改为：调用形态在编译期已知，直接由策略描述符携带该形态的基线分类；`member` 名称启发式只用于它本来该负责的场景（方法名判读）。

**为什么不是"只把匹配表里的字符串改对"**：那能修掉当次 bug，但保留了同一个陷阱——下次有人改动标签文案（例如为日志可读性调整）就会再次静默错分类，且没有测试会发现。把耦合从字符串移到类型上，编译器就能替代缺失的测试。

**行为影响（有意，需记录）**：普通属性读取不再强制新鲜 Busy 探测，改为遵循既有 200ms 读 TTL。COM 往返次数下降，读取结果不变。这是本次唯一会改变 COM 流量特征的变更。

### 决策 3：门控内部区分"忙"与"错误"，对外错误契约不变

`checkSessionBusyOnCOMThread` 当前用 `(true, error)` 同时表达"忙"和"出错"，使 `recordProbe` 的忙态分支不可达。改为返回可区分的忙态信号，由调用点自行决定是否转成错误。

**为什么保留"忙 → 对调用方返回错误"**：这是现有 MCP 可观测行为。调用方（`handle/`）依赖该错误做 `session_busy` 语义。内部表示可以修，外部契约不动。

### 决策 4：`resolveSessionDispatch` 向上传播 COM 错误

现状吞掉 Parent 读取错误并返回 `nil, false, nil`，使"未找到 session"与"COM 出错"不可区分。改为分别返回。

**为什么门控的跳过决策仍保持不变**：`checkBusyGuardOnCOMThread` 在拿不到 session 时本就选择跳过门控并记 debug 日志（保守但不阻塞）。传播错误后仍走同一分支，只是日志里能看到真实原因。行为等价，诊断能力提升。

### 决策 5：导出面降级为非导出，而非归并高频符号

先说被否掉的方案。归并高频导出符号（`CallVoidMethod` 265、`CallMethodValue` 227、`GetPropertyValue` 163、`PutVoidProperty` 93）经实测收益不成立：合并 5 个 `Call*` 方法能删约 40 行薄包装，但必须补回约 30 行按类型分派的转换，utils 净减约 10 行；751 处调用点是**改写而非删除**，总行数基本不动。750+ 处 churn 换约 10 行，在无测试网项目里风险收益比明显不成立。

实测暴露的真杠杆是可见性，不是归并。66 个导出名中 20 个零外部引用，且**无一是真死代码**——全部在 utils 内部有调用者。因此动作是降级为非导出：

| 类别 | 数量 | 处理 |
|---|---|---|
| 零外部引用、内部有调用者 | ~20 | 降级为非导出 |
| 零外部引用但载荷在签名/常量上 | 3 | 保持导出 |
| 零裸引用 HRESULT 常量 | 13 | 直接删除 |

必须保持导出的 3 个及其原因：`ComTaskPolicy`（类型名 0 引用，但 `ComTaskPolicyBounded` 外部 4 次、`ComTaskPolicyWaitForCompletion` 外部 1 次）、`SessionBusyProbe` 与 `IdleSessionIdentity`（外部使用的导出函数返回类型，仅经 `:=` 推断，从不具名）。

降级不减行数，收益是公共面 66 → 约 46（−30%）、误用路径减少，且让未来的死代码检测变得有意义。零外部调用点改动。

同义名收敛仍做：`GetStringProperty`（外部 101）与包级 `GetPropertyString`（外部 1）收敛到引用数高的那个。

### 决策 6：消除调用点句柄样板，这是本次减量主体

`sapgui/` 有 884 处 `mgr.X(...)` 与 744 行 `mgr := utils.GetComManager()` 句柄声明。按方法分布：

```
mgr.CallVoidMethod        265   已有包级包装
mgr.CallMethodValue       227   需新增包级包装
mgr.GetPropertyValue      163   需新增包级包装
mgr.PutVoidProperty        93   已有包级包装
mgr.ToInt32                73   需新增包级包装
mgr.ToBool                 58   需新增包级包装
mgr.RunInSTA                2   STA 内部，保留句柄
mgr.SetSTAEventSink         1   STA 内部，保留句柄
mgr.ScriptingEngineOnSTA    1   STA 内部，保留句柄
mgr.ClearSTAEventSink       1   STA 内部，保留句柄
```

新增 4 个包级包装（约 16 行）后 879 处可转为 `utils.X(...)`，随之删除约 739 行句柄声明。净减约 723 行——**约占本次总减量的 80%**。

**为什么这条安全而归并不安全**：两者都动数百处调用点，但性质不同。归并改变函数签名与类型语义，编译器只能证明"能编译"，不能证明"语义没变"。句柄消除是纯形态转换（`mgr.X(a,b)` → `utils.X(a,b)`，被调用逻辑完全相同的包级包装），编译器可覆盖全部风险，漏改必然构建失败。

**为什么 `ToBool`/`ToInt32` 可以包级化**：二者 receiver 完全未使用（`commanager.go:492-539`），本就是伪方法。

### 决策 7：改动按工作流分层提交，每层独立可编译

顺序：A 死代码+降级 → B 同构合并 → C 脚手架收敛 → D 探针窄去重 → F 缺陷修复 → E 句柄消除。

E 排最后的理由：它体量最大（879 处），且依赖 B 提供的 `ToBool`/`ToInt32` 包级入口与 A/C 稳定后的导出面。前面各层完成后，E 退化为纯机械替换。每层 `go build ./...` 通过后单独提交，任一层出问题可精确 `git revert` 而不影响其他层。

## Risks / Trade-offs

- **utils 是全部 36 个 MCP 工具的公共底座，回归会同时影响所有工具** → 分层提交（决策 6）使回退粒度可控；每层只做一类机械变换，不混合语义改动。
- **项目禁止测试文件，无自动化回归网** → 方案偏向编译器可证明的改法（决策 2 把字符串耦合改成类型耦合；决策 5 只做降级/删除；决策 6 只做形态转换）。验收补以重构前后导出符号清单的机械对比。
- **决策 2 改变 COM 流量特征（属性读取的探测次数下降）** → 这是有意的行为变更，已在 proposal 标注。风险在于若某处调用方隐式依赖"每次读取都刷新 Busy"，行为会变。缓解：读 TTL 仍是既有的 200ms，且 mutating 操作后的 uncertain 机制会强制新鲜探测，安全兜底路径未变。
- **合并脚手架时可能丢掉表格里某个差异维度** → 上表是合并的验收清单，逐行核对；`GetLocatorProperty` 的全阶段日志是最容易被"顺手简化"掉的一项，需显式保留。
- **策略描述符字面量的零值陷阱** → 漏写字段会静默取零值且 `go vet` 抓不到。对策：四份字面量**全字段显式书写**（漏写在 review 中表现为缺行），外加 package init 断言 `invoke != nil` 且 `classifyBy` 有效。
- **决策 6 的 879 处形态转换是全仓最大一片 diff** → 编译器覆盖全部漏改风险（包级包装与方法同签名，漏改处仍引用已删句柄变量 `mgr` 而报 declared and not used 或 undefined）。真实成本是审查量，非正确性；按文件分批提交。
- **句柄删除的前提是该函数内 `mgr` 的全部用途都可包级化** → 仅含 STA 内部方法（`RunInSTA` 等 5 处）的函数必须保留句柄。逐函数确认，不做全局正则替换。
- **真机行为未验证** → 与项目现有做法一致，记为已知待验债务，不作为门禁。COM 层的真机确认在本次交付范围外。

## Migration Plan

1. 在隔离工作区（分支或 worktree）执行，不在 `main` 直接改。
2. 按决策 7 的顺序推进 A → B → C → D → F → E，每层 `go build ./...` + `go vet ./...` 通过后提交；E 可按文件分批多次提交。
3. 重构前先用 `go doc -all ./utils | grep -E '^(func|type) '` 导出 66 行基线清单，重构后再导出一份逐行对比，确认只有预期的删除/降级/改名三类差异。
4. 净减量分 `utils/` 与 `sapgui/` 两处分别记账，避免把 sapgui 的句柄减量误算成 utils 的减量。
5. 回退策略：任一层出现构建或审查问题，`git revert` 该层提交即可，不影响已完成层。

## Open Questions

无。三个缺陷的处理策略、范围边界与验收方式已在 open 阶段由用户确认。
