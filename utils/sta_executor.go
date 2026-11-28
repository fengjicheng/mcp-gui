//go:build windows
// +build windows

package utils

// sta_executor.go 承载 STA 执行器：SAP GUI COM 单线程 apartment 的生命周期、
// 任务队列与派发、Windows 消息泵，以及超时后的解绑与惰性重建。
//
// 它是 comSTAState 的**唯一所有者**（Design Doc D2）：其他协作者不持有 state 分片，
// 一律经 runInSTAState / runInSTAStateContext 的任务闭包获得 STA 能力令牌。
// 这一单一所有权是 detachStuckWorker 能原子替换整组 tasks/stop/done/sta 的前提。

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// defaultCOMTaskTimeout 是单个 STA COM 任务的默认最长等待时间。
//
// 事实源是 config 的 comTaskTimeoutSeconds（默认 20s）：进程启动时 main.go 与
// pipe worker 都会经 sapgui.Init(...) → SetTaskTimeout(...) 注入该值，因此本常量
// 只在注入发生之前生效。取值与 config 默认值保持一致，避免两处默认值互相矛盾。
const defaultCOMTaskTimeout = 20 * time.Second

// staPumpInterval 是事件 sink 已 Advise 时，STA 主循环回泵 Windows 消息的最大间隔。
// 它是事件投递的延迟上限：调大会延迟事件回调，调小会空耗 CPU。属实现细节而非
// 运维可调的策略参数，因此止于具名常量，不进配置。
const staPumpInterval = 10 * time.Millisecond

// comTask 表示排队到 STA worker 的一次 COM 操作。
type comTask struct {
	id       uint64
	name     string
	queuedAt time.Time
	fn       func() (interface{}, error)
	resp     chan comResult
}

// comResult 保存 STA worker 执行 COM 任务后的返回值、错误和耗时。
type comResult struct {
	value   interface{}
	err     error
	elapsed time.Duration
}

// staEventSinkRegistration 是一次不可拆分的 COM 事件订阅。
// sink 防止 Go 对象被 GC；cp/cookie 唯一负责 Unadvise 和 Release。
type staEventSinkRegistration struct {
	sink   interface{}
	cp     *ole.IConnectionPoint
	cookie uint32
}

// disconnect 只在 Unadvise 成功后释放并清空 registration。
// 失败时必须完整保留三项所有权，避免仍可回调的 sink 失去 Go 根。
func (r *staEventSinkRegistration) disconnect() error {
	if r == nil {
		return nil
	}
	if r.cp == nil {
		return fmt.Errorf("event sink connection point is nil")
	}
	if r.cookie != 0 {
		if err := r.cp.Unadvise(r.cookie); err != nil {
			return err
		}
	}
	r.cp.Release()
	r.sink = nil
	r.cp = nil
	r.cookie = 0
	return nil
}

// comSTAState 保存 STA 线程缓存的 COM proxy，同时充当 STA 能力令牌。
//
// 这些 proxy 只能在 STA worker 内访问，并在 worker 停止时统一释放。持有本类型的
// 指针即证明调用方处于某次 STA 任务中——它只能经 staExecutor 的任务闭包获得。
type comSTAState struct {
	sap    *ole.IDispatch
	engine *ole.IDispatch

	requestScopes map[string]*comRequestScopeState

	// 单 sink 语义是有意的；多 sink 只需把该字段换为 registration map，
	// 不改变单个订阅的所有权和失败语义。该演进只触及本文件与
	// com_event_sink_windows.go，不波及其他协作者。
	eventSink *staEventSinkRegistration
}

// staExecutor 管理当前进程唯一的 SAP GUI COM STA apartment。
type staExecutor struct {
	mu      sync.Mutex
	tasks   chan comTask
	stop    chan struct{}
	done    chan struct{}
	running bool
	sta     *comSTAState

	nextTaskID  uint64
	taskTimeout time.Duration

	// onTaskTimeout 在 COM 任务超时后被调用，用于把"会话状态已不确定"这一事实
	// 通知给 Busy 门控。以回调而非直接依赖表达：执行器只报告超时事实，不需要
	// 知道 Busy 语义，也不反向依赖 ComManager 单例。由 newComManager 接线。
	onTaskTimeout func(reason string)

	// 仅保存 worker 退出时无法 Unadvise 的 sink Go 根，防止 COM 继续回调悬空地址。
	// 这里不保存 connection point，也不提供重试或路由能力。
	eventSinkQuarantine []interface{}
}

func newSTAExecutor() *staExecutor { return &staExecutor{} }

// timeout 返回当前 COM 任务超时时间。未显式设置时返回默认值。
func (e *staExecutor) timeout() time.Duration {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.taskTimeout <= 0 {
		return defaultCOMTaskTimeout
	}
	return e.taskTimeout
}

// setTimeout 设置后续 COM 任务的超时时间。
// 小于等于 0 的值不会立即报错，但读取时会回退到默认值。
func (e *staExecutor) setTimeout(timeout time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.taskTimeout = timeout
}

func (e *staExecutor) isRunning() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.running
}

// start 启动并初始化 STA worker。
// 如果 worker 已运行则直接返回；未运行时（含超时分支解绑后）惰性新建整组 channel + goroutine。
func (e *staExecutor) start() error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return nil
	}

	tasks := make(chan comTask)
	stop := make(chan struct{})
	done := make(chan struct{})
	initCh := make(chan error, 1)
	e.tasks = tasks
	e.stop = stop
	e.done = done
	e.running = true
	e.mu.Unlock()

	slog.Info("ComManager starting STA worker")
	go e.runWorker(tasks, stop, done, initCh)

	if err := <-initCh; err != nil {
		e.mu.Lock()
		e.running = false
		e.tasks = nil
		e.stop = nil
		e.done = nil
		e.mu.Unlock()
		slog.Error("ComManager STA worker initialization failed", "error", err)
		return err
	}
	return nil
}

// runWorker 在锁定的 OS 线程上初始化 COM 并串行执行任务。
// 该 goroutine 是唯一允许访问缓存根对象的地方，退出前会释放 SAPGUI/ScriptingEngine。
func (e *staExecutor) runWorker(tasks <-chan comTask, stop <-chan struct{}, done chan<- struct{}, initCh chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(done)

	if err := ole.CoInitialize(0); err != nil {
		initCh <- err
		return
	}
	defer ole.CoUninitialize()

	state := &comSTAState{}
	e.mu.Lock()
	e.sta = state
	e.mu.Unlock()
	defer func() {
		e.releaseAll(state)
		e.mu.Lock()
		if e.sta == state {
			e.sta = nil
		}
		e.mu.Unlock()
	}()

	slog.Info("ComManager STA worker started")
	initCh <- nil

	for {
		// 事件 sink 已 Advise 时：先排空 Windows 消息（COM Invoke 经 dispatchMessage
		// 投递），再让 select 带一个回泵超时。无 sink 时 pump 保持 nil——从 nil channel
		// 接收永久阻塞，该 case 等价于不存在，因此无 sink 路径与合并前的纯阻塞 select
		// 逐字等价，零空转唤醒。
		//
		// msg 用 x64MSG（非 ole.Msg）——ole.Msg 28B vs x64 MSG 48B 会栈溢出。
		//
		// pump 必须每轮重建：eventSink 可在循环运行期间由 ReplaceSTAEventSink /
		// ClearSTAEventSink 任务设置或清除，一次性创建的 Ticker 无法响应该变化。
		var pump <-chan time.Time
		if state.eventSink != nil {
			var msg x64MSG
			for peekMessage(&msg) {
				dispatchMessage(&msg)
			}
			pump = time.After(staPumpInterval)
		}

		select {
		case <-stop:
			slog.Info("ComManager STA worker stopped")
			return
		case task := <-tasks:
			if e.rejectStoppedTask(task, stop) {
				return
			}
			e.runTask(task)
		case <-pump:
			// 回循环顶继续排空消息
		}
	}
}

// rejectStoppedTask prevents a sender already waiting on an old unbuffered
// task channel from winning select against a closed stop channel after detach.
func (e *staExecutor) rejectStoppedTask(task comTask, stop <-chan struct{}) bool {
	select {
	case <-stop:
		slog.Warn("ComManager rejected task queued on stopped STA worker", "task_id", task.id, "task", task.name)
		return true
	default:
		return false
	}
}

// runTask 执行单个 STA COM 任务。
// 超时后的旧 goroutine 由 runInSTAStateContext 解绑 + close 旧 stop 驱动自然退出。
func (e *staExecutor) runTask(task comTask) {
	wait := time.Since(task.queuedAt)
	slog.Debug("ComManager STA task started", "task_id", task.id, "task", task.name, "queue_wait", wait)
	start := time.Now()
	value, err := task.fn()
	elapsed := time.Since(start)
	if err != nil {
		slog.Warn("ComManager STA task failed", "task_id", task.id, "task", task.name, "elapsed", elapsed, "queue_wait", wait, "error", err)
	} else {
		slog.Debug("ComManager STA task completed", "task_id", task.id, "task", task.name, "elapsed", elapsed, "queue_wait", wait)
	}
	// resp 带缓冲（make(chan comResult, 1)），即便任务已超时被解绑成孤儿，
	// 此写入也不会阻塞旧 goroutine，使其能继续走到 select 感知 close 的旧 stop。
	task.resp <- comResult{value: value, err: err, elapsed: elapsed}
}

// quarantineEventSink keeps only a Go root after worker-exit cleanup fails.
// COM cleanup must never be retried from a different apartment.
func (e *staExecutor) quarantineEventSink(sink interface{}) {
	if sink == nil {
		return
	}
	e.mu.Lock()
	e.eventSinkQuarantine = append(e.eventSinkQuarantine, sink)
	e.mu.Unlock()
}

// releaseAll releases the COM roots owned by one STA worker.
func (e *staExecutor) releaseAll(state *comSTAState) {
	state.releaseRequestScopes()
	// 先断开事件 sink：在释放 sink 订阅的 ScriptingEngine 之前撤销 Advise，
	// 避免 engine 释放后仍有回调投递到 sink。
	if registration := state.eventSink; registration != nil {
		if err := registration.disconnect(); err != nil {
			cookie := registration.cookie
			sink := registration.sink
			// worker 即将销毁，无法保留 apartment；只在原 STA 释放本地 cp
			// 引用，并把仍可能被 COM 回调的 sink Go 根隔离到进程生命周期。
			if registration.cp != nil {
				registration.cp.Release()
				registration.cp = nil
			}
			registration.cookie = 0
			registration.sink = nil
			e.quarantineEventSink(sink)
			slog.Error("ComManager quarantined event sink after disconnect failure", "cookie", cookie, "error", err)
		} else {
			slog.Debug("ComManager released event sink connection point")
		}
		state.eventSink = nil
	}
	if state.engine != nil {
		state.engine.Release()
		state.engine = nil
		slog.Debug("ComManager released cached ScriptingEngine root")
	}
	if state.sap != nil {
		state.sap.Release()
		state.sap = nil
		slog.Debug("ComManager released cached SAPGUI root")
	}
}

// runInSTAState 使用默认超时把任务及其精确 STA state 一起派发到 worker。
func (e *staExecutor) runInSTAState(name string, fn func(*comSTAState) (interface{}, error)) (interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout())
	defer cancel()
	return e.runInSTAStateContext(ctx, name, fn)
}

// runInSTAStateContext 在同一快照中捕获 task channel 与对应 STA state。
// 超时后的孤儿任务始终操作原 state，不会重新读取并误写重建后的 e.sta。
//
// 这里的 state 快照是包内 STA 能力令牌的**唯一产出点**。
//
// 若任务超时（COM 被调试器等冻结），只让当次调用失败，并把卡住的 STA worker 解绑：
// 下次 start() 惰性重建干净的 STA 通道。不置进程级不健康标记，因此单 session 冻结
// 不会拉黑整个进程的 COM 通道，busy 轮询/枚举等恢复机制对其它 session 存活。
func (e *staExecutor) runInSTAStateContext(ctx context.Context, name string, fn func(*comSTAState) (interface{}, error)) (interface{}, error) {
	if err := e.start(); err != nil {
		return nil, err
	}

	e.mu.Lock()
	tasks := e.tasks
	done := e.done
	running := e.running
	state := e.sta
	e.nextTaskID++
	taskID := e.nextTaskID
	e.mu.Unlock()
	if !running || tasks == nil || done == nil || state == nil {
		return nil, fmt.Errorf("COM manager is not running")
	}

	queuedAt := time.Now()
	resp := make(chan comResult, 1)
	task := comTask{
		id:       taskID,
		name:     name,
		queuedAt: queuedAt,
		fn: func() (interface{}, error) {
			return fn(state)
		},
		resp: resp,
	}
	slog.Debug("ComManager queueing STA task", "task_id", taskID, "task", name, "timeout", e.timeout())
	select {
	case tasks <- task:
		slog.Debug("ComManager queued STA task", "task_id", taskID, "task", name)
	case <-done:
		err := fmt.Errorf("COM task %s could not be queued: STA worker stopped", name)
		slog.Error("ComManager STA worker stopped before queueing", "task_id", taskID, "task", name, "elapsed", time.Since(queuedAt), "error", err)
		return nil, err
	case <-ctx.Done():
		err := fmt.Errorf("COM task %s timed out before queueing: %w", name, ctx.Err())
		slog.Error("ComManager STA task queue timeout", "task_id", taskID, "task", name, "elapsed", time.Since(queuedAt), "error", err)
		return nil, err
	}

	select {
	case result := <-resp:
		slog.Debug("ComManager received STA task result", "task_id", taskID, "task", name, "elapsed", result.elapsed, "total_elapsed", time.Since(queuedAt), "error", result.err)
		return result.value, result.err
	case <-done:
		err := fmt.Errorf("COM task %s did not complete: STA worker stopped", name)
		slog.Error("ComManager STA worker stopped before task completed", "task_id", taskID, "task", name, "elapsed", time.Since(queuedAt), "error", err)
		return nil, err
	case <-ctx.Done():
		err := fmt.Errorf("COM task %s timed out after %s: %w", name, time.Since(queuedAt).Round(time.Millisecond), ctx.Err())
		e.detachStuckWorker(tasks)
		if e.onTaskTimeout != nil {
			e.onTaskTimeout(err.Error())
		}
		slog.Error("ComManager STA task timed out; detaching stuck STA worker for lazy rebuild", "task_id", taskID, "task", name, "timeout", e.timeout(), "elapsed", time.Since(queuedAt), "orphaned_task", true, "error", err)
		return nil, err
	}
}

// detachStuckWorker 在 COM 任务超时（STA goroutine 卡在无法被 Go context 取消的
// COM Invoke 中）时，把卡住的 STA worker 解绑，使下次 start() 惰性重建一组干净的
// tasks/stop/done/sta + goroutine 接续后续任务。
//
// 解绑全程在 e.mu 锁内完成，与 start()、其它派发入队互斥。仅当当前绑定的 tasks
// 仍是发起本次超时任务时使用的那个 channel 时才解绑，避免竞态下误解绑已被重建的新 worker。
//
// close 旧 stop：卡住的 goroutine 在 orphan task 最终返回后（其 resp channel 带缓冲，
// 写入不阻塞），下一轮 select 命中 case <-stop 自然 return → defer releaseAll + CoUninitialize，
// 不泄漏 goroutine（COM apartment 泄漏到调试器释放为止，单进程单次，可接受）。
// 不 join done：旧 goroutine 仍卡在 task.fn()，join 会把调用方一并卡死。
func (e *staExecutor) detachStuckWorker(stuckTasks chan comTask) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.tasks != stuckTasks {
		// 已被其它路径重建/解绑，无需重复处理。
		return
	}
	oldStop := e.stop
	e.running = false
	e.tasks = nil
	e.stop = nil
	e.done = nil
	e.sta = nil
	if oldStop != nil {
		close(oldStop)
	}
}

// scriptingEngineOnState binds or returns roots owned by the captured STA state.
//
// 这是包内绑定 ScriptingEngine 的唯一入口：它要求调用方出示 STA 能力令牌
// （*comSTAState），因此不存在"在任务内重新读取执行器字段"的路径。
func (e *staExecutor) scriptingEngineOnState(state *comSTAState) (*ole.IDispatch, error) {
	if state == nil {
		return nil, fmt.Errorf("COM STA worker is not initialized")
	}
	if state.engine != nil {
		return state.engine, nil
	}

	unknown, err := ole.GetObject("SAPGUI", nil, ole.IID_IUnknown)
	if err != nil {
		slog.Error("ComManager failed to get SAPGUI ROT object", "error", err)
		return nil, err
	}
	sap, err := unknown.QueryInterface(ole.IID_IDispatch)
	unknown.Release()
	if err != nil {
		slog.Error("ComManager failed to query SAPGUI IDispatch", "error", err)
		return nil, err
	}

	engineVar, err := oleutil.CallMethod(sap, "GetScriptingEngine")
	if err != nil {
		sap.Release()
		slog.Error("ComManager failed to bind ScriptingEngine", "error", err)
		return nil, err
	}
	engine := detachDispatch(engineVar)
	if engine == nil {
		sap.Release()
		slog.Error("ComManager ScriptingEngine dispatch is nil")
		return nil, fmt.Errorf(ErrScriptingEngineNil)
	}

	state.sap = sap
	state.engine = engine
	slog.Info("ComManager bound SAPGUI/ScriptingEngine roots")
	return state.engine, nil
}

// resolveDispatchByID 在 STA 线程内根据 SAP GUI Id 解析对象。
func (e *staExecutor) resolveDispatchByID(state *comSTAState, id string) (*ole.IDispatch, error) {
	id = strings.TrimSpace(id)
	engine, err := e.scriptingEngineOnState(state)
	if err != nil {
		return nil, err
	}

	if id == "SAPGUI" {
		return detachIDispatch(state.sap), nil
	}
	if id == "/app" || id == "app" {
		return detachIDispatch(engine), nil
	}
	res, err := oleutil.CallMethod(engine, "FindById", id)
	if err != nil {
		return nil, err
	}
	dispatch := detachDispatch(res)
	if dispatch == nil {
		return nil, errors.New(ErrComObjNil)
	}
	return dispatch, nil
}
