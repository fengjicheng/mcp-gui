package handle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) callReadWorker(ctx context.Context, request mcp.CallToolRequest, role, tool, action string, payload map[string]interface{}) (*mcp.CallToolResult, error) {
	sessionID := canonicalSessionIDInput(requestSessionID(request))
	if sessionID == "" && !readWorkerAllowsEmptySession(tool, action) {
		return ErrorResponse("session_id is required")
	}
	if payload == nil {
		payload = map[string]interface{}{}
	}
	timeout := pipeWorkerRequestTimeout()
	if role == "session-busy" {
		timeout = pipeWorkerBusyProbeDeadline()
	}
	// session-list 是轻量枚举；调试模式下 COM 轮询会阻塞，缩短到 10s 让 watcher 兜底尽快介入
	// （正常模式 COM 枚举 <1s，10s 足够）。
	if role == "session-list" {
		timeout = 10 * time.Second
	}
	req := pipeWorkerRequest{
		Tool:       tool,
		Action:     action,
		Payload:    payload,
		RequestID:  newPipeRequestID(),
		DeadlineMS: int(timeout.Milliseconds()),
	}
	dispatchCtx := ctx
	cancelDispatch := func() {}
	if tool == "session" && action == "create" {
		dispatchCtx, cancelDispatch = context.WithTimeout(ctx, timeout)
	}
	defer cancelDispatch()
	call, err := s.callPipeWorker(dispatchCtx, role, sessionID, req, timeout)
	worker := pipeWorkerResultMap(call, role, sessionID)
	var transitionOutcome sessionTransitionOutcome
	transitionKnown := false
	if tool == "session" && action == "create" {
		transitionOutcome, transitionKnown = s.sessionManager.waitTransitionOutcome(dispatchCtx, req.RequestID)
	}
	emptySessionLogin := sessionID == "" && tool == "session" && action == "login"
	if err != nil && emptySessionLogin && strings.TrimSpace(call.Response.RequestID) != "" && call.Response.Data != nil {
		// session/login intentionally starts without a session key. Preserve the
		// terminal completion's explicit dispatch verdict instead of degrading it
		// to the generic failed-before-dispatch response.
		err = nil
	}
	if err != nil {
		waitState := "worker_dispatch_failed"
		errorCode := "pipe_worker_failed"
		message := fmt.Sprintf("Pipe worker read failed: %v", err)
		stateSessionID := sessionID
		if transitionKnown {
			switch transitionOutcome.State {
			case transitionStateResolved:
				stateSessionID = transitionOutcome.ResultSessionID
			case transitionStateUnresolved:
				stateSessionID = ""
			}
		}
		var state map[string]interface{}
		if stateSessionID != "" {
			state = s.sessionManager.sessionStateSnapshot(stateSessionID)
		}
		var block *sessionDispatchBlock
		unsafeUntilVerified := stateFieldBool(state, "unsafe_until_verified", "true")
		sessionBlocked := errors.As(err, &block) || stateFieldBool(state, "transport_state", transportStateOccupied, transportStatePending) || unsafeUntilVerified
		if pipeWorkerTimedOut(err) {
			waitState = "worker_timeout"
			errorCode = "worker_timeout"
			message = "Pipe worker foreground wait timed out. The read result is unavailable; wait for final completion and verify SAP GUI Busy state before continuing."
		}
		if role == "session-busy" {
			waitState = "session_not_safe_to_dispatch"
			errorCode = "session_not_safe_to_dispatch"
			sessionBlocked = true
		}
		if sessionBlocked {
			message = "The target SAP session is not safe to operate now. Wait briefly or choose an available session."
		}
		result := map[string]interface{}{
			"success":                    false,
			"dispatch_method":            "pipe_worker",
			"wait_state":                 waitState,
			"error_code":                 errorCode,
			"worker":                     worker,
			"message":                    message,
			"blocked_by_session_manager": sessionBlocked,
			"exclusive_detected":         unsafeUntilVerified,
			"session_state":              state,
			"last_worker_role":           firstStringField(state, "last_worker_role"),
			"last_worker_error":          firstStringField(state, "last_worker_error"),
		}
		if emptySessionLogin {
			result["dispatch_accepted"] = false
			result["action_result_unknown"] = false
		}
		if transitionKnown {
			applySessionTransitionOutcome(result, sessionID, transitionOutcome)
		}
		enrichSessionStateFields(result, state)
		return JSONResponse(result)
	}
	data := call.Response.Data
	if data == nil {
		data = map[string]interface{}{}
	}
	data["success"] = call.Response.Success
	data["dispatch_method"] = "pipe_worker"
	data["worker"] = worker
	if call.Response.WaitState != "" {
		data["wait_state"] = call.Response.WaitState
	}
	if call.Response.ErrorCode != "" {
		data["error_code"] = call.Response.ErrorCode
	}
	if call.Response.Message != "" {
		data["message"] = call.Response.Message
	}
	if transitionKnown {
		applySessionTransitionOutcome(data, sessionID, transitionOutcome)
	}
	stateSessionID := sessionID
	if transitionKnown && transitionOutcome.State == transitionStateResolved {
		stateSessionID = transitionOutcome.ResultSessionID
	}
	if stateSessionID != "" && (!transitionKnown || transitionOutcome.State == transitionStateResolved) {
		state := s.sessionManager.sessionStateSnapshot(stateSessionID)
		data["session_state"] = state
		enrichSessionStateFields(data, state)
	}
	s.enrichReadWorkerResponse(role, data)
	return JSONResponse(data)
}

func (s *Server) callPipeWorker(ctx context.Context, role, sessionID string, req pipeWorkerRequest, timeout time.Duration) (pipeWorkerCallResult, error) {
	if req.Version == 0 {
		req.Version = pipeWorkerVersion
	}
	req.Kind = "call"
	if req.RequestID == "" {
		req.RequestID = newPipeRequestID()
	}
	req.SessionID = canonicalSessionIDInput(firstNonEmpty(req.SessionID, sessionID))
	if req.DeadlineMS <= 0 && timeout > 0 {
		req.DeadlineMS = int(timeout.Milliseconds())
	}

	block, lifecycleEpoch := s.sessionManager.beginWorkerDispatch(ctx, req.SessionID, role, req)
	if block != nil {
		return pipeWorkerCallResult{}, block
	}
	if blocked := s.preflightWorkerDispatch(ctx, role, req, lifecycleEpoch); blocked != nil {
		return *blocked, nil
	}
	// Busy=false was proved by the idle target worker; dispatch the requested action.
	finalDone := make(chan struct{})
	finalization := &workerDispatchFinalization{
		server:         s,
		req:            req,
		role:           role,
		lifecycleEpoch: lifecycleEpoch,
		finalDone:      finalDone,
	}
	onFinal := finalization.finish
	call, err, ownsFinal, debuggerHandoff := s.callPipeWorkerWithFinalCallback(ctx, req, timeout, onFinal)
	if call.Response.Data == nil {
		call.Response.Data = map[string]interface{}{}
	}
	intent := classifyExecutionIntent(role, req)
	call.Response.Data["execution_intent"] = intent
	if requestSessionTransitionType(req) != "" {
		call.Response.Data["expectation_kind"] = expectationKindRequested
	}
	if transition := s.sessionManager.transitionExpectationSnapshot(req.RequestID); transition != nil {
		call.Response.Data["transition"] = transition
	}
	if debuggerHandoff != nil {
		call.Response = pipeWorkerDebuggerHandoffResponse(role, req, *debuggerHandoff, call)
		slog.Info("debugger handoff returned before source worker final completion",
			"request_id", req.RequestID,
			"source_session_id", req.SessionID,
			"debug_session_id", debuggerHandoff.ResultSessionID,
			"worker_pid", call.PID,
		)
		return call, nil
	}
	if !ownsFinal {
		message := strings.TrimSpace(call.Response.Message)
		if message == "" && err != nil {
			message = err.Error()
		}
		s.sessionManager.markWorkerDispatchNotAccepted(req.SessionID, role, req, lifecycleEpoch, call.Response.WaitState, call.Response.ErrorCode, message)
	} else if !pipeWorkerTimedOut(err) {
		<-finalDone
	}
	if err != nil && pipeWorkerTimedOut(err) {
		s.sessionManager.markWorkerDispatchForegroundTimeout(req.SessionID, role, req)
		state := s.sessionManager.sessionStateSnapshot(req.SessionID)
		call.Response = pipeWorkerTimeoutResponse(role, req, state, call)

		// 判断是否为写操作（有副作用的操作）
		isWriteOp := writeOpPolicy(role, req)

		if isWriteOp {
			// 写操作前台超时只标记 unsafe，pending 由 final callback 收口。
			slog.Warn("write_operation_timeout_session_marked_unsafe",
				"request_id", req.RequestID,
				"role", role,
				"tool", req.Tool,
				"action", req.Action,
				"session_id", req.SessionID,
			)
		} else {
			// 读操作超时：保留 worker pending，等待 final response。
			slog.Info("read_operation_timeout",
				"request_id", req.RequestID,
				"role", role,
				"tool", req.Tool,
				"action", req.Action,
				"session_id", req.SessionID,
			)
		}

		slog.Warn("pipe_worker_timeout_result",
			"request_id", req.RequestID,
			"role", role,
			"tool", req.Tool,
			"action", req.Action,
			"session_id", req.SessionID,
			"wait_state", call.Response.WaitState,
			"timeout_ms", req.DeadlineMS,
			"dispatch_accepted", call.Started,
			"is_write_operation", isWriteOp,
		)
		return call, nil
	}
	return call, err
}

func (s *Server) callPipeWorkerWithFinalCallback(ctx context.Context, req pipeWorkerRequest, timeout time.Duration, onFinal func(*managedPipeWorker, pipeWorkerCallResult, error, bool, *workerDispatchBusyVerification)) (pipeWorkerCallResult, error, bool, *sessionTransitionOutcome) {
	if timeout < 0 {
		timeout = pipeWorkerRequestTimeout()
	}
	req.IsWriteOp = writeOpPolicy("", req)
	worker, err := defaultPipeWorkerManager.StartWorker(ctx, req.SessionID)
	if err != nil {
		return pipeWorkerCallResult{}, err, false, nil
	}
	s.sessionManager.markWorkerDispatchStarted(req.SessionID, req.RequestID, worker.pid)
	var busyVerification *workerDispatchBusyVerification
	if req.IsWriteOp {
		busyVerification = s.prepareWorkerDispatchBusyVerification(req.SessionID, worker)
	}
	callCtx := ctx
	var cancel context.CancelFunc
	if timeout > 0 {
		callCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	if deadline, ok := callCtx.Deadline(); ok {
		req.DeadlineUnixMS = deadline.UnixMilli()
	}
	result, err, ownsFinal, debuggerHandoff := worker.callWithFinalCallback(callCtx, req, func(call pipeWorkerCallResult, finalErr error, foregroundTimedOut bool) {
		onFinal(worker, call, finalErr, foregroundTimedOut, busyVerification)
	}, busyVerification.transportSuccessor(), s.sessionManager.debuggerHandoffWaiter(req.RequestID), func() {
		if !s.sessionManager.markTransitionDispatchStarted(req) {
			slog.Error("session transition expectation missing after pipe dispatch accepted",
				"request_id", req.RequestID,
				"session_id", req.SessionID,
				"tool", req.Tool,
				"action", req.Action,
			)
		}
	})
	return result, err, ownsFinal, debuggerHandoff
}

func (w *managedPipeWorker) foregroundTimeoutResult(result pipeWorkerCallResult, req pipeWorkerRequest, err error) (pipeWorkerCallResult, error) {
	result.Output = strings.TrimSpace(w.output.String())
	return result, &pipeWorkerTimeoutError{
		Err:       err,
		Timeout:   time.Duration(req.DeadlineMS) * time.Millisecond,
		RequestID: req.RequestID,
	}
}

func (w *managedPipeWorker) callWithFinalCallback(ctx context.Context, req pipeWorkerRequest, onFinal func(pipeWorkerCallResult, error, bool), successor *pipePendingSuccessor, debuggerHandoff <-chan sessionTransitionOutcome, onDispatchAccepted func()) (pipeWorkerCallResult, error, bool, *sessionTransitionOutcome) {
	entry, result, err := w.tryBeginRequest(req, onFinal, successor, onDispatchAccepted)
	if errors.Is(err, errPipeWorkerPending) {
		result.Started = false
		return result, nil, false, nil
	}
	if err != nil {
		result.Started = false
		return result, err, false, nil
	}
	if err := w.sendRequest(ctx, entry); err != nil {
		w.terminalClose("pipe_send_failed", err)
		result = <-entry.result
		return result, entry.finalErr, true, nil
	}
	for {
		select {
		case result = <-entry.result:
			result, err = w.logCallResult(req, result, entry.finalErr)
			if debuggerHandoff != nil {
				if handoff, terminal := pollDebuggerHandoff(debuggerHandoff); terminal {
					if handoff != nil {
						return result, nil, true, handoff
					}
					return result, err, true, nil
				}
				select {
				case handoff, ok := <-debuggerHandoff:
					if ok {
						return result, nil, true, &handoff
					}
				case <-ctx.Done():
					if handoff, _ := pollDebuggerHandoff(debuggerHandoff); handoff != nil {
						return result, nil, true, handoff
					}
				}
			}
			return result, err, true, nil
		case handoff, ok := <-debuggerHandoff:
			if !ok {
				debuggerHandoff = nil
				continue
			}
			result.Output = strings.TrimSpace(w.output.String())
			return result, nil, true, &handoff
		case <-ctx.Done():
			if handoff, terminal := pollDebuggerHandoff(debuggerHandoff); handoff != nil {
				return result, nil, true, handoff
			} else if terminal {
				debuggerHandoff = nil
			}
			if !w.markForegroundTimedOut(entry) {
				result = <-entry.result
				result, err = w.logCallResult(req, result, entry.finalErr)
				if handoff, _ := pollDebuggerHandoff(debuggerHandoff); handoff != nil {
					return result, nil, true, handoff
				}
				return result, err, true, nil
			}
			select {
			case result = <-entry.result:
				result, err = w.logCallResult(req, result, entry.finalErr)
				if handoff, _ := pollDebuggerHandoff(debuggerHandoff); handoff != nil {
					return result, nil, true, handoff
				}
				return result, err, true, nil
			default:
			}
			if handoff, _ := pollDebuggerHandoff(debuggerHandoff); handoff != nil {
				return result, nil, true, handoff
			}
			result, err = w.foregroundTimeoutResult(result, req, ctx.Err())
			return result, err, true, nil
		}
	}
}

func pollDebuggerHandoff(ch <-chan sessionTransitionOutcome) (*sessionTransitionOutcome, bool) {
	if ch == nil {
		return nil, false
	}
	select {
	case handoff, ok := <-ch:
		if !ok {
			return nil, true
		}
		return &handoff, true
	default:
		return nil, false
	}
}

type workerDispatchFinalization struct {
	server         *Server
	req            pipeWorkerRequest
	role           string
	lifecycleEpoch uint64
	finalDone      chan struct{}
}

func (f *workerDispatchFinalization) finish(
	worker *managedPipeWorker,
	finalCall pipeWorkerCallResult,
	finalErr error,
	foregroundTimedOut bool,
	busyVerification *workerDispatchBusyVerification,
) {
	successorInstalled := false
	successorConsumed := false
	if busyVerification != nil {
		successorInstalled, successorConsumed = busyVerification.successorState()
	}
	busyProbeCleanupFailed := false
	discardSuccessor := false
	if successorInstalled || successorConsumed {
		busyVerification.generation = f.server.sessionManager.beginWorkerBusyVerification(f.req.SessionID, busyVerification.request.RequestID)
		if busyVerification.generation == 0 && successorInstalled {
			discardSuccessor = true
		}
	}
	if busyVerification != nil {
		close(busyVerification.registrationDone)
	}
	if discardSuccessor {
		discardErr := errors.New("busy probe generation exhausted before successor dispatch")
		discardCall := pipeWorkerCallResult{
			PID:    worker.pid,
			Output: strings.TrimSpace(worker.output.String()),
			Response: pipeWorkerResponse{
				Version:   pipeWorkerVersion,
				Kind:      "response",
				RequestID: busyVerification.request.RequestID,
				Success:   false,
				WaitState: "busy_probe_generation_exhausted",
				ErrorCode: "busy_probe_generation_exhausted",
				Message:   discardErr.Error(),
				Data: map[string]interface{}{
					"action_result_unknown": false,
					"dispatch_accepted":     false,
				},
				Worker: pipeWorkerInfo{PID: worker.pid, Role: worker.role, SessionID: worker.sessionID},
			},
		}
		if !worker.completeDiscardedPending(busyVerification.successor.entry, discardCall, discardErr) {
			_, consumed := busyVerification.successorState()
			successorConsumed = successorConsumed || consumed
			busyProbeCleanupFailed = !successorConsumed
		}
		successorInstalled = false
	}
	reservation, reserved := f.server.sessionManager.completeWorkerDispatch(f.req.SessionID, f.role, f.req, f.lifecycleEpoch, finalCall, finalErr, foregroundTimedOut)
	close(f.finalDone)
	if busyProbeCleanupFailed {
		go worker.terminalClose("busy_probe_generation_exhausted_cleanup_failed", errors.New("failed to discard unsent Busy probe successor after generation exhaustion"))
	}
	if successorInstalled {
		busyVerification.start()
	} else if !successorConsumed && reserved {
		go executeDebuggerCandidateVerification(reservation)
	}
}

func readWorkerAllowsEmptySession(tool, action string) bool {
	return tool == "session" && (action == "login" || action == "recover_existing")
}
