package handle

import (
	"context"
	"errors"
	"time"

	"sap-gui-mcp/utils"
)

const (
	pipeWorkerArg            = "--sap-gui-pipe-worker"
	pipeWorkerCommandPipeArg = "--command-pipe-name"
	pipeWorkerEventPipeArg   = "--event-pipe-name"
	pipeWorkerAuthTokenEnv   = "SAP_GUI_MCP_PIPE_AUTH_TOKEN"
	pipeWorkerVersion        = 3
)

// pipeWorkerRequest defines the protocol for pipe worker requests.
//
// Supported Action values include:
//   - "component" - SAP GUI component operations
//   - "submit_login" - Login flow field filling and submission
//   - other tool-specific actions
//
// For Action="submit_login", the Payload structure should contain:
//
//	{
//	  "conn_str": "string",    // SAP connection string (e.g., "/H/host/S/port")
//	  "mandt": "string",       // Client/Mandant (e.g., "800")
//	  "user": "string",        // Username
//	  "password": "string",    // Password
//	  "language": "string"     // Language code (EN, ZH, DE, etc.)
//	}
type pipeWorkerRequest struct {
	Version        int                        `json:"version"`
	RequestID      string                     `json:"request_id"`
	Kind           string                     `json:"kind"`
	Tool           string                     `json:"tool,omitempty"`
	Action         string                     `json:"action,omitempty"`
	SessionID      string                     `json:"session_id,omitempty"`
	DeadlineMS     int                        `json:"deadline_ms,omitempty"`
	DeadlineUnixMS int64                      `json:"deadline_unix_ms,omitempty"`
	IsWriteOp      bool                       `json:"is_write_op,omitempty"` // Marks operations that may mutate SAP GUI state.
	Payload        map[string]interface{}     `json:"payload,omitempty"`
	COMExecution   *utils.ComExecutionContext `json:"-"`
	StartedAt      time.Time                  `json:"-"`
}

var errWritePolicyMismatch = errors.New("worker request write policy mismatch")

func attachCOMExecution(req *pipeWorkerRequest) error {
	expectedWrite := writeOpPolicy("", *req)
	if expectedWrite != req.IsWriteOp {
		return errWritePolicyMismatch
	}
	if pipeWorkerHealthPing(*req) || req.Kind == "shutdown" {
		return nil
	}
	policy := utils.ComTaskPolicyBounded
	if expectedWrite {
		policy = utils.ComTaskPolicyWaitForCompletion
	}
	req.COMExecution = utils.NewScopedComExecutionContext(context.Background(), policy, req.RequestID, req.SessionID)
	return nil
}

type pipeWorkerResponse struct {
	Version   int                    `json:"version"`
	Kind      string                 `json:"kind"`
	RequestID string                 `json:"request_id"`
	Success   bool                   `json:"success"`
	WaitState string                 `json:"wait_state,omitempty"`
	ErrorCode string                 `json:"error_code,omitempty"`
	Message   string                 `json:"message,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Worker    pipeWorkerInfo         `json:"worker"`
	ElapsedMS int64                  `json:"elapsed_ms,omitempty"`
}

// pipeWorkerEnvelope contains the common wire fields for coordinator-side
// dispatch. The background reader decodes every post-handshake frame into this
// strict envelope before routing it as a response or notification.
type pipeWorkerEnvelope struct {
	Version     int                    `json:"version"`
	Kind        string                 `json:"kind"`
	RequestID   string                 `json:"request_id"`
	Success     bool                   `json:"success"`
	WaitState   string                 `json:"wait_state,omitempty"`
	ErrorCode   string                 `json:"error_code,omitempty"`
	Message     string                 `json:"message,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
	Worker      pipeWorkerInfo         `json:"worker"`
	ElapsedMS   int64                  `json:"elapsed_ms,omitempty"`
	Event       string                 `json:"event,omitempty"`
	SessionID   string                 `json:"session_id,omitempty"`
	Timestamp   string                 `json:"timestamp,omitempty"`
	WorkerEpoch string                 `json:"worker_epoch,omitempty"`
	WorkerSeq   uint64                 `json:"worker_seq,omitempty"`
	Payload     map[string]interface{} `json:"payload,omitempty"`
}

func (e pipeWorkerEnvelope) response() pipeWorkerResponse {
	return pipeWorkerResponse{
		Version:   e.Version,
		Kind:      e.Kind,
		RequestID: e.RequestID,
		Success:   e.Success,
		WaitState: e.WaitState,
		ErrorCode: e.ErrorCode,
		Message:   e.Message,
		Data:      e.Data,
		Worker:    e.Worker,
		ElapsedMS: e.ElapsedMS,
	}
}

func (e pipeWorkerEnvelope) notification() pipeWorkerNotification {
	return pipeWorkerNotification{
		Version:     e.Version,
		Kind:        e.Kind,
		Event:       e.Event,
		RequestID:   e.RequestID,
		SessionID:   e.SessionID,
		Timestamp:   e.Timestamp,
		WorkerEpoch: e.WorkerEpoch,
		WorkerSeq:   e.WorkerSeq,
		Payload:     e.Payload,
	}
}

type pipeWorkerHandshake struct {
	Version   int            `json:"version"`
	Kind      string         `json:"kind"`
	Success   bool           `json:"success"`
	AuthToken string         `json:"auth_token,omitempty"`
	Message   string         `json:"message,omitempty"`
	Worker    pipeWorkerInfo `json:"worker"`
	StartedAt string         `json:"started_at"`
}

type pipeWorkerInfo struct {
	PID       int    `json:"pid,omitempty"`
	Role      string `json:"role,omitempty"`
	SessionID string `json:"session_id,omitempty"`
}

type pipeWorkerCallResult struct {
	Response pipeWorkerResponse
	Started  bool
	PID      int
	Output   string
}

type pipePendingEntry struct {
	request            pipeWorkerRequest
	result             chan pipeWorkerCallResult
	successor          *pipePendingSuccessor
	onDispatchAccepted func()
	dispatchAccepted   bool
	dispatchAcceptedCh chan struct{}
	foregroundTimedOut bool
	completed          bool
	finalErr           error
	onFinal            func(pipeWorkerCallResult, error, bool)
}

type pipeWorkerDataError struct {
	Err  error
	Data map[string]interface{}
}

type pipeWorkerTimeoutError struct {
	Err       error
	Timeout   time.Duration
	RequestID string
}

var errPipeWorkerPending = errors.New("pipe worker already has a pending request")

func (e *pipeWorkerTimeoutError) Error() string {
	if e == nil {
		return ""
	}
	return "pipe worker request timed out"
}

func (e *pipeWorkerTimeoutError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func (e *pipeWorkerDataError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *pipeWorkerDataError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func pipeWorkerTimedOut(err error) bool {
	var timeoutErr *pipeWorkerTimeoutError
	return errors.As(err, &timeoutErr)
}

func pipeWorkerRequestTimeout() time.Duration {
	if cfg, err := loadRuntimeConfig(); err == nil && cfg.WorkerRequestTimeoutSeconds > 0 {
		return time.Duration(cfg.WorkerRequestTimeoutSeconds) * time.Second
	}
	return 25 * time.Second
}

// pipeWorkerBusyProbeTimeout returns the timeout for busy state probe requests.
// P2 FIX: Increased from 3s to 5s to accommodate slow network conditions and
// large data loading scenarios in SAP GUI. The busy probe is a lightweight check
// but SAP GUI may need extra time to respond during heavy operations.
func pipeWorkerBusyProbeTimeout() time.Duration {
	if timeout := pipeWorkerRequestTimeout(); timeout > 0 && timeout < 5*time.Second {
		return timeout
	}
	return 5 * time.Second
}

func pipeWorkerStartupTimeout() time.Duration {
	if cfg, err := loadRuntimeConfig(); err == nil && cfg.WorkerStartupTimeoutSeconds > 0 {
		return time.Duration(cfg.WorkerStartupTimeoutSeconds) * time.Second
	}
	return 5 * time.Second
}

type pipeWorkerNotification struct {
	Version     int                    `json:"version"`
	Kind        string                 `json:"kind"`
	Event       string                 `json:"event"`
	RequestID   string                 `json:"request_id,omitempty"`
	SessionID   string                 `json:"session_id"`
	Timestamp   string                 `json:"timestamp"`
	WorkerEpoch string                 `json:"worker_epoch,omitempty"`
	WorkerSeq   uint64                 `json:"worker_seq,omitempty"`
	Payload     map[string]interface{} `json:"payload,omitempty"`
}
