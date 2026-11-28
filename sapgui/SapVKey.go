package sapgui

import "fmt"

// SapVKey 表示 SAP GUI 的虚拟按键 (Virtual Keys)
type SapVKey int

const (
	VKeyEnter         SapVKey = 0
	VKeyF1            SapVKey = 1
	VKeyF2            SapVKey = 2
	VKeyF3            SapVKey = 3
	VKeyF4            SapVKey = 4
	VKeyF5            SapVKey = 5
	VKeyF6            SapVKey = 6
	VKeyF7            SapVKey = 7
	VKeyF8            SapVKey = 8
	VKeyF9            SapVKey = 9
	VKeyF10           SapVKey = 10
	VKeyCtrlS         SapVKey = 11
	VKeyF12           SapVKey = 12
	VKeyShiftF1       SapVKey = 13
	VKeyShiftF2       SapVKey = 14
	VKeyShiftF3       SapVKey = 15
	VKeyShiftF4       SapVKey = 16
	VKeyShiftF5       SapVKey = 17
	VKeyShiftF6       SapVKey = 18
	VKeyShiftF7       SapVKey = 19
	VKeyShiftF8       SapVKey = 20
	VKeyShiftF9       SapVKey = 21
	VKeyShiftCtrl0    SapVKey = 22
	VKeyShiftF11      SapVKey = 23
	VKeyShiftF12      SapVKey = 24
	VKeyCtrlF1        SapVKey = 25
	VKeyCtrlF2        SapVKey = 26
	VKeyCtrlF3        SapVKey = 27
	VKeyCtrlF4        SapVKey = 28
	VKeyCtrlF5        SapVKey = 29
	VKeyCtrlF6        SapVKey = 30
	VKeyCtrlF7        SapVKey = 31
	VKeyCtrlF8        SapVKey = 32
	VKeyCtrlF9        SapVKey = 33
	VKeyCtrlF10       SapVKey = 34
	VKeyCtrlF11       SapVKey = 35
	VKeyCtrlF12       SapVKey = 36
	VKeyCtrlShiftF1   SapVKey = 37
	VKeyCtrlShiftF2   SapVKey = 38
	VKeyCtrlShiftF3   SapVKey = 39
	VKeyCtrlShiftF4   SapVKey = 40
	VKeyCtrlShiftF5   SapVKey = 41
	VKeyCtrlShiftF6   SapVKey = 42
	VKeyCtrlShiftF7   SapVKey = 43
	VKeyCtrlShiftF8   SapVKey = 44
	VKeyCtrlShiftF9   SapVKey = 45
	VKeyCtrlShiftF10  SapVKey = 46
	VKeyCtrlShiftF11  SapVKey = 47
	VKeyCtrlShiftF12  SapVKey = 48
	VKeyCtrlE         SapVKey = 70
	VKeyCtrlF         SapVKey = 71
	VKeyCtrlSlash     SapVKey = 72
	VKeyCtrlBackslash SapVKey = 73
	VKeyCtrlN         SapVKey = 74
	VKeyCtrlO         SapVKey = 75
	VKeyCtrlX         SapVKey = 76
	VKeyCtrlC         SapVKey = 77
	VKeyCtrlV         SapVKey = 78
	VKeyCtrlZ         SapVKey = 79
	VKeyCtrlPageUp    SapVKey = 80
	VKeyPageUp        SapVKey = 81
	VKeyPageDown      SapVKey = 82
	VKeyCtrlPageDown  SapVKey = 83
	VKeyCtrlG         SapVKey = 84
	VKeyCtrlR         SapVKey = 85
	VKeyCtrlP         SapVKey = 86
)

// String 返回按键的可读名称
func (k SapVKey) String() string {
	switch k {
	case VKeyEnter:
		return "Enter"
	case VKeyF1:
		return "F1"
	case VKeyF2:
		return "F2"
	case VKeyF3:
		return "F3"
	case VKeyF4:
		return "F4"
	case VKeyF5:
		return "F5"
	case VKeyF6:
		return "F6"
	case VKeyF7:
		return "F7"
	case VKeyF8:
		return "F8"
	case VKeyF9:
		return "F9"
	case VKeyF10:
		return "F10"
	case VKeyCtrlS:
		return "Ctrl+S (Save)"
	case VKeyF12:
		return "F12"
	case VKeyShiftF1:
		return "Shift+F1"
	case VKeyShiftF2:
		return "Shift+F2"
	case VKeyShiftF3:
		return "Shift+F3"
	case VKeyShiftF4:
		return "Shift+F4"
	case VKeyShiftF5:
		return "Shift+F5"
	case VKeyShiftF6:
		return "Shift+F6"
	case VKeyShiftF7:
		return "Shift+F7"
	case VKeyShiftF8:
		return "Shift+F8"
	case VKeyShiftF9:
		return "Shift+F9"
	case VKeyShiftCtrl0:
		return "Shift+Ctrl+0"
	case VKeyShiftF11:
		return "Shift+F11"
	case VKeyShiftF12:
		return "Shift+F12"
	case VKeyCtrlF1:
		return "Ctrl+F1"
	case VKeyCtrlF2:
		return "Ctrl+F2"
	case VKeyCtrlF3:
		return "Ctrl+F3"
	case VKeyCtrlF4:
		return "Ctrl+F4"
	case VKeyCtrlF5:
		return "Ctrl+F5"
	case VKeyCtrlF6:
		return "Ctrl+F6"
	case VKeyCtrlF7:
		return "Ctrl+F7"
	case VKeyCtrlF8:
		return "Ctrl+F8"
	case VKeyCtrlF9:
		return "Ctrl+F9"
	case VKeyCtrlF10:
		return "Ctrl+F10"
	case VKeyCtrlF11:
		return "Ctrl+F11"
	case VKeyCtrlF12:
		return "Ctrl+F12"
	case VKeyCtrlShiftF1:
		return "Ctrl+Shift+F1"
	case VKeyCtrlShiftF2:
		return "Ctrl+Shift+F2"
	case VKeyCtrlShiftF3:
		return "Ctrl+Shift+F3"
	case VKeyCtrlShiftF4:
		return "Ctrl+Shift+F4"
	case VKeyCtrlShiftF5:
		return "Ctrl+Shift+F5"
	case VKeyCtrlShiftF6:
		return "Ctrl+Shift+F6"
	case VKeyCtrlShiftF7:
		return "Ctrl+Shift+F7"
	case VKeyCtrlShiftF8:
		return "Ctrl+Shift+F8"
	case VKeyCtrlShiftF9:
		return "Ctrl+Shift+F9"
	case VKeyCtrlShiftF10:
		return "Ctrl+Shift+F10"
	case VKeyCtrlShiftF11:
		return "Ctrl+Shift+F11"
	case VKeyCtrlShiftF12:
		return "Ctrl+Shift+F12"
	case VKeyCtrlE:
		return "Ctrl+E"
	case VKeyCtrlF:
		return "Ctrl+F"
	case VKeyCtrlSlash:
		return "Ctrl+/"
	case VKeyCtrlBackslash:
		return "Ctrl+\\"
	case VKeyCtrlN:
		return "Ctrl+N"
	case VKeyCtrlO:
		return "Ctrl+O"
	case VKeyCtrlX:
		return "Ctrl+X"
	case VKeyCtrlC:
		return "Ctrl+C"
	case VKeyCtrlV:
		return "Ctrl+V"
	case VKeyCtrlZ:
		return "Ctrl+Z"
	case VKeyCtrlPageUp:
		return "Ctrl+PageUp"
	case VKeyPageUp:
		return "PageUp"
	case VKeyPageDown:
		return "PageDown"
	case VKeyCtrlPageDown:
		return "Ctrl+PageDown"
	case VKeyCtrlG:
		return "Ctrl+G"
	case VKeyCtrlR:
		return "Ctrl+R"
	case VKeyCtrlP:
		return "Ctrl+P"
	default:
		return fmt.Sprintf("VKey(%d)", k)
	}
}
func (k SapVKey) Error() string {
	return k.String()
}
