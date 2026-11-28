//go:build windows
// +build windows

package utils

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/go-ole/go-ole"
)

// com_busy_guard.go
//
// This file contains SAP GUI Busy guard logic.
// The Busy guard prevents COM operations from being dispatched while a session
// is still processing a previous mutating operation, avoiding race conditions
// and unexpected behavior.

// busyBinding 把纯状态机 busyGuard 绑定到 COM 线程上的实际探测与标记动作。
//
// busy_guard.go 保持为不依赖 ComManager 的纯状态机（既定分层，不合并）：
// 那里只有 TTL 判定与会话状态表；本文件负责解析 session、发起 COM 探测、
// 并把结果回写状态机。
type busyBinding struct {
	guard *busyGuard
}

func newBusyBinding() *busyBinding { return &busyBinding{guard: newBusyGuard()} }

// markSessionUncertain marks a session as uncertain after a mutating operation.
// This triggers a Busy probe before the next operation on that session.
func (b *busyBinding) markSessionUncertain(sessionKey, reason string) {
	b.guard.markUncertain(sessionKey, reason)
}

// checkBusyGuardOnCOMThread checks if a COM operation should be allowed based
// on the current Busy state of the target session. Must be called on the STA thread.
func (b *busyBinding) checkBusyGuardOnCOMThread(state *comSTAState, target interface{}, disp *ole.IDispatch, member string, kind comOperationKind) error {
	if kind == comOperationBusyProbe || kind == comOperationResolverMeta {
		return nil
	}
	sessionKey, session, releaseSession, err := sessionFromCOMTargetOnThread(state, target, disp)
	if err != nil {
		slog.Debug("skipping SAP GUI Busy guard; session could not be resolved", "member", member, "error", err)
		return nil
	}
	if releaseSession {
		defer session.Release()
	}
	if session == nil {
		return nil
	}
	execution := comExecutionContextForTarget(target)
	if state.scopeBusyChecked(execution, sessionKey) {
		return nil
	}
	decision := b.guard.decision(sessionKey, kind)
	if !decision.probe {
		state.markScopeBusyChecked(execution, sessionKey)
		return nil
	}
	busy, err := checkSessionBusyOnCOMThread(session)
	b.guard.recordProbe(sessionKey, busy, err)
	if err != nil {
		return err
	}
	if busy {
		return fmt.Errorf("sap gui session is busy")
	}
	state.markScopeBusyChecked(execution, sessionKey)
	return nil
}

// recordBusyProbeResultOnCOMThread records the result of a Busy property read.
// This is called automatically when reading the "Busy" property to update the guard state.
func (b *busyBinding) recordBusyProbeResultOnCOMThread(state *comSTAState, target interface{}, disp *ole.IDispatch, member string, res *ole.VARIANT) {
	if !strings.EqualFold(strings.TrimSpace(member), "Busy") || res == nil {
		return
	}
	sessionKey, err := sessionKeyFromCOMTargetOnThread(state, target, disp)
	if err != nil || sessionKey == "" {
		return
	}
	busy, err := variantToBool(res)
	b.guard.recordProbe(sessionKey, busy, err)
	if err == nil {
		state.markScopeBusyChecked(comExecutionContextForTarget(target), sessionKey)
	}
}

// markMutatingOperationOnCOMThread marks a mutating COM operation.
func (b *busyBinding) markMutatingOperationOnCOMThread(state *comSTAState, target interface{}, disp *ole.IDispatch, member string, kind comOperationKind, invalidateScope bool) {
	if kind != comOperationMutating && kind != comOperationUnknown {
		return
	}
	reason := fmt.Sprintf("mutating COM operation dispatched: %s", member)
	sessionKey, err := sessionKeyFromCOMTargetOnThread(state, target, disp)
	if err == nil && sessionKey != "" {
		b.markSessionUncertain(sessionKey, reason)
	}
	if invalidateScope {
		state.invalidateScope(comExecutionContextForTarget(target), reason)
	}
}
