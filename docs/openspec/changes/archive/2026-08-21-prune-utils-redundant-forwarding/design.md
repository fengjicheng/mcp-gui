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

## Risks / Trade-offs

| 风险 | 缓解 |
|---|---|
| 删除导出方法后存在未被 grep 发现的外部调用 | D3 第 3 条：`sapgui/` 与 `handle/` 零改动作为硬性验收；任何改动即触发停止 |
| 合并文件导致 `com_helpers.go` 过大 | 合并后约 305 行，仍在健康区间；且合并的是同类内容，不引入新职责 |
| 补 build 约束改变非 Windows 平台行为 | D5 已显式记录；本项目不受影响，作为已知变化写入验收项 |
| 「消除代理方法」被后续改动误读为「短函数即冗余」 | D1 的判据写入本文档，并在 tasks 中要求逐项对照 |

**主要 trade-off**：D3 主动解除了上一轮的导出面冻结。冻结在上一轮是必要的（那轮涉及状态所有权迁移，需要把风险面压到最小）；本轮风险等级不同（全部编译器可捕获），且冻结已无保护对象。用不同的证据形态替代不同风险等级下的保护手段，是合理的取舍。

## Migration Plan

四层递进，每层独立可构建、可回退、独立成 commit：

| 层 | 内容 | 风险 |
|---|---|---|
| 1 | 死代码清理（删 2 个零调用者符号、内联 1 个转发、修正注释名实不符） | 最低，纯删减 |
| 2 | 文件边界与 build 约束（合并 `com_conversion.go`、补 2 处约束） | 低，纯移动 |
| 3 | 包级函数迁出到 `com_api.go` | 低，纯移动 |
| 4 | 三跳链压平（5 个改直调 + 删 5 个导出方法） | **本 change 唯一的 BREAKING 层** |
| 5 | `CLAUDE.md` 文档更新 | 无代码风险 |

第 4 层独立成 commit：若导出面缩小被证明有问题，回退它不牵连前三层的收益。

## Open Questions

无。所有测量均已在 open 阶段完成并写入 proposal，D1–D5 无遗留待定项。
