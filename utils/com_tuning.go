//go:build windows

package utils

import (
	"sync"
	"time"
)

// 默认值与重构前的包级常量逐字一致。配置化不改变默认行为：
// 未调用 ApplyComTuning 时，读取器返回的就是这两个值。
const (
	defaultBusyGuardReadTTL      = 200 * time.Millisecond
	defaultBusyGuardUncertainTTL = 10 * time.Second
)

// ComTuning 聚合 utils 层可由宿主进程注入的运行时策略参数。
//
// 只收录真正的策略参数——取值权衡有运维意义的那些。防御性上限
// （staPumpInterval、maxSessionParentWalkDepth、maxBSTRLength 等）不在此列：
// 需要调整它们意味着遇到了缺陷，而不是配置不当。
//
// 零值字段表示"未设置"，读取时回退到包级默认值。
type ComTuning struct {
	// BusyGuardReadTTL 是只读操作复用上次 Busy 探测结果的有效期。
	BusyGuardReadTTL time.Duration
	// BusyGuardUncertainTTL 是写操作后强制重新探测 Busy 的持续时间。
	BusyGuardUncertainTTL time.Duration
}

var (
	tuningMu sync.RWMutex
	tuning   ComTuning
)

// ApplyComTuning 注入运行时策略参数。
//
// 由宿主进程在启动期调用（与 sapgui.Init 相邻）。utils 不 import config，
// 因此配置值必须由调用方转换为 time.Duration 后传入——这保持了 utils 的叶子包属性，
// 也是 utils 能被 sapgui 与 handle 双向消费而不产生循环依赖的前提。
//
// 非正值字段被忽略，对应参数继续使用默认值。
func ApplyComTuning(t ComTuning) {
	tuningMu.Lock()
	defer tuningMu.Unlock()
	if t.BusyGuardReadTTL > 0 {
		tuning.BusyGuardReadTTL = t.BusyGuardReadTTL
	}
	if t.BusyGuardUncertainTTL > 0 {
		tuning.BusyGuardUncertainTTL = t.BusyGuardUncertainTTL
	}
}

// busyGuardReadTTL 返回只读操作复用 Busy 探测结果的有效期。
func busyGuardReadTTL() time.Duration {
	tuningMu.RLock()
	defer tuningMu.RUnlock()
	if tuning.BusyGuardReadTTL > 0 {
		return tuning.BusyGuardReadTTL
	}
	return defaultBusyGuardReadTTL
}

// busyGuardUncertainTTL 返回写操作后强制重新探测 Busy 的持续时间。
func busyGuardUncertainTTL() time.Duration {
	tuningMu.RLock()
	defer tuningMu.RUnlock()
	if tuning.BusyGuardUncertainTTL > 0 {
		return tuning.BusyGuardUncertainTTL
	}
	return defaultBusyGuardUncertainTTL
}
