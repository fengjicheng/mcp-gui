---
change: enforce-handle-sapgui-boundary
phase: verify
verify_mode: full
verified_at: 2026-08-12
base-ref: fcc090edec88da6498eb84caecd87aba4ed74ec7
head: ea78ff1
---

# enforce-handle-sapgui-boundary 验证报告

验证模式：**full**（规模评估：31 个任务 / 33 个变更文件，均超阈值；delta spec 0 个）。

所有证据均在 HEAD `ea78ff1` 上重新采集，不复用 build 阶段的历史输出。

## 摘要记分卡

| 维度 | 状态 |
|---|---|
| Completeness | 31/31 任务完成；0 个 delta spec 需求（`skip_specs: true`） |
| Correctness | proposal 的 6 项 What Changes 全部落实；4 条边界扫描符合预期 |
| Coherence | design.md 的 D1–D8 决策全部遵循；1 项措辞级细化 |

**结论：无 CRITICAL、无 IMPORTANT 问题。**

## 1. Completeness

### 1.1 任务完成度

```bash
grep -c '^- \[' tasks.md   # 31
grep -c '^- \[x\]' tasks.md # 31
grep -c '^- \[ \]' tasks.md # 0
```

31/31 完成，0 个未勾选。实施计划
`docs/superpowers/plans/2026-08-11-enforce-handle-sapgui-boundary.md` 的
全部 Step 复选框亦无剩余未勾选项。

### 1.2 Spec 覆盖

该 change 的 `.openspec.yaml` 使用 `skip_specs: true`；
`comet classic openspec -- status` 返回 `specs.existingOutputPaths: []`，
确认无 delta spec。proposal.md 已说明本 change 不新增也不修改任何 capability，
现有 MCP 可观测契约不变，因此不创建虚假 capability delta。

**按 Graceful Degradation 跳过**：spec 需求映射、scenario 覆盖率检查。
跳过原因为「本 change 确无 delta spec」，非「未检查」。

同时因无 delta spec，**不存在 delta spec 与 design doc 的漂移风险**，
comet-verify 检查项 6 的 Spec 漂移决策点不触发。

## 2. Correctness

### 2.1 边界扫描（design.md Verification 节，HEAD ea78ff1 重跑）

| # | 扫描 | 期望 | 实测 |
|---|---|---|---|
| 1 | `rg 'github\.com/go-ole/go-ole\|oleutil\|\*ole\.IDispatch' handle` | 零命中 | 退出码 1，零命中 ✅ |
| 2 | `rg 'utils\.(GetComManager\|Get\*Property\|Put\*Property\|Call\*)' handle` | 零命中 | 退出码 1，零命中 ✅ |
| 3 | `rg 'NewComLocatorByIDWithContext' handle` | 仅私有 helper | 仅 `worker_session_locator.go:25` ✅ |
| 4 | `rg 'StrictCollectionCount\|StrictCollectionElementAt' handle utils` | 零命中 | 退出码 1，零命中 ✅ |

### 2.2 D1 补充审计：`comp.Ref()` 后是否接低层 helper

design.md D1 禁止「`comp.Ref()` 后接任意低层 COM helper」，该约束**未被上述 4 条扫描覆盖**，
因此单独审计：

```bash
rg -n '\.Ref\(\)' handle
```

命中 6 处，**全部**为 `sapgui.NewGuiXxxFromRef(comp.Ref())` 包装器模式：

| 位置 | 用法 |
|---|---|
| `login_session.go:482` | `sapgui.NewGuiSessionFromRef(sessComp.Ref())` |
| `pipe_worker_windows.go:2520` | `sapgui.NewGuiConnectionFromRef(connectionComponent.Ref())` |
| `pipe_worker_windows.go:2669` | `sapgui.NewGuiConnectionFromRef(connComp.Ref())` |
| `pipe_worker_windows.go:2690` | `sapgui.NewGuiSessionFromRef(sessComp.Ref())` |
| `session_routing.go:284` | `sapgui.NewGuiConnectionFromRef(connComp.Ref())` |
| `session_routing.go:330` | `sapgui.NewGuiSessionFromRef(sessComp.Ref())` |

无一处将 ref 交给低层 COM helper，均是移交给 sapgui 包装器。**D1 边界封闭** ✅

### 2.3 proposal.md 目标达成

| proposal「What Changes」 | 证据 |
|---|---|
| 保持 sapgui 文档边界，不新增门面 | `git diff --name-only <base> -- sapgui` 仅 6 个文档化组件/集合文件；D2 列出的 5 个门面文件均未出现 ✅ |
| 允许 handle→utils 高层依赖 | handle 仍直接使用 `ComExecutionContext`、probe、Landscape、`VariantValueToString` ✅ |
| 禁止 handle 低层 COM 直连 | 扫描 1、2 零命中；2.2 的 Ref 审计通过 ✅ |
| 控件语义回归 sapgui | SetFocus/Text/Tooltip/CaretPosition 均走文档化路径（见 3.3） ✅ |
| 统一集合错误语义 | `Count/Length` 已为 `(int32, error)`，19 个调用方跟随；StrictCollection 已删 ✅ |
| 集中非组件胶水 | locator 唯一拼装点、`utils.COMTaskTimeout()`、`SessionIDFromEventArgs` 均已落地 ✅ |
| 保持功能一致 | 见 2.4 ✅ |

### 2.4 功能契约

`tools_register.go` 与 `pipe_worker_protocol.go` **均不在变更文件清单内**，
MCP 工具名、参数 schema 与 pipe 请求/响应字段结构上不可能改变。
`workerDetectSessions` 的 8 个返回字段经人工逐项核对，名称、类型、语义未变。

有意改变的行为共 3 项，均在 design.md D7「允许改变」范围内：
Count/Length 失败不再折叠为 0；CaretPosition 对不支持类型返回明确错误；
事件 Id 为 VT_NULL 时不再产出字面量 `"<nil>"`。

### 2.5 编译与静态检查（HEAD ea78ff1 新鲜采集）

| 命令 | 退出码 |
|---|---|
| `go build ./...` | 0 |
| `go vet ./...` | 0 |

按项目规则未新增、未运行任何测试；
`git diff --name-only <base>..HEAD \| grep '_test\.go'` 退出码 1（零命中）。

### 2.6 安全检查

变更 diff 中无硬编码凭据、密钥或令牌；未引入 `unsafe` 新用法
（`pipe_worker_windows.go` 的 `unsafe` import 为既有，本 change 未改动相关代码）；
未新增网络调用或外部进程执行。事件回调路径的 borrowed dispatch 明确不被 Release，
降低了原实现的所有权风险。

## 3. Coherence

### 3.1 design.md 决策遵循度

| 决策 | 结论 |
|---|---|
| D1 目标依赖与边界 | 遵循。禁止项经 2.1 + 2.2 双重验证 ✅ |
| D2 sapgui 不新增门面 | 遵循。5 个待删门面文件均未出现，无别名/转发符号 ✅ |
| D3 控件语义迁移 | 遵循（1 项措辞级细化，见 3.3） |
| D4 严格集合语义 | 遵循。含「不修改 GuiCollection/GuiTableColumn/GuiTableRow」约束 ✅ |
| D5 运行时 helper 留在所有者包 | 遵循。`COMTaskTimeout` 在 utils；locator helper 为 handle 私有 ✅ |
| D6 事件 sink 与 borrowed dispatch | 遵循。同步、只读 Id、只清 VARIANT、不 Release dispatch ✅ |
| D7 错误与功能一致性 | 遵循。见 2.4 ✅ |
| D8 迁移顺序 | 遵循。7 个步骤与 6 个提交一一对应，顺序一致 ✅ |

D8 与提交历史对照：

| D8 步骤 | 提交 |
|---|---|
| 1. 刷新基线、改动前 build | `4b189fa`（含 verification.md §0） |
| 2. 迁移控件语义 | `4b189fa` |
| 3. 收紧 GuiComponentCollection | `49f3c5c` |
| 4. 迁移枚举、删 StrictCollection | `f99d63f` |
| 5. 集中 session locator | `b6ef0e2` |
| 6. timeout/event helper，移除 GetComManager 与 go-ole | `b6ef0e2` + `a22ffe3` |
| 7. 静态扫描与验收证据 | `9096bff` |

### 3.2 代码模式一致性

新增的 3 个文件均与项目既有约定一致：`worker_component_observe.go` 与
`worker_session_locator.go` 沿用 handle 的 `worker_*` 命名与私有 helper 风格；
`session_event_windows.go` 采用项目 utils 目录既有的 `_windows` 后缀 +
`//go:build windows` 双行标记（与 `com_conversion.go` 等一致）。
best-effort 路径统一使用命名 `countErr` 并记 Warn/Debug，与既有诊断风格吻合。

### 3.3 SUGGESTION（不影响正确性）

**S1 — ActiveWindow Text 读取的类型层级措辞差异**

- 位置：`handle/worker_press_direct.go`（`snapshotActiveWindow` / `snapshotActiveWindows`）
- design.md D3 表格第 4 行写的是「转成文档化 GuiFrameWindow/GuiMainWindow 后调用 Text()」，
  实际实现经 `componentTextBestEffort` 调用 `GuiVComponent.Text()`。
- 为何不构成矛盾：`Text` 属性在 SAP GUI Scripting API 中定义于 **GuiVComponent**，
  `GuiFrameWindow`/`GuiMainWindow` 的 Text 正是继承自该层级；且同表格第 2 行已明确授权
  `GuiVComponent.Text()`。实施计划（后于 design 生成并经用户批准）在 Task 1 Step 5 中
  明确指定复用 `componentTextBestEffort`，以避免为窗口快照单独引入一条读取路径。
- 影响：无。读取的是同一个文档化属性，且集中 helper 减少了重复。
- 建议：无需修改。此处记录仅为说明实现与 design 措辞的层级差异是有意为之。

## 4. 证据缺口（WARNING，已由用户裁决）

**W1 — 独立代码审查未执行**

- `review_mode` 为 `standard`，要求在 build→verify 前完成一次覆盖整个 change 的代码审查。
- 已两次派发 `general-purpose` reviewer subagent，均在**启动阶段**因同一 API 网关配置错误终止：
  `API Error: 400 {"error":"1m 上下文已经全量可用，请启用 1m 上下文后重试"}`。
  两次失败均**未产生任何审查发现**（第一次指定 `model: opus`，第二次继承会话模型，错误相同，
  可判定为环境侧问题）。
- 已按 decision-point 协议暂停并向用户提出三个选项，**用户明确指示继续推进**。
- 定级理由：这是**证据缺口**而非已发现的缺陷。按 comet-verify Step 1b 的不确定性原则，
  CRITICAL 仅用于构建失败、测试失败、安全问题，故定为 WARNING。
- **影响范围**：本 change 的质量证据全部来自静态门禁、边界扫描与实施者自述的人工核对，
  缺少第三方视角复核。风险最集中于两处：
  1. 新增 error/continue 分支中的 COM 引用释放路径
     （`workerDetectSessions`、`listSessions`、`discoverWorkerSessionID`）；
  2. best-effort 降级语义与原行为的等价性。
  验证者已就这两处做了逐分支人工核对（见 verification.md §2、§3），
  但该核对与实施为同一主体。
- 详细记录见 `docs/openspec/changes/enforce-handle-sapgui-boundary/verification.md` §6.7。
  `review_mode` 保留为 `standard` 未改写为 `off`，以免掩盖原本要求的审查级别。

## 5. 未执行的验证（待验债务，非本阶段门禁）

静态构建与扫描只能证明结构与编译一致性，**不能**替代运行时验证。以下**未执行**：

- **SAP 真机长会话**：未验证严格 Count 在长连接下的稳定性。
- **Busy / debugger handoff**：未验证 debugger 激活期间组件快照与 Busy 预检的交互。
- **事件压力**：未对 `SessionIDFromEventArgs` 做高频 CreateSession/DestroySession 压测，
  borrowed dispatch 生命周期仅经代码推理确认。
- **Count 失败分支**：新增的降级路径未在真实 COM 故障下触发验证。

按 proposal 约定，真机抽验不作为本 change 的交付门禁，上述记为待验债务。

## 6. 最终评估

| 级别 | 数量 | 说明 |
|---|---|---|
| CRITICAL | 0 | — |
| IMPORTANT | 0 | — |
| WARNING | 1 | W1 独立代码审查缺口（用户已裁决继续） |
| SUGGESTION | 1 | S1 措辞级层级差异，建议不修改 |

**验证结论：通过。**

无 CRITICAL 与 IMPORTANT 问题；唯一的 WARNING 是证据缺口而非缺陷，且已由用户明确裁决继续。
本报告的结论表述为「**静态边界与编译一致性已验证**」，
不表述为「运行时已完全验证」。
