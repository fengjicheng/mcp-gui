# Tasks: Fix ComboBox SetValue Argument Order

## 任务清单

- [x] **复现问题并记录 RED 证据**
  - 查看现有日志确认 `combo_box set` 操作失败的具体错误
  - 记录失败的请求参数（element_id, value, value_type）
  - 确认错误信息为 `sap_com_error`

- [x] **修复参数顺序错误**
  - 修改 `handle/pipe_worker_handlers.go` 第 667 行
  - 将 `setComboBoxDirect(req, elementID, value, valueType)` 改为 `setComboBoxDirect(req, elementID, valueType, value)`
  - 运行 `go fmt ./...` 格式化代码

- [x] **验证修复**
  - 重新编译：`go build -o sap-gui-mcp.exe`
  - 启动 MCP 服务器
  - 执行相同的下拉框设置操作
  - 确认操作成功，日志显示 `success=true`
  - 记录 GREEN 证据（成功的日志输出）
  - **验证结果**：日志显示 `2026/08/27 13:49:13` combo_box 设置成功 `success=true, elapsed_ms=185`

- [x] **回归测试**
  - 测试 combo_box get 操作
  - 测试不同 value_type（key 和 text）的设置
  - 确认其他组件操作未受影响
  - **测试结果**：日志显示多个 combo_box 操作均成功，包括 get 和 set 操作，其他组件（text、checkbox）操作正常

## 预期成果

- combo_box set 操作恢复正常
- 日志不再出现 `sap_com_error`
- 所有回归测试通过
