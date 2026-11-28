//go:build windows
// +build windows

package utils

// commanager.go 承载 ComManager 门面：它把既有的导出方法集转发给各协作者，
// 从而在拆解职责的同时保持 1500+ 处调用点零改动。
//
// 协作者分工：
// - sta_executor.go:     STA 线程生命周期、任务队列与派发、消息泵、超时解绑
// - com_request_scope.go: 请求作用域缓存（comSTAState 的方法）
// - com_busy_guard.go:    Busy 门控在 COM 线程上的绑定
// - com_methods.go:       七步 STA 调用管道与四份策略
// - com_errors.go:        错误格式化与阶段日志
// - com_conversion.go:    COM 线程内的类型转换辅助

import (
	"context"
	"fmt"
	"time"
)

// COM 管理器使用的固定错误文本。
const (
	ErrComObjNil          = "COM object is nil"
	ErrScriptingEngineNil = "ScriptingEngine is nil"
)

// ComManager 是 utils COM 层的门面。
// 它自身不持有 COM 状态,只把导出方法集转发给三个协作者：
// staExecutor（线程与派发）、callPipeline（调用管道），
// 以及作为 STA 能力令牌的 comSTAState（由执行器单一所有）。
type ComManager struct {
	executor *staExecutor
	pipeline *callPipeline
}

var manager = newComManager()

func newComManager() *ComManager {
	executor := newSTAExecutor()
	busy := newBusyBinding()
	// 显式接线：任务超时后由执行器回调通知 Busy 门控，把会话标记为状态不确定。
	// busyBinding 只在构造期被需要——接线给 executor.onTaskTimeout 与 newCallPipeline，
	// 此后由 callPipeline 持有引用。
	executor.onTaskTimeout = func(reason string) { busy.markSessionUncertain("", reason) }
	return &ComManager{
		executor: executor,
		pipeline: newCallPipeline(executor, busy),
	}
}

// GetComManager 返回进程级 COM 管理器单例。
func GetComManager() *ComManager { return manager }

// COMTaskTimeout returns the configured timeout for a single STA COM task.
// 调用方只需要超时时长时使用本函数，无需取得 ComManager 单例。
func COMTaskTimeout() time.Duration {
	return GetComManager().TaskTimeout()
}

// TaskTimeout 返回当前 COM 任务超时时间。
// 未显式设置时返回默认值。
func (m *ComManager) TaskTimeout() time.Duration { return m.executor.timeout() }

// SetTaskTimeout 设置后续 COM 任务的超时时间。
// 小于等于 0 的值不会立即报错，但读取时会回退到默认值。
func (m *ComManager) SetTaskTimeout(timeout time.Duration) { m.executor.setTimeout(timeout) }

// Start 启动并初始化 STA worker。
func (m *ComManager) Start() error { return m.executor.start() }

// runInSTAWithExecutionContext dispatches a typed task using the policy carried
// by its target locator. The bounded default remains in effect when execution
// is nil. Wait-for-completion preserves context values while deliberately
// dropping foreground cancellation and deadlines.
//
// 闭包接收 *comSTAState —— STA 能力令牌。它由执行器在派发时于锁内快照，随任务
// 一起传入；持有它即证明调用方处于该次 STA 任务中。这是包内获取 STA state 的
// 唯一途径，因此「在任务内重新读取执行器的 state 字段」在代码中不可表达，
// 超时后的孤儿任务也始终操作原 state。
func runInSTAWithExecutionContext[T any](e *staExecutor, execution *ComExecutionContext, name string, fn func(*comSTAState) (T, error)) (T, error) {
	var zero T
	base := context.Background()
	policy := ComTaskPolicyBounded
	if execution != nil {
		base = execution.Context
		policy = execution.TaskPolicy
	}
	if base == nil {
		base = context.Background()
	}

	var taskContext context.Context
	var cancel context.CancelFunc
	if policy == ComTaskPolicyWaitForCompletion {
		taskContext = context.WithoutCancel(base)
		cancel = func() {}
	} else {
		taskContext, cancel = context.WithTimeout(base, execution.taskTimeout())
	}
	defer cancel()

	value, err := e.runInSTAStateContext(taskContext, name, func(state *comSTAState) (interface{}, error) {
		return fn(state)
	})
	if err != nil {
		return zero, err
	}
	typed, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("COM task %s returned unexpected type %T", name, value)
	}
	return typed, nil
}

// comIntegerValue 把 COM 常见整数表示归一为 int64。
// ok=false 表示传入值不属于受支持的整数类型。
// 归一为 int64 不改变后续窄化结果：截断到 int32 只取决于低 32 位，
// 而 int64(v) 保留低 64 位，因此与逐类型直接 int32(v) 逐位等价。
func comIntegerValue(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case byte:
		return int64(v), true
	case int16:
		return int64(v), true
	case uint16:
		return int64(v), true
	case int32:
		return int64(v), true
	case uint32:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case uint64:
		return int64(v), true
	}
	return 0, false
}

// ToBool 将 COM 常见布尔/整数表示转换为 bool。
func ToBool(value interface{}) (bool, error) {
	if b, ok := value.(bool); ok {
		return b, nil
	}
	if n, ok := comIntegerValue(value); ok {
		return n != 0, nil
	}
	return false, fmt.Errorf("unexpected type for boolean conversion: %T", value)
}

// ToInt32 将 COM 常见整数表示转换为 int32。
func ToInt32(value interface{}) (int32, error) {
	if n, ok := comIntegerValue(value); ok {
		return int32(n), nil
	}
	return 0, fmt.Errorf("unexpected type for int32 conversion: %T", value)
}
