package sapgui

import "fmt"

// GuiMessageBoxOption 定义了消息框中显示的按钮组合
type GuiMessageBoxOption int

const (
	// MsgOptionOk 仅显示“确定”按钮 (0)
	MsgOptionOk GuiMessageBoxOption = 0
	// MsgOptionYesNo 显示“是”和“否”按钮 (1)
	MsgOptionYesNo GuiMessageBoxOption = 1
	// MsgOptionOkCancel 显示“确定”和“取消”按钮 (2)
	MsgOptionOkCancel GuiMessageBoxOption = 2
)

// String 返回选项的描述性名称
func (o GuiMessageBoxOption) String() string {
	switch o {
	case MsgOptionOk:
		return "OK"
	case MsgOptionYesNo:
		return "Yes/No"
	case MsgOptionOkCancel:
		return "OK/Cancel"
	default:
		return fmt.Sprintf("UnknownOption(%d)", o)
	}
}
