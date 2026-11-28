# Brainstorm Summary

- Change: enforce-handle-sapgui-boundary
- Date: 2026-08-11
- Status: 已确认（用户确认整体设计）

## 确认的技术方案

- 依赖硬边界：`handle → sapgui → utils`；handle 零 `utils` / `go-ole` / `oleutil`；无白名单
- 基础设施经 `sapgui` 薄门面再导出（类型别名 + 函数转发）：
  - `com_execution.go`：ComExecutionContext / ComTaskPolicy* / New* / NewScoped*
  - `session_probe.go`：Busy/Identity 探针与 phase 错误类型
  - `process.go`：IsSapGuiRunning / GetSapGuiExe / Landscape / 连接串校验
  - `com_runtime.go`：COMTaskTimeout()、VariantToString（不暴露 *ComManager）
- 控件语义：优先既有 GuiVComponent.Text/Tooltip/SetFocus；基类补 SetCaretPosition；窗口 Text 走 FrameWindow；grid/debugger variant 走门面
- 集合：收紧 `GuiComponentCollection.Count/Length` 为 `(int32, error)`；全量跟随 handle/sapgui/examples；不新增 Strict*；ElementAt/Item 传播 Count error
- locator：sapgui session 工厂封装，handle 不直连 NewComLocator*
- sink：`SessionIDFromEventArgs`，no-reenter 只读 Id
- 实现路径 A：门面 → handle infra → 控件 → 集合/sink → 清 import；分层 commit
- 与 refactor-utils-com-layer 独立；不改 utils STA/Busy 内部；MCP 契约不变；skip_specs

## 关键取舍与风险

- Count/Length 签名变更扩大到 sapgui/examples；编译器是主安全网；禁止 `n, _ :=`
- ElementAt 依赖 Count：失败从假 0 变为 error（更正确）
- 门面稀释 sapgui「纯 GUI」纯度 — 接受（用户选定单一再导出点）
- sink 误用 STA 排队 → 死锁：封装内只允许回调 dispatch 只读 Id
- 半截状态：每层 go build 绿 + 分层 commit 可回滚
- 清零后仍可再 import utils：本 change 不做 CI 防回潮（非目标）

## 测试策略

- 交付门禁：`go build ./...`、`go vet ./...`、`go fmt ./...`
- 边界探针：`rg -n 'sap-gui-mcp/utils|go-ole|oleutil' handle/` 零命中
- Count/Length 漏改由编译器捕获；无新增测试文件；无真机 SAP 门禁

## Spec Patch

无（skip_specs: true）
