//go:build windows
// +build windows

package utils

import (
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const (
	busyGuardGlobalKey = "*"
)

type comOperationKind int

const (
	comOperationUnknown comOperationKind = iota
	comOperationBusyProbe
	comOperationResolverMeta
	comOperationReadOnly
	comOperationMutating
)

type busyGuardState struct {
	lastChecked     time.Time
	lastBusy        bool
	uncertainUntil  time.Time
	uncertainReason string
}

type busyGuardDecision struct {
	sessionKey string
	kind       comOperationKind
	probe      bool
	reason     string
}

type busyGuard struct {
	mu       sync.Mutex
	sessions map[string]busyGuardState
}

func newBusyGuard() *busyGuard {
	return &busyGuard{sessions: make(map[string]busyGuardState)}
}

func (g *busyGuard) markUncertain(sessionKey, reason string) {
	if strings.TrimSpace(reason) == "" {
		reason = "COM state uncertain"
	}
	if strings.TrimSpace(sessionKey) == "" {
		sessionKey = busyGuardGlobalKey
	}
	until := time.Now().Add(busyGuardUncertainTTL())
	g.mu.Lock()
	state := g.sessions[sessionKey]
	state.uncertainUntil = until
	state.uncertainReason = reason
	g.sessions[sessionKey] = state
	g.mu.Unlock()
	if strings.Contains(reason, "mutating COM operation dispatched") {
		slog.Debug("SAP GUI BusyGuard marked session uncertain", "session", sessionKey, "reason", reason, "until", until)
		return
	}
	slog.Info("SAP GUI BusyGuard marked session uncertain", "session", sessionKey, "reason", reason, "until", until)
}

func (g *busyGuard) decision(sessionKey string, kind comOperationKind) busyGuardDecision {
	sessionKey = strings.TrimSpace(sessionKey)
	decision := busyGuardDecision{sessionKey: sessionKey, kind: kind}
	switch kind {
	case comOperationBusyProbe, comOperationResolverMeta:
		return decision
	case comOperationMutating, comOperationUnknown:
		decision.probe = true
		decision.reason = "fresh_check_required"
		return decision
	}
	if sessionKey == "" {
		decision.probe = true
		decision.reason = "missing_session_key"
		return decision
	}
	now := time.Now()
	g.mu.Lock()
	state := g.sessions[sessionKey]
	global := g.sessions[busyGuardGlobalKey]
	g.mu.Unlock()
	if state.uncertainUntil.After(now) || global.uncertainUntil.After(now) {
		decision.probe = true
		decision.reason = "uncertain"
		return decision
	}
	if !state.lastBusy && now.Sub(state.lastChecked) <= busyGuardReadTTL() {
		decision.reason = "cached_not_busy"
		return decision
	}
	decision.probe = true
	decision.reason = "ttl_expired"
	return decision
}

func (g *busyGuard) recordProbe(sessionKey string, busy bool, err error) {
	sessionKey = strings.TrimSpace(sessionKey)
	if sessionKey == "" {
		return
	}
	now := time.Now()
	g.mu.Lock()
	state := g.sessions[sessionKey]
	previousBusy := state.lastBusy
	wasUncertain := state.uncertainUntil.After(now)
	state.lastChecked = now
	state.lastBusy = busy
	if err == nil && !busy {
		state.uncertainUntil = time.Time{}
		state.uncertainReason = ""
	}
	g.sessions[sessionKey] = state
	g.mu.Unlock()
	if err != nil {
		slog.Warn("SAP GUI BusyGuard probe failed", "session", sessionKey, "error", err)
		return
	}
	if busy && !previousBusy {
		slog.Info("SAP GUI BusyGuard session busy", "session", sessionKey)
	} else if !busy && wasUncertain {
		slog.Info("SAP GUI BusyGuard session recovered", "session", sessionKey)
	}
}

// classifyMemberName 按成员名判读操作类型。
// ok=false 表示成员名无判别特征，调用方应使用策略描述符编译期携带的 baseKind 作为分类基线
// （缺陷 3 修复：分类基线不再由操作标签字符串匹配得出）。
// 注意：入参在此统一小写，调用方无需预处理。
func classifyMemberName(member string) (comOperationKind, bool) {
	name := strings.ToLower(strings.TrimSpace(member))
	switch name {
	case "busy":
		return comOperationBusyProbe, true
	case "id", "type", "parent", "info", "systemsessionid":
		return comOperationResolverMeta, true
	}
	if isReadOnlyMethodName(name) {
		return comOperationReadOnly, true
	}
	if isResolverMethodName(name) {
		return comOperationResolverMeta, true
	}
	return comOperationUnknown, false
}

func isReadOnlyMethodName(name string) bool {
	if strings.HasPrefix(name, "get") || strings.HasPrefix(name, "is") {
		return true
	}
	switch name {
	case "item", "elementat", "dumpstate":
		return true
	}
	return false
}

func isResolverMethodName(name string) bool {
	switch name {
	case "findbyid", "findbyname", "findbynameex", "findallbyname", "findallbynameex":
		return true
	}
	return false
}

func sessionKeyFromDispatch(disp *ole.IDispatch) (string, *ole.IDispatch, bool, error) {
	session, releaseSession, err := resolveSessionDispatch(disp)
	if err != nil || session == nil {
		return "", session, releaseSession, err
	}
	id, err := rawPropertyString(session, "Id")
	if err != nil || strings.TrimSpace(id) == "" {
		return "", session, releaseSession, err
	}
	key, ok := sessionPrefixFromComponentID(id)
	if !ok {
		key = id
	}
	return key, session, releaseSession, nil
}

func sessionFromCOMTargetOnThread(state *comSTAState, target interface{}, disp *ole.IDispatch) (string, *ole.IDispatch, bool, error) {
	locator, _ := target.(*ComLocator)
	if locator == nil {
		return sessionKeyFromDispatch(disp)
	}
	sessionKey := strings.TrimSpace(locator.sessionKey())
	if sessionKey == "" {
		if execution := locator.ExecutionContext(); execution != nil && execution.scopeID() != "" {
			return "", nil, false, nil
		}
		return sessionKeyFromDispatch(disp)
	}
	sessionLocator := NewComLocatorByIDWithContext("/app/"+sessionKey, locator.ExecutionContext())
	session, err := sessionLocator.resolveOnCOMThread(state)
	if err != nil {
		return sessionKey, nil, false, err
	}
	return sessionKey, session, true, nil
}

func sessionKeyFromCOMTargetOnThread(state *comSTAState, target interface{}, disp *ole.IDispatch) (string, error) {
	if locator, ok := target.(*ComLocator); ok && locator != nil {
		if sessionKey := strings.TrimSpace(locator.sessionKey()); sessionKey != "" {
			return sessionKey, nil
		}
		if execution := locator.ExecutionContext(); execution != nil && execution.scopeID() != "" {
			return "", nil
		}
	}
	sessionKey, session, releaseSession, err := sessionKeyFromDispatch(disp)
	if releaseSession && session != nil {
		session.Release()
	}
	return sessionKey, err
}

func checkSessionBusyOnCOMThread(session *ole.IDispatch) (bool, error) {
	busyVar, err := oleutil.GetProperty(session, "Busy")
	if err != nil {
		return false, fmt.Errorf("check SAP GUI session Busy: %w", err)
	}
	if busyVar == nil {
		return false, fmt.Errorf("check SAP GUI session Busy: nil VARIANT")
	}
	defer busyVar.Clear()
	busy, err := variantToBool(busyVar)
	if err != nil {
		return false, fmt.Errorf("check SAP GUI session Busy: %w", err)
	}
	return busy, nil
}
