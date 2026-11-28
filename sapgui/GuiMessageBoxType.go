package sapgui

import "fmt"

// GuiMessageBoxType 定义了消息框中显示的图标类型
type GuiMessageBoxType int

const (
	// MsgTypeInformation 显示“i”图标，用于一般信息提示 (0)
	MsgTypeInformation GuiMessageBoxType = 0
	// MsgTypeQuestion 显示问号图标，用于询问用户 (1)
	MsgTypeQuestion GuiMessageBoxType = 1
	// MsgTypeWarning 显示感叹号图标，用于警告提示 (2)
	MsgTypeWarning GuiMessageBoxType = 2
	// MsgTypeError 显示停止符号图标，用于错误提示 (3)
	MsgTypeError GuiMessageBoxType = 3
	// MsgTypePlain 不显示任何图标 (4)
	MsgTypePlain GuiMessageBoxType = 4
)

// String 返回图标类型的描述
func (t GuiMessageBoxType) String() string {
	switch t {
	case MsgTypeInformation:
		return "Information (i)"
	case MsgTypeQuestion:
		return "Question (?)"
	case MsgTypeWarning:
		return "Warning (!)"
	case MsgTypeError:
		return "Error (Stop)"
	case MsgTypePlain:
		return "Plain (No Icon)"
	default:
		return fmt.Sprintf("UnknownIconType(%d)", t)
	}
}
