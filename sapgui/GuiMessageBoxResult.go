package sapgui

import "fmt"

// GuiMessageBoxResult 定义了 showMessageBox 方法返回的用户点击结果
type GuiMessageBoxResult int

const (
	// MsgResultCancel 用户点击了“取消”按钮 (0)
	MsgResultCancel GuiMessageBoxResult = 0
	// MsgResultOk 用户点击了“确定”按钮 (1)
	MsgResultOk GuiMessageBoxResult = 1
	// MsgResultYes 用户点击了“是”按钮 (2)
	MsgResultYes GuiMessageBoxResult = 2
	// MsgResultNo 用户点击了“否”按钮 (3)
	MsgResultNo GuiMessageBoxResult = 3
)

// String 返回结果的描述性名称
func (r GuiMessageBoxResult) String() string {
	switch r {
	case MsgResultCancel:
		return "Cancel"
	case MsgResultOk:
		return "OK"
	case MsgResultYes:
		return "Yes"
	case MsgResultNo:
		return "No"
	default:
		return fmt.Sprintf("UnknownResult(%d)", r)
	}
}
