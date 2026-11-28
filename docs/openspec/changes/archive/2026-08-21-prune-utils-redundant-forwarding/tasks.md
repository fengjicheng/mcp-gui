## 1. 基线与证据固定

- [x] 1.1 确认起点干净：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条均无输出
- [x] 1.2 生成导出面基线快照：`go doc -all ./utils | grep -E "^(func|type|const|var) " > .comet/baseline/exports-before.txt`，确认为 **59 条声明**
- [x] 1.3 记录 `utils/` 文件数与行数基线（当前 20 文件），供收尾比对

## 2. 死代码清理（迁移第 1 层）

- [x] 2.1 删除 `ComManager.markSessionUncertain`（`utils/commanager.go:102-105`）。删除前用 grep 复核零调用者：`commanager.go:47` 与 `com_busy_guard.go:101` 调的是 `busyBinding` 的同名方法，不是它
- [x] 2.2 删除 `runInSTA[T]` 泛型（`utils/commanager.go:107-111`）。删除前复核零调用者
- [x] 2.3 内联 `resolveDispatchByIDOnCOMThread`（`utils/com_locator.go:230-233`）到其唯一调用者 `utils/com_locator.go:196`，改为直接调用 `GetComManager().executor.resolveDispatchByID(state, r.id)`
- [x] 2.4 修正 `utils/sta_executor.go:471` 的注释名实不符（注释写 `resolveDispatchByIDOnCOMThread`，函数名实为 `resolveDispatchByID`）
- [x] 2.5 本层验证：三条门禁均无输出；导出面与 1.2 基线比对**应无任何变化**（本层删的全是未导出符号）；提交

## 3. 文件边界与 build 约束（迁移第 2 层）

- [x] 3.1 把 `utils/com_conversion.go` 的两个函数（`variantToStringSliceOnCOMThread`、`rawPropertyString`）移入 `utils/com_helpers.go`，使 `variantToStringSliceOnCOMThread` 与其调用的 `variantToStringSliceWith` 同处一文件；为 `com_helpers.go` 补 `oleutil` 导入
- [x] 3.2 删除 `utils/com_conversion.go`
- [x] 3.3 为 `utils/com_helpers.go` 补 `//go:build windows` + `// +build windows`（实测 3 处 Windows 专有包依赖）
- [x] 3.4 为 `utils/sap.go` 补 `//go:build windows` + `// +build windows`（实测 2 处 Windows 专有包依赖）
- [x] 3.5 确认 `utils/valid.go` **保持无 build 约束**（实测 0 处 Windows 依赖，是本包唯一真正跨平台的文件）
- [x] 3.6 核验 build 约束一致性：遍历 `utils/*.go`，确认「有 Windows 依赖 ⟺ 有 build 约束（tag 或 `_windows.go` 文件名）」，唯一例外是零依赖的 `valid.go`
- [x] 3.7 本层验证：三条门禁均无输出；导出面无变化；提交。**在提交信息中记录已知行为变化**：补约束后非 Windows 平台上 `utils` 变为「只含 `valid.go` 且可编译」（此前编译失败），对本项目无影响

## 4. 包级 API 迁出（迁移第 3 层）

- [x] 4.1 新建 `utils/com_api.go`（带 `//go:build windows` 约束），文件头注释说明：本文件是包级 API 表面，与 `com_methods.go` 的七步调用管道是两件事
- [x] 4.2 把 `com_methods.go` 中 `// Package-level convenience functions` 标记之后的 11 个包级函数整体迁入 `com_api.go`，**本层不改变它们的调用路径**（保持 5 个经门面、6 个直穿的现状）
- [x] 4.3 本层验证：三条门禁均无输出；导出面无变化（仅文件位置变动）；`com_methods.go` 行数由 532 降至约 475；提交

## 5. 三跳链压平（迁移第 4 层，**唯一 BREAKING 层**）

- [x] 5.1 把 `com_api.go` 中 5 个经门面的函数改为直接调 pipeline，与同文件另外 6 个统一：`GetComManager().CallVoidMethod(...)` → `GetComManager().pipeline.CallVoidMethod(...)`；`CallMethodValue`、`CallLocatorMethod`、`GetPropertyValue`、`PutVoidProperty` 同理
- [x] 5.2 核验 `com_api.go` 全部 11 个函数均为 `GetComManager().pipeline.xxx` 形态，无一经门面
- [x] 5.3 删除 `ComManager` 上的 5 个导出方法：`CallVoidMethod`、`CallMethodValue`、`CallLocatorMethod`、`GetPropertyValue`、`PutVoidProperty`（`utils/commanager.go:75-100` 区段）
- [x] 5.4 核验 `ComManager` 剩余方法均为有实际去向的转发或本身有逻辑，无零调用者残留
- [x] 5.5 导出面核验：声明行 **59 → 54**，diff 差异**恰为被删的 5 个 `ComManager` 方法，无第六处**
- [x] 5.6 **硬性验收**：`git diff --name-only <base-ref>...HEAD -- sapgui/ handle/` 返回**空**。若有任何输出，说明存在未被 grep 发现的外部依赖，**立即停止并回退本层**
- [x] 5.7 本层验证：三条门禁均无输出；独立成 commit（便于单独回退）

## 6. 文档更新（迁移第 5 层）

- [x] 6.1 更新 `CLAUDE.md` 的 `utils/` 目录描述：现写「工具函数 (6 个文件)」且列有已不存在的 `helper.go` / `win.go`，改为按四协作者结构（`staExecutor` / `comSTAState` / `busyBinding` / `callPipeline` + `ComManager` 门面）的准确描述，文件数为实际值
- [x] 6.2 更新 `CLAUDE.md` 设计模式表中已过时的 `utils/commanager.go` 条目（现描述为「单 OS 线程串行执行 COM 调用」，实际该职责已在 `sta_executor.go`）
- [x] 6.3 本层验证：文档描述与 `ls utils/*.go` 实际结果一致；提交

## 7. 收尾验证

- [x] 7.1 完整门禁：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条均无输出
- [x] 7.2 导出面终检：声明行 59 → 54，差异**恰为 5 个 `ComManager` 方法**，无其他增减
- [x] 7.3 调用点范围终检：`sapgui/` 与 `handle/` 改动文件数均为 **0**；全部改动落在 `utils/` 与 `CLAUDE.md`
- [x] 7.4 判据核验（`design.md — D1`）：确认 `NewComLocatorByID`、`GetSapGuiExe`、`busyBinding.markSessionUncertain` 三个「携带信息」的单行函数**未被误删**
- [x] 7.5 非目标核查：`TaskTimeout`/`SetTaskTimeout` 仍成对存在；`com_event_pump_windows.go` 与 `session_event_windows.go` 仍独立；两个探针函数仍独立；`busy_guard.go`/`com_busy_guard.go` 仍分立；`staEventSinkRegistration` 未改动；`utils` 不 import `config`
- [x] 7.6 统计并记录：`utils/` 文件数 20 → 20（删 `com_conversion.go` + 增 `com_api.go`）；净行数 3422 行；`ComManager` 导出方法 7 → 2
- [x] 7.7 记录构建证据：`comet state record-check prune-utils-redundant-forwarding build --command "go build ./... && go vet ./... && gofmt -l ." --exit-code 0`
