//go:build windows

package handle

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"sap-gui-mcp/config"
	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"

	"golang.org/x/sys/windows"
	"gopkg.in/natefinch/lumberjack.v2"
)

var pipeWorkerSapguiInitOnce sync.Once
var pipeWorkerSapguiInitErr error
var procCancelSynchronousIO = windows.NewLazySystemDLL("kernel32.dll").NewProc("CancelSynchronousIo")

var (
	pipeEncoderMu     sync.Mutex
	pipeEncoderWriter *bufio.Writer
	pipeEncoderEnc    *json.Encoder
)

func pushNotification(event, sessionID string) {
	if err := pushRequestNotification(event, sessionID, ""); err != nil {
		slog.Warn("push notification failed", "event", event, "session_id", sessionID, "error", err)
	}
}

func pushRequestNotification(event, sessionID, requestID string) error {
	return writePipeWorkerFrame(pipeWorkerNotification{
		Version:   pipeWorkerVersion,
		Kind:      "notification",
		Event:     event,
		RequestID: requestID,
		SessionID: sessionID,
		Timestamp: time.Now().Format(time.RFC3339Nano),
	})
}

func writePipeWorkerFrame(frame interface{}) error {
	pipeEncoderMu.Lock()
	defer pipeEncoderMu.Unlock()
	if pipeEncoderEnc == nil || pipeEncoderWriter == nil {
		return fmt.Errorf("pipe notification encoder is unavailable")
	}
	if err := pipeEncoderEnc.Encode(frame); err != nil {
		return fmt.Errorf("encode pipe worker frame: %w", err)
	}
	if err := pipeEncoderWriter.Flush(); err != nil {
		return fmt.Errorf("flush pipe worker frame: %w", err)
	}
	return nil
}

func IsPipeWorkerArgs(args []string) bool {
	return len(args) > 0 && args[0] == pipeWorkerArg
}

func RunPipeWorker(args []string) int {
	fs := flag.NewFlagSet("sap-gui-pipe-worker", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	commandPipeName := fs.String(strings.TrimPrefix(pipeWorkerCommandPipeArg, "--"), "", "command named pipe path")
	eventPipeName := fs.String(strings.TrimPrefix(pipeWorkerEventPipeArg, "--"), "", "event named pipe path")
	role := fs.String("worker-role", "", "worker role")
	sessionID := fs.String("session-id", "", "SAP GUI session id")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if strings.TrimSpace(*commandPipeName) == "" || strings.TrimSpace(*eventPipeName) == "" {
		fmt.Fprintln(os.Stderr, "command-pipe-name and event-pipe-name are required")
		return 2
	}
	token := strings.TrimSpace(os.Getenv(pipeWorkerAuthTokenEnv))
	if token == "" {
		fmt.Fprintln(os.Stderr, pipeWorkerAuthTokenEnv+" is required")
		return 2
	}
	setupPipeWorkerLogger(strings.TrimSpace(*role))

	startedAt := time.Now()
	info := pipeWorkerInfo{
		PID:       os.Getpid(),
		Role:      strings.TrimSpace(*role),
		SessionID: canonicalSessionIDInput(*sessionID),
	}
	slog.Info("pipe worker starting",
		"worker_pid", info.PID,
		"worker_role", info.Role,
		"session_id", info.SessionID,
	)
	if err := ensurePipeWorkerSapgui(); err != nil {
		slog.Error("pipe worker SAP GUI COM initialization failed", "error", err)
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	commandFile, err := openNamedPipeClient(strings.TrimSpace(*commandPipeName), windows.GENERIC_READ, pipeWorkerStartupTimeout())
	if err != nil {
		slog.Error("pipe worker failed to connect named pipe", "error", err)
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer commandFile.Close()
	eventFile, err := openNamedPipeClient(strings.TrimSpace(*eventPipeName), windows.GENERIC_WRITE, pipeWorkerStartupTimeout())
	if err != nil {
		slog.Error("pipe worker failed to connect event named pipe", "error", err)
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer eventFile.Close()

	commandReader := bufio.NewReader(commandFile)
	commandDecoder := json.NewDecoder(commandReader)
	eventWriter := bufio.NewWriter(eventFile)
	eventEncoder := json.NewEncoder(eventWriter)

	// Expose encoder/writer at package level for pushNotification (event sink goroutine)
	pipeEncoderEnc = eventEncoder
	pipeEncoderWriter = eventWriter
	handshake := pipeWorkerHandshake{
		Version:   pipeWorkerVersion,
		Kind:      "handshake",
		Success:   true,
		AuthToken: token,
		Message:   "pipe worker ready",
		Worker:    info,
		StartedAt: startedAt.Format(time.RFC3339Nano),
	}
	if err := eventEncoder.Encode(handshake); err != nil {
		slog.Error("pipe worker failed to encode handshake", "error", err)
		return 1
	}
	if err := eventWriter.Flush(); err != nil {
		slog.Error("pipe worker failed to flush handshake", "error", err)
		return 1
	}

	// Watcher 在启动时即订阅事件（而非首请求懒订阅）：调试 session 的 CreateSession
	// 发生在 press_button 期间（早于首次拓扑刷新），懒订阅会错过该事件。
	// 失败仅告警不阻断——watcher 仍能响应 list_seen_sessions（registry 暂为空）。
	if info.Role == watcherRole {
		adviseWorkerEventSink()
	} else if info.SessionID != "" {
		startSessionNotificationHub()
		adviseSessionWorkerEventSink(info, startedAt)
	}

	for {
		var req pipeWorkerRequest
		if err := commandDecoder.Decode(&req); err != nil {
			slog.Error("pipe worker failed to decode request", "error", err)
			return 1
		}
		slog.Info("pipe worker decoded request",
			"request_id", req.RequestID,
			"tool", req.Tool,
			"action", req.Action,
			"session_id", req.SessionID,
			"worker_pid", info.PID,
		)
		if err := validatePipeWorkerRequest(req); err != nil {
			slog.Error("pipe worker rejected invalid request envelope",
				"request_id", req.RequestID,
				"kind", req.Kind,
				"version", req.Version,
				"error", err,
			)
			return 1
		}
		start := time.Now()
		req.StartedAt = start
		var resp pipeWorkerResponse
		if err := attachCOMExecution(&req); err != nil {
			resp = pipeWorkerResponse{
				Version:   pipeWorkerVersion,
				RequestID: req.RequestID,
				Success:   false,
				Worker:    info,
				WaitState: "invalid_request",
				ErrorCode: "write_policy_mismatch",
				Message:   err.Error(),
				Data:      map[string]interface{}{},
			}
		} else if err := enforceReadOnlyPipeRequest(req); err != nil {
			resp = pipeWorkerResponse{
				Version:   pipeWorkerVersion,
				RequestID: req.RequestID,
				Success:   false,
				Worker:    info,
				WaitState: "blocked",
				ErrorCode: "read_only_policy_rejected",
				Message:   err.Error(),
				Data:      map[string]interface{}{},
			}
		} else {
			resp = safeExecutePipeWorkerRequest(req, info)
		}
		if req.COMExecution != nil {
			if err := req.COMExecution.Close(); err != nil {
				slog.Warn("pipe worker failed to close request COM scope", "request_id", req.RequestID, "error", err)
			}
		}
		resp.ElapsedMS = time.Since(start).Milliseconds()
		// 单一出线口：所有 worker response 在发送前统一置 Kind，无论经 helper 还是直接构造，
		// 使每条 response 在 wire 上自描述类型（pipe-message-envelope Requirement 1）。
		resp.Kind = "response"

		if err := writePipeWorkerFrame(resp); err != nil {
			slog.Error("pipe worker failed to encode response",
				"request_id", req.RequestID,
				"tool", req.Tool,
				"action", req.Action,
				"error", err,
			)
			return 1
		}
		if pipeWorkerHealthPing(req) {
			slog.Debug("pipe worker completed health ping",
				"request_id", req.RequestID,
				"session_id", req.SessionID,
				"success", resp.Success,
				"wait_state", resp.WaitState,
				"elapsed_ms", resp.ElapsedMS,
			)
		} else {
			slog.Info("pipe worker completed request",
				"request_id", req.RequestID,
				"tool", req.Tool,
				"action", req.Action,
				"session_id", req.SessionID,
				"success", resp.Success,
				"wait_state", resp.WaitState,
				"error_code", resp.ErrorCode,
				"elapsed_ms", resp.ElapsedMS,
			)
		}
		if req.Kind == "shutdown" {
			return 0
		}
	}
}

// safeExecutePipeWorkerRequest wraps executePipeWorkerRequest with panic
// recovery. The worker request loop has no other recover boundary (main.go's
// WithRecovery only protects the coordinator process), so an unrecovered panic
// here would crash the entire worker process and drop the pipe connection
// without returning a structured error. On panic we convert it into a failed
// response so the coordinator gets a clean error and the worker keeps serving.
func safeExecutePipeWorkerRequest(req pipeWorkerRequest, info pipeWorkerInfo) (resp pipeWorkerResponse) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("pipe worker recovered from panic",
				"request_id", req.RequestID,
				"tool", req.Tool,
				"action", req.Action,
				"session_id", req.SessionID,
				"panic", fmt.Sprintf("%v", r),
			)
			resp = pipeWorkerResponse{
				Version:   pipeWorkerVersion,
				RequestID: req.RequestID,
				Success:   false,
				Worker:    info,
				WaitState: "worker_panic",
				ErrorCode: "worker_panic",
				Message:   fmt.Sprintf("pipe worker panicked while handling %s/%s: %v", req.Tool, req.Action, r),
				Data:      map[string]interface{}{},
			}
		}
	}()
	return executePipeWorkerRequest(req, info)
}

func executePipeWorkerRequest(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Success:   false,
		Worker:    info,
		Data:      map[string]interface{}{},
	}
	if req.Version != pipeWorkerVersion {
		resp.WaitState = "invalid_request"
		resp.ErrorCode = "protocol_version_mismatch"
		resp.Message = fmt.Sprintf("unsupported worker protocol version %d", req.Version)
		return resp
	}
	if req.Kind == "shutdown" {
		resp.Success = true
		resp.WaitState = "ok"
		resp.Message = "pipe worker shutting down"
		return resp
	}

	// Log the request
	if pipeWorkerHealthPing(req) {
		slog.Debug("pipe worker executing health ping",
			"request_id", req.RequestID,
			"session_id", req.SessionID,
			"deadline_ms", req.DeadlineMS,
		)
	} else {
		slog.Info("pipe worker executing request",
			"request_id", req.RequestID,
			"tool", req.Tool,
			"action", req.Action,
			"session_id", req.SessionID,
			"deadline_ms", req.DeadlineMS,
		)
	}

	// Dispatch through the worker handler registry.
	key := req.Tool + "/" + req.Action
	if entry, ok := handlerRegistry[key]; ok {
		if guarded := workerLoginGuard(req, info, entry.loginPolicy); guarded != nil {
			return *guarded
		}
		return entry.handler(req, info)
	}

	// registry 未命中：统一错误响应（原 fallback switch 的 default 分支语义）
	resp.WaitState = "invalid_request"
	resp.ErrorCode = "unknown_action"
	resp.Message = fmt.Sprintf("unknown worker action %s/%s", req.Tool, req.Action)
	return resp
}

// handleWatcherListSeenSessions handles watcher/list_seen_sessions requests.
// 非 COM：直接读本进程事件 registry。watcher 不跑用户 action，pipe loop 始终可响应。
func handleWatcherListSeenSessions(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}
	ids := workerEventRegistry.list()
	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = "seen sessions"
	resp.Data["sessions"] = ids
	resp.Data["session_count"] = len(ids)
	return resp
}

// handleScannerDetectSessions handles scanner/detect_sessions requests.
func handleScannerDetectSessions(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}
	data, err := workerDetectSessions(req)
	if err != nil {
		resp.WaitState = "sap_com_error"
		resp.ErrorCode = "sap_com_error"
		resp.Message = err.Error()
		return resp
	}
	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = "sessions detected"
	for k, v := range data {
		resp.Data[k] = v
	}
	if complete, ok := resp.Data["topology_complete"].(bool); ok && !complete {
		resp.WaitState = "partial_topology"
		resp.Message = "sessions partially detected"
	}
	return resp
}

// handleAbapEditorCheckBreakpoints handles abap_editor/check_breakpoints requests.
func handleAbapEditorCheckBreakpoints(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
	resp := pipeWorkerResponse{
		Version:   pipeWorkerVersion,
		RequestID: req.RequestID,
		Worker:    info,
		Data:      map[string]interface{}{},
	}
	elementID := stringPayload(req.Payload, "element_id")
	if strings.TrimSpace(req.SessionID) == "" || strings.TrimSpace(elementID) == "" {
		resp.WaitState = "invalid_request"
		resp.ErrorCode = "missing_required"
		resp.Message = "session_id and payload.element_id are required"
		return resp
	}
	hasBreakpoints, err := checkEditorBreakpointsDirect(req, elementID)
	if err != nil {
		resp.WaitState = "sap_com_error"
		resp.ErrorCode = "check_failed"
		resp.Message = fmt.Sprintf("Failed to check breakpoints: %v", err)
		return resp
	}
	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = "breakpoint check completed"
	resp.Data["has_breakpoints"] = hasBreakpoints
	resp.Data["element_id"] = elementID
	return resp
}

// callPipeWorkerBypassSessionGate is the raw pipe transport. Use it after
// Server.callPipeWorker has applied the session gate, or for internal flows
// that cannot be gated: scanner and login recovery.
func callPipeWorkerBypassSessionGate(ctx context.Context, sessionID string, req pipeWorkerRequest, timeout time.Duration) (pipeWorkerCallResult, error) {
	req.Kind = "call"
	return defaultPipeWorkerManager.CallWorker(ctx, sessionID, req, timeout)
}

func pipeWorkerHealthPing(req pipeWorkerRequest) bool {
	return req.Tool == "health" && req.Action == "ping"
}

var defaultPipeWorkerManager = newPipeWorkerManager()

var errPipeWorkerManagerClosed = errors.New("pipe worker manager is closed")

type pipeWorkerStart struct {
	done   chan struct{}
	worker *managedPipeWorker
	err    error
}

type pipeWorkerManager struct {
	mu          sync.Mutex
	workers     map[string]*managedPipeWorker
	starting    map[string]*pipeWorkerStart
	startWorker func(context.Context, string) (*managedPipeWorker, error)
	closed      bool
}

type managedPipeWorker struct {
	key             string
	role            string
	sessionID       string
	commandPipeName string
	eventPipeName   string
	cmd             *exec.Cmd
	commandFile     *os.File
	eventFile       *os.File
	commandWriter   *bufio.Writer
	commandEncoder  *json.Encoder
	eventReader     *bufio.Reader
	eventDecoder    *json.Decoder
	output          *syncBuffer
	pid             int
	workerEpoch     string
	startedAt       time.Time
	processWait     *pipeWorkerProcessWait
	terminalDone    chan struct{}
	readerDone      chan struct{}
	stateMu         sync.Mutex
	sendMu          sync.Mutex
	pendingMu       sync.Mutex
	inflight        *pipePendingEntry
	lastUsed        time.Time
	closing         bool
	closed          bool
	closeReason     string
	// Health monitoring state.
	lastHeartbeat     time.Time
	heartbeatFailed   bool
	healthCheckCtx    context.Context
	healthCheckCancel context.CancelFunc
}

type pipeWorkerCloseState struct {
	cancel      context.CancelFunc
	commandFile *os.File
	eventFile   *os.File
	cmd         *exec.Cmd
	processWait *pipeWorkerProcessWait
}

type pipeWorkerProcessWait struct {
	done chan struct{}
	mu   sync.Mutex
	err  error
}

type pipeConnectOperation struct {
	name        string
	thread      windows.Handle
	done        chan error
	release     chan struct{}
	releaseOnce sync.Once
}

type pipeConnectStart struct {
	operation *pipeConnectOperation
	err       error
}

func startPipeConnectOperation(name string, pipeHandle windows.Handle) (*pipeConnectOperation, error) {
	ready := make(chan pipeConnectStart, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		thread, err := windows.OpenThread(windows.THREAD_TERMINATE, false, windows.GetCurrentThreadId())
		if err != nil {
			ready <- pipeConnectStart{err: fmt.Errorf("open %s pipe connection thread: %w", name, err)}
			return
		}
		operation := &pipeConnectOperation{
			name:    name,
			thread:  thread,
			done:    make(chan error, 1),
			release: make(chan struct{}),
		}
		ready <- pipeConnectStart{operation: operation}
		operation.done <- connectNamedPipe(pipeHandle)
		<-operation.release
	}()

	started := <-ready
	if started.err != nil {
		return nil, started.err
	}
	return started.operation, nil
}

func (o *pipeConnectOperation) releaseThread() {
	if o == nil {
		return
	}
	o.releaseOnce.Do(func() {
		_ = windows.CloseHandle(o.thread)
		close(o.release)
	})
}

func (o *pipeConnectOperation) cancel() error {
	if o == nil {
		return nil
	}
	result, _, callErr := procCancelSynchronousIO.Call(uintptr(o.thread))
	if result != 0 || errors.Is(callErr, windows.ERROR_NOT_FOUND) {
		return nil
	}
	if callErr == nil || errors.Is(callErr, windows.ERROR_SUCCESS) {
		callErr = windows.ERROR_GEN_FAILURE
	}
	return fmt.Errorf("cancel %s pipe connection: %w", o.name, callErr)
}

func cancelAndJoinPipeConnectOperations(operations ...*pipeConnectOperation) error {
	var cancelErrors []error
	for _, operation := range operations {
		if operation == nil {
			continue
		}
		if err := operation.cancel(); err != nil {
			cancelErrors = append(cancelErrors, err)
		}
	}
	for _, operation := range operations {
		if operation == nil {
			continue
		}
		<-operation.done
		operation.releaseThread()
	}
	return errors.Join(cancelErrors...)
}

func newPipeWorkerProcessWait(cmd *exec.Cmd) *pipeWorkerProcessWait {
	wait := &pipeWorkerProcessWait{done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		wait.mu.Lock()
		wait.err = err
		wait.mu.Unlock()
		close(wait.done)
	}()
	return wait
}

func (w *pipeWorkerProcessWait) wait() error {
	if w == nil {
		return nil
	}
	<-w.done
	return w.result()
}

func (w *pipeWorkerProcessWait) result() error {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.err
}

func (w *pipeWorkerProcessWait) exited() bool {
	if w == nil {
		return true
	}
	select {
	case <-w.done:
		return true
	default:
		return false
	}
}

type pipeWorkerTerminalError struct {
	reason string
	cause  error
}

func (e *pipeWorkerTerminalError) Error() string {
	if e == nil {
		return ""
	}
	if e.cause != nil {
		return fmt.Sprintf("pipe worker terminal event %s: %v", e.reason, e.cause)
	}
	return fmt.Sprintf("pipe worker terminal event %s", e.reason)
}

func (e *pipeWorkerTerminalError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

type pipePendingSuccessor struct {
	request pipeWorkerRequest
	entry   *pipePendingEntry
}

func newPipeWorkerManager() *pipeWorkerManager {
	return &pipeWorkerManager{
		workers:  map[string]*managedPipeWorker{},
		starting: map[string]*pipeWorkerStart{},
	}
}

func (m *pipeWorkerManager) StartWorker(ctx context.Context, sessionID string) (*managedPipeWorker, error) {
	// Workers are keyed by session and reused across actions.
	sessionID = canonicalSessionIDInput(sessionID)
	key := pipeWorkerKey(sessionID)

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, errPipeWorkerManagerClosed
	}
	if worker := m.workers[key]; worker != nil && !worker.isClosed() {
		m.mu.Unlock()
		return worker, nil
	}
	if start := m.starting[key]; start != nil {
		done := start.done
		m.mu.Unlock()
		select {
		case <-done:
			return start.worker, start.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	start := &pipeWorkerStart{done: make(chan struct{})}
	m.starting[key] = start
	m.mu.Unlock()

	startWorker := m.startWorker
	if startWorker == nil {
		startWorker = startManagedPipeWorkerProcess
	}
	worker, err := startWorker(ctx, sessionID)
	var retire *managedPipeWorker
	retireReason := "duplicate_worker"
	m.mu.Lock()
	switch {
	case m.closed:
		start.err = errPipeWorkerManagerClosed
		retire = worker
		retireReason = "server_shutdown"
	case err != nil:
		start.err = err
	case m.workers[key] != nil && !m.workers[key].isClosed():
		start.worker = m.workers[key]
		retire = worker
	default:
		m.workers[key] = worker
		start.worker = worker
	}
	delete(m.starting, key)
	if retire != nil {
		m.mu.Unlock()
		retire.terminalClose(retireReason, start.err)
		m.mu.Lock()
	}
	close(start.done)
	m.mu.Unlock()

	if start.err != nil {
		slog.Error("failed to start persistent pipe worker",
			"session_id", sessionID,
			"worker_key", key,
			"error", start.err,
		)
		return nil, start.err
	}

	// Monitor worker process exit and clean up manager state.
	go m.monitorWorkerExit(start.worker)

	return start.worker, nil
}

// monitorWorkerExit waits for worker process to exit, completes terminal state,
// and then cleans up the manager mapping.
func (m *pipeWorkerManager) monitorWorkerExit(worker *managedPipeWorker) {
	exitErr := worker.processWait.wait()
	worker.terminalClose("process_exit", exitErr)

	m.mu.Lock()
	key := worker.key
	if m.workers[key] == worker {
		delete(m.workers, key)
	}
	m.mu.Unlock()

	if exitErr != nil {
		slog.Info("pipe worker process exited with error - cleaned up",
			"worker_pid", worker.pid,
			"session_id", worker.sessionID,
			"worker_key", key,
			"exit_error", exitErr,
		)
	} else {
		slog.Info("pipe worker process exited cleanly - cleaned up",
			"worker_pid", worker.pid,
			"session_id", worker.sessionID,
			"worker_key", key,
		)
	}
}

func (m *pipeWorkerManager) CallWorker(ctx context.Context, sessionID string, req pipeWorkerRequest, timeout time.Duration) (pipeWorkerCallResult, error) {
	// Workers are keyed by session and reused across actions.
	if timeout < 0 {
		timeout = pipeWorkerRequestTimeout()
	}
	if req.Version == 0 {
		req.Version = pipeWorkerVersion
	}
	if req.RequestID == "" {
		req.RequestID = newPipeRequestID()
	}
	req.SessionID = canonicalSessionIDInput(firstNonEmpty(req.SessionID, sessionID))
	if req.DeadlineMS <= 0 && timeout > 0 {
		req.DeadlineMS = int(timeout.Milliseconds())
	}

	// Derive mutation policy directly from the tool and action.
	req.IsWriteOp = writeOpPolicy("", req)
	if err := enforceReadOnlyPipeRequest(req); err != nil {
		return pipeWorkerCallResult{}, err
	}

	worker, err := m.StartWorker(ctx, req.SessionID)
	if err != nil {
		slog.Error("pipe worker unavailable for request",
			"request_id", req.RequestID,
			"session_id", req.SessionID,
			"tool", req.Tool,
			"action", req.Action,
			"kind", req.Kind,
			"deadline_ms", req.DeadlineMS,
			"error", err,
		)
		return pipeWorkerCallResult{}, err
	}

	callCtx := ctx
	var cancel context.CancelFunc
	if timeout > 0 {
		callCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	result, err := worker.call(callCtx, req)
	if err != nil {
		if pipeWorkerTimedOut(err) {
			slog.Warn("pipe worker foreground wait timed out - pending request and reader preserved",
				"request_id", req.RequestID,
				"worker_pid", worker.pid,
				"session_id", req.SessionID,
				"tool", req.Tool,
				"action", req.Action,
				"is_write_op", req.IsWriteOp,
				"kind", req.Kind,
				"deadline_ms", req.DeadlineMS,
				"timeout_ms", timeout.Milliseconds(),
				"output_tail", pipeWorkerOutputTail(result.Output),
			)
			return result, err
		}

		slog.Warn("pipe worker request failed",
			"request_id", req.RequestID,
			"worker_pid", worker.pid,
			"session_id", req.SessionID,
			"tool", req.Tool,
			"action", req.Action,
			"kind", req.Kind,
			"deadline_ms", req.DeadlineMS,
			"timeout_ms", timeout.Milliseconds(),
			"output_tail", pipeWorkerOutputTail(result.Output),
			"error", err,
		)
		return result, err
	}
	return result, nil
}

// ShutdownAll 关闭全部 managed worker。注：常驻 watcher（key=watcherSessionKey）
// 也在 m.workers 中，随此一并 shutdown；monitorWorkerExit 同理覆盖其退出清理。
func (m *pipeWorkerManager) ShutdownAll() {
	m.mu.Lock()
	m.closed = true
	workers := make([]*managedPipeWorker, 0, len(m.workers))
	for key, worker := range m.workers {
		workers = append(workers, worker)
		delete(m.workers, key)
	}
	starts := make([]chan struct{}, 0, len(m.starting))
	for _, start := range m.starting {
		starts = append(starts, start.done)
	}
	m.mu.Unlock()
	for _, done := range starts {
		<-done
	}
	for _, worker := range workers {
		worker.shutdown("server_shutdown")
	}
}

func (m *pipeWorkerManager) terminalCloseSession(sessionID string, occurredAt time.Time, expectedPID int, expectedEpoch, reason string, cause error) {
	key := pipeWorkerKey(canonicalSessionIDInput(sessionID))
	m.mu.Lock()
	worker := m.workers[key]
	m.mu.Unlock()
	if worker == nil || (expectedPID > 0 && worker.pid != expectedPID) || (expectedEpoch != "" && worker.workerEpoch != expectedEpoch) {
		return
	}
	if occurredAt.IsZero() || worker.startedAt.IsZero() || !worker.startedAt.After(occurredAt) {
		worker.retire(reason, cause)
	}
}

func startManagedPipeWorkerProcess(ctx context.Context, sessionID string) (*managedPipeWorker, error) {
	commandPipeName := newPipeName(sessionID)
	eventPipeName := newPipeName(sessionID)
	token, err := newPipeToken()
	if err != nil {
		return nil, fmt.Errorf("generate pipe worker auth token: %w", err)
	}
	commandFile, commandHandle, err := createNamedPipeServer(commandPipeName, windows.PIPE_ACCESS_OUTBOUND)
	if err != nil {
		return nil, err
	}
	eventFile, eventHandle, err := createNamedPipeServer(eventPipeName, windows.PIPE_ACCESS_INBOUND)
	if err != nil {
		commandFile.Close()
		return nil, err
	}

	exe, err := os.Executable()
	if err != nil {
		commandFile.Close()
		eventFile.Close()
		return nil, fmt.Errorf("resolve executable: %w", err)
	}
	workerRole := "session-worker"
	if sessionID == watcherSessionKey {
		workerRole = watcherRole
	}
	args := pipeWorkerArgs(commandPipeName, eventPipeName, workerRole, sessionID)
	cmd := exec.Command(exe, args...)
	cmd.Env = pipeWorkerEnvironment(token)
	output := &syncBuffer{}
	cmd.Stdout = output
	cmd.Stderr = output
	if err := cmd.Start(); err != nil {
		commandFile.Close()
		eventFile.Close()
		return nil, err
	}

	processWait := newPipeWorkerProcessWait(cmd)
	closePipes := func() {
		_ = commandFile.Close()
		_ = eventFile.Close()
	}
	failStartup := func(reason string, err error) (*managedPipeWorker, error) {
		closePipes()
		killPipeWorkerAndWait(cmd, processWait, reason, pipeWorkerStartupTimeout())
		return nil, err
	}

	startupCtx, cancel := context.WithTimeout(ctx, pipeWorkerStartupTimeout())
	defer cancel()
	commandConnect, err := startPipeConnectOperation("command", commandHandle)
	if err != nil {
		return failStartup("pipe_connect_setup_failed", err)
	}
	eventConnect, err := startPipeConnectOperation("event", eventHandle)
	if err != nil {
		cleanupErr := cancelAndJoinPipeConnectOperations(commandConnect)
		return failStartup("pipe_connect_setup_failed", errors.Join(err, cleanupErr))
	}
	commandDone := commandConnect.done
	eventDone := eventConnect.done
	for commandDone != nil || eventDone != nil {
		select {
		case connectErr := <-commandDone:
			commandConnect.releaseThread()
			commandConnect = nil
			commandDone = nil
			if connectErr != nil {
				cleanupErr := cancelAndJoinPipeConnectOperations(eventConnect)
				return failStartup("pipe_connect_failed", errors.Join(fmt.Errorf("connect command named pipe: %w", connectErr), cleanupErr))
			}
		case connectErr := <-eventDone:
			eventConnect.releaseThread()
			eventConnect = nil
			eventDone = nil
			if connectErr != nil {
				cleanupErr := cancelAndJoinPipeConnectOperations(commandConnect)
				return failStartup("pipe_connect_failed", errors.Join(fmt.Errorf("connect event named pipe: %w", connectErr), cleanupErr))
			}
		case <-startupCtx.Done():
			cleanupErr := cancelAndJoinPipeConnectOperations(commandConnect, eventConnect)
			return failStartup("pipe_connect_timeout", errors.Join(fmt.Errorf("pipe worker connect timed out after %s", pipeWorkerStartupTimeout()), cleanupErr))
		}
	}

	commandWriter := bufio.NewWriter(commandFile)
	commandEncoder := json.NewEncoder(commandWriter)
	eventReader := bufio.NewReader(eventFile)
	eventDecoder := json.NewDecoder(eventReader)
	var handshake pipeWorkerHandshake
	if err := decodeWithContext(startupCtx, eventDecoder, &handshake); err != nil {
		return failStartup("handshake_failed", fmt.Errorf("read pipe worker handshake: %w", err))
	}
	if err := validatePipeWorkerHandshake(handshake, token, cmd.Process.Pid, workerRole, sessionID); err != nil {
		return failStartup(pipeWorkerHandshakeKillReason(handshake, token), err)
	}
	startedAt, _ := time.Parse(time.RFC3339Nano, handshake.StartedAt)
	if startedAt.IsZero() {
		startedAt = time.Now()
	}

	worker := &managedPipeWorker{
		key:             pipeWorkerKey(sessionID),
		role:            workerRole,
		sessionID:       sessionID,
		commandPipeName: commandPipeName,
		eventPipeName:   eventPipeName,
		cmd:             cmd,
		commandFile:     commandFile,
		eventFile:       eventFile,
		commandWriter:   commandWriter,
		commandEncoder:  commandEncoder,
		eventReader:     eventReader,
		eventDecoder:    eventDecoder,
		output:          output,
		pid:             cmd.Process.Pid,
		workerEpoch:     handshake.StartedAt,
		startedAt:       startedAt,
		processWait:     processWait,
		terminalDone:    make(chan struct{}),
		readerDone:      make(chan struct{}),
		lastUsed:        time.Now(),
	}

	go worker.readLoop()

	// Start background health monitoring.
	worker.startHealthMonitor()

	slog.Info("persistent pipe worker started",
		"worker_pid", worker.pid,
		"session_id", sessionID,
		"command_pipe_name_hash", shortHash(commandPipeName),
		"event_pipe_name_hash", shortHash(eventPipeName),
	)
	return worker, nil
}

func (w *managedPipeWorker) call(ctx context.Context, req pipeWorkerRequest) (pipeWorkerCallResult, error) {
	entry, result, err := w.tryBeginRequest(req, nil, nil, nil)
	if errors.Is(err, errPipeWorkerPending) {
		return result, nil
	}
	if err != nil {
		return result, err
	}

	if err := w.sendRequest(ctx, entry); err != nil {
		w.terminalClose("pipe_send_failed", err)
		result = <-entry.result
		return result, entry.finalErr
	}

	select {
	case result = <-entry.result:
		return w.logCallResult(req, result, entry.finalErr)
	case <-ctx.Done():
		if !w.retireForegroundTimeout(entry, ctx.Err()) {
			result = <-entry.result
			return w.logCallResult(req, result, entry.finalErr)
		}
		return w.foregroundTimeoutResult(result, req, ctx.Err())
	}
}

func (w *managedPipeWorker) tryBeginRequest(req pipeWorkerRequest, onFinal func(pipeWorkerCallResult, error, bool), successor *pipePendingSuccessor, onDispatchAccepted func()) (*pipePendingEntry, pipeWorkerCallResult, error) {
	result := pipeWorkerCallResult{Started: true, PID: w.pid}
	if err := validatePipeWorkerRequest(req); err != nil {
		result.Output = strings.TrimSpace(w.output.String())
		return nil, result, err
	}

	w.pendingMu.Lock()
	w.stateMu.Lock()
	defer w.pendingMu.Unlock()
	defer w.stateMu.Unlock()

	if w.closed || (w.closing && req.Kind != "shutdown") {
		result.Output = strings.TrimSpace(w.output.String())
		return nil, result, fmt.Errorf("pipe worker is closed")
	}
	if w.inflight != nil {
		pending := w.inflight.request
		result.Response = pipeWorkerResponse{
			Version:   pipeWorkerVersion,
			Kind:      "response",
			RequestID: req.RequestID,
			Success:   false,
			WaitState: "worker_pending",
			ErrorCode: "worker_pending",
			Message:   "pipe worker already has an inflight request",
			Data: map[string]interface{}{
				"pending_request_id": pending.RequestID,
				"pending_action":     strings.Trim(strings.TrimSpace(pending.Tool)+"/"+strings.TrimSpace(pending.Action), "/"),
			},
			Worker: pipeWorkerInfo{PID: w.pid, Role: w.role, SessionID: w.sessionID},
		}
		result.Output = strings.TrimSpace(w.output.String())
		return nil, result, errPipeWorkerPending
	}
	if !pipeWorkerHealthPing(req) && w.heartbeatFailed {
		result.Output = strings.TrimSpace(w.output.String())
		return nil, result, fmt.Errorf("pipe worker health check failed - worker may be unresponsive")
	}

	entry := &pipePendingEntry{
		request:            req,
		result:             make(chan pipeWorkerCallResult, 1),
		dispatchAcceptedCh: make(chan struct{}),
		onFinal:            onFinal,
		successor:          successor,
		onDispatchAccepted: onDispatchAccepted,
	}
	w.inflight = entry
	return entry, result, nil
}

func (w *managedPipeWorker) sendRequest(ctx context.Context, entry *pipePendingEntry) error {
	if entry == nil {
		return fmt.Errorf("send pipe worker request: pending entry is required")
	}
	req := entry.request
	slog.Info("pipe worker request send started",
		"request_id", req.RequestID,
		"tool", req.Tool,
		"action", req.Action,
		"session_id", req.SessionID,
		"worker_pid", w.pid,
	)

	sendDone := make(chan error, 1)
	go func() {
		w.sendMu.Lock()

		if err := w.commandEncoder.Encode(req); err != nil {
			w.sendMu.Unlock()
			err = fmt.Errorf("encode pipe worker request: %w", err)
			slog.Warn("pipe worker request send failed",
				"request_id", req.RequestID,
				"tool", req.Tool,
				"action", req.Action,
				"session_id", req.SessionID,
				"worker_pid", w.pid,
				"error", err,
			)
			sendDone <- err
			return
		}
		if err := w.commandWriter.Flush(); err != nil {
			w.sendMu.Unlock()
			err = fmt.Errorf("flush pipe worker request: %w", err)
			slog.Warn("pipe worker request send failed",
				"request_id", req.RequestID,
				"tool", req.Tool,
				"action", req.Action,
				"session_id", req.SessionID,
				"worker_pid", w.pid,
				"error", err,
			)
			sendDone <- err
			return
		}
		w.pendingMu.Lock()
		notifyAccepted, onDispatchAccepted := w.markDispatchAcceptedLocked(entry)
		w.pendingMu.Unlock()
		if onDispatchAccepted != nil {
			onDispatchAccepted()
		}
		w.sendMu.Unlock()
		if notifyAccepted {
			close(entry.dispatchAcceptedCh)
		}
		slog.Info("pipe worker request flush completed",
			"request_id", req.RequestID,
			"tool", req.Tool,
			"action", req.Action,
			"session_id", req.SessionID,
			"worker_pid", w.pid,
		)
		sendDone <- nil
	}()

	for {
		select {
		case err := <-sendDone:
			if err == nil || w.dispatchWasAccepted(entry) {
				return nil
			}
			return err
		case <-entry.dispatchAcceptedCh:
			return nil
		case <-ctx.Done():
			select {
			case err := <-sendDone:
				if err == nil || w.dispatchWasAccepted(entry) {
					return nil
				}
				return err
			case <-entry.dispatchAcceptedCh:
				return nil
			default:
			}
			if w.dispatchWasAccepted(entry) {
				return nil
			}
			err := fmt.Errorf("send pipe worker request: %w", ctx.Err())
			slog.Warn("pipe worker request send timed out",
				"request_id", req.RequestID,
				"tool", req.Tool,
				"action", req.Action,
				"session_id", req.SessionID,
				"worker_pid", w.pid,
				"error", err,
			)
			return err
		}
	}
}

func (w *managedPipeWorker) markDispatchAcceptedLocked(entry *pipePendingEntry) (bool, func()) {
	if entry == nil || w.inflight != entry || entry.completed || entry.dispatchAccepted {
		return false, nil
	}
	entry.dispatchAccepted = true
	return true, entry.onDispatchAccepted
}

func (w *managedPipeWorker) dispatchWasAccepted(entry *pipePendingEntry) bool {
	w.pendingMu.Lock()
	defer w.pendingMu.Unlock()
	return entry != nil && entry.dispatchAccepted
}

func (w *managedPipeWorker) readLoop() {
	defer close(w.readerDone)
	for {
		var envelope pipeWorkerEnvelope
		if err := w.eventDecoder.Decode(&envelope); err != nil {
			if reason, expected := w.expectedCloseReason(); expected && expectedPipeCloseError(err) {
				slog.Debug("pipe worker response reader stopped during expected close",
					"worker_pid", w.pid,
					"session_id", w.sessionID,
					"close_reason", reason,
				)
				return
			}
			if errors.Is(err, io.EOF) {
				err = fmt.Errorf("pipe closed before response: %w", err)
			} else {
				err = fmt.Errorf("decode pipe worker envelope: %w", err)
			}
			w.failReadLoop(err)
			return
		}

		switch envelope.Kind {
		case "notification":
			notif := envelope.notification()
			if err := validatePipeWorkerNotification(notif); err != nil {
				w.failReadLoop(err)
				return
			}
			if notif.WorkerEpoch != "" && notif.WorkerEpoch != w.workerEpoch {
				slog.Warn("stale pipe notification ignored", "event", notif.Event, "worker_epoch", notif.WorkerEpoch, "expected_epoch", w.workerEpoch)
				continue
			}
			handlePipeNotification(notif)
			if notif.Event == "session_destroyed" {
				occurredAt, err := time.Parse(time.RFC3339Nano, notif.Timestamp)
				if err != nil {
					slog.Warn("ignoring session_destroyed with invalid timestamp", "session_id", notif.SessionID, "worker_pid", w.pid, "error", err)
					continue
				}
				defaultPipeWorkerManager.terminalCloseSession(notif.SessionID, occurredAt, w.pid, w.workerEpoch, "session_destroyed", fmt.Errorf("SAP GUI session destroyed"))
			}
		case "response":
			if err := w.routeResponse(envelope.response()); err != nil {
				w.failReadLoop(err)
				return
			}
		default:
			w.failReadLoop(fmt.Errorf("unsupported pipe worker message kind %q", envelope.Kind))
			return
		}
	}
}

func (w *managedPipeWorker) failReadLoop(err error) {
	slog.Error("pipe worker response reader stopped",
		"worker_pid", w.pid,
		"session_id", w.sessionID,
		"error", err,
	)
	go w.terminalClose("pipe_read_failed", err)
}

func expectedPipeCloseError(err error) bool {
	return errors.Is(err, io.EOF) ||
		errors.Is(err, os.ErrClosed) ||
		errors.Is(err, windows.ERROR_BROKEN_PIPE) ||
		errors.Is(err, windows.ERROR_PIPE_NOT_CONNECTED)
}

func (w *managedPipeWorker) routeResponse(resp pipeWorkerResponse) error {
	if strings.TrimSpace(resp.RequestID) == "" {
		return fmt.Errorf("pipe worker response request_id is required")
	}
	w.pendingMu.Lock()
	entry := w.inflight
	if entry == nil {
		w.pendingMu.Unlock()
		return fmt.Errorf("pipe worker response request_id %q has no inflight request", resp.RequestID)
	}
	if resp.RequestID != entry.request.RequestID {
		w.pendingMu.Unlock()
		return fmt.Errorf("pipe worker response request_id %q does not match inflight request %q", resp.RequestID, entry.request.RequestID)
	}
	notifyAccepted, onDispatchAccepted := w.markDispatchAcceptedLocked(entry)
	w.pendingMu.Unlock()
	if onDispatchAccepted != nil {
		onDispatchAccepted()
	}
	if notifyAccepted {
		close(entry.dispatchAcceptedCh)
	}
	if err := validatePipeWorkerResponse(entry.request, resp); err != nil {
		return err
	}
	if resp.Data == nil {
		resp.Data = map[string]interface{}{}
	}
	resp.Data["dispatch_accepted"] = true
	resp.Data["worker_accepted"] = true
	result := pipeWorkerCallResult{
		Response: resp,
		Started:  true,
		PID:      w.pid,
		Output:   strings.TrimSpace(w.output.String()),
	}
	if !w.completePending(entry, result, nil) {
		return fmt.Errorf("pipe worker response request_id %q was already completed", resp.RequestID)
	}
	return nil
}

func finishPendingCompletion(entry *pipePendingEntry, result pipeWorkerCallResult, err error, notifyAccepted bool, foregroundTimedOut bool, onFinal func(pipeWorkerCallResult, error, bool)) {
	callbackResult := result
	callbackResult.Response.Data = cloneMap(result.Response.Data)
	if notifyAccepted {
		close(entry.dispatchAcceptedCh)
	}
	entry.result <- result
	close(entry.result)
	if onFinal != nil {
		onFinal(callbackResult, err, foregroundTimedOut)
	}
}

func (w *managedPipeWorker) completePending(entry *pipePendingEntry, result pipeWorkerCallResult, err error) bool {
	w.pendingMu.Lock()
	if entry == nil || w.inflight != entry || entry.completed {
		w.pendingMu.Unlock()
		return false
	}
	notifyAccepted, onDispatchAccepted := w.markDispatchAcceptedLocked(entry)
	entry.completed = true
	entry.finalErr = err
	w.inflight = nil
	successor := entry.successor
	w.stateMu.Lock()
	if err == nil && successor != nil && successor.entry != nil && !successor.entry.completed {
		w.inflight = successor.entry
	}
	if err == nil {
		w.lastUsed = time.Now()
	}
	w.stateMu.Unlock()
	foregroundTimedOut := entry.foregroundTimedOut
	onFinal := entry.onFinal
	w.pendingMu.Unlock()
	if onDispatchAccepted != nil {
		onDispatchAccepted()
	}

	finishPendingCompletion(entry, result, err, notifyAccepted, foregroundTimedOut, onFinal)
	if successor != nil {
		w.pendingMu.Lock()
		sendSuccessor := w.inflight == successor.entry && !successor.entry.completed && successor.entry.request.RequestID == successor.request.RequestID
		w.pendingMu.Unlock()
		if sendSuccessor {
			go func() {
				timeout := time.Duration(successor.request.DeadlineMS) * time.Millisecond
				if timeout <= 0 {
					timeout = pipeWorkerRequestTimeout()
				}
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				defer cancel()
				if sendErr := w.sendRequest(ctx, successor.entry); sendErr != nil {
					w.terminalClose("busy_verification_send_failed", sendErr)
				}
			}()
		}
	}
	return true
}

func (w *managedPipeWorker) completeDiscardedPending(entry *pipePendingEntry, result pipeWorkerCallResult, err error) bool {
	w.pendingMu.Lock()
	if entry == nil || w.inflight != entry || entry.completed || entry.dispatchAccepted {
		w.pendingMu.Unlock()
		return false
	}
	entry.completed = true
	entry.finalErr = err
	w.inflight = nil
	foregroundTimedOut := entry.foregroundTimedOut
	onFinal := entry.onFinal
	w.pendingMu.Unlock()

	finishPendingCompletion(entry, result, err, false, foregroundTimedOut, onFinal)
	return true
}

func (w *managedPipeWorker) completeTerminalPending(reason string, err error) {
	type terminalCompletion struct {
		entry            *pipePendingEntry
		dispatchAccepted bool
	}

	w.pendingMu.Lock()
	entries := make([]terminalCompletion, 0, 2)
	appendEntry := func(entry *pipePendingEntry) {
		if entry == nil || entry.completed {
			return
		}
		entry.completed = true
		entry.finalErr = err
		entries = append(entries, terminalCompletion{
			entry:            entry,
			dispatchAccepted: entry.dispatchAccepted,
		})
	}
	entry := w.inflight
	w.inflight = nil
	appendEntry(entry)
	if entry != nil && entry.successor != nil {
		appendEntry(entry.successor.entry)
	}
	w.pendingMu.Unlock()

	for _, completion := range entries {
		entry := completion.entry
		action := strings.Trim(strings.TrimSpace(entry.request.Tool)+"/"+strings.TrimSpace(entry.request.Action), "/")
		result := pipeWorkerCallResult{
			Started: completion.dispatchAccepted,
			PID:     w.pid,
			Output:  strings.TrimSpace(w.output.String()),
			Response: pipeWorkerResponse{
				Version:   pipeWorkerVersion,
				Kind:      "response",
				RequestID: entry.request.RequestID,
				Success:   false,
				WaitState: "worker_terminal",
				ErrorCode: "pipe_worker_terminal",
				Message:   err.Error(),
				Data: map[string]interface{}{
					"action_result_unknown": completion.dispatchAccepted && entry.request.IsWriteOp,
					"dispatch_accepted":     completion.dispatchAccepted,
					"terminal_reason":       reason,
				},
				Worker: pipeWorkerInfo{PID: w.pid, Role: w.role, SessionID: w.sessionID},
			},
		}
		slog.Warn("pipe worker terminal completion",
			"request_id", entry.request.RequestID,
			"worker_pid", w.pid,
			"session_id", w.sessionID,
			"action", action,
			"is_write_op", entry.request.IsWriteOp,
			"dispatch_accepted", completion.dispatchAccepted,
			"action_result_unknown", completion.dispatchAccepted && entry.request.IsWriteOp,
			"foreground_timed_out", entry.foregroundTimedOut,
			"terminal_reason", reason,
			"error", err,
		)
		finishPendingCompletion(entry, result, err, false, entry.foregroundTimedOut, entry.onFinal)
	}
}

func (w *managedPipeWorker) retireForegroundTimeout(entry *pipePendingEntry, cause error) bool {
	w.pendingMu.Lock()
	if entry == nil || w.inflight != entry || entry.completed || w.inflight.request.RequestID != entry.request.RequestID {
		w.pendingMu.Unlock()
		return false
	}
	entry.foregroundTimedOut = true
	w.pendingMu.Unlock()
	w.retire("foreground_timeout", cause)
	return true
}

func (w *managedPipeWorker) IsPending() bool {
	w.pendingMu.Lock()
	defer w.pendingMu.Unlock()
	return w.inflight != nil
}

func (w *managedPipeWorker) isClosed() bool {
	w.stateMu.Lock()
	defer w.stateMu.Unlock()
	return w.closing || w.closed
}

func (w *managedPipeWorker) logCallResult(req pipeWorkerRequest, result pipeWorkerCallResult, err error) (pipeWorkerCallResult, error) {
	if err != nil {
		return result, err
	}
	resp := result.Response
	if pipeWorkerHealthPing(req) {
		if !resp.Success {
			slog.Warn("persistent pipe worker health response failed",
				"request_id", req.RequestID,
				"worker_pid", w.pid,
				"worker_role", w.role,
				"session_id", req.SessionID,
				"wait_state", resp.WaitState,
				"error_code", resp.ErrorCode,
				"elapsed_ms", resp.ElapsedMS,
			)
		}
	} else {
		slog.Info("persistent pipe worker response received",
			"request_id", req.RequestID,
			"worker_pid", w.pid,
			"worker_role", w.role,
			"session_id", req.SessionID,
			"tool", req.Tool,
			"action", req.Action,
			"success", resp.Success,
			"wait_state", resp.WaitState,
			"error_code", resp.ErrorCode,
			"elapsed_ms", resp.ElapsedMS,
		)
	}
	return result, nil
}

func (w *managedPipeWorker) shutdown(reason string) {
	if w.IsPending() {
		w.terminalClose(reason, nil)
		return
	}
	reason, closeState, owner := w.beginClosing(reason)
	if !owner {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), pipeWorkerStartupTimeout())
	defer cancel()
	call, err := w.callShutdown(ctx, pipeWorkerRequest{
		Version:   pipeWorkerVersion,
		RequestID: newPipeRequestID(),
		Kind:      "shutdown",
		Tool:      "health",
		Action:    "shutdown",
		SessionID: w.sessionID,
	})
	w.finishClosing(reason, err, closeState)
	slog.Info("persistent pipe worker graceful shutdown completed",
		"worker_pid", w.pid,
		"worker_role", w.role,
		"session_id", w.sessionID,
		"reason", reason,
		"call_error", err,
		"wait_error", w.processWait.result(),
		"output_tail", pipeWorkerOutputTail(firstNonEmpty(call.Output, strings.TrimSpace(w.output.String()))),
	)
}

func (w *managedPipeWorker) callShutdown(ctx context.Context, req pipeWorkerRequest) (pipeWorkerCallResult, error) {
	entry, result, err := w.tryBeginRequest(req, nil, nil, nil)
	if errors.Is(err, errPipeWorkerPending) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	if err := w.sendRequest(ctx, entry); err != nil {
		result.Output = strings.TrimSpace(w.output.String())
		return result, err
	}
	select {
	case result = <-entry.result:
		return w.logCallResult(req, result, entry.finalErr)
	case <-ctx.Done():
		return w.foregroundTimeoutResult(result, req, ctx.Err())
	}
}

func (w *managedPipeWorker) terminalClose(reason string, cause error) {
	reason, closeState, owner := w.beginClosing(reason)
	if !owner {
		return
	}
	w.finishClosing(reason, cause, closeState)
}

func (w *managedPipeWorker) retire(reason string, cause error) {
	reason, closeState, owner := w.beginClosing(reason)
	if owner {
		go w.finishClosing(reason, cause, closeState)
	}
}

func (w *managedPipeWorker) beginClosing(reason string) (string, pipeWorkerCloseState, bool) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "unknown"
	}

	w.stateMu.Lock()
	if w.closing || w.closed {
		done := w.terminalDone
		w.stateMu.Unlock()
		<-done
		return reason, pipeWorkerCloseState{}, false
	}
	if w.closeReason != "" {
		reason = w.closeReason
	} else {
		w.closeReason = reason
	}
	w.closing = true
	closeState := pipeWorkerCloseState{
		cancel:      w.healthCheckCancel,
		commandFile: w.commandFile,
		eventFile:   w.eventFile,
		cmd:         w.cmd,
		processWait: w.processWait,
	}
	w.stateMu.Unlock()
	if closeState.cancel != nil {
		closeState.cancel()
	}

	slog.Warn("closing persistent pipe worker terminally",
		"worker_pid", w.pid,
		"worker_role", w.role,
		"session_id", w.sessionID,
		"reason", reason,
		"output_tail", pipeWorkerOutputTail(strings.TrimSpace(w.output.String())),
	)
	return reason, closeState, true
}

func (w *managedPipeWorker) finishClosing(reason string, cause error, closeState pipeWorkerCloseState) {
	if closeState.commandFile != nil {
		_ = closeState.commandFile.Close()
	}
	if closeState.eventFile != nil {
		_ = closeState.eventFile.Close()
	}
	if closeState.processWait != nil && !closeState.processWait.exited() {
		killPipeWorker(closeState.cmd, reason)
	}
	if closeState.processWait != nil {
		_ = closeState.processWait.wait()
	}
	// Closing the pipe must settle both writer and reader routing before the
	// terminal completion snapshots whether the request was accepted.
	w.sendMu.Lock()
	w.sendMu.Unlock()
	<-w.readerDone

	terminalErr := &pipeWorkerTerminalError{reason: reason, cause: cause}
	w.stateMu.Lock()
	w.closing = false
	w.closed = true
	w.stateMu.Unlock()
	w.completeTerminalPending(reason, terminalErr)
	close(w.terminalDone)
}

func (w *managedPipeWorker) expectedCloseReason() (string, bool) {
	w.stateMu.Lock()
	defer w.stateMu.Unlock()
	return w.closeReason, w.closeReason != "" && (w.closing || w.closed)
}

// startHealthMonitor launches a background goroutine that periodically pings
// the worker to verify it is still responsive.
func (w *managedPipeWorker) startHealthMonitor() {
	ctx, cancel := context.WithCancel(context.Background())
	w.stateMu.Lock()
	w.healthCheckCtx = ctx
	w.healthCheckCancel = cancel
	w.lastHeartbeat = time.Now()
	w.stateMu.Unlock()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				// Worker is shutting down or killed
				return
			case <-ticker.C:
				if w.IsPending() {
					slog.Debug("health ping skipped for pending worker",
						"worker_pid", w.pid,
						"session_id", w.sessionID,
					)
					continue
				}
				// Send health ping with 5 second timeout
				pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
				result, err := w.call(pingCtx, pipeWorkerRequest{
					Version:   pipeWorkerVersion,
					RequestID: newPipeRequestID(),
					Kind:      "call",
					Tool:      "health",
					Action:    "ping",
					SessionID: w.sessionID,
				})
				pingCancel()
				if result.Response.WaitState == "worker_pending" {
					continue
				}
				if w.IsPending() {
					slog.Debug("health result deferred while worker remains pending",
						"worker_pid", w.pid,
						"session_id", w.sessionID,
					)
					continue
				}
				if err == nil && !result.Response.Success {
					err = fmt.Errorf("pipe worker health response failed: %s", firstNonEmpty(result.Response.Message, result.Response.ErrorCode, result.Response.WaitState))
				}
				w.recordHealthCheckResult(result, err)
			}
		}
	}()
}

func (w *managedPipeWorker) recordHealthCheckResult(result pipeWorkerCallResult, err error) {
	w.stateMu.Lock()
	if w.closing || w.closed {
		w.stateMu.Unlock()
		return
	}
	if err != nil {
		if !w.heartbeatFailed {
			w.heartbeatFailed = true
			slog.Warn("pipe worker health check failed",
				"worker_pid", w.pid,
				"worker_role", w.role,
				"session_id", w.sessionID,
				"error", err,
				"output_tail", pipeWorkerOutputTail(result.Output),
			)
		}
	} else {
		wasFailedBefore := w.heartbeatFailed
		w.lastHeartbeat = time.Now()
		w.heartbeatFailed = false
		if wasFailedBefore {
			slog.Info("pipe worker health check recovered",
				"worker_pid", w.pid,
				"worker_role", w.role,
				"session_id", w.sessionID,
			)
		} else {
			slog.Debug("pipe worker health check passed",
				"worker_pid", w.pid,
				"worker_role", w.role,
				"session_id", w.sessionID,
			)
		}
	}
	w.stateMu.Unlock()
	if err != nil {
		w.retire("health_check_failed", err)
	}
}

func pipeWorkerOutputTail(output string) string {
	output = strings.TrimSpace(output)
	if len(output) <= 1000 {
		return output
	}
	return output[len(output)-1000:]
}

func pipeWorkerKey(sessionID string) string {
	// Keep one worker mapping per canonical session.
	return canonicalSessionIDInput(sessionID)
}

// watcherRole 是 watcher worker 的 role 标识，经 --worker-role 传入 worker 进程；
// RunPipeWorker 据此在启动时订阅事件（调试 session 的 CreateSession 发生在
// press_button 期间，早于首次查询，懒订阅会错过，故须启动即订阅）。
const watcherRole = "session-event-watcher"

// watcherSessionKey 是常驻 watcher worker 的固定 key/sentinel。canonicalSessionIDInput
// 对非 con[/ses[ 格式原样返回，sentinel 不被破坏。不绑定真实 session；pipe name 与
// workers map key 均由此派生。
const watcherSessionKey = "__session-event-watcher__"

// StartWatcher 启动（或复用）常驻 watcher worker。不绑定 session、不跑用户 action，
// 仅订阅 SAP GUI 事件并响应 watcher/list_seen_sessions。幂等：已存活则直接返回。
func (m *pipeWorkerManager) StartWatcher(ctx context.Context) (*managedPipeWorker, error) {
	worker, err := m.StartWorker(ctx, watcherSessionKey)
	if err != nil {
		return nil, err
	}
	// Watcher restart recovery reconciles the coordinator registry through worker data only.
	go m.syncWatcherStateAfterRestart(worker)
	return worker, nil
}

// syncWatcherStateAfterRestart reconciles the coordinator registry against the watcher's
// current seen-sessions list shortly after the watcher (re)starts. Best-effort failures are
// logged and left for the next registry-first polling cycle.
func (m *pipeWorkerManager) syncWatcherStateAfterRestart(worker *managedPipeWorker) {
	// Give the watcher a moment to advise its event sink and receive its first events.
	time.Sleep(1 * time.Second)

	data, err := m.CallWatcher(context.Background(), "list_seen_sessions")
	if err != nil {
		slog.Debug("syncWatcherStateAfterRestart: watcher list_seen_sessions unavailable", "error", err)
		return
	}
	watcherSessions := toStringSlice(data["sessions"])
	registeredSessions := defaultSessionManager.listKnownSessions()

	watcherSet := make(map[string]bool, len(watcherSessions))
	for _, ws := range watcherSessions {
		watcherSet[ws] = true
	}

	missing := []string{}
	for _, rs := range registeredSessions {
		if rs.Source == "event_watcher" && !watcherSet[rs.SessionID] {
			missing = append(missing, rs.SessionID)
		}
	}

	if len(missing) > 0 {
		slog.Info("watcher restart detected missing sessions", "missing", missing, "action", "trigger worker registry refresh")
		defaultSessionManager.pollAllSessions()
	}
}

// CallWatcher 向 watcher 发一个非 session-gate 请求。watcher 无 session，须绕过
// sessionManager 的 unsafe/busy 门控——直接走 CallWorker（与 callPipeWorkerBypassSessionGate
// 同款 raw 路径）。用独立 background ctx + busy-probe 超时（5s），不依赖调用方可能已
// 过期/取消的 ctx。watcher/list_seen_sessions 非写操作（writeOpPolicy
// 返回 false），超时不会标 session unsafe。
func (m *pipeWorkerManager) CallWatcher(ctx context.Context, action string) (map[string]interface{}, error) {
	wctx, cancel := context.WithTimeout(context.Background(), pipeWorkerBusyProbeTimeout())
	defer cancel()
	_ = ctx // 不使用调用方 ctx（超时响应场景调用方 ctx 已过期）
	req := pipeWorkerRequest{
		Version:   pipeWorkerVersion,
		RequestID: newPipeRequestID(),
		Kind:      "call",
		Tool:      "watcher",
		Action:    action,
		SessionID: watcherSessionKey,
	}
	timeout := pipeWorkerBusyProbeTimeout()
	req.DeadlineMS = int(timeout.Milliseconds())
	result, err := m.CallWorker(wctx, watcherSessionKey, req, timeout)
	if err != nil {
		return nil, err
	}
	if !result.Response.Success {
		return result.Response.Data, fmt.Errorf("watcher %s failed: %s", action, result.Response.Message)
	}
	return result.Response.Data, nil
}

const scannerSessionKey = "__session-scanner__"

type scannerTopologyResult struct {
	Sessions                []map[string]interface{}
	Complete                bool
	Diagnostics             []map[string]interface{}
	ActiveSessionID         string
	ActiveSessionObservedAt time.Time
}

func decodeScannerMapArray(data map[string]interface{}, key string) ([]map[string]interface{}, bool, error) {
	value, exists := data[key]
	if !exists {
		return nil, false, nil
	}
	if typed, ok := value.([]map[string]interface{}); ok {
		return typed, true, nil
	}
	items, ok := value.([]interface{})
	if !ok {
		return nil, true, fmt.Errorf("scanner detect_sessions response %s must be an array, got %T", key, value)
	}
	out := make([]map[string]interface{}, 0, len(items))
	for index, item := range items {
		entry, ok := item.(map[string]interface{})
		if !ok {
			return nil, true, fmt.Errorf("scanner detect_sessions response %s[%d] must be an object, got %T", key, index, item)
		}
		out = append(out, entry)
	}
	return out, true, nil
}

func validateScannerSessions(sessions []map[string]interface{}) error {
	for index, session := range sessions {
		sessionID, ok := session["session_id"].(string)
		if !ok || strings.TrimSpace(sessionID) == "" {
			return fmt.Errorf("scanner detect_sessions response sessions[%d].session_id must be a non-empty string", index)
		}
		parsed, err := parseSessionID(sessionID)
		if err != nil || !parsed.MatchByID {
			return fmt.Errorf("scanner detect_sessions response sessions[%d].session_id is invalid: %q", index, sessionID)
		}
	}
	return nil
}

func validateScannerDiagnostics(diagnostics []map[string]interface{}) error {
	for index, issue := range diagnostics {
		phase, ok := issue["phase"].(string)
		if !ok || strings.TrimSpace(phase) == "" {
			return fmt.Errorf("scanner detect_sessions response scan_issues[%d].phase must be a non-empty string", index)
		}
		message, ok := issue["message"].(string)
		if !ok || strings.TrimSpace(message) == "" {
			return fmt.Errorf("scanner detect_sessions response scan_issues[%d].message must be a non-empty string", index)
		}
	}
	return nil
}

// CallScanner returns topology data produced inside the dedicated scanner
// worker. Complete is the authoritative-topology contract; diagnostics explain
// why a successful scan was partial without requiring coordinator string parsing.
func (m *pipeWorkerManager) CallScanner(ctx context.Context) (scannerTopologyResult, error) {
	timeout := pipeWorkerRequestTimeout()
	sctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req := pipeWorkerRequest{
		Version:    pipeWorkerVersion,
		RequestID:  newPipeRequestID(),
		Kind:       "call",
		Tool:       "scanner",
		Action:     "detect_sessions",
		SessionID:  scannerSessionKey,
		DeadlineMS: int(timeout.Milliseconds()),
	}
	result, err := m.CallWorker(sctx, scannerSessionKey, req, timeout)
	if err != nil {
		return scannerTopologyResult{}, err
	}
	if !result.Response.Success {
		return scannerTopologyResult{}, fmt.Errorf("scanner detect_sessions failed: %s", firstNonEmpty(result.Response.Message, result.Response.WaitState))
	}
	complete, ok := boolFromMap(result.Response.Data, "topology_complete")
	if !ok {
		return scannerTopologyResult{}, errors.New("scanner detect_sessions response is missing topology completeness")
	}
	sessions, sessionsPresent, err := decodeScannerMapArray(result.Response.Data, "sessions")
	if err != nil {
		return scannerTopologyResult{}, err
	}
	if complete && !sessionsPresent {
		return scannerTopologyResult{}, errors.New("scanner detect_sessions complete response is missing sessions")
	}
	if err := validateScannerSessions(sessions); err != nil {
		return scannerTopologyResult{}, err
	}
	diagnostics, diagnosticsPresent, err := decodeScannerMapArray(result.Response.Data, "scan_issues")
	if err != nil {
		return scannerTopologyResult{}, err
	}
	if err := validateScannerDiagnostics(diagnostics); err != nil {
		return scannerTopologyResult{}, err
	}
	if !complete && (!diagnosticsPresent || len(diagnostics) == 0) {
		return scannerTopologyResult{}, errors.New("scanner detect_sessions partial response is missing scan diagnostics")
	}
	activeSessionID := canonicalSessionIDInput(firstStringField(result.Response.Data, "active_session_id"))
	activeSessionObservedAtText := strings.TrimSpace(firstStringField(result.Response.Data, "active_session_observed_at"))
	if (activeSessionID == "") != (activeSessionObservedAtText == "") {
		return scannerTopologyResult{}, errors.New("scanner detect_sessions active session evidence is incomplete")
	}
	if activeSessionID != "" {
		if _, err := parseSessionID(activeSessionID); err != nil {
			return scannerTopologyResult{}, fmt.Errorf("scanner detect_sessions active session id is invalid: %w", err)
		}
	}
	var activeSessionObservedAt time.Time
	if activeSessionObservedAtText != "" {
		activeSessionObservedAt, err = time.Parse(time.RFC3339Nano, activeSessionObservedAtText)
		if err != nil {
			return scannerTopologyResult{}, fmt.Errorf("scanner detect_sessions active session timestamp is invalid: %w", err)
		}
	}
	return scannerTopologyResult{
		Sessions:                sessions,
		Complete:                complete,
		Diagnostics:             diagnostics,
		ActiveSessionID:         activeSessionID,
		ActiveSessionObservedAt: activeSessionObservedAt,
	}, nil
}

// HasWorker reports whether a non-closed worker is registered for sessionID.
// Used by the prewarm hook to skip sessions that already have a warm worker (D6).
func (m *pipeWorkerManager) HasWorker(sessionID string) bool {
	key := pipeWorkerKey(canonicalSessionIDInput(sessionID))
	m.mu.Lock()
	w, ok := m.workers[key]
	m.mu.Unlock()
	if !ok {
		return false
	}
	return !w.isClosed()
}

func createNamedPipeServer(pipeName string, access uint32) (*os.File, windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(pipeName)
	if err != nil {
		return nil, 0, err
	}
	securityAttrs, err := currentUserPipeSecurityAttributes()
	if err != nil {
		return nil, 0, err
	}
	handle, err := windows.CreateNamedPipe(
		name,
		access,
		windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT,
		1,
		64*1024,
		64*1024,
		uint32(pipeWorkerStartupTimeout().Milliseconds()),
		securityAttrs,
	)
	if err != nil {
		return nil, 0, err
	}
	return os.NewFile(uintptr(handle), pipeName), handle, nil
}

func currentUserPipeSecurityAttributes() (*windows.SecurityAttributes, error) {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return nil, fmt.Errorf("open current process token: %w", err)
	}
	defer token.Close()
	tokenUser, err := token.GetTokenUser()
	if err != nil {
		return nil, fmt.Errorf("get current process token user: %w", err)
	}
	userSID := tokenUser.User.Sid.String()
	if strings.TrimSpace(userSID) == "" {
		return nil, fmt.Errorf("current process token user SID is empty")
	}
	sddl := fmt.Sprintf("D:P(A;;GA;;;%s)(A;;GA;;;SY)", userSID)
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return nil, fmt.Errorf("create named pipe security descriptor: %w", err)
	}
	return &windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: sd,
	}, nil
}

func connectNamedPipe(handle windows.Handle) error {
	err := windows.ConnectNamedPipe(handle, nil)
	if err == nil || errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		return nil
	}
	return err
}

func openNamedPipeClient(pipeName string, access uint32, timeout time.Duration) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(pipeName)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(timeout)
	var lastErr error
	for {
		handle, err := windows.CreateFile(
			name,
			access,
			0,
			nil,
			windows.OPEN_EXISTING,
			windows.FILE_ATTRIBUTE_NORMAL,
			0,
		)
		if err == nil {
			return os.NewFile(uintptr(handle), pipeName), nil
		}
		lastErr = err
		if time.Now().After(deadline) {
			return nil, lastErr
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func decodeWithContext(ctx context.Context, dec *json.Decoder, out interface{}) error {
	done := make(chan error, 1)
	go func() {
		done <- dec.Decode(out)
	}()
	select {
	case err := <-done:
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("pipe closed before response")
		}
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func handlePipeNotification(notif pipeWorkerNotification) {
	slog.Info("pipe notification received", "event", notif.Event, "session_id", notif.SessionID)
	switch notif.Event {
	case "session_created":
		reservation, reserved := defaultSessionManager.handleSessionCreated(notif.SessionID)
		if reserved {
			go executeDebuggerCandidateVerification(reservation)
		}
	case "session_destroyed":
		defaultSessionManager.unregisterSession(notif.SessionID)
	case "sap_action_dispatched":
		defaultSessionManager.markSAPActionDispatched(notif.SessionID, notif.RequestID)
	case "session.request_started", "session.request_ended", "session.progress", "session.error", "session.abap_scripting":
		defaultSessionManager.recordSessionEvent(notif)
	default:
		slog.Warn("unknown pipe notification event", "event", notif.Event)
	}
}

func validatePipeWorkerRequest(req pipeWorkerRequest) error {
	if req.Version != pipeWorkerVersion {
		return fmt.Errorf("pipe worker request protocol version mismatch: got %d, want %d", req.Version, pipeWorkerVersion)
	}
	if strings.TrimSpace(req.RequestID) == "" {
		return fmt.Errorf("pipe worker request_id is required")
	}
	switch req.Kind {
	case "call", "shutdown":
		return nil
	default:
		return fmt.Errorf("unsupported pipe worker request kind %q", req.Kind)
	}
}

func validatePipeWorkerNotification(notif pipeWorkerNotification) error {
	if notif.Version != pipeWorkerVersion {
		return fmt.Errorf("pipe worker notification protocol version mismatch: got %d, want %d", notif.Version, pipeWorkerVersion)
	}
	if notif.Kind != "notification" {
		return fmt.Errorf("pipe worker notification kind mismatch: got %q", notif.Kind)
	}
	if notif.Event == "sap_action_dispatched" && strings.TrimSpace(notif.RequestID) == "" {
		return fmt.Errorf("sap action notification request_id is required")
	}
	if strings.HasPrefix(notif.Event, "session.") {
		if strings.TrimSpace(notif.SessionID) == "" {
			return fmt.Errorf("session event notification session_id is required")
		}
		if strings.TrimSpace(notif.WorkerEpoch) == "" || notif.WorkerSeq == 0 {
			return fmt.Errorf("session event notification worker epoch and sequence are required")
		}
	}
	return nil
}

func validatePipeWorkerHandshake(handshake pipeWorkerHandshake, token string, expectedPID int, expectedRole, expectedSessionID string) error {
	if handshake.Version != pipeWorkerVersion {
		return fmt.Errorf("pipe worker protocol version mismatch: got %d, want %d", handshake.Version, pipeWorkerVersion)
	}
	if handshake.Kind != "handshake" {
		return fmt.Errorf("pipe worker handshake kind mismatch: got %q", handshake.Kind)
	}
	if !handshake.Success {
		return fmt.Errorf("pipe worker handshake rejected: %s", strings.TrimSpace(handshake.Message))
	}
	if handshake.AuthToken != token {
		return fmt.Errorf("pipe worker handshake token mismatch")
	}
	if handshake.Worker.PID != expectedPID {
		return fmt.Errorf("pipe worker handshake PID mismatch: got %d, want %d", handshake.Worker.PID, expectedPID)
	}
	if handshake.Worker.Role != expectedRole {
		return fmt.Errorf("pipe worker handshake role mismatch: got %q, want %q", handshake.Worker.Role, expectedRole)
	}
	if canonicalSessionIDInput(handshake.Worker.SessionID) != canonicalSessionIDInput(expectedSessionID) {
		return fmt.Errorf("pipe worker handshake session mismatch: got %q, want %q", handshake.Worker.SessionID, expectedSessionID)
	}
	return nil
}

func validatePipeWorkerResponse(req pipeWorkerRequest, resp pipeWorkerResponse) error {
	if resp.Version != pipeWorkerVersion {
		return fmt.Errorf("pipe worker response protocol version mismatch: got %d, want %d", resp.Version, pipeWorkerVersion)
	}
	if resp.Kind != "response" {
		return fmt.Errorf("pipe worker response kind mismatch: got %q", resp.Kind)
	}
	if strings.TrimSpace(resp.RequestID) == "" {
		return fmt.Errorf("pipe worker response request_id is required")
	}
	if resp.RequestID != req.RequestID {
		return fmt.Errorf("pipe worker response request_id mismatch: got %q, want %q", resp.RequestID, req.RequestID)
	}
	return nil
}

func pipeWorkerHandshakeKillReason(handshake pipeWorkerHandshake, token string) string {
	switch {
	case handshake.Version != pipeWorkerVersion:
		return "handshake_version_mismatch"
	case handshake.Kind != "handshake":
		return "handshake_kind_mismatch"
	case !handshake.Success:
		return "handshake_rejected"
	case handshake.AuthToken != token:
		return "handshake_token_mismatch"
	default:
		return "handshake_invalid"
	}
}

func killPipeWorker(cmd *exec.Cmd, reason string) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	slog.Warn("killing pipe worker", "worker_pid", cmd.Process.Pid, "reason", reason)
	_ = cmd.Process.Kill()
}

func killPipeWorkerAndWait(cmd *exec.Cmd, processWait *pipeWorkerProcessWait, reason string, timeout time.Duration) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	killPipeWorker(cmd, reason)
	if timeout <= 0 {
		timeout = pipeWorkerStartupTimeout()
	}
	select {
	case <-processWait.done:
		err := processWait.result()
		slog.Warn("pipe worker process reaped after kill", "worker_pid", cmd.Process.Pid, "reason", reason, "wait_error", err)
	case <-time.After(timeout):
		slog.Warn("pipe worker process did not exit after kill before timeout", "worker_pid", cmd.Process.Pid, "reason", reason, "timeout_ms", timeout.Milliseconds())
	}
}

func setupPipeWorkerLogger(role string) {
	cfg, err := loadRuntimeConfig()
	if err != nil {
		return
	}
	role = sanitizePipeNamePart(firstNonEmpty(role, "worker"))
	logPath := filepath.Join(cfg.WorkerLogDir, fmt.Sprintf("worker-%s-%d.log", role, os.Getpid()))
	writer := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    cfg.LogMaxSize,
		MaxBackups: cfg.LogMaxBackups,
		MaxAge:     cfg.LogMaxAge,
		Compress:   true,
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: config.ParseLogLevel(cfg.LogLevel),
	})))
}

func loadRuntimeConfig() (*config.Config, error) {
	return config.GetConfig()
}

func newPipeName(role string) string {
	return `\\.\pipe\sap-gui-mcp-` + fmt.Sprint(os.Getpid()) + "-" + sanitizePipeNamePart(role) + "-" + mustNewPipeToken()
}

func newPipeRequestID() string {
	return time.Now().UTC().Format("20060102T150405.000000000Z") + "-" + mustNewPipeToken()
}

func newPipeToken() (string, error) {
	var b [32]byte
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		return "", fmt.Errorf("generate secure random token: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

func mustNewPipeToken() string {
	token, err := newPipeToken()
	if err != nil {
		panic(err)
	}
	return token
}

func pipeWorkerArgs(commandPipeName, eventPipeName, role, sessionID string) []string {
	args := []string{
		pipeWorkerArg,
		pipeWorkerCommandPipeArg, commandPipeName,
		pipeWorkerEventPipeArg, eventPipeName,
		"--worker-role", role,
	}
	if sessionID != "" {
		args = append(args, "--session-id", sessionID)
	}
	return args
}

func pipeWorkerEnvironment(token string) []string {
	prefix := pipeWorkerAuthTokenEnv + "="
	env := make([]string, 0, len(os.Environ())+1)
	for _, item := range os.Environ() {
		if !strings.HasPrefix(item, prefix) {
			env = append(env, item)
		}
	}
	return append(env, prefix+token)
}

func sanitizePipeNamePart(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "worker"
	}
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-_")
	if out == "" {
		return "worker"
	}
	return out
}

func shortHash(value string) string {
	encoded := hex.EncodeToString([]byte(value))
	if len(encoded) > 16 {
		return encoded[:16]
	}
	return encoded
}

func stringPayload(payload map[string]interface{}, key string) string {
	if payload == nil {
		return ""
	}
	value, ok := payload[key]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func rawStringPayload(payload map[string]interface{}, key string) string {
	if payload == nil {
		return ""
	}
	if value, ok := payload[key]; ok && value != nil {
		return fmt.Sprint(value)
	}
	return ""
}

func intPayload(payload map[string]interface{}, key string) (int, bool) {
	if payload == nil {
		return 0, false
	}
	return strictIntFromAny(payload[key])
}

func boolPayload(payload map[string]interface{}, key string) (bool, bool) {
	if payload == nil {
		return false, false
	}
	switch value := payload[key].(type) {
	case bool:
		return value, true
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "true", "1", "yes", "y":
			return true, true
		case "false", "0", "no", "n":
			return false, true
		default:
			return false, false
		}
	case int:
		return value != 0, true
	case int32:
		return value != 0, true
	case int64:
		return value != 0, true
	case float64:
		return value != 0, true
	default:
		return false, false
	}
}

func boolPayloadDefault(payload map[string]interface{}, key string, defaultValue bool) bool {
	if value, ok := boolPayload(payload, key); ok {
		return value
	}
	return defaultValue
}

func pipeWorkerDataResponse(resp pipeWorkerResponse, data map[string]interface{}, message string, err error) pipeWorkerResponse {
	if err != nil {
		resp.WaitState = "sap_com_error"
		resp.ErrorCode = "sap_com_error"
		resp.Message = err.Error()
		if data != nil {
			resp.Data = data
		}
		return resp
	}
	if data == nil {
		data = map[string]interface{}{}
	}
	resp.Success = true
	resp.WaitState = "ok"
	resp.Message = firstNonEmpty(stringPayload(data, "message"), message)
	resp.Data = data
	resp.Data["dispatch_method"] = "pipe_worker"
	return resp
}

func ensurePipeWorkerSapgui() error {
	pipeWorkerSapguiInitOnce.Do(func() {
		pipeWorkerSapguiInitErr = initPipeWorkerSapgui()
	})
	return pipeWorkerSapguiInitErr
}

func workerSapApplication(execution *utils.ComExecutionContext) (*sapgui.GuiApplication, error) {
	app, err := sapgui.NewGuiApplication(execution)
	if err != nil {
		return nil, fmt.Errorf("get SAP GUI application in pipe worker: %w", err)
	}
	return app, nil
}

// adviseWorkerEventSink 在 worker 进程的 ComManager STA 内注册一个仅记日志的事件 sink，
// 接收 SAP GUI Application 级事件（CreateSession 等）。失败仅告警不阻断 worker 启动。
//
// 触发点：worker 首次初始化 sapgui 之后（COM STA 已启动）。NewGuiApplication 只创建
// 惰性 ComLocator（不触发第二次 ROT 绑定）；AdviseEvents 内复用 ComManager 缓存的
// ScriptingEngine（首次绑定时建立）。handler 经 utils 同步只读 borrowed Session.Id（no-reenter 合规）。
func adviseWorkerEventSink() {
	execution := utils.NewComExecutionContext(context.Background(), utils.ComTaskPolicyBounded)
	app, err := sapgui.NewGuiApplication(execution)
	if err != nil {
		slog.Warn("worker event sink: NewGuiApplication failed", "error", err)
		return
	}
	defer app.Release()
	handler := func(event sapgui.GuiEventType, args []interface{}) {
		sessionID := utils.SessionIDFromEventArgs(args)
		slog.Info("sap gui application event", "event", event.String(), "dispid", int(event), "session_id", sessionID)
		switch event {
		case sapgui.SapApplicationCreateSessionEvent:
			workerEventRegistry.add(sessionID)
			pushNotification("session_created", normalizeEventSessionID(sessionID))
		case sapgui.SapApplicationDestroySessionEvent:
			workerEventRegistry.remove(sessionID)
			pushNotification("session_destroyed", normalizeEventSessionID(sessionID))
		}
	}
	if _, err := app.AdviseEvents(handler); err != nil {
		slog.Warn("worker event sink: AdviseEvents failed", "error", err)
	}
}

func workerServerSession(req pipeWorkerRequest) (*sapgui.GuiSession, string, error) {
	execution, err := workerCOMExecutionContext(req)
	if err != nil {
		return nil, "", err
	}
	if err := ensurePipeWorkerSapgui(); err != nil {
		return nil, "", err
	}
	parsed, err := parseSessionID(req.SessionID)
	if err != nil || !parsed.MatchByID {
		return nil, "", fmt.Errorf("invalid session id %q", req.SessionID)
	}
	ref := sessionIDFromIndexes(parsed.ConnectionIndex, parsed.SessionIndex)
	session, err := newWorkerGuiSession(execution, ref)
	if err != nil {
		return nil, "", err
	}
	return session, ref, nil
}

func workerCOMExecutionContext(req pipeWorkerRequest) (*utils.ComExecutionContext, error) {
	if req.COMExecution == nil || req.COMExecution.Context == nil {
		return nil, errors.New("worker request is missing COM execution context")
	}
	return req.COMExecution, nil
}

func workerSessionList(req pipeWorkerRequest) (map[string]interface{}, error) {
	slog.Debug("workerSessionList: starting",
		"worker_pid", os.Getpid())

	execution, err := workerCOMExecutionContext(req)
	if err != nil {
		return nil, err
	}
	if err := ensurePipeWorkerSapgui(); err != nil {
		slog.Error("workerSessionList: failed to ensure sapgui",
			"worker_pid", os.Getpid(),
			"error", err)
		return nil, err
	}

	slog.Debug("workerSessionList: creating server",
		"worker_pid", os.Getpid())
	srv := NewServer()

	slog.Debug("workerSessionList: getting SAP application",
		"worker_pid", os.Getpid())
	app, err := workerSapApplication(execution)
	if err != nil {
		slog.Error("workerSessionList: failed to get SAP application",
			"worker_pid", os.Getpid(),
			"error", err)
		return nil, err
	}
	defer app.Release()

	slog.Debug("workerSessionList: calling listSessions",
		"worker_pid", os.Getpid())
	sessions := srv.listSessions(app)

	slog.Info("workerSessionList: completed",
		"worker_pid", os.Getpid(),
		"session_count", len(sessions))

	return map[string]interface{}{
		"session_count": len(sessions),
		"sessions":      sessions,
	}, nil
}

func workerDetectSessions(req pipeWorkerRequest) (map[string]interface{}, error) {
	execution, err := workerCOMExecutionContext(req)
	if err != nil {
		return nil, err
	}
	if err := ensurePipeWorkerSapgui(); err != nil {
		return nil, err
	}
	app, err := workerSapApplication(execution)
	if err != nil {
		return nil, err
	}
	defer app.Release()
	activeSessionID := ""
	activeSessionObservedAt := ""
	activeSession, activeErr := app.ActiveSession()
	if activeErr != nil {
		slog.Debug("scanner active session observation unavailable", "error", activeErr)
	} else if activeSession == nil {
		slog.Debug("scanner active session observation returned no session")
	} else {
		rawID, idErr := activeSession.Id()
		activeSession.Release()
		if idErr != nil {
			slog.Debug("scanner active session id unavailable", "error", idErr)
		} else {
			activeSessionID = sessionIDFromID(rawID)
			if activeSessionID == "" {
				slog.Debug("scanner active session id is not canonical", "raw_id", rawID)
			} else {
				activeSessionObservedAt = time.Now().UTC().Format(time.RFC3339Nano)
			}
		}
	}
	connections, err := app.Connections()
	if err != nil {
		return nil, err
	}
	defer connections.Release()

	sessions := make([]map[string]interface{}, 0)
	issues := make([]map[string]interface{}, 0)
	connectionsScanned := 0
	addIssue := func(phase string, connIndex, sessionIndex int, err error) {
		issue := map[string]interface{}{
			"phase":            phase,
			"connection_index": connIndex,
			"message":          err.Error(),
		}
		if sessionIndex >= 0 {
			issue["session_index"] = sessionIndex
		}
		issues = append(issues, issue)
	}
	connectionCount32, countErr := connections.Count()
	connectionCount := int(connectionCount32)
	if countErr != nil {
		connectionCount = 0
		addIssue("count_connections", -1, -1, countErr)
	}
	for connIndex := 0; connIndex < connectionCount; connIndex++ {
		connectionComponent, err := connections.ElementAt(connIndex)
		if err != nil {
			addIssue("resolve_connection", connIndex, -1, err)
			continue
		}
		connection := sapgui.NewGuiConnectionFromRef(connectionComponent.Ref())
		connectionComponent.Release()
		if connection == nil {
			addIssue("wrap_connection", connIndex, -1, errors.New("connection locator could not be wrapped"))
			continue
		}
		sessionCollection, err := connection.Sessions()
		if err != nil {
			connection.Release()
			addIssue("enumerate_sessions", connIndex, -1, err)
			continue
		}
		sessionCount32, err := sessionCollection.Count()
		if err != nil {
			sessionCollection.Release()
			connection.Release()
			addIssue("count_sessions", connIndex, -1, err)
			continue
		}
		sessionCount := int(sessionCount32)
		connectionsScanned++
		for sessionIndex := 0; sessionIndex < sessionCount; sessionIndex++ {
			sessionComponent, err := sessionCollection.ElementAt(sessionIndex)
			if err != nil {
				addIssue("resolve_session", connIndex, sessionIndex, err)
				continue
			}
			// ElementAt 只用于确认目标 session 存在，session_id 仍由
			// connection/session index 生成，不额外读取 COM Id。
			sessionComponent.Release()
			sessionID := sessionIDFromIndexes(connIndex, sessionIndex)
			data := map[string]interface{}{
				"session_id":       sessionID,
				"connection_index": connIndex,
				"session_index":    sessionIndex,
			}
			sessions = append(sessions, data)
		}
		sessionCollection.Release()
		connection.Release()
	}
	return map[string]interface{}{
		"connection_count":           connectionCount,
		"connections_scanned_count":  connectionsScanned,
		"session_count":              len(sessions),
		"sessions":                   sessions,
		"topology_complete":          len(issues) == 0,
		"scan_issues":                issues,
		"active_session_id":          activeSessionID,
		"active_session_observed_at": activeSessionObservedAt,
	}, nil
}

// workerListAllSessionWindows lists windows for all sessions
func workerListAllSessionWindows(req pipeWorkerRequest) (map[string]interface{}, error) {
	execution, err := workerCOMExecutionContext(req)
	if err != nil {
		return nil, err
	}
	if err := ensurePipeWorkerSapgui(); err != nil {
		return nil, err
	}
	srv := NewServer()
	app, err := workerSapApplication(execution)
	if err != nil {
		return nil, err
	}
	defer app.Release()

	sessions := srv.listSessions(app)
	sessionWindows := make([]map[string]interface{}, 0, len(sessions))

	for _, sessionData := range sessions {
		sessionID, ok := sessionData["session_id"].(string)
		if !ok {
			continue
		}
		sessionReq := req
		sessionReq.SessionID = sessionID
		session, _, err := workerServerSession(sessionReq)
		if err != nil {
			continue
		}
		windows := srv.listActiveWindows(session)
		session.Release()

		windowCount := 0
		if windows != nil {
			windowCount = len(windows)
		}

		entry := map[string]interface{}{
			"session_id":    sessionID,
			"is_current":    sessionData["is_current"],
			"is_active":     sessionData["is_active"],
			"session_state": slimSessionResponse(cloneMap(sessionData)),
			"busy":          sessionData["busy"],
			"windows":       windows,
			"window_count":  windowCount,
		}
		if rawID, ok := sessionData["id"]; ok {
			entry["diagnostics"] = map[string]interface{}{"raw_session_id": rawID}
		}
		sessionWindows = append(sessionWindows, entry)
	}

	return map[string]interface{}{
		"success":       true,
		"scope":         "all_sessions",
		"session_count": len(sessionWindows),
		"sessions":      sessionWindows,
	}, nil
}

func discoverWorkerSessionID(app *sapgui.GuiApplication, preferredSID string) (string, error) {
	preferredSID = strings.TrimSpace(preferredSID)
	if preferredSID == "" {
		session, err := app.ActiveSession()
		if err != nil || session == nil {
			return "", fmt.Errorf("no active SAP session")
		}
		defer session.Release()
		rawID, idErr := session.Id()
		if idErr != nil {
			return "", fmt.Errorf("read active SAP session id: %w", idErr)
		}
		ref := sessionIDFromID(rawID)
		if ref == "" {
			return "", fmt.Errorf("active SAP session has no canonical id")
		}
		return ref, nil
	}

	connections, err := app.Connections()
	if err != nil {
		return "", fmt.Errorf("get SAP connections: %w", err)
	}
	defer connections.Release()

	wantedSID := strings.ToUpper(preferredSID)
	connectionCount, countErr := connections.Count()
	if countErr != nil {
		return "", fmt.Errorf("count SAP connections: %w", countErr)
	}
	for connIdx := 0; connIdx < int(connectionCount); connIdx++ {
		connComp, err := connections.ElementAt(connIdx)
		if err != nil {
			continue
		}
		conn := sapgui.NewGuiConnectionFromRef(connComp.Ref())
		connComp.Release()
		if conn == nil {
			continue
		}

		sessions, err := conn.Sessions()
		conn.Release()
		if err != nil {
			continue
		}
		sessionCount, sessCountErr := sessions.Count()
		if sessCountErr != nil {
			sessions.Release()
			continue
		}
		for sessIdx := 0; sessIdx < int(sessionCount); sessIdx++ {
			sessComp, err := sessions.ElementAt(sessIdx)
			if err != nil {
				continue
			}
			session := sapgui.NewGuiSessionFromRef(sessComp.Ref())
			sessComp.Release()
			if session == nil {
				continue
			}
			info, err := session.Info()
			if err != nil {
				session.Release()
				continue
			}
			matches := strings.EqualFold(strings.TrimSpace(info.SystemName()), wantedSID)
			info.Release()
			session.Release()
			if matches {
				sessions.Release()
				return sessionIDFromIndexes(connIdx, sessIdx), nil
			}
		}
		sessions.Release()
	}

	return "", fmt.Errorf("no session found for SID %s", preferredSID)
}

func workerRecoverExistingSession(req pipeWorkerRequest, system string) (map[string]interface{}, error) {
	execution, err := workerCOMExecutionContext(req)
	if err != nil {
		return nil, err
	}
	if err := ensurePipeWorkerSapgui(); err != nil {
		return nil, err
	}
	app, err := workerSapApplication(execution)
	if err != nil {
		return nil, err
	}
	defer app.Release()

	// Unknown sessions are discovered through the bounded application bootstrap.
	// Once identified, all session access uses the request-bound canonical locator.
	sessionID, err := discoverWorkerSessionID(app, system)
	if err != nil {
		// No existing session, proceed with normal login flow
		return map[string]interface{}{
			"recovered": false,
			"system":    system,
		}, nil
	}

	data := map[string]interface{}{
		"recovered":  true,
		"session_id": sessionID, // Now returns actual sessionID like "con[0]/ses[0]"
		"system":     system,
		"message":    "SAP Logon is already running, recovered existing session",
	}
	req.SessionID = sessionID
	if info, err := workerSessionInfo(req); err == nil {
		for key, value := range info {
			data[key] = value
		}
	}
	return slimSessionResponse(data), nil
}

func workerLogin(req pipeWorkerRequest, payload map[string]interface{}) (map[string]interface{}, error) {
	execution, err := workerCOMExecutionContext(req)
	if err != nil {
		return nil, err
	}
	if err := ensurePipeWorkerSapgui(); err != nil {
		return nil, err
	}
	params := loginParams{
		System:      rawStringPayload(payload, "system"),
		ConnStr:     rawStringPayload(payload, "conn_str"),
		Client:      rawStringPayload(payload, "client"),
		User:        rawStringPayload(payload, "user"),
		Password:    rawStringPayload(payload, "password"),
		Language:    rawStringPayload(payload, "language"),
		UsingConfig: boolPayloadDefault(payload, "using_config", false),
	}
	if strings.TrimSpace(params.Language) == "" {
		params.Language = "EN"
	}
	app, err := workerSapApplication(execution)
	if err != nil {
		return nil, err
	}
	defer app.Release()
	session, err := performRobustLogin(app, params.ConnStr, params.Client, params.User, params.Password, params.Language, execution)
	if err != nil && !isLoginSubmittedIncompleteError(err) {
		if session != nil {
			session.Release()
		}
		return nil, err
	}
	if session == nil {
		return nil, fmt.Errorf("login did not return a SAP session")
	}
	defer session.Release()
	// Session identity is returned without caching it in Server.
	rawSessionID, idErr := session.Id()
	if idErr != nil {
		return nil, fmt.Errorf("read login session id: %w", idErr)
	}
	sessionID := sessionIDFromID(rawSessionID)
	operationState := "completed"
	message := "Login successful"
	verified := true
	if isLoginSubmittedIncompleteError(err) {
		operationState = "login_submitted"
		message = "SAP login was submitted. Final verification is incomplete; check existing session instead of retrying login."
		verified = false
	}
	data := map[string]interface{}{
		"success":            true,
		"operation_state":    operationState,
		"verified":           verified,
		"session_id":         sessionID,
		"system":             params.System,
		"user":               params.User,
		"client":             params.Client,
		"language":           params.Language,
		"do_not_retry_login": operationState == "login_submitted",
		"next_action":        "check_existing_session",
		"message":            message,
	}
	addSessionSafetyWarning(data)
	req.SessionID = sessionID
	if info, err := workerSessionInfo(req); err == nil {
		for key, value := range info {
			data[key] = value
		}
	}
	if operationState == "completed" {
		delete(data, "do_not_retry_login")
		delete(data, "next_action")
	}
	return openSapLogonPadResponse(data), nil
}

func workerSessionInfo(req pipeWorkerRequest) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	rawSessionID, idErr := session.Id()
	if idErr != nil {
		return nil, fmt.Errorf("read session id: %w", idErr)
	}
	data := map[string]interface{}{
		"session_id":     resolvedRef,
		"raw_session_id": responseElementID(rawSessionID),
		"login_screen":   isLoginScreen(session),
	}
	addSessionSafetyWarning(data)

	// Get session info with busy check
	if sessionInfo, err := getSessionInfo(session); err == nil {
		for key, value := range sessionInfo {
			data[key] = value
		}
	}

	if comp, err := session.FindById("wnd[0]/sbar"); err == nil {
		if sbar := comp.AsGuiStatusbar(); sbar != nil {
			data["statusbar"] = map[string]interface{}{
				"message_type":     coalesceStringCall(sbar.MessageType),
				"message_text":     coalesceStringCall(sbar.Text),
				"message_as_popup": coalesceBoolCall(sbar.MessageAsPopup),
			}
		}
		comp.Release()
	}
	if comp, err := session.FindById("wnd[0]/titl"); err == nil {
		if titl := comp.AsGuiTitlebar(); titl != nil {
			data["titlebar"] = map[string]interface{}{
				"title":   coalesceStringCall(titl.Text),
				"tooltip": coalesceStringCall(titl.Tooltip),
			}
		}
		comp.Release()
	}
	return slimSessionResponse(data), nil
}

func workerSessionBusy(req pipeWorkerRequest) (map[string]interface{}, error) {
	execution, err := workerCOMExecutionContext(req)
	if err != nil {
		return nil, err
	}
	if err := ensurePipeWorkerSapgui(); err != nil {
		return nil, err
	}
	identity, err := utils.ReadIdleSessionIdentityByID(execution, req.SessionID)
	data := map[string]interface{}{
		"session_id":          identity.SessionID,
		"busy_known":          identity.BusyKnown,
		"probe_phase":         identity.Phase,
		"com_thread_occupied": false,
	}
	if identity.BusyKnown {
		data["busy"] = identity.Busy
	}
	if identity.BusyKnown && !identity.Busy {
		data["round_trips"] = identity.RoundTrips
		data["transaction"] = identity.Transaction
		data["program"] = identity.Program
		data["screen_number"] = identity.ScreenNumber
		data["session_number"] = identity.SessionNumber
		data["system_session_id"] = identity.SystemSessionID
	}
	if err != nil {
		return data, err
	}
	return data, nil
}

func workerVerifyDebuggerSession(req pipeWorkerRequest) (map[string]interface{}, error) {
	execution, err := workerCOMExecutionContext(req)
	if err != nil {
		return nil, err
	}
	if err := ensurePipeWorkerSapgui(); err != nil {
		return nil, err
	}
	identity, err := utils.ReadIdleSessionIdentityByID(execution, req.SessionID)
	data := map[string]interface{}{
		"session_id":        identity.SessionID,
		"busy_known":        identity.BusyKnown,
		"probe_phase":       identity.Phase,
		"window_accessible": identity.WindowID == "wnd[0]",
		"window_id":         identity.WindowID,
		"program":           identity.Program,
		"transaction":       identity.Transaction,
		"screen_number":     identity.ScreenNumber,
		"signature_matched": false,
		"verified":          false,
	}
	if identity.BusyKnown {
		data["busy"] = identity.Busy
	}
	if err != nil {
		return data, err
	}
	if identity.Busy {
		return data, nil
	}

	program := strings.ToUpper(strings.TrimSpace(identity.Program))
	transaction := strings.ToUpper(strings.TrimSpace(identity.Transaction))
	reason := ""
	if program == "RSTPDAMAIN" || program == "SAPLSTPDA" {
		reason = "debugger_program"
	} else if transaction == "S000" && identity.ScreenNumber == 100 {
		reason = "debugger_transaction_screen"
	}
	if reason != "" {
		data["signature_matched"] = true
		data["verified"] = true
		data["verification_reason"] = reason
	}
	return data, nil
}

func workerSessionWaitProcessing(req pipeWorkerRequest, timeoutSec int) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
	start := time.Now()
	err = safeWaitForProcessing(session, timeoutSec)
	elapsed := time.Since(start)
	data := map[string]interface{}{
		"session_id":          resolvedRef,
		"com_thread_occupied": false,
		"elapsed_ms":          elapsed.Milliseconds(),
	}
	if err != nil {
		data["success"] = false
		data["timeout"] = true
		data["wait_state"] = "timeout"
		data["error_code"] = "wait_timeout"
		data["message"] = fmt.Sprintf("Wait for processing timed out after %.1f seconds", elapsed.Seconds())
		data["hint"] = "This session may be blocked while another SAP session/window is active. Use check_gui_busy scope=all_sessions or session_manage action=list if a new session may have opened."
		return data, nil
	}
	data["success"] = true
	data["wait_state"] = "ok"
	data["message"] = "Processing completed"
	return data, nil
}

func workerListWindows(req pipeWorkerRequest, scope string) (map[string]interface{}, error) {
	if strings.EqualFold(scope, "all_sessions") || strings.EqualFold(scope, "all") {
		// Use workerListAllSessionWindows to get windows for all sessions
		return workerListAllSessionWindows(req)
	}
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	srv := NewServer()
	windows := srv.listActiveWindows(session)
	return map[string]interface{}{
		"session_id":   resolvedRef,
		"window_count": len(windows),
		"windows":      windows,
	}, nil
}

func workerSessionCreate(req pipeWorkerRequest) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	if err := session.CreateSession(); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"session_id": resolvedRef,
		"action":     "session.create",
	}, nil
}

func workerGuiTreeRead(req pipeWorkerRequest, payload map[string]interface{}) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	srv := NewServer()
	depth, ok := intPayload(payload, "depth")
	if !ok || depth < 1 {
		depth = 20
	}
	filter := firstNonEmpty(stringPayload(payload, "filter"), "all")
	windowID := stringPayload(payload, "window_id")
	windowCtx, err := srv.resolveWindowContext(session, windowID)
	if err != nil {
		return nil, err
	}

	rootID := stringPayload(payload, "root")
	if rootID == "" {
		rootID = windowCtx.ID
	}
	rootComp, err := session.FindById(rootID)
	if err != nil {
		return nil, err
	}
	defer rootComp.Release()
	rootContainer := &sapgui.GuiContainer{GuiComponent: *rootComp}
	children, err := rootContainer.Children()
	if err != nil {
		return nil, err
	}
	defer children.Release()
	tree, err := srv.buildGuiTree(children, 0, depth, filter, false)
	if err != nil {
		return nil, err
	}
	screenInfo := srv.getScreenInfo(session, windowCtx)
	actionButtons := srv.getActionBar(session, windowCtx, true)
	windows := srv.listActiveWindows(session)
	guiDomTree := BuildGuiDomStructure(screenInfo, tree, actionButtons)
	delete(guiDomTree, "hints")
	result := map[string]interface{}{
		"schema_version": "gui_tree_result.v1",
		"session_id":     resolvedRef,
		"request": map[string]interface{}{
			"window_id": responseElementID(windowID),
			"root":      responseElementID(rootID),
			"depth":     depth,
			"filter":    filter,
		},
		"screen":       buildGuiTreeScreenSummary(screenInfo, windowCtx),
		"modals":       buildModalSummary(windows),
		"gui_dom_tree": guiDomTree,
		"guidance": map[string]interface{}{
			"tree_scope":       "Direct children of the resolved window.",
			"important_fields": "Read gui_dom_tree.important_fields before changing values.",
			"override_root":    "Pass root to scope traversal and reduce response size.",
			"modal_windows":    "Handle modal windows before operating on the main screen.",
			"dispatch_method":  "pipe_worker",
			"worker_isolation": "All SAP GUI COM reads for this DOM were performed in the pipe worker.",
		},
	}
	return result, nil
}

// workerScreenProbe is the lightweight read path for send_command. Instead of the
// full DOM walk that workerGuiTreeRead performs (depth 20, filter "all", recursing
// into ALV grids / trees / table controls), it walks only plain visual containers
// under wnd[0]/usr to collect direct input fields, and reads tbar[1] via getActionBar.
// It emits the same gui_dom_tree structure as workerGuiTreeRead so the existing
// send_command consumers (sendCommandScreenFromGuiTree / sendCommandToolbarFromGuiTree
// / sendCommandUserAreaFromGuiTree) can read it without any contract change.
func workerScreenProbe(req pipeWorkerRequest, payload map[string]interface{}) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	srv := NewServer()

	windowID := stringPayload(payload, "window_id")
	windowCtx, err := srv.resolveWindowContext(session, windowID)
	if err != nil {
		return nil, err
	}

	rootID := stringPayload(payload, "root")
	if rootID == "" {
		rootID = windowCtx.ID
	}
	rootComp, err := session.FindById(rootID)
	if err != nil {
		return nil, err
	}
	defer rootComp.Release()
	rootContainer := &sapgui.GuiContainer{GuiComponent: *rootComp}
	children, err := rootContainer.Children()
	if err != nil {
		return nil, err
	}
	defer children.Release()
	// probe=true prunes descent into shell/grid/tree/table subtrees and skips the
	// deep attachTreePreview / attachInnerShellInfo reads. depth is generous because
	// the pruning, not a shallow cap, is what bounds the cost.
	tree, err := srv.buildGuiTree(children, 0, 20, "all", true)
	if err != nil {
		return nil, err
	}
	screenInfo := srv.getScreenInfo(session, windowCtx)
	// Only tbar[1] (application) buttons are consumed by send_command; skip tbar[0].
	actionButtons := srv.getActionBar(session, windowCtx, false)
	windows := srv.listActiveWindows(session)
	guiDomTree := BuildGuiDomStructure(screenInfo, tree, actionButtons)
	delete(guiDomTree, "hints")
	result := map[string]interface{}{
		"session_id": resolvedRef,
		"request": map[string]interface{}{
			"window_id": responseElementID(windowID),
			"root":      responseElementID(rootID),
			"mode":      "screen_probe",
		},
		"screen":       buildGuiTreeScreenSummary(screenInfo, windowCtx),
		"modals":       buildModalSummary(windows),
		"gui_dom_tree": guiDomTree,
	}
	return result, nil
}

func workerFindByID(req pipeWorkerRequest, elementID string, raiseError bool) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	component, err := session.FindById(elementID)
	if err != nil {
		if !raiseError {
			return map[string]interface{}{
				"found":      false,
				"element_id": elementID,
				"session_id": resolvedRef,
			}, nil
		}
		return nil, err
	}
	defer component.Release()
	result := map[string]interface{}{
		"found":      true,
		"session_id": resolvedRef,
		"element_id": responseElementID(elementID),
	}
	if documentedType, ok := sapgui.ComponentTypeFromID(elementID); ok {
		result["element_type"] = documentedType
		result["effective_type"] = documentedType
		return result, nil
	}
	typeInfo := component.ResolveTypeInfo()
	if typeInfo.Err != nil {
		return nil, typeInfo.Err
	}
	result["element_type"] = typeInfo.RawType
	if name, nameErr := component.Name(); nameErr == nil {
		result["name"] = name
	}
	if containerType, containerErr := component.ContainerType(); containerErr == nil {
		result["container_type"] = containerType
		result["is_container"] = containerType == "1"
	}
	if typeInfo.EffectiveType != "" {
		result["effective_type"] = typeInfo.EffectiveType
	}
	if typeInfo.SubType != "" {
		result["shell_sub_type"] = typeInfo.SubType
	}
	return result, nil
}

func workerMenuList(req pipeWorkerRequest) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	srv := NewServer()
	mbarComp, err := session.FindById("wnd[0]/mbar")
	if err != nil {
		return nil, err
	}
	defer mbarComp.Release()
	menubar := mbarComp.AsGuiMenubar()
	if menubar == nil {
		return nil, fmt.Errorf("wnd[0]/mbar is not a GuiMenubar")
	}
	children, err := menubar.Children()
	if err != nil {
		return nil, err
	}
	defer children.Release()
	count32, countErr := children.Count()
	if countErr != nil {
		return nil, fmt.Errorf("count menubar children: %w", countErr)
	}
	count := int(count32)
	topMenus := make([]map[string]interface{}, 0)
	limit := count
	if limit >= 2 {
		limit = count - 2
	}
	for i := 0; i < limit; i++ {
		comp, err := children.ElementAt(i)
		if err != nil {
			continue
		}
		menu := comp.AsGuiMenu()
		if menu == nil {
			comp.Release()
			continue
		}
		enabled, known := menuAvailability(menu)
		if !known || !enabled {
			comp.Release()
			continue
		}
		node := srv.buildMenuNode(menu, comp)
		if subItems := srv.buildMenuTree(menu); len(subItems) > 0 {
			node["children"] = subItems
		}
		topMenus = append(topMenus, node)
		comp.Release()
	}
	return map[string]interface{}{
		"session_id": resolvedRef,
		"menus":      topMenus,
		"tip":        "Use select_menu with the menu id to execute an enabled menu item.",
	}, nil
}

func workerStatusbarMessage(req pipeWorkerRequest) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	component, err := session.FindById("wnd[0]/sbar")
	if err != nil {
		return nil, err
	}
	defer component.Release()
	statusbar := component.AsGuiStatusbar()
	if statusbar == nil {
		return nil, fmt.Errorf("wnd[0]/sbar is not a GuiStatusbar")
	}
	messageType := coalesceStringCall(statusbar.MessageType)
	result := map[string]interface{}{
		"session_id":       resolvedRef,
		"message_type":     messageType,
		"message_text":     coalesceStringCall(statusbar.Text),
		"message_as_popup": coalesceBoolCall(statusbar.MessageAsPopup),
		"type_description": messageTypeDescription(messageType),
		"has_error":        messageType == "E" || messageType == "A",
		"has_warning":      messageType == "W",
		"is_success":       messageType == "S",
		"is_info":          messageType == "I",
		"has_message":      messageType != "",
	}
	if value := coalesceStringCall(statusbar.MessageId); value != "" {
		result["message_id"] = value
	}
	if value := coalesceStringCall(statusbar.MessageNumber); value != "" {
		result["message_number"] = value
	}
	if value, err := statusbar.MessageHasLongText(); err == nil {
		result["has_long_text"] = value
	}
	return result, nil
}

func workerStatusbarPane(req pipeWorkerRequest, paneIndex int) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	paneID := fmt.Sprintf("wnd[0]/sbar/pane[%d]", paneIndex)
	component, err := session.FindById(paneID)
	if err != nil {
		return nil, err
	}
	defer component.Release()
	pane := component.AsGuiStatusPane()
	if pane == nil {
		return nil, fmt.Errorf("%s is not a GuiStatusPane", paneID)
	}
	return map[string]interface{}{
		"session_id": resolvedRef,
		"pane_index": paneIndex,
		"text":       coalesceStringCall(pane.Text),
	}, nil
}

func workerStatusbarWaitMessage(req pipeWorkerRequest, messageType string, timeoutSec int) (map[string]interface{}, error) {
	if timeoutSec <= 0 {
		timeoutSec = 10
	}
	start := time.Now()
	deadline := start.Add(time.Duration(timeoutSec) * time.Second)
	for time.Now().Before(deadline) {
		data, err := workerStatusbarMessage(req)
		if err == nil {
			currentType, _ := data["message_type"].(string)
			if currentType != "" && (messageType == "" || currentType == messageType) {
				data["found"] = true
				data["wait_time_ms"] = time.Since(start).Milliseconds()
				return data, nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return map[string]interface{}{
		"found":        false,
		"timeout":      true,
		"wait_time_ms": time.Since(start).Milliseconds(),
	}, nil
}

func workerWindowInfo(req pipeWorkerRequest, elementID string) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	component, err := session.FindById(elementID)
	if err != nil {
		return nil, err
	}
	defer component.Release()
	info := map[string]interface{}{
		"session_id": resolvedRef,
		"element_id": responseElementID(elementID),
	}
	if mw := component.AsGuiMainWindow(); mw != nil {
		info["type"] = "GuiMainWindow"
		info["title"] = coalesceStringCall(mw.Title)
		if value, err := mw.Left(); err == nil {
			info["left"] = value
		}
		if value, err := mw.Top(); err == nil {
			info["top"] = value
		}
		if value, err := mw.Width(); err == nil {
			info["width"] = value
		}
		if value, err := mw.Height(); err == nil {
			info["height"] = value
		}
		if value, err := mw.IsMaximized(); err == nil {
			info["is_maximized"] = value
		}
		if value, err := mw.Iconic(); err == nil {
			info["is_minimized"] = value
		}
		return info, nil
	}
	if modal := component.AsGuiModalWindow(); modal != nil {
		info["type"] = "GuiModalWindow"
		info["title"] = coalesceStringCall(modal.Title)
		if value, err := modal.Left(); err == nil {
			info["left"] = value
		}
		if value, err := modal.Top(); err == nil {
			info["top"] = value
		}
		if value, err := modal.Width(); err == nil {
			info["width"] = value
		}
		if value, err := modal.Height(); err == nil {
			info["height"] = value
		}
		if value, err := modal.Iconic(); err == nil {
			info["is_minimized"] = value
		}
		if value, err := modal.IsPopupDialog(); err == nil {
			info["is_popup_dialog"] = value
		}
		if value := coalesceStringCall(modal.PopupDialogText); value != "" {
			info["popup_dialog_text"] = value
		}
		return info, nil
	}
	return nil, fmt.Errorf("element %s is not a window", elementID)
}

func workerScrollbarInfo(req pipeWorkerRequest, elementID, scrollType string) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	component, err := session.FindById(elementID)
	if err != nil {
		return nil, err
	}
	defer component.Release()
	scrollbar := component.AsGuiScrollbar()
	if scrollbar == nil {
		switch {
		case component.AsGuiTableControl() != nil:
			table := component.AsGuiTableControl()
			if strings.EqualFold(scrollType, "horizontal") {
				scrollbar, err = table.HorizontalScrollbar()
			} else {
				scrollbar, err = table.VerticalScrollbar()
			}
		case component.AsGuiUserArea() != nil:
			userArea := component.AsGuiUserArea()
			if strings.EqualFold(scrollType, "horizontal") {
				scrollbar, err = userArea.HorizontalScrollbar()
			} else {
				scrollbar, err = userArea.VerticalScrollbar()
			}
		default:
			return nil, fmt.Errorf("element %s is not a GuiScrollbar, GuiTableControl, or GuiUserArea", elementID)
		}
		if err != nil {
			return nil, err
		}
		if scrollbar == nil {
			return nil, fmt.Errorf("element %s has no %s scrollbar", elementID, firstNonEmpty(scrollType, "vertical"))
		}
		defer scrollbar.Release()
	}
	data := map[string]interface{}{
		"session_id":  resolvedRef,
		"element_id":  responseElementID(elementID),
		"scroll_type": scrollType,
	}
	if value, err := scrollbar.Position(); err == nil {
		data["position"] = value
	}
	if value, err := scrollbar.Maximum(); err == nil {
		data["maximum"] = value
	}
	if value, err := scrollbar.Minimum(); err == nil {
		data["minimum"] = value
	}
	if value, err := scrollbar.PageSize(); err == nil {
		data["page_size"] = value
	}
	return data, nil
}

func workerComponentRead(req pipeWorkerRequest, action string, payload map[string]interface{}) (map[string]interface{}, error) {
	session, resolvedRef, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	elementID := stringPayload(payload, "element_id")
	component, err := session.FindById(elementID)
	if err != nil {
		return nil, err
	}
	defer component.Release()
	data := map[string]interface{}{
		"session_id":   resolvedRef,
		"element_id":   responseElementID(elementID),
		"element_type": component.Type(),
	}
	switch action {
	case "get_text":
		if tf := component.AsGuiTextField(); tf != nil {
			data["text"] = coalesceStringCall(tf.Text)
			return data, nil
		}
		if label := component.AsGuiLabel(); label != nil {
			data["text"] = coalesceStringCall(label.Text)
			return data, nil
		}
		if btn := component.AsGuiButton(); btn != nil {
			data["text"] = coalesceStringCall(btn.Text)
			data["tooltip"] = coalesceStringCall(btn.Tooltip)
			return data, nil
		}
		return nil, fmt.Errorf("element %s is not a readable text component", elementID)
	case "get_caret":
		if tf := component.AsGuiTextField(); tf != nil {
			if value, err := tf.CaretPosition(); err == nil {
				data["position"] = value
				return data, nil
			} else {
				return nil, err
			}
		}
		if label := component.AsGuiLabel(); label != nil {
			if value, err := label.CaretPosition(); err == nil {
				data["position"] = value
				return data, nil
			} else {
				return nil, err
			}
		}
		return nil, fmt.Errorf("element %s does not expose caret position", elementID)
	case "get_checkbox":
		cb := component.AsGuiCheckBox()
		if cb == nil {
			return nil, fmt.Errorf("element %s is not a GuiCheckBox", elementID)
		}
		data["checked"] = coalesceBoolCall(cb.IsChecked)
		data["text"] = coalesceStringCall(cb.Text)
		return data, nil
	case "get_combo_box":
		combo := component.AsGuiComboBox()
		if combo == nil {
			return nil, fmt.Errorf("element %s is not a GuiComboBox", elementID)
		}
		data["key"] = coalesceStringCall(combo.Key)
		data["text"] = coalesceStringCall(combo.Text)
		return data, nil
	case "get_radio_button":
		rb := component.AsGuiRadioButton()
		if rb == nil {
			return nil, fmt.Errorf("element %s is not a GuiRadioButton", elementID)
		}
		data["selected"] = coalesceBoolCall(rb.IsSelected)
		data["text"] = coalesceStringCall(rb.Text)
		return data, nil
	case "tab_get_info":
		data["name"] = observableComponentName(component)
		if tab := component.AsGuiTab(); tab != nil {
			data["text"] = coalesceStringCall(tab.Text)
			data["tooltip"] = coalesceStringCall(tab.Tooltip)
			return data, nil
		}
		if strip := sapgui.NewGuiTabStripFromComponent(component); strip != nil {
			tabs, err := strip.Tabs()
			if err != nil {
				return nil, err
			}
			out := make([]map[string]interface{}, 0, len(tabs))
			for _, tab := range tabs {
				out = append(out, map[string]interface{}{"id": observableComponentID(&tab.GuiComponent), "name": observableComponentName(&tab.GuiComponent), "text": coalesceStringCall(tab.Text)})
			}
			data["tabs"] = out
			data["count"] = len(out)
			return data, nil
		}
		return nil, fmt.Errorf("element %s is not a tab or tabstrip", elementID)
	case "calendar_info":
		calendar := component.AsGuiCalendar()
		if calendar == nil {
			return nil, fmt.Errorf("element %s is not a GuiCalendar", elementID)
		}
		if value, err := calendar.FocusDate(); err == nil {
			data["focus_date"] = value
		}
		if value, err := calendar.Today(); err == nil {
			data["today"] = value
		}
		if value, err := calendar.FirstVisibleDate(); err == nil {
			data["first_visible_date"] = value
		}
		if value, err := calendar.LastVisibleDate(); err == nil {
			data["last_visible_date"] = value
		}
		if value, err := calendar.StartSelection(); err == nil {
			data["selection_start"] = value
		}
		if value, err := calendar.EndSelection(); err == nil {
			data["selection_end"] = value
		}
		if value, err := calendar.SelectionInterval(); err == nil && value != "" {
			data["selection_interval"] = value
		}
		if value, err := calendar.Horizontal(); err == nil {
			data["horizontal"] = value
		}
		return data, nil
	case "textedit_get":
		textedit := component.AsGuiTextedit()
		if textedit == nil {
			return nil, fmt.Errorf("element %s is not a GuiTextedit", elementID)
		}
		if selected, err := textedit.SelectedText(); err == nil && selected != "" {
			data["selected_text"] = selected
			return data, nil
		}
		lineCount, err := textedit.LineCount()
		if err != nil {
			return nil, err
		}
		lines := make([]string, 0, lineCount)
		for line := int32(0); line < lineCount; line++ {
			if value, err := textedit.GetLineText(line); err == nil {
				lines = append(lines, value)
			}
		}
		data["line_count"] = lineCount
		data["lines"] = lines
		return data, nil
	case "textedit_get_line":
		textedit := component.AsGuiTextedit()
		if textedit == nil {
			return nil, fmt.Errorf("element %s is not a GuiTextedit", elementID)
		}
		line, ok := intPayload(payload, "line")
		if !ok {
			return nil, fmt.Errorf("line is required for textedit_get_line")
		}
		value, err := textedit.GetLineText(int32(line))
		if err != nil {
			return nil, err
		}
		data["line"] = line
		data["text"] = value
		return data, nil
	case "textedit_info":
		textedit := component.AsGuiTextedit()
		if textedit == nil {
			return nil, fmt.Errorf("element %s is not a GuiTextedit", elementID)
		}
		if value, err := textedit.LineCount(); err == nil {
			data["line_count"] = value
		}
		if value, err := textedit.CurrentLine(); err == nil {
			data["current_line"] = value
		}
		if value, err := textedit.CurrentColumn(); err == nil {
			data["current_column"] = value
		}
		if value, err := textedit.FirstVisibleLine(); err == nil {
			data["first_visible_line"] = value
		}
		if value, err := textedit.LastVisibleLine(); err == nil {
			data["last_visible_line"] = value
		}
		if value, err := textedit.NumberOfUnprotectedTextParts(); err == nil {
			data["unprotected_parts"] = value
		}
		if value, err := textedit.SelectionIndexStart(); err == nil {
			data["selection_start"] = value
		}
		if value, err := textedit.SelectionIndexEnd(); err == nil {
			data["selection_end"] = value
		}
		return data, nil
	default:
		return nil, fmt.Errorf("worker read action %s is not implemented", action)
	}
}

func coalesceStringCall(fn func() (string, error)) string {
	value, err := fn()
	if err != nil {
		return ""
	}
	return value
}

func coalesceBoolCall(fn func() (bool, error)) bool {
	value, err := fn()
	if err != nil {
		return false
	}
	return value
}

func pipeWorkerResultMap(call pipeWorkerCallResult, role, sessionID string) map[string]interface{} {
	worker := map[string]interface{}{
		"pid":        call.PID,
		"started":    call.Started,
		"role":       role,
		"session_id": sessionID,
		"transport":  "pipe",
	}
	if call.Response.Worker.PID != 0 {
		worker["reported_pid"] = call.Response.Worker.PID
	}
	if call.Response.Worker.Role != "" {
		worker["reported_role"] = call.Response.Worker.Role
	}
	if call.Response.ElapsedMS > 0 {
		worker["elapsed_ms"] = call.Response.ElapsedMS
	}
	if call.Output != "" {
		worker["output"] = call.Output
	}
	return worker
}

func initPipeWorkerSapgui() error {
	cfg, err := loadRuntimeConfig()
	if err != nil {
		return err
	}
	// Busy guard TTLs: injected rather than read from config inside utils, which
	// must stay a leaf package. Defaults unchanged (200ms / 10s) when unset.
	utils.ApplyComTuning(utils.ComTuning{
		BusyGuardReadTTL:      time.Duration(cfg.BusyGuardReadTTLMillis) * time.Millisecond,
		BusyGuardUncertainTTL: time.Duration(cfg.BusyGuardUncertainTTLSecond) * time.Second,
	})
	return sapgui.Init(time.Duration(cfg.ComTaskTimeoutSeconds) * time.Second)
}

// checkEditorBreakpointsDirect checks if the ABAP editor has any breakpoints set.
// It scans the editor line by line using IsBreakpointSet method.
// Returns true if at least one breakpoint is found, false otherwise.
func checkEditorBreakpointsDirect(req pipeWorkerRequest, elementID string) (bool, error) {
	req.SessionID = canonicalSessionIDInput(req.SessionID)
	elementID = strings.TrimSpace(elementID)
	if req.SessionID == "" || elementID == "" {
		return false, fmt.Errorf("session_id and element_id are required")
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return false, fmt.Errorf("get session: %w", err)
	}
	defer session.Release()

	comp, err := session.FindById(elementID)
	if err != nil {
		return false, fmt.Errorf("failed to find editor %s: %w", elementID, err)
	}
	defer comp.Release()

	if typeName := comp.Type(); !strings.EqualFold(typeName, "GuiAbapEditor") {
		return false, fmt.Errorf("element %s is %s, not GuiAbapEditor", elementID, typeName)
	}

	editor := sapgui.NewGuiAbapEditorFromComponent(comp)

	lineCount, err := editor.LineCount()
	if err != nil {
		return false, fmt.Errorf("failed to get line count: %w", err)
	}

	maxLines := lineCount
	if maxLines > 500 {
		maxLines = 500
	}

	for line := int32(1); line <= maxLines; line++ {
		isSet, callErr := editor.IsBreakpointSet(line)
		if callErr != nil {
			continue
		}
		if isSet {
			return true, nil
		}
	}
	return false, nil
}
