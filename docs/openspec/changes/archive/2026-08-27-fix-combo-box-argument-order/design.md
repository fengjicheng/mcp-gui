# Design: Fix ComboBox SetValue Argument Order

## 问题定位

**文件**: `handle/pipe_worker_handlers.go`  
**函数**: `handleComponentSetComboBox` (第 662-672 行)  
**错误代码** (第 667 行):
```go
if err := setComboBoxDirect(req, elementID, value, valueType); err != nil {
```

**函数签名** (`handle/worker_press_direct.go` 第 293 行):
```go
func setComboBoxDirect(req pipeWorkerRequest, elementID, valueType, value string) error
```

**根因**: 参数顺序不匹配。调用传递 `(req, elementID, value, valueType)`，但函数期望 `(req, elementID, valueType, value)`。

## 修复方案

**单行修改**，将第 667 行改为：
```go
if err := setComboBoxDirect(req, elementID, valueType, value); err != nil {
```

**修复逻辑**:
- `valueType` 参数控制使用 `SetKey()` 还是 `SetValue()` 方法
- `value` 参数是实际要设置的值
- 参数顺序正确后，`setComboBoxDirect` 内部可以正确判断应该调用哪个 COM 方法

## 验证计划

1. **复现问题** (RED 证据):
   - 使用现有日志中的失败场景：设置下拉框时出现 `sap_com_error`
   - 记录失败的请求参数和错误信息

2. **应用修复**:
   - 修改 `pipe_worker_handlers.go` 第 667 行

3. **验证修复** (GREEN 证据):
   - 重新编译并运行 MCP 服务器
   - 执行相同的下拉框设置操作
   - 确认操作成功，日志显示 `success=true`

4. **回归测试**:
   - 测试其他 combo box 操作（get、不同 value_type）
   - 确认未影响其他组件操作

## 影响范围

- **修改**: 1 个文件，1 行代码
- **风险**: 极低（纯参数顺序修正，不涉及逻辑变更）
- **测试范围**: combo_box 工具的 set 操作
