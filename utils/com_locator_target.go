//go:build windows
// +build windows

package utils

import (
	"errors"
	"fmt"

	"github.com/go-ole/go-ole"
)

// comExecutionContextForTarget returns the execution policy carried by a COM
// locator. Targets without a locator use the bounded default.
func comExecutionContextForTarget(target interface{}) *ComExecutionContext {
	locator, _ := target.(*ComLocator)
	if locator == nil {
		return nil
	}
	return locator.ExecutionContext()
}

// resolveCOMTargetOnCOMThread 在 STA 线程内解析调用目标。
// 该函数避免从 STA 任务里再次排队；由调用方在同一 COM 任务内使用并释放返回对象。
func resolveCOMTargetOnCOMThread(state *comSTAState, target interface{}) (*ole.IDispatch, func(), error) {
	switch typed := target.(type) {
	case *ole.IDispatch:
		if typed == nil {
			return nil, func() {}, errors.New(ErrComObjNil)
		}
		return typed, func() {}, nil
	case *ComLocator:
		if typed == nil {
			return nil, func() {}, errors.New(ErrComObjNil)
		}
		dispatch, err := typed.resolveOnCOMThread(state)
		if err != nil {
			return nil, func() {}, err
		}
		return dispatch, func() {
			if dispatch != nil {
				dispatch.Release()
			}
		}, nil
	default:
		return nil, func() {}, fmt.Errorf("unsupported COM target type %T", target)
	}
}

// releaseAllReverse 按注册的反向顺序释放临时 COM proxy。
func releaseAllReverse(releases []func()) {
	for i := len(releases) - 1; i >= 0; i-- {
		releases[i]()
	}
}

// resolveCOMParams 在 STA 线程内解析参数中的 ComLocator。
// 返回的 release 函数会按反向顺序释放临时 COM proxy，调用方必须在 COM 调用后执行。
func resolveCOMParams(state *comSTAState, params []interface{}) ([]interface{}, func(), error) {
	if len(params) == 0 {
		return params, func() {}, nil
	}

	resolved := make([]interface{}, len(params))
	releases := make([]func(), 0)
	for i, param := range params {
		switch typed := param.(type) {
		case *ComLocator:
			if typed == nil {
				releaseAllReverse(releases)
				return nil, func() {}, errors.New(ErrComObjNil)
			}
			dispatch, err := typed.resolveOnCOMThread(state)
			if err != nil {
				releaseAllReverse(releases)
				return nil, func() {}, err
			}
			resolved[i] = dispatch
			releases = append(releases, func() {
				if dispatch != nil {
					dispatch.Release()
				}
			})
		default:
			resolved[i] = param
		}
	}

	return resolved, func() { releaseAllReverse(releases) }, nil
}
