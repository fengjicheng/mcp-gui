package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiOkCodeField 表示 SAP GUI 工具栏上的事务代码输入字段
// 位于主窗口的工具栏上，用于输入事务代码和执行命令
// GuiOkCodeField extends the GuiVComponent Object [page 281]
// 类型前缀: okcd
// 参考 SAP GUI Scripting API 8.00 PL08 第 173 页
type GuiOkCodeField struct {
	GuiVComponent
}

// ============================================================
// 方法 (Methods)
// ============================================================

// SetFocus 将焦点设置到事务代码字段。继承自 GuiVComponent。
// API: SetFocus()
func (o *GuiOkCodeField) SetFocus() error {
	if err := utils.CallVoidMethod(o.comObj, "SetFocus"); err != nil {
		return fmt.Errorf("set focus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件（用于调试）。继承自 GuiVComponent。
// API: Visualize(On As Boolean, [InnerObject]) As Byte
func (o *GuiOkCodeField) Visualize(on bool, innerObject ...string) error {
	args := []interface{}{on}
	if len(innerObject) > 0 {
		args = append(args, innerObject[0])
	}
	if err := utils.CallVoidMethod(o.comObj, "Visualize", args...); err != nil {
		return fmt.Errorf("visualize failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiOkCodeField 特有 (Properties)
// ============================================================

// Text 获取事务代码字段的内容
// API: Text (Read-write) As String
func (o *GuiOkCodeField) Text() (string, error) {
	return utils.GetStringProperty(o.comObj, "Text")
}

// SetText 设置事务代码字段的内容
// 注意：设置文本不会立即执行命令，需要调用 Execute() 或发送回车键 (VKey 0)
// API: Text (Read-write) As String
func (o *GuiOkCodeField) SetText(text string) error {
	if err := utils.PutVoidProperty(o.comObj, "Text", text); err != nil {
		return fmt.Errorf("set text failed: %v", err)
	}
	return nil
}

// Opened 检查事务代码字段是否展开
// 在比 Classic 设计更新的 SAP GUI 设计中，GuiOkCodeField 可以使用右侧的箭头按钮折叠
// 在 SAP GUI for Windows 中，GuiOkCodeField 也可以通过 Windows 注册表中的设置折叠
// 如果 GuiOkCodeField 被折叠，此属性返回 False
// API: Opened (Read-only) As Byte
func (o *GuiOkCodeField) Opened() (bool, error) {
	return utils.GetBoolProperty(o.comObj, "Opened")
}

// ============================================================
// 便捷方法 (Convenience Methods)
// ============================================================

// Clear 清空事务代码字段
func (o *GuiOkCodeField) Clear() error {
	return o.SetText("")
}

// Execute 执行输入的事务代码
// 这相当于在字段中输入文本后按回车键
func (o *GuiOkCodeField) Execute() error {
	if err := utils.CallVoidMethod(o.comObj, "SendVKey", 0); err != nil {
		return fmt.Errorf("execute command failed: %v", err)
	}
	return nil
}

// ExecuteCommand 执行指定的事务代码
// 这是一个便捷方法，先设置文本然后执行
func (o *GuiOkCodeField) ExecuteCommand(command string) error {
	if err := o.SetText(command); err != nil {
		return fmt.Errorf("set command failed: %v", err)
	}
	return o.Execute()
}

// IsReadOnly 检查事务代码字段是否为只读
func (o *GuiOkCodeField) IsReadOnly() (bool, error) {
	changeable, err := o.Changeable()
	if err != nil {
		return false, err
	}
	return !changeable, nil
}

// IsEnabled 检查是否可更改
func (o *GuiOkCodeField) IsEnabled() (bool, error) {
	return o.Changeable()
}
