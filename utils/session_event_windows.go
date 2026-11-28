//go:build windows
// +build windows

package utils

import "github.com/go-ole/go-ole"

// SessionIDFromEventArgs synchronously reads Id from the borrowed dispatch
// supplied to an SAP GUI application event callback.
//
// 该函数在事件 callback 栈内同步执行，满足 no-reenter 约束：
//   - dispatch 由 COM callback 所有，本函数不 Release；
//   - rawPropertyString 只 Clear 自己创建的 VARIANT；
//   - 不调度 STA task、不做二次组件查找、不遍历父链、不写属性。
//
// 读取失败返回空串，由调用方按既有语义忽略无法识别的 session。
func SessionIDFromEventArgs(args []interface{}) string {
	if len(args) == 0 {
		return ""
	}
	dispatch, ok := args[0].(*ole.IDispatch)
	if !ok || dispatch == nil {
		return ""
	}
	sessionID, err := rawPropertyString(dispatch, "Id")
	if err != nil {
		return ""
	}
	return sessionID
}
