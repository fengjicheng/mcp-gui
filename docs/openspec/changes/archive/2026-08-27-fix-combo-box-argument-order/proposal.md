# Proposal: Fix ComboBox SetValue Argument Order

## Why

MCP 工具 `combo_box` 的 `set` 操作持续失败，日志显示 `sap_com_error`。根因分析发现在 `pipe_worker_handlers.go` 第 667 行，调用 `setComboBoxDirect` 时参数顺序错误：函数签名要求 `(req, elementID, valueType, value)`，但实际传递的是 `(req, elementID, value, valueType)`，导致 SAP GUI COM 调用时使用了错误的属性设置方法。

此 bug 导致所有下拉框设置操作失败，影响自动化测试和 MCP 客户端的 SAP GUI 操作。

## What Changes

- 修正 `handleComponentSetComboBox` 函数中 `setComboBoxDirect` 的调用参数顺序
- 将 `setComboBoxDirect(req, elementID, value, valueType)` 改为 `setComboBoxDirect(req, elementID, valueType, value)`

## Capabilities

此修复不涉及新增或修改 spec 级别的需求，仅修复实现层的 bug。Change 配置将设置 `skip_specs: true`。

### New Capabilities
<!-- 无新增能力 -->

### Modified Capabilities
<!-- 无需求变更，仅修复实现 bug -->

## Impact

**受影响文件**:
- `handle/pipe_worker_handlers.go` (1 行修改)

**影响范围**:
- MCP 工具 `combo_box` 的 `action: set` 操作
- 依赖该工具的自动化测试和 MCP 客户端

**风险评估**:
- 低风险：仅参数顺序调整，逻辑不变
- 需要回归测试确认下拉框设置功能恢复正常
