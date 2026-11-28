//go:build windows
// +build windows

package utils

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ComTaskPolicy controls how a caller waits for an STA COM task.
type ComTaskPolicy uint8

const (
	// ComTaskPolicyBounded limits the task with ComManager.TaskTimeout.
	ComTaskPolicyBounded ComTaskPolicy = iota
	// ComTaskPolicyWaitForCompletion waits for the STA result without inheriting
	// cancellation or deadlines from the foreground request.
	ComTaskPolicyWaitForCompletion
)

// ComExecutionContext carries the immutable execution policy for a COM target.
type ComExecutionContext struct {
	context.Context
	TaskPolicy ComTaskPolicy
	// timeout 是构造时对进程级 COM 任务超时的快照。把它绑定到 execution 上
	// 消除了派发路径上对 ComManager 锁的重复读取，并使一次调用的超时判据
	// 在其生命周期内不可变。
	//
	// 仅对 ComTaskPolicyBounded 有意义：ComTaskPolicyWaitForCompletion 走
	// context.WithoutCancel、不设 deadline，根本不读该字段。两者是互斥维度。
	timeout time.Duration
	scope   *comExecutionScope
}

type comExecutionScope struct {
	id        string
	sessionID string
	closed    atomic.Bool
	closeOnce sync.Once
	mu        sync.Mutex
	closeErr  error
}

// NewComExecutionContext creates an execution context for a root COM locator.
// 构造时快照进程级超时；此后 SetTaskTimeout 不再影响已构造的 context。
// 该快照与重构前"派发时读全局"的唯一差异是 SetTaskTimeout 的生效范围，而它的
// 唯一调用点是 sapgui.Init()，只在进程启动期执行一次——实际调用序列下行为等价。
func NewComExecutionContext(ctx context.Context, policy ComTaskPolicy) *ComExecutionContext {
	if ctx == nil {
		ctx = context.Background()
	}
	return &ComExecutionContext{Context: ctx, TaskPolicy: policy, timeout: COMTaskTimeout()}
}

// NewScopedComExecutionContext creates a COM execution context whose live
// proxies are reusable only within one worker request.
func NewScopedComExecutionContext(ctx context.Context, policy ComTaskPolicy, scopeID, sessionID string) *ComExecutionContext {
	execution := NewComExecutionContext(ctx, policy)
	scopeID = strings.TrimSpace(scopeID)
	if scopeID != "" {
		execution.scope = &comExecutionScope{
			id:        scopeID,
			sessionID: executionSessionID(sessionID),
		}
	}
	return execution
}

func executionSessionID(sessionID string) string {
	sessionID = strings.TrimSpace(sessionID)
	if sessionKey, ok := sessionPrefixFromComponentID(sessionID); ok {
		return sessionKey
	}
	return ""
}

// snapshotComExecutionContext copies the execution context container while
// preserving the attached context values, policy and timeout snapshot.
//
// 新增字段必须在此逐字段复制：locator 派生链（ComLocator.ExecutionContext）
// 每一跳都会经过本函数，遗漏字段会让派生目标上的超时静默归零。
func snapshotComExecutionContext(execution *ComExecutionContext) *ComExecutionContext {
	if execution == nil {
		return nil
	}
	return &ComExecutionContext{
		Context:    execution.Context,
		TaskPolicy: execution.TaskPolicy,
		timeout:    execution.timeout,
		scope:      execution.scope,
	}
}

// taskTimeout 返回本次执行应使用的 COM 任务超时。
// execution 为 nil 或未快照到值时回退进程级默认值，与重构前逐字一致。
func (e *ComExecutionContext) taskTimeout() time.Duration {
	if e == nil || e.timeout <= 0 {
		return COMTaskTimeout()
	}
	return e.timeout
}

func (e *ComExecutionContext) scopeID() string {
	if e == nil || e.scope == nil || e.scope.closed.Load() {
		return ""
	}
	return e.scope.id
}

func (e *ComExecutionContext) sessionID() string {
	if e == nil || e.scope == nil {
		return ""
	}
	return e.scope.sessionID
}

// Close releases every live proxy retained by this worker request.
func (e *ComExecutionContext) Close() error {
	if e == nil || e.scope == nil {
		return nil
	}
	scope := e.scope
	scope.closeOnce.Do(func() {
		scope.closed.Store(true)
		scope.mu.Lock()
		scope.closeErr = GetComManager().releaseExecutionScope(scope.id)
		scope.mu.Unlock()
	})
	scope.mu.Lock()
	defer scope.mu.Unlock()
	return scope.closeErr
}
