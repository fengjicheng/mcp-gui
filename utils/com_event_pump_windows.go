//go:build windows

package utils

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// x64MSG 是 Windows x64 MSG 的正确布局。go-ole ole.Msg 字段过窄（Hwnd/Wparam/Lparam
// 为 uint32/int32，struct 共 28B），用 ole.GetMessage/PeekMessage/DispatchMessage 会
// 栈溢出（Windows 写 48B MSG 进 28B 局部变量，破坏相邻栈槽——spike Task 2 已踩此坑修复）。
// 故本地定义 x64 正确 MSG 并直调 user32，绕过 ole.Msg/ole.GetMessage/ole.DispatchMessage。
type x64MSG struct {
	Hwnd    uintptr
	Message uint32
	_       [4]byte // 对齐填充（x64 MSG: HWND@0..7, message@8..11, pad@12..15）
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      [2]int32
}

var (
	procPeekMessageW     = windows.NewLazySystemDLL("user32.dll").NewProc("PeekMessageW")
	procDispatchMessageW = windows.NewLazySystemDLL("user32.dll").NewProc("DispatchMessageW")
)

const pmRemove = 0x0001

// peekMessage 非阻塞探测一条当前线程的消息；有消息时填入 msg 并返回 true（PM_REMOVE）。
// go-ole 未封装 PeekMessage，且 ole.Msg 布局错误，故直接 syscall user32.PeekMessageW
// 配合本地 x64MSG。COM Invoke 经 dispatchMessage 触发。
func peekMessage(msg *x64MSG) bool {
	ret, _, _ := procPeekMessageW.Call(
		uintptr(unsafe.Pointer(msg)),
		0, 0, 0,
		uintptr(pmRemove),
	)
	return ret != 0
}

// dispatchMessage 把消息派发给窗口过程（COM STA 经此触发事件 sink 的 Invoke 回调）。
// 不用 ole.DispatchMessage（其按 ole.Msg 错误偏移读 wParam/lParam）。
func dispatchMessage(msg *x64MSG) {
	procDispatchMessageW.Call(uintptr(unsafe.Pointer(msg)))
}
