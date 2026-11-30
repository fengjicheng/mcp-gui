package handle

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"sap-gui-mcp/utils"
)

func (s *Server) preflightWorkerDispatch(ctx context.Context, role string, req pipeWorkerRequest, lifecycleEpoch uint64) *pipeWorkerCallResult {
	if req.SessionID == "" || sessionWorkerGateBypass(role, req) {
		return nil
	}
	probeCall, probeErr := defaultPipeWorkerManager.CallIdleSessionBusyProbe(ctx, req.SessionID)
	probeWaitState := strings.TrimSpace(probeCall.Response.WaitState)
	if probeErr != nil || !probeCall.Response.Success || probeWaitState != "busy_false" {
		if probeWaitState == "" {
			probeWaitState = "busy_probe_failed"
		}
		probeErrorCode := firstNonEmpty(probeCall.Response.ErrorCode, probeWaitState)
		message := strings.TrimSpace(probeCall.Response.Message)
		if probeErr != nil {
			message = fmt.Sprintf("SAP GUI session Busy state could not be verified; the target worker action was not executed: %v", probeErr)
		}
		if message == "" {
			message = "SAP GUI session Busy state could not be verified; the target worker action was not executed."
		}
		s.sessionManager.markWorkerDispatchNotAccepted(req.SessionID, role, req, lifecycleEpoch, probeWaitState, probeErrorCode, message)
		s.sessionManager.recordWorkerBusyProbe(req.SessionID, "dispatch-busy-preflight", probeCall, probeErr)
		state := s.sessionManager.sessionStateSnapshot(req.SessionID)
		extra := cloneMap(probeCall.Response.Data)
		if extra == nil {
			extra = map[string]interface{}{}
		}
		extra["hint"] = "Use check_gui_busy scope=all_sessions or session_manage action=list, then operate a verified debugger session if one is reported. Do not retry an old pending session."
		blocked := pipeWorkerPreflightBlockedCall(role, req.SessionID, probeWaitState, probeErrorCode, message, state, extra)
		return &blocked
	}
	if block := s.sessionManager.recordDispatchEvidenceBefore(req.SessionID, req, probeCall); block != nil {
		defaultPipeWorkerManager.terminalCloseSession(req.SessionID, time.Now(), probeCall.PID, "", block.ErrorCode, errors.New(block.Message))
		blocked := pipeWorkerPreflightBlockedCall(role, req.SessionID, block.WaitState, block.ErrorCode, block.Message, block.State, nil)
		return &blocked
	}
	return nil
}

type workerDispatchBusyVerification struct {
	server           *Server
	worker           *managedPipeWorker
	request          pipeWorkerRequest
	successor        *pipePendingSuccessor
	finalDone        chan struct{}
	registrationDone chan struct{}
	generation       uint64
	timeout          time.Duration
}

func (s *Server) prepareWorkerDispatchBusyVerification(sessionID string, worker *managedPipeWorker) *workerDispatchBusyVerification {
	timeout := pipeWorkerBusyProbeDeadline()
	req := pipeWorkerRequest{
		Version:    pipeWorkerVersion,
		RequestID:  newPipeRequestID(),
		Kind:       "call",
		Tool:       "session",
		Action:     "busy",
		SessionID:  sessionID,
		DeadlineMS: int(timeout.Milliseconds()),
	}
	verification := &workerDispatchBusyVerification{
		server:           s,
		worker:           worker,
		request:          req,
		finalDone:        make(chan struct{}),
		registrationDone: make(chan struct{}),
		timeout:          timeout,
	}
	verification.successor = &pipePendingSuccessor{
		request: req,
		entry: &pipePendingEntry{
			request:            req,
			result:             make(chan pipeWorkerCallResult, 1),
			dispatchAcceptedCh: make(chan struct{}),
			onFinal: func(call pipeWorkerCallResult, finalErr error, foregroundTimedOut bool) {
				installed, consumed := verification.successorState()
				if installed || consumed {
					<-verification.registrationDone
				}
				reservation, reserved := s.sessionManager.completeWorkerBusyVerification(sessionID, "dispatch-final-busy-verification", req.RequestID, verification.generation, call, finalErr)
				close(verification.finalDone)
				if reserved {
					go executeDebuggerCandidateVerification(reservation)
				}
			},
		},
	}
	return verification
}

func (v *workerDispatchBusyVerification) transportSuccessor() *pipePendingSuccessor {
	if v == nil {
		return nil
	}
	return v.successor
}

func (v *workerDispatchBusyVerification) successorState() (installed bool, consumed bool) {
	if v == nil || v.worker == nil || v.successor == nil || v.successor.entry == nil {
		return false, false
	}
	entry := v.successor.entry
	if entry.request.RequestID != v.successor.request.RequestID {
		return false, false
	}
	v.worker.pendingMu.Lock()
	defer v.worker.pendingMu.Unlock()
	return v.worker.inflight == entry && !entry.completed, entry.completed
}

func (v *workerDispatchBusyVerification) start() {
	go func() {
		timer := time.NewTimer(v.timeout)
		defer timer.Stop()
		select {
		case <-v.finalDone:
		case <-timer.C:
			if v.worker.retireForegroundTimeout(v.successor.entry, context.DeadlineExceeded) {
				v.server.sessionManager.markWorkerBusyVerificationForegroundTimeout(v.request.SessionID, "dispatch-final-busy-verification", v.request.RequestID, v.generation)
			}
		}
	}()
}

const busyProbeTransportMargin = time.Second

func pipeWorkerBusyProbeDeadline() time.Duration {
	return utils.COMTaskTimeout() + busyProbeTransportMargin
}

// CallIdleSessionBusyProbe schedules a Busy probe only when the target worker
// has no inflight request. This prevents a pending action from receiving a
// concurrent probe while still allowing a fresh worker to be started.
func (m *pipeWorkerManager) CallIdleSessionBusyProbe(ctx context.Context, sessionID string) (pipeWorkerCallResult, error) {
	return m.callIdleSessionBusyProbe(ctx, sessionID, newPipeRequestID())
}

func (m *pipeWorkerManager) callIdleSessionBusyProbe(ctx context.Context, sessionID, requestID string) (pipeWorkerCallResult, error) {
	sessionID = canonicalSessionIDInput(sessionID)
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		return pipeWorkerCallResult{}, fmt.Errorf("Busy probe request_id is required")
	}
	deadline := pipeWorkerBusyProbeDeadline()
	probeCtx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	worker, err := m.StartWorker(probeCtx, sessionID)
	if err != nil {
		return pipeWorkerCallResult{}, err
	}
	if worker.IsPending() {
		return pipeWorkerCallResult{}, errPipeWorkerPending
	}
	req := pipeWorkerRequest{
		Version:    pipeWorkerVersion,
		RequestID:  requestID,
		Kind:       "call",
		Tool:       "session",
		Action:     "busy",
		SessionID:  sessionID,
		DeadlineMS: int(deadline.Milliseconds()),
	}
	call, err := worker.call(probeCtx, req)
	if err == nil && call.Response.WaitState == "worker_pending" {
		return call, errPipeWorkerPending
	}
	return call, err
}

// CallIdleSessionDebuggerVerification runs the Busy-first identity action only
// when the candidate's persistent worker has no inflight request.
func (m *pipeWorkerManager) CallIdleSessionDebuggerVerification(ctx context.Context, sessionID string) (pipeWorkerCallResult, error) {
	sessionID = canonicalSessionIDInput(sessionID)
	deadline := pipeWorkerBusyProbeDeadline()
	verifyCtx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	worker, err := m.StartWorker(verifyCtx, sessionID)
	if err != nil {
		return pipeWorkerCallResult{}, err
	}
	req := pipeWorkerRequest{
		Version:    pipeWorkerVersion,
		RequestID:  newPipeRequestID(),
		Kind:       "call",
		Tool:       "session",
		Action:     "verify_debugger_session",
		SessionID:  sessionID,
		DeadlineMS: int(deadline.Milliseconds()),
	}
	call, err := worker.call(verifyCtx, req)
	if err == nil && call.Response.WaitState == "worker_pending" {
		return call, errPipeWorkerPending
	}
	return call, err
}

func executeDebuggerCandidateVerification(reservation debuggerCandidateVerificationReservation) {
	if !reservation.valid() {
		return
	}
	call, err := defaultPipeWorkerManager.CallIdleSessionDebuggerVerification(context.Background(), reservation.sessionID)
	defaultSessionManager.completeDebuggerCandidateVerification(reservation, call, err)
}

func workerBusyVerificationProvedIdle(call pipeWorkerCallResult, err error) bool {
	if err != nil || !call.Response.Success {
		return false
	}
	busyKnown, busyKnownOK := boolFromMap(call.Response.Data, "busy_known")
	busy, busyOK := boolFromMap(call.Response.Data, "busy")
	return busyKnownOK && busyKnown && busyOK && !busy
}
