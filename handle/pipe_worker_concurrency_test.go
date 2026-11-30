//go:build windows

package handle

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSyncBufferRetainsBoundedTail(t *testing.T) {
	var output syncBuffer
	prefix := strings.Repeat("x", maxSyncBufferBytes+128)
	suffix := "worker-output-tail"
	if n, err := output.Write([]byte(prefix + suffix)); err != nil || n != len(prefix)+len(suffix) {
		t.Fatalf("Write() = (%d, %v), want (%d, nil)", n, err, len(prefix)+len(suffix))
	}
	got := output.String()
	if len(got) != maxSyncBufferBytes {
		t.Fatalf("buffered bytes = %d, want %d", len(got), maxSyncBufferBytes)
	}
	if !strings.HasSuffix(got, suffix) {
		t.Fatalf("buffered output does not retain the newest bytes: %q", got)
	}
}

func TestSyncBufferConcurrentReadWrite(t *testing.T) {
	var output syncBuffer
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_, _ = output.Write([]byte("0123456789"))
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = output.String()
		}
	}()
	wg.Wait()
}

func TestFinishPendingCompletionIsolatesResponseData(t *testing.T) {
	entry := &pipePendingEntry{
		result:             make(chan pipeWorkerCallResult, 1),
		dispatchAcceptedCh: make(chan struct{}),
	}
	entry.onFinal = func(call pipeWorkerCallResult, err error, foregroundTimedOut bool) {
		if err != nil || foregroundTimedOut {
			t.Errorf("onFinal() = (%v, %v), want (nil, false)", err, foregroundTimedOut)
		}
		if _, shared := call.Response.Data["caller"]; shared {
			t.Error("onFinal observed the caller's Response.Data mutation")
		}
		call.Response.Data["callback"] = true
	}
	finishPendingCompletion(entry, pipeWorkerCallResult{
		Response: pipeWorkerResponse{Data: map[string]interface{}{"worker": true}},
	}, nil, false, false, entry.onFinal)

	call := <-entry.result
	call.Response.Data["caller"] = true
	if _, leaked := call.Response.Data["callback"]; leaked {
		t.Error("caller observed the callback's Response.Data mutation")
	}
}

func TestDispatchEvidenceRejectionReleasesReservation(t *testing.T) {
	const sessionID = "con[0]/ses[0]"
	tests := []struct {
		name            string
		action          string
		data            map[string]interface{}
		wantWaitState   string
		wantExecution   string
		wantUnsafe      bool
		wantExpectation bool
	}{
		{
			name:            "incomplete identity",
			action:          "create",
			data:            map[string]interface{}{"busy": false},
			wantWaitState:   "session_identity_unverified",
			wantExecution:   executionStateCompleted,
			wantExpectation: true,
		},
		{
			name:            "mismatched identity",
			action:          "create",
			data:            map[string]interface{}{"system_session_id": "new-system-session", "session_number": 2},
			wantWaitState:   "session_identity_mismatch",
			wantExecution:   executionStateDispatchedUnknown,
			wantUnsafe:      true,
			wantExpectation: true,
		},
		{
			name:          "debugger handoff",
			action:        "control",
			data:          map[string]interface{}{"busy": false},
			wantWaitState: "session_identity_unverified",
			wantExecution: executionStateCompleted,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := newSessionManager()
			metadata := map[string]interface{}(nil)
			if tt.wantWaitState == "session_identity_mismatch" {
				metadata = map[string]interface{}{"system_session_id": "old-system-session", "session_number": 1}
			}
			manager.registerSession(sessionID, "test", metadata)
			req := pipeWorkerRequest{
				Version:   pipeWorkerVersion,
				RequestID: "request-" + tt.name,
				Kind:      "call",
				Tool:      "session",
				Action:    tt.action,
				SessionID: sessionID,
			}
			if tt.action == "control" {
				req.Tool = "debug"
			}
			block, epoch := manager.beginWorkerDispatch(context.Background(), sessionID, "test", req)
			if block != nil {
				t.Fatalf("beginWorkerDispatch() blocked: %v", block)
			}
			manager.mu.RLock()
			expectation := manager.transitionExpectations[req.RequestID]
			manager.mu.RUnlock()
			if expectation == nil {
				t.Fatal("transition expectation was not registered")
			}

			probe := pipeWorkerCallResult{Response: pipeWorkerResponse{
				Success:   true,
				WaitState: "busy_false",
				Data:      tt.data,
			}}
			block = manager.recordDispatchEvidenceBefore(sessionID, req, probe)
			if block == nil || block.WaitState != tt.wantWaitState {
				t.Fatalf("recordDispatchEvidenceBefore() = %#v, want wait state %q", block, tt.wantWaitState)
			}
			state := manager.sessionStateSnapshot(sessionID)
			if _, pending := state["pending"]; pending {
				t.Error("rejected preflight left a pending request")
			}
			if got := state["transport_state"]; got != transportStateIdle {
				t.Errorf("transport_state = %v, want %q", got, transportStateIdle)
			}
			if got := state["execution_state"]; got != tt.wantExecution {
				t.Errorf("execution_state = %v, want %q", got, tt.wantExecution)
			}
			if got := state["unsafe_until_verified"]; got != tt.wantUnsafe {
				t.Errorf("unsafe_until_verified = %v, want %v", got, tt.wantUnsafe)
			}
			manager.mu.RLock()
			_, leased := manager.connectionTransitionLeases[transitionConnection(sessionID)]
			remaining := manager.transitionExpectations[req.RequestID]
			manager.mu.RUnlock()
			if leased {
				t.Error("rejected preflight leaked its connection transition lease")
			}
			if (remaining != nil) != tt.wantExpectation {
				t.Errorf("transition expectation retained = %v, want %v", remaining != nil, tt.wantExpectation)
			}
			if tt.wantExpectation && remaining.State != transitionStateDispatchFailed {
				t.Errorf("transition state = %q, want %q", remaining.State, transitionStateDispatchFailed)
			}
			select {
			case <-expectation.leaseDone:
			default:
				t.Error("rejected preflight did not release transition waiters")
			}
			if epoch == 0 {
				t.Error("beginWorkerDispatch() returned a zero lifecycle epoch")
			}
		})
	}
}

func TestStartWorkerCoalescesConcurrentStarts(t *testing.T) {
	const callers = 32
	ready := make(chan struct{}, callers)
	results := make(chan *managedPipeWorker, callers)
	errorsCh := make(chan error, callers)
	started := make(chan struct{}, callers)
	var calls atomic.Int32
	release := make(chan struct{})
	manager := newPipeWorkerManager()
	manager.startWorker = func(ctx context.Context, sessionID string) (*managedPipeWorker, error) {
		calls.Add(1)
		started <- struct{}{}
		<-release
		return newTestManagedPipeWorker(sessionID), nil
	}
	for i := 0; i < callers; i++ {
		go func() {
			ready <- struct{}{}
			worker, err := manager.StartWorker(context.Background(), "con[0]/ses[0]")
			results <- worker
			errorsCh <- err
		}()
	}
	for i := 0; i < callers; i++ {
		<-ready
	}
	<-started
	time.Sleep(100 * time.Millisecond)
	close(release)

	var first *managedPipeWorker
	for i := 0; i < callers; i++ {
		if err := <-errorsCh; err != nil {
			t.Fatalf("StartWorker() error: %v", err)
		}
		worker := <-results
		if first == nil {
			first = worker
		} else if worker != first {
			t.Error("concurrent StartWorker() calls returned different workers")
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("worker starts = %d, want 1", got)
	}
}

func TestShutdownAllPreventsLaterWorkerStarts(t *testing.T) {
	var calls atomic.Int32
	manager := newPipeWorkerManager()
	manager.startWorker = func(ctx context.Context, sessionID string) (*managedPipeWorker, error) {
		calls.Add(1)
		return newTestManagedPipeWorker(sessionID), nil
	}
	manager.ShutdownAll()
	if _, err := manager.StartWorker(context.Background(), "con[0]/ses[0]"); !errors.Is(err, errPipeWorkerManagerClosed) {
		t.Fatalf("StartWorker() error = %v, want %v", err, errPipeWorkerManagerClosed)
	}
	if got := calls.Load(); got != 0 {
		t.Fatalf("worker starts after shutdown = %d, want 0", got)
	}
}

func TestShutdownAllWaitsForInProgressStart(t *testing.T) {
	started := make(chan *managedPipeWorker, 1)
	release := make(chan struct{})
	manager := newPipeWorkerManager()
	manager.startWorker = func(ctx context.Context, sessionID string) (*managedPipeWorker, error) {
		worker := newTestManagedPipeWorker(sessionID)
		started <- worker
		<-release
		return worker, nil
	}
	startDone := make(chan error, 1)
	go func() {
		_, err := manager.StartWorker(context.Background(), "con[0]/ses[0]")
		startDone <- err
	}()
	worker := <-started

	shutdownDone := make(chan struct{})
	go func() {
		manager.ShutdownAll()
		close(shutdownDone)
	}()
	deadline := time.Now().Add(time.Second)
	for {
		manager.mu.Lock()
		closed := manager.closed
		manager.mu.Unlock()
		if closed {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("ShutdownAll() did not close the manager")
		}
		time.Sleep(time.Millisecond)
	}
	select {
	case <-shutdownDone:
		t.Fatal("ShutdownAll() returned while a worker start was still in progress")
	default:
	}
	close(release)
	if err := <-startDone; !errors.Is(err, errPipeWorkerManagerClosed) {
		t.Fatalf("StartWorker() error = %v, want %v", err, errPipeWorkerManagerClosed)
	}
	select {
	case <-shutdownDone:
	case <-time.After(time.Second):
		t.Fatal("ShutdownAll() did not finish after the in-progress start settled")
	}
	select {
	case <-worker.terminalDone:
	case <-time.After(time.Second):
		t.Fatal("worker started during shutdown was not retired")
	}
}

func TestForegroundTimeoutRetiresWorkerAndCompletesWrite(t *testing.T) {
	worker := newTestManagedPipeWorker("con[0]/ses[0]")
	entry := &pipePendingEntry{
		request: pipeWorkerRequest{
			Version:   pipeWorkerVersion,
			RequestID: "write-request",
			Kind:      "call",
			Tool:      "component",
			Action:    "set_text",
			SessionID: worker.sessionID,
			IsWriteOp: true,
		},
		result:             make(chan pipeWorkerCallResult, 1),
		dispatchAcceptedCh: make(chan struct{}),
		dispatchAccepted:   true,
	}
	worker.inflight = entry
	if !worker.retireForegroundTimeout(entry, context.DeadlineExceeded) {
		t.Fatal("retireForegroundTimeout() rejected the inflight request")
	}
	select {
	case call := <-entry.result:
		if !call.Started {
			t.Error("terminal completion lost dispatch acceptance")
		}
		if got := call.Response.Data["action_result_unknown"]; got != true {
			t.Errorf("action_result_unknown = %v, want true", got)
		}
		if got := call.Response.Data["dispatch_accepted"]; got != true {
			t.Errorf("dispatch_accepted = %v, want true", got)
		}
	case <-time.After(time.Second):
		t.Fatal("foreground timeout left the write request pending")
	}
	if !entry.foregroundTimedOut {
		t.Error("terminal completion lost the foreground timeout marker")
	}
	if !worker.isClosed() {
		t.Error("foreground timeout did not close the worker")
	}
}

func TestStopBusyPollingJoinsLoop(t *testing.T) {
	manager := newSessionManager()
	manager.startBusyPolling()
	manager.mu.RLock()
	done := manager.busyPollDone
	manager.mu.RUnlock()
	manager.stopBusyPolling()
	select {
	case <-done:
	default:
		t.Fatal("stopBusyPolling returned before the loop exited")
	}
}

func TestHeartbeatFailureRetiresWorker(t *testing.T) {
	worker := newTestManagedPipeWorker("con[0]/ses[0]")
	worker.recordHealthCheckResult(pipeWorkerCallResult{}, errors.New("heartbeat failed"))
	select {
	case <-worker.terminalDone:
	case <-time.After(time.Second):
		t.Fatal("heartbeat failure did not close the worker")
	}
	if !worker.isClosed() {
		t.Error("worker remained reusable after heartbeat failure")
	}
}

func TestTerminalCloseSessionDoesNotKillReplacementWorker(t *testing.T) {
	const sessionID = "con[0]/ses[0]"
	destroyedAt := time.Now()
	manager := newPipeWorkerManager()
	replacement := newTestManagedPipeWorker(sessionID)
	replacement.startedAt = destroyedAt.Add(time.Second)
	manager.workers[pipeWorkerKey(sessionID)] = replacement

	manager.terminalCloseSession(sessionID, destroyedAt, 0, "", "session_destroyed", errors.New("session destroyed"))
	if replacement.isClosed() {
		t.Error("stale session_destroyed event closed a newer worker")
	}
}

func TestTerminalCloseSessionDoesNotKillDifferentWorkerPID(t *testing.T) {
	const sessionID = "con[0]/ses[0]"
	occurredAt := time.Now()
	manager := newPipeWorkerManager()
	replacement := newTestManagedPipeWorker(sessionID)
	replacement.pid = 2
	replacement.startedAt = occurredAt.Add(-time.Second)
	manager.workers[pipeWorkerKey(sessionID)] = replacement

	manager.terminalCloseSession(sessionID, occurredAt, 1, "", "session_identity_mismatch", errors.New("identity mismatch"))
	if replacement.isClosed() {
		t.Error("preflight failure closed a replacement worker with a different PID")
	}
}

func TestTerminalCloseSessionDoesNotKillDifferentWorkerEpoch(t *testing.T) {
	const sessionID = "con[0]/ses[0]"
	occurredAt := time.Now()
	manager := newPipeWorkerManager()
	replacement := newTestManagedPipeWorker(sessionID)
	replacement.pid = 1
	replacement.workerEpoch = "new-epoch"
	replacement.startedAt = occurredAt.Add(-time.Second)
	manager.workers[pipeWorkerKey(sessionID)] = replacement

	manager.terminalCloseSession(sessionID, occurredAt, 1, "old-epoch", "session_destroyed", errors.New("session destroyed"))
	if replacement.isClosed() {
		t.Error("stale worker epoch closed a replacement worker")
	}
}

func TestTerminalCloseSessionClosesWorkerFromDestroyedGeneration(t *testing.T) {
	const sessionID = "con[0]/ses[0]"
	destroyedAt := time.Now()
	manager := newPipeWorkerManager()
	worker := newTestManagedPipeWorker(sessionID)
	worker.startedAt = destroyedAt.Add(-time.Second)
	manager.workers[pipeWorkerKey(sessionID)] = worker

	manager.terminalCloseSession(sessionID, destroyedAt, 0, "", "session_destroyed", errors.New("session destroyed"))
	select {
	case <-worker.terminalDone:
	case <-time.After(time.Second):
		t.Fatal("session_destroyed event did not close the destroyed session's worker")
	}
}

func TestWriteTimeoutCompletionRemainsUnsafe(t *testing.T) {
	const sessionID = "con[0]/ses[0]"
	manager := newSessionManager()
	manager.registerSession(sessionID, "test", nil)
	req := pipeWorkerRequest{
		Version:   pipeWorkerVersion,
		RequestID: "write-request",
		Kind:      "call",
		Tool:      "component",
		Action:    "set_text",
		SessionID: sessionID,
		IsWriteOp: true,
	}
	block, epoch := manager.beginWorkerDispatch(context.Background(), sessionID, "test", req)
	if block != nil {
		t.Fatalf("beginWorkerDispatch() blocked: %v", block)
	}
	if !manager.markWorkerDispatchForegroundTimeout(sessionID, "test", req) {
		t.Fatal("markWorkerDispatchForegroundTimeout() rejected the pending request")
	}
	manager.completeWorkerDispatch(sessionID, "test", req, epoch, pipeWorkerCallResult{
		Started: true,
		Response: pipeWorkerResponse{Data: map[string]interface{}{
			"dispatch_accepted":     true,
			"action_result_unknown": true,
		}},
	}, errors.New("worker terminal"), true)
	state := manager.sessionStateSnapshot(sessionID)
	if got := state["execution_state"]; got != executionStateDispatchedUnknown {
		t.Errorf("execution_state = %v, want %q", got, executionStateDispatchedUnknown)
	}
	if got := state["unsafe_until_verified"]; got != true {
		t.Errorf("unsafe_until_verified = %v, want true", got)
	}
	if _, pending := state["pending"]; pending {
		t.Error("terminal completion left the write request pending")
	}
}

func newTestManagedPipeWorker(sessionID string) *managedPipeWorker {
	processDone := make(chan struct{})
	close(processDone)
	readerDone := make(chan struct{})
	close(readerDone)
	return &managedPipeWorker{
		key:          pipeWorkerKey(sessionID),
		sessionID:    sessionID,
		pid:          1,
		startedAt:    time.Now(),
		output:       &syncBuffer{},
		processWait:  &pipeWorkerProcessWait{done: processDone},
		terminalDone: make(chan struct{}),
		readerDone:   readerDone,
		lastUsed:     time.Now(),
	}
}
