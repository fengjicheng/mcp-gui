package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiPasswordField 表示 SAP GUI 中的密码字段控件
// GuiPasswordField extends GuiTextField Object [page 250]
// 类型前缀: pwd，名称为数据字典字段名
// 参考 SAP GUI Scripting API 8.00 PL08 第 174 页
// 注意：GuiPasswordField 和 GuiTextField 的唯一区别是 Text 属性不能被读取（总是返回空字符串）
type GuiPasswordField struct {
	GuiTextField
}

// NewGuiPasswordFieldFromComponent 将 GuiComponent 转换为 GuiPasswordField
func NewGuiPasswordFieldFromComponent(comp *GuiComponent) *GuiPasswordField {
	return &GuiPasswordField{
		GuiTextField: GuiTextField{
			GuiVComponent: GuiVComponent{
				GuiComponent: *comp,
			},
		},
	}
}

// ============================================================
// 方法 - GuiPasswordField 特有
// ============================================================

// Password 获取密码字段的内容
// 注意：出于安全原因，SAP GUI 不会返回实际的密码值，总是返回空字符串
// API: Text (Read-only for GuiPasswordField) - 始终返回空字符串
func (p *GuiPasswordField) Password() (string, error) {
	return utils.GetStringProperty(p.comObj, "Text")
}

// SetPassword 设置密码字段的内容
// API: Text (Write-only for GuiPasswordField)
func (p *GuiPasswordField) SetPassword(password string) error {
	return utils.PutVoidProperty(p.comObj, "Text", password)
}

// Clear 清空密码字段
func (p *GuiPasswordField) Clear() error {
	return p.SetPassword("")
}

// ============================================================
// 重写 GuiTextField 的方法
// ============================================================

// Text 获取密码字段的文本
// 注意：对于密码字段，此方法始终返回空字符串（安全限制）
// 这是 GuiPasswordField 与 GuiTextField 的唯一区别
func (p *GuiPasswordField) Text() (string, error) {
	return "", nil
}

// SetText 设置密码字段的文本
// 这是设置密码值的方法
func (p *GuiPasswordField) SetText(text string) error {
	return p.SetPassword(text)
}

// ============================================================
// 继承自 GuiTextField 的方法
// GuiPasswordField 继承 GuiTextField，因此具有以下能力:
// - MaxLength (获取最大长度)
// - CaretPosition (获取/设置光标位置)
// - SetFocus (设置焦点)
// - IsReadOnly (检查是否只读)
// - 以及从 GuiVComponent 继承的所有属性和方法
// ============================================================

// MaxLength 获取密码字段的最大长度
// API: MaxLength (Read-only) As Long
func (p *GuiPasswordField) MaxLength() (int, error) {
	res, err := utils.GetPropertyValue(p.comObj, "MaxLength")
	if err != nil {
		return 0, fmt.Errorf("get max length failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("max length type invalid: %T", res)
	}

	return int(val), nil
}

// CaretPosition 获取光标位置
// API: CaretPosition (Read-write) As Long
func (p *GuiPasswordField) CaretPosition() (int, error) {
	res, err := utils.GetPropertyValue(p.comObj, "CaretPosition")
	if err != nil {
		return 0, fmt.Errorf("get caret position failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("caret position type invalid: %T", res)
	}

	return int(val), nil
}

// SetCaretPosition 设置光标位置
// API: CaretPosition (Read-write) As Long
func (p *GuiPasswordField) SetCaretPosition(position int) error {
	return utils.PutVoidProperty(p.comObj, "CaretPosition", position)
}

// IsPasswordMasked 检查密码是否被屏蔽（显示为星号）
func (p *GuiPasswordField) IsPasswordMasked() (bool, error) {
	typeStr := p.Type()
	return typeStr == "GuiPasswordField" || typeStr == "PasswordField", nil
}
