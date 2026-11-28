//go:build windows
// +build windows

package utils

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/go-ole/go-ole"
)

type comRequestScopeState struct {
	dispatches  map[string]*ole.IDispatch
	busyChecked map[string]bool
}

func (s *comSTAState) requestScope(scopeID string) *comRequestScopeState {
	if strings.TrimSpace(scopeID) == "" {
		return nil
	}
	if s.requestScopes == nil {
		s.requestScopes = make(map[string]*comRequestScopeState)
	}
	scope := s.requestScopes[scopeID]
	if scope == nil {
		scope = &comRequestScopeState{
			dispatches:  make(map[string]*ole.IDispatch),
			busyChecked: make(map[string]bool),
		}
		s.requestScopes[scopeID] = scope
	}
	return scope
}

// cacheDispatch 在请求作用域内复用已解析的 COM proxy。
//
// 引用计数契约：
//   - 无作用域时直接 resolve()，返回值调用方持 1
//   - 命中缓存时 AddRef 后返回：调用方持 1，scope 持 1
//   - 未命中时 resolve() +1 给调用方，AddRef +1 给 scope
func (s *comSTAState) cacheDispatch(execution *ComExecutionContext, key string, resolve func() (*ole.IDispatch, error)) (*ole.IDispatch, error) {
	scopeID := execution.scopeID()
	key = strings.TrimSpace(key)
	if scopeID == "" || key == "" {
		return resolve()
	}
	scope := s.requestScope(scopeID)
	if cached := scope.dispatches[key]; cached != nil {
		cached.AddRef()
		return cached, nil
	}
	dispatch, err := resolve()
	if err != nil {
		return nil, err
	}
	if dispatch == nil {
		return nil, errors.New(ErrComObjNil)
	}
	scope.dispatches[key] = dispatch
	dispatch.AddRef()
	return dispatch, nil
}

// retainDispatch 把已解析的 COM proxy 登记到请求作用域。
//
// 不转移所有权给调用方；key 未被占用时 scope AddRef 持 1。
//
// 此处的 AddRef 是必需的，原因在调用点而非本函数内部：com_methods.go 的管道
// 传入的是 result.ToIDispatch()，此时 VARIANT 仍持有该 dispatch，而管道 Step 6
// 的 defer res.Clear() 会释放 VARIANT 那一份。省略 AddRef 会在 scope 中留下悬空指针。
func (s *comSTAState) retainDispatch(execution *ComExecutionContext, key string, dispatch *ole.IDispatch) {
	scopeID := execution.scopeID()
	key = strings.TrimSpace(key)
	if scopeID == "" || key == "" || dispatch == nil {
		return
	}
	scope := s.requestScope(scopeID)
	if scope.dispatches[key] != nil {
		return
	}
	dispatch.AddRef()
	scope.dispatches[key] = dispatch
}

func releaseRequestScopeDispatches(scope *comRequestScopeState) int {
	if scope == nil {
		return 0
	}
	count := 0
	for key, dispatch := range scope.dispatches {
		if dispatch != nil {
			dispatch.Release()
		}
		delete(scope.dispatches, key)
		count++
	}
	return count
}

// invalidateScope 释放作用域持有的全部引用并清空 dispatch map，scope 对象本身保留。
func (s *comSTAState) invalidateScope(execution *ComExecutionContext, reason string) {
	scopeID := execution.scopeID()
	if scopeID == "" {
		return
	}
	if s.requestScopes == nil {
		return
	}
	scope := s.requestScopes[scopeID]
	if scope == nil {
		return
	}
	count := releaseRequestScopeDispatches(scope)
	clear(scope.busyChecked)
	if count > 0 {
		slog.Debug("ComManager invalidated request COM scope", "scope_id", scopeID, "count", count, "reason", reason)
	}
}

func (s *comSTAState) scopeBusyChecked(execution *ComExecutionContext, sessionKey string) bool {
	scopeID := execution.scopeID()
	sessionKey = strings.TrimSpace(sessionKey)
	if scopeID == "" || sessionKey == "" {
		return false
	}
	return s.requestScope(scopeID).busyChecked[sessionKey]
}

func (s *comSTAState) markScopeBusyChecked(execution *ComExecutionContext, sessionKey string) {
	scopeID := execution.scopeID()
	sessionKey = strings.TrimSpace(sessionKey)
	if scopeID == "" || sessionKey == "" {
		return
	}
	s.requestScope(scopeID).busyChecked[sessionKey] = true
}

func (m *ComManager) releaseExecutionScope(scopeID string) error {
	scopeID = strings.TrimSpace(scopeID)
	if scopeID == "" {
		return nil
	}
	if !m.executor.isRunning() {
		return nil
	}
	_, err := m.executor.runInSTAState("ReleaseCOMExecutionScope", func(state *comSTAState) (interface{}, error) {
		scope := state.requestScopes[scopeID]
		count := releaseRequestScopeDispatches(scope)
		delete(state.requestScopes, scopeID)
		if count > 0 {
			slog.Debug("ComManager released request COM scope", "scope_id", scopeID, "count", count)
		}
		return struct{}{}, nil
	})
	return err
}

func (s *comSTAState) releaseRequestScopes() {
	for scopeID, scope := range s.requestScopes {
		releaseRequestScopeDispatches(scope)
		delete(s.requestScopes, scopeID)
	}
}
