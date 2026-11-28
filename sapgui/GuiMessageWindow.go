package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiMessageWindow 表示 SAP GUI 中的消息窗口控件。
// GuiMessageWindow extends GuiVComponent。
// 参考 SAP GUI Scripting API 8.00 PL08 第 160 页。
type GuiMessageWindow struct {
	GuiVComponent
}

// ============================================================
// 属性 - GuiMessageWindow 特有 (Properties - GuiMessageWindow Specific)
// ============================================================

// FocusedButton 获取焦点按钮索引（只读）。
// API: FocusedButton (Read-only) As Long
func (m *GuiMessageWindow) FocusedButton() (int32, error) {
	return utils.GetInt32Property(m.comObj, "FocusedButton")
}

// HelpButtonHelpText 获取帮助按钮帮助文本（只读）。
// API: HelpButtonHelpText (Read-only) As String
func (m *GuiMessageWindow) HelpButtonHelpText() (string, error) {
	return utils.GetStringProperty(m.comObj, "HelpButtonHelpText")
}

// HelpButtonText 获取帮助按钮文本（只读）。
// API: HelpButtonText (Read-only) As String
func (m *GuiMessageWindow) HelpButtonText() (string, error) {
	return utils.GetStringProperty(m.comObj, "HelpButtonText")
}

// MessageText 获取消息文本（只读）。
// API: MessageText (Read-only) As String
func (m *GuiMessageWindow) MessageText() (string, error) {
	return utils.GetStringProperty(m.comObj, "MessageText")
}

// MessageType 获取消息类型（只读）。
// API: MessageType (Read-only) As Long
func (m *GuiMessageWindow) MessageType() (int32, error) {
	return utils.GetInt32Property(m.comObj, "MessageType")
}

// OKButtonHelpText 获取 OK 按钮帮助文本（只读）。
// API: OKButtonHelpText (Read-only) As String
func (m *GuiMessageWindow) OKButtonHelpText() (string, error) {
	return utils.GetStringProperty(m.comObj, "OKButtonHelpText")
}

// OKButtonText 获取 OK 按钮文本（只读）。
// API: OKButtonText (Read-only) As String
func (m *GuiMessageWindow) OKButtonText() (string, error) {
	return utils.GetStringProperty(m.comObj, "OKButtonText")
}

// ScreenLeft 获取/设置屏幕左边位置。
// API: ScreenLeft (Read-write) As Long
func (m *GuiMessageWindow) ScreenLeft() (int32, error) {
	return utils.GetInt32Property(m.comObj, "ScreenLeft")
}

// SetScreenLeft 设置屏幕左边位置。
func (m *GuiMessageWindow) SetScreenLeft(left int32) error {
	err := utils.PutVoidProperty(m.comObj, "ScreenLeft", left)
	if err != nil {
		return fmt.Errorf("SetScreenLeft failed: %v", err)
	}
	return nil
}

// ScreenTop 获取/设置屏幕顶边位置。
// API: ScreenTop (Read-write) As Long
func (m *GuiMessageWindow) ScreenTop() (int32, error) {
	return utils.GetInt32Property(m.comObj, "ScreenTop")
}

// SetScreenTop 设置屏幕顶边位置。
func (m *GuiMessageWindow) SetScreenTop(top int32) error {
	err := utils.PutVoidProperty(m.comObj, "ScreenTop", top)
	if err != nil {
		return fmt.Errorf("SetScreenTop failed: %v", err)
	}
	return nil
}

// Visible 获取可见性（只读）。
// API: Visible (Read-only) As Byte
func (m *GuiMessageWindow) Visible() (bool, error) {
	return utils.GetBoolProperty(m.comObj, "Visible")
}
