//go:build windows

package utils

import (
	"fmt"
	"log/slog"

	"github.com/go-ole/go-ole"
)

// ReplaceSTAEventSink 在同一个 STA state 内事务式替换事件订阅。
// 旧订阅成功断开后才创建新订阅；任何阻塞 COM 调用后都不重新读取 m.sta。
func (m *ComManager) ReplaceSTAEventSink(
	advise func(*ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error),
) (uint32, error) {
	return m.replaceSTAEventSink(func(state *comSTAState) (*ole.IDispatch, error) {
		return m.executor.scriptingEngineOnState(state)
	}, false, advise)
}

// ReplaceSTAEventSinkForLocator advises an event sink on a locator-resolved
// dispatch. Resolution and Advise run in the same STA task.
func (m *ComManager) ReplaceSTAEventSinkForLocator(
	locator *ComLocator,
	advise func(*ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error),
) (uint32, error) {
	if locator == nil {
		return 0, fmt.Errorf("event sink locator is nil")
	}
	return m.replaceSTAEventSink(func(state *comSTAState) (*ole.IDispatch, error) {
		return locator.resolveOnCOMThread(state)
	}, true, advise)
}

func (m *ComManager) replaceSTAEventSink(
	resolve func(*comSTAState) (*ole.IDispatch, error),
	releaseTarget bool,
	advise func(*ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error),
) (uint32, error) {
	result, err := m.executor.runInSTAState("replace_event_sink", func(state *comSTAState) (interface{}, error) {
		if state.eventSink != nil {
			oldCookie := state.eventSink.cookie
			if err := state.eventSink.disconnect(); err != nil {
				return nil, fmt.Errorf("disconnect existing STA event sink cookie %d: %w", oldCookie, err)
			}
			state.eventSink = nil
			slog.Info("ComManager disconnected previous STA event sink", "old_cookie", oldCookie)
		}

		target, err := resolve(state)
		if err != nil {
			return nil, err
		}
		if releaseTarget {
			defer target.Release()
		}
		sink, cp, cookie, err := advise(target)
		if err != nil {
			return nil, err
		}
		state.eventSink = &staEventSinkRegistration{sink: sink, cp: cp, cookie: cookie}
		slog.Info("ComManager STA event sink advised", "cookie", cookie)
		return cookie, nil
	})
	if err != nil {
		return 0, err
	}
	cookie, ok := result.(uint32)
	if !ok {
		return 0, fmt.Errorf("replace STA event sink returned %T", result)
	}
	return cookie, nil
}

// ClearSTAEventSink 在当前 registration 所属 STA 内断开事件 sink。
// Unadvise 失败时完整保留 registration，继续保持消息泵和 sink Go 根。
func (m *ComManager) ClearSTAEventSink() error {
	_, err := m.executor.runInSTAState("clear_event_sink", func(state *comSTAState) (interface{}, error) {
		if state.eventSink == nil {
			return nil, nil
		}
		cookie := state.eventSink.cookie
		if err := state.eventSink.disconnect(); err != nil {
			return nil, fmt.Errorf("disconnect STA event sink cookie %d: %w", cookie, err)
		}
		state.eventSink = nil
		slog.Info("ComManager STA event sink cleared", "cookie", cookie)
		return nil, nil
	})
	return err
}
