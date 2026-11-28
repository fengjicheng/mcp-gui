# 验证报告：refactor-utils-com-layer

- **验证日期**：2026-08-15
- **验证模式**：full（44 任务 / 157 变更文件，超轻量阈值）
- **review_mode**：thorough
- **绑定分支**：main（经用户确认，由 `comet state rebind` 从 `feature/20260810/refactor-utils-com-layer` 换绑）
- **改动区间**：`ccf2724...HEAD`，94 文件 +1840 / −2453（utils/ + sapgui/ + handle/）

## 摘要

| 维度 | 状态 |
|------|------|
| Completeness | tasks 44/44；delta spec 0（`skip_specs: true`，纯重构） |
| Correctness | proposal 11 项声明全部落地；本轮修复 3 处回归 |
| Coherence | Design Doc 差异表 6 维度 × 4 形态全部匹配（修复后） |

**门禁证据**（2026-08-15 本轮实跑）：

```
go build ./...   exit=0
go vet ./...     exit=0
gofmt -l ...     0 个未格式化文件
```

## 一、本轮发现并修复的问题（提交 cdbc9ce）

前一轮验证（feature 分支 `fddfc45`）只跑了静态门禁，未做语义比对，**漏掉以下 3 处回归**。三者同源：统一管道 Step 3/8 的分类逻辑与重构前 `classifyCOMOperation` 不等价。

### R1 — Step 3 大小写缺陷导致启发式全程失效（IMPORTANT，已修）

管道以**原始大小写** `memberName` 调 `isReadOnlyMethodName`，而该函数只匹配小写前缀；重构前 `classifyCOMOperation` 先 `ToLower`。结果 `get*` / `is*` / `findBy*` 启发式在管道中从不命中。

### R2 — 成员名特例分类丢失（IMPORTANT，已修）

`"busy" → busyProbe`、`"id"/"type"/"parent"/"info"/"systemsessionid" → resolverMeta` 未被管道保留。这两类在 `checkBusyGuardOnCOMThread` 中本应早退；退化为 `readOnly` 后每次都要走 session 解析与 Busy 探测决策。`Id`/`Parent` 是定位器解析热路径。

经核对 `resolveSessionDispatch` 走裸 COM（`rawPropertyString` / `oleutil.GetProperty`），**不经受控管道，无无限递归风险**；影响限于额外开销。

### R3 — Step 8 硬编码 kind，直接违反 Design Doc 差异表（IMPORTANT，已修）

`markMutatingOperationOnCOMThread` 以 `kind` 作早退门闩（`if kind != mutating && kind != unknown { return }`）。管道硬编码传入 `comOperationMutating` 且 `scopeInvalid` 恒置 `false`，造成：

- **过度标记**：readOnly/resolverMeta 的方法调用也被标记会话 uncertain —— 与缺陷 3 同类症状
- **漏失效**：真 mutating 的方法调用不再作废执行 scope

Design Doc `2026-08-10-refactor-utils-com-layer-design.md:26-33` 差异表明确规定 `callMethodConverted` 的「mutating 标记 = 按分类结果」「scope 失效 = 按 kind」。**修复前的实现违反了这两格**，而任务 8.2 声称"逐字段对照差异表 6 行、确认无维度丢失"并已勾选 —— 该验收声明与事实不符。

### 修复内容

- 孤儿函数 `classifyCOMOperation`（已无任何调用点）改写为 `classifyMemberName(member) (kind, ok)`，内部统一 `ToLower`；`ok=false` 时调用方回退 `baseKind`。既保留缺陷 3 修复（分类基线编译期携带），又恢复成员名特例与启发式。
- Step 8 改传 `finalKind`；`scopeInvalid` 按策略区分 put（属性名白名单）与 call（精化后 kind）两种口径。
- 删除 `staCallPolicy.recordBusyProbe` 死字段：声明并在 4 份字面量赋值，但管道从不读取。
- 新增 `staCallContext` 承载 `kind`/`execution`，消除 `callMethodConverted` 中重复的启发式计算与三处重复的 `comExecutionContextForTarget` 调用。

## 二、Design Doc 差异表逐格核对（修复后）

| 维度 | call | get | locator | put |
|---|---|---|---|---|
| retain 结果 | 仅 RO/RM ✅ | 无条件 ✅ | 只取 Id ✅ | 不适用 ✅ |
| mutating 标记 | 按分类结果 ✅ | 不标记 ✅ | 不标记 ✅ | Mutating ✅ |
| Busy 探测记录 | 不记录 ✅ | 记录 ✅ | 不记录 ✅ | 不适用 ✅ |
| 分阶段日志 | 仅失败 ✅ | 仅失败 ✅ | 全阶段含 success ✅ | 仅失败 ✅ |
| scope 失效 | 按 kind ✅ | 不失效 ✅ | 不失效 ✅ | 属性名白名单 ✅ |

「分类器标签」一行由缺陷 3 修复取代（分类基线改为编译期 `baseKind` 携带），符合 Design Doc 自身的缺陷 3 设计。

Design Doc 特别警示的「`GetLocatorProperty` 全阶段日志最易被顺手简化掉」已确认保留（`logVerbosity: 2`）。

## 三、proposal 声明逐项核验

| # | 声明 | 证据 | 结果 |
|---|------|------|------|
| 1 | 4 份脚手架合并为单一管道 | `runSTACallWithPolicy` + 4 份策略字面量，四种形态全部委托 | ✅ |
| 2 | 分类改为编译期携带（修缺陷 3） | `baseKind`；属性读取回归 readOnly 基线 | ✅ |
| 3 | 删 13 个 HRESULT 常量 | grep 零裸引用残留 | ✅ |
| 4 | 导出面 66 → ~46 | 基线 73 → 当前 58（−23/+8） | ⚠️ 见 W1 |
| 5 | 消除句柄样板 | `GetComManager()` 747→4、`mgr.X` 884→5、包级包装 518 处调用 | ✅ |
| 6 | 合并同构实现 | `readStringPropertyOnSTA` 零残留，归并入 `rawPropertyString`（9 调用点） | ✅ |
| 7 | 探针窄去重 | `wrapProbeError` 共享辅助；两探针各自保留 `activePhase` 与 STA 结构 | ✅ |
| 8 | 同义导出名收敛 | `GetStringProperty` 98 处、`GetPropertyString` 0 处 | ✅ |
| 9 | 超时默认值对齐 | `defaultCOMTaskTimeout = 20 * time.Second`（原 2min） | ✅ |
| 10 | 修缺陷 1 | `checkSessionBusyOnCOMThread` 返回 `(bool, error)`，忙态不再走 error 分支 | ✅ |
| 11 | 修缺陷 2 | `resolveSessionDispatch` 传播 Type/Parent 读取错误；三条路径可区分 | ✅ |

## 四、遗留问题

### WARNING

**W1 — 任务 8.1 的验收断言与事实不符**
基线 73 → 当前 58。其中 20 项降级 + 1 项改名符合 2.2/3.5；但另有 4 项新增（`COMTaskTimeout`、`SessionBusyProbe.GetSessionID`、`SessionBusyProbe.SetPhase`、`SessionIDFromEventArgs`）与 2 项整体删除（`StrictCollectionCount`、`StrictCollectionElementAt`，全仓零引用）未被 proposal 或 tasks 枚举。

任务 8.1 勾选并声称"差异仅为预期的删除（2.1）、降级（2.2）、改名（3.5）、新增（3.2/3.3 四个包级包装）四类"——**该断言不成立**。这与任务 8.2 声称"逐字段对照差异表 6 行、确认无维度丢失"（见第一节 R3）属同一类问题：勾选的验收项断言了不成立的事实。两者应同标准记录，不因 W1 无功能影响而降格为"记账问题"。

功能层面无害：构建通过证明被删除的两个符号无调用方。

**W2 — proposal 的 Impact 段未回填实际值**
基线 3095 → 3188（**+93**），proposal 目标为 −160~190。`.comet/acceptance-8.5.md` 已如实记录为"未达预期减量"并给出预期 vs 实际对比表，未隐瞒；但 proposal.md 的 Impact 段仍写着预期减量，归档后与事实不符。减量主体（−739 行）全部落在 sapgui/，与 proposal 自己的诚实结论（"减量主体约 80% 落在 sapgui"）一致。

**W1/W2 的处理**：经用户决定，归档件作为历史快照不改动，由本报告承担纠正职责。读者应以本报告为准。

### SUGGESTION

**S1 — put 路径的成员名覆盖与 Design Doc 不符**（**已于归档后修复，见附录**）
Design Doc 规定 put 的 mutating 标记为"硬编码 Mutating"，但 `policyPutProperty.baseKind = mutating` 会被 `classifyMemberName` 无条件覆盖。当前 SAP GUI 可写属性（Text/Selected/Key/FirstVisibleRow/Position/TopNode/SelectedTab 等）均不触发覆盖规则，**无实际影响**；且与重构前行为一致。若将来出现 `Is*`/`Get*` 前缀的可写属性，会被误判为 readOnly 而跳过 mutating 标记。

**S2 — `staCallPolicy` 由 6 字段减为 5**（**已于归档后回到 6，见附录**）
`recordBusyProbe` 死字段已删。Design Doc 差异表的「Busy 探测记录」维度是**行为要求**而非结构要求，该行为仍由 `getPropertyConverted` 正确承载（见第二节核对表），故不构成 Design Doc 偏离。

## 五、有意的行为变更（任务 8.6）

1. **缺陷 1**：忙态走正确的状态记录与日志分支，日志级别与文案改变；对调用方返回的错误契约不变
2. **缺陷 2**：`resolveSessionDispatch` 向上传播 COM 错误，新增诊断日志；门控跳过决策结果不变
3. **缺陷 3**：属性读取回归 200ms 读 TTL，COM 往返次数下降；读取结果不变
4. **本轮新增（R1–R3 修复）**：CallMethod 路径的 mutating 标记与 scope 失效口径回归 Design Doc 规定；readOnly/resolverMeta 方法调用不再标记会话 uncertain，真 mutating 方法调用恢复作废执行 scope

前 3 项为 proposal 原列；第 4 项是本轮修复引入，**为回归 Design Doc 规定值，非新增偏离**。

## 六、已知待验债务

- **真机 SAP 未抽验**：与项目现有做法一致，COM 层行为的真机确认继续记为待验债务。本轮 R1–R3 修复触及 Busy 门控与 scope 失效路径，建议真机抽验时优先覆盖：属性读取的 Busy 探测频次、mutating 方法调用后的 scope 作废、调试器场景下的会话 uncertain 标记。

## 结论

**无 CRITICAL 问题。** 本轮发现的 3 处 IMPORTANT 回归（R1–R3）已在 verify 前修复并通过全部门禁。

W1/W2 为验收断言失实，由本报告承担纠正；S1 已于归档后修复（见附录）。

**可以归档。**

---

## 附录：归档后跟进（2026-08-15）

归档提交 `a4ece7a` 完成后，用户指出报告遗留三项未处理，复核确认这是验证判断失误而非流程必然：Comet verify 协议 Step 1b 对 WARNING/SUGGESTION 只允许两种处置——**无取舍则自动修复**，**有取舍则交用户决策**。原报告对 W1/W2/S1 三项均未走这两条路，而是自行接受偏差后放行。其中 W1 与任务 8.2 属同类问题（勾选项断言失实），却被降格为"记账问题"，构成对前一轮验证与对本轮自身的双重标准。

经用户决策后的处置：

| 项 | 决策 | 落地 |
|---|---|---|
| S1 | 修复 | 提交 `77642af` |
| W1 | 归档件不动，报告纠正 | 本报告第四节已改按验收断言失实记录 |
| W2 | 同上 | 同上 |

### S1 修复内容（`77642af`）

新增 `staCallPolicy.memberKindOverride`：`call`/`get`/`locator` 为 `true`（需保留 `"Busy" → busyProbe`、`"Id"/"Parent" → resolverMeta` 等特例），**`put` 为 `false`**，使属性写入恒按 `baseKind = comOperationMutating` 处理，回归 Design Doc 差异表「put 的 mutating 标记 = 硬编码 Mutating」。

与此前删除的 `recordBusyProbe` 的区别：`memberKindOverride` 由管道 Step 3 实际读取，是活字段；`recordBusyProbe` 声明后从无读取点，是死字段。因此 `staCallPolicy` 回到 6 字段并**不是**恢复原状，而是用一个生效的维度替换了一个失效的维度（S2 随之关闭）。

门禁（2026-08-15 实跑）：

```
go build ./...   exit=0
go vet ./...     exit=0
gofmt -l ...     0 个未格式化文件
```

### 附录后的最终状态

- 代码遗留：无
- 文档遗留：归档件内任务 8.1 断言与 proposal Impact 段仍为归档时快照，**以本报告为准**
- 待验债务：真机 SAP 未抽验（不变）。S1 修复触及 put 路径的 mutating 标记，建议抽验时一并覆盖属性写入后的会话 uncertain 记录
