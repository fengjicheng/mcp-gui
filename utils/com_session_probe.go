//go:build windows

package utils

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const (
	SessionProbePhaseResolveSession = "resolve_session"
	SessionProbePhaseReadBusy       = "read_busy"
	SessionProbePhaseReadIdentity   = "read_identity"
)

// SessionBusyProbe is the pure-data result of a single session Busy probe.
type SessionBusyProbe struct {
	SessionID string
	Busy      bool
	BusyKnown bool
	Phase     string
}

// IdleSessionIdentity contains identity fields that are safe to read only
// after the target session has returned Busy=false.
type IdleSessionIdentity struct {
	SessionBusyProbe
	WindowID        string
	Program         string
	Transaction     string
	ScreenNumber    int
	RoundTrips      int
	SessionNumber   int
	SystemSessionID string
}

// GetSessionID returns the SessionID for probe error wrapping.
func (p *SessionBusyProbe) GetSessionID() string {
	return p.SessionID
}

// SetPhase updates the Phase field for probe error wrapping.
func (p *SessionBusyProbe) SetPhase(phase string) {
	p.Phase = phase
}

// SessionProbePhaseError identifies the COM phase that failed without losing
// the underlying error.
type SessionProbePhaseError struct {
	SessionID string
	Phase     string
	Err       error
}

func (e *SessionProbePhaseError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("SAP GUI session probe %s failed for %s: %v", e.Phase, e.SessionID, e.Err)
}

func (e *SessionProbePhaseError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// ProbeSessionBusyByID resolves the target session once and reads only Busy in
// the same STA task. It deliberately bypasses the generic component resolver
// and Busy guard so no other session property is touched before Busy.
func ProbeSessionBusyByID(execution *ComExecutionContext, sessionID string) (SessionBusyProbe, error) {
	probe := SessionBusyProbe{SessionID: canonicalProbeSessionID(sessionID)}
	if probe.SessionID == "" {
		probe.Phase = SessionProbePhaseResolveSession
		return probe, &SessionProbePhaseError{
			SessionID: probe.SessionID,
			Phase:     SessionProbePhaseResolveSession,
			Err:       fmt.Errorf("session id is empty"),
		}
	}

	var activePhase atomic.Int32
	activePhase.Store(1)
	result, err := runInSTAWithExecutionContext(GetComManager().executor, execution, "ProbeSessionBusyByID", func(state *comSTAState) (SessionBusyProbe, error) {
		taskProbe := probe
		session, err := resolveProbeSessionOnSTA(state, taskProbe.SessionID)
		if err != nil {
			taskProbe.Phase = SessionProbePhaseResolveSession
			return taskProbe, &SessionProbePhaseError{SessionID: taskProbe.SessionID, Phase: taskProbe.Phase, Err: err}
		}
		defer session.Release()

		activePhase.Store(2)
		busy, err := readProbeBusyOnSTA(session)
		if err != nil {
			taskProbe.Phase = SessionProbePhaseReadBusy
			return taskProbe, &SessionProbePhaseError{SessionID: taskProbe.SessionID, Phase: taskProbe.Phase, Err: err}
		}
		taskProbe.Busy = busy
		taskProbe.BusyKnown = true
		taskProbe.Phase = SessionProbePhaseReadBusy
		return taskProbe, nil
	})
	if err == nil {
		return result, nil
	}
	wrapped, wrappedErr := wrapProbeError(&result, &probe, err, &activePhase)
	return *wrapped, wrappedErr
}

// ReadIdleSessionIdentityByID resolves the target session once, reads Busy
// first, and reads identity fields only when Busy=false.
func ReadIdleSessionIdentityByID(execution *ComExecutionContext, sessionID string) (IdleSessionIdentity, error) {
	identity := IdleSessionIdentity{
		SessionBusyProbe: SessionBusyProbe{SessionID: canonicalProbeSessionID(sessionID)},
	}
	if identity.SessionID == "" {
		identity.Phase = SessionProbePhaseResolveSession
		return identity, &SessionProbePhaseError{
			SessionID: identity.SessionID,
			Phase:     SessionProbePhaseResolveSession,
			Err:       fmt.Errorf("session id is empty"),
		}
	}

	var activePhase atomic.Int32
	activePhase.Store(1)
	result, err := runInSTAWithExecutionContext(GetComManager().executor, execution, "ReadIdleSessionIdentityByID", func(state *comSTAState) (IdleSessionIdentity, error) {
		taskIdentity := identity
		session, err := resolveProbeSessionOnSTA(state, taskIdentity.SessionID)
		if err != nil {
			taskIdentity.Phase = SessionProbePhaseResolveSession
			return taskIdentity, &SessionProbePhaseError{SessionID: taskIdentity.SessionID, Phase: taskIdentity.Phase, Err: err}
		}
		defer session.Release()

		activePhase.Store(2)
		busy, err := readProbeBusyOnSTA(session)
		if err != nil {
			taskIdentity.Phase = SessionProbePhaseReadBusy
			return taskIdentity, &SessionProbePhaseError{SessionID: taskIdentity.SessionID, Phase: taskIdentity.Phase, Err: err}
		}
		taskIdentity.Busy = busy
		taskIdentity.BusyKnown = true
		taskIdentity.Phase = SessionProbePhaseReadBusy
		if busy {
			return taskIdentity, nil
		}

		activePhase.Store(3)
		if err := readIdleSessionIdentityOnSTA(session, &taskIdentity); err != nil {
			taskIdentity.Phase = SessionProbePhaseReadIdentity
			return taskIdentity, &SessionProbePhaseError{SessionID: taskIdentity.SessionID, Phase: taskIdentity.Phase, Err: err}
		}
		taskIdentity.Phase = SessionProbePhaseReadIdentity
		return taskIdentity, nil
	})
	if err == nil {
		return result, nil
	}
	wrapped, wrappedErr := wrapProbeError(&result, &identity, err, &activePhase)
	return *wrapped, wrappedErr
}

// wrapProbeError 是泛型辅助：处理探针的错误尾巴与 activePhase 管道。
// T 必须有嵌入的 SessionBusyProbe（提供 .SessionID）和 .Phase 字段。
func wrapProbeError[T interface {
	GetSessionID() string
	SetPhase(string)
}](result, fallback T, err error, activePhase *atomic.Int32) (T, error) {
	var phaseErr *SessionProbePhaseError
	if errors.As(err, &phaseErr) {
		if result.GetSessionID() == "" {
			result = fallback
		}
		result.SetPhase(phaseErr.Phase)
		return result, err
	}
	if result.GetSessionID() == "" {
		result = fallback
	}
	phase := probePhaseName(activePhase.Load())
	result.SetPhase(phase)
	return result, &SessionProbePhaseError{SessionID: result.GetSessionID(), Phase: phase, Err: err}
}

func probePhaseName(phase int32) string {
	switch phase {
	case 2:
		return SessionProbePhaseReadBusy
	case 3:
		return SessionProbePhaseReadIdentity
	default:
		return SessionProbePhaseResolveSession
	}
}

func canonicalProbeSessionID(sessionID string) string {
	sessionID = strings.TrimSpace(sessionID)
	sessionID = strings.TrimPrefix(sessionID, "/app/")
	return sessionID
}

func resolveProbeSessionOnSTA(state *comSTAState, sessionID string) (*ole.IDispatch, error) {
	manager := GetComManager()
	engine, err := manager.executor.scriptingEngineOnState(state)
	if err != nil {
		return nil, fmt.Errorf("get ScriptingEngine: %w", err)
	}
	result, err := oleutil.CallMethod(engine, "FindById", "/app/"+sessionID)
	if err != nil {
		return nil, fmt.Errorf("FindById session: %w", err)
	}
	session := detachDispatch(result)
	if session == nil {
		return nil, fmt.Errorf("FindById session returned nil dispatch")
	}
	return session, nil
}

func readProbeBusyOnSTA(session *ole.IDispatch) (bool, error) {
	result, err := oleutil.GetProperty(session, "Busy")
	if err != nil {
		return false, fmt.Errorf("read Busy: %w", err)
	}
	if result != nil {
		defer result.Clear()
	}
	busy, err := variantToBool(result)
	if err != nil {
		return false, fmt.Errorf("convert Busy: %w", err)
	}
	return busy, nil
}

func readIdleSessionIdentityOnSTA(session *ole.IDispatch, identity *IdleSessionIdentity) error {
	windowResult, err := oleutil.CallMethod(session, "FindById", "wnd[0]")
	if err != nil {
		return fmt.Errorf("resolve wnd[0]: %w", err)
	}
	window := detachDispatch(windowResult)
	if window == nil {
		return fmt.Errorf("resolve wnd[0]: nil dispatch")
	}
	window.Release()
	identity.WindowID = "wnd[0]"

	infoResult, err := oleutil.GetProperty(session, "Info")
	if err != nil {
		return fmt.Errorf("read Info: %w", err)
	}
	info := detachDispatch(infoResult)
	if info == nil {
		return fmt.Errorf("read Info: nil dispatch")
	}
	defer info.Release()

	if identity.Program, err = rawPropertyString(info, "Program"); err != nil {
		return fmt.Errorf("read Program: %w", err)
	}
	if identity.Transaction, err = rawPropertyString(info, "Transaction"); err != nil {
		return fmt.Errorf("read Transaction: %w", err)
	}
	screenNumber, err := readInt32PropertyOnSTA(info, "ScreenNumber")
	if err != nil {
		return err
	}
	identity.ScreenNumber = int(screenNumber)
	roundTrips, err := readInt32PropertyOnSTA(info, "RoundTrips")
	if err != nil {
		return err
	}
	identity.RoundTrips = int(roundTrips)
	sessionNumber, err := readInt32PropertyOnSTA(info, "SessionNumber")
	if err != nil {
		return err
	}
	identity.SessionNumber = int(sessionNumber)
	if identity.SystemSessionID, err = rawPropertyString(info, "SystemSessionId"); err != nil {
		return fmt.Errorf("read SystemSessionId: %w", err)
	}
	return nil
}

func readInt32PropertyOnSTA(dispatch *ole.IDispatch, property string) (int32, error) {
	result, err := oleutil.GetProperty(dispatch, property)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", property, err)
	}
	if result != nil {
		defer result.Clear()
	}
	value, err := variantToInt32(result)
	if err != nil {
		return 0, fmt.Errorf("convert %s: %w", property, err)
	}
	return value, nil
}
