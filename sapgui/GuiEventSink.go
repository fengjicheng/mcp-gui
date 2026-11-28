package sapgui

import (
	"fmt"
	"log/slog"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
)

// GuiEventSink 是自建的 IDispatch 事件接收器，用于接收 SAP GUI Scripting
// Engine 的 outgoing dispinterface 回调。
//
// 不使用 go-ole 内置 stdDispatch：其 funcMap 从未填充且 reflect.Call 不传参，
// 无法拿到 CreateSession(Session) 的 Session 参数（design D2）。vtable 经
// syscall.NewCallback 构造（参考 go-ole _example/winsock EventReceiver）。
//
// sink/cp/cookie 所有权：sink 自身不缓存连接点与 cookie；三者作为不可拆分的
// registration 归于 utils.comSTAState。因 sapgui→utils 存在 import cycle，utils
// 以 interface{} 持有 sink 的 Go 引用防 GC，并持有 *ole.IConnectionPoint 完成断开。
// sink 的 COM 身份仅依赖首字段 lpVtbl，后续字段增减不影响 COM identity/vtable 分发。
type GuiEventSink struct {
	// lpVtbl 必须保持首字段：sink 首地址就是 COM identity。
	lpVtbl   *guiEventSinkVtbl
	ref      int32
	handler  EventHandler
	eventIID *ole.GUID // Advise 前写入，sink 发布给 COM 后只读。
}

type guiEventSinkVtbl struct {
	pQueryInterface   uintptr
	pAddRef           uintptr
	pRelease          uintptr
	pGetTypeInfoCount uintptr
	pGetTypeInfo      uintptr
	pGetIDsOfNames    uintptr
	pInvoke           uintptr
}

// NewGuiEventSink 构造一个未绑定的 sink。随后用 AdviseOn 在 STA 线程内绑定。
func NewGuiEventSink(handler EventHandler) *GuiEventSink {
	s := &GuiEventSink{handler: handler}
	s.lpVtbl = &guiEventSinkVtbl{
		pQueryInterface:   syscall.NewCallback(guiSinkQueryInterface),
		pAddRef:           syscall.NewCallback(guiSinkAddRef),
		pRelease:          syscall.NewCallback(guiSinkRelease),
		pGetTypeInfoCount: syscall.NewCallback(guiSinkGetTypeInfoCount),
		pGetTypeInfo:      syscall.NewCallback(guiSinkGetTypeInfo),
		pGetIDsOfNames:    syscall.NewCallback(guiSinkGetIDsOfNames),
		pInvoke:           syscall.NewCallback(guiSinkInvoke),
	}
	return s
}

// COMIdentity 返回 sink 的 COM IUnknown 身份指针（sink 首地址即 COM 对象指针）。
func (s *GuiEventSink) COMIdentity() *ole.IUnknown {
	return (*ole.IUnknown)(unsafe.Pointer(s))
}

// --- IDispatch vtable 回调（均在 ComManager STA 线程内触发）---

func guiSinkQueryInterface(this *ole.IUnknown, iid *ole.GUID, punk **ole.IUnknown) uintptr {
	// COM QI 契约保证 punk/iid 非空，但 nil 会让 *punk=nil 与 IsEqualGUID 解引用
	// 直接 panic STA worker 线程（进程崩）。防御性返回 E_POINTER。
	if punk == nil || iid == nil {
		return uintptr(ole.E_POINTER)
	}
	*punk = nil
	s := (*GuiEventSink)(unsafe.Pointer(this))
	if ole.IsEqualGUID(iid, ole.IID_IUnknown) ||
		ole.IsEqualGUID(iid, ole.IID_IDispatch) ||
		(s.eventIID != nil && ole.IsEqualGUID(iid, s.eventIID)) {
		guiSinkAddRef(this)
		*punk = this
		return uintptr(ole.S_OK)
	}
	return uintptr(ole.E_NOINTERFACE)
}

// ref 只为 AddRef/Release 提供符合 COM 约定的返回值，不参与生命周期管理。
// 实际生命周期由 utils.comSTAState.eventSink.sink 持有的 Go 引用决定。回调由
// STA 串行执行，因此这里不做原子操作；计数即使变为负数也不参与任何释放决策。
func guiSinkAddRef(this *ole.IUnknown) uintptr {
	s := (*GuiEventSink)(unsafe.Pointer(this))
	s.ref++
	return uintptr(s.ref)
}

// guiSinkRelease 只递减契约计数，不在计数归零时释放 sink 或其 COM 资源。
func guiSinkRelease(this *ole.IUnknown) uintptr {
	s := (*GuiEventSink)(unsafe.Pointer(this))
	s.ref--
	return uintptr(s.ref)
}

func guiSinkGetTypeInfoCount(this *ole.IUnknown, pcount *uint32) uintptr {
	if pcount != nil {
		*pcount = 0
	}
	return uintptr(ole.S_OK)
}

func guiSinkGetTypeInfo(this *ole.IUnknown, ptypeif *uintptr) uintptr {
	return uintptr(ole.E_NOTIMPL)
}

func guiSinkGetIDsOfNames(this *ole.IUnknown, iid *ole.GUID, wnames **uint16, namelen uint32, lcid uint32, pdisp *int32) uintptr {
	// 事件 sink 只需 Invoke；名字查找返回 E_NOTIMPL。
	return uintptr(ole.E_NOTIMPL)
}

func guiSinkInvoke(this *ole.IDispatch, dispid int32, riid *ole.GUID, lcid int, flags int16, dispparams *ole.DISPPARAMS, result *ole.VARIANT, pexcepinfo *ole.EXCEPINFO, nerr *uint) (status uintptr) {
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error("GuiEventSink recovered from callback panic", "dispid", dispid, "panic", fmt.Sprint(recovered))
			status = uintptr(ole.E_FAIL)
		}
	}()
	s := (*GuiEventSink)(unsafe.Pointer(this))
	if s.handler == nil || dispparams == nil {
		return uintptr(ole.S_OK)
	}
	var eventType GuiEventType
	// 2002-2005 来自 SAP GUI 真机实测，不是官方文档给出的事件 dispid。
	// 文档中的 GuiEventType 只定义未引用，GuiMagicDispIDs 也不含事件条目；
	// 不得据此臆造后续 session 级事件的 dispid。
	switch GuiEventType(dispid) {
	case SapApplicationCreateSessionEvent:
		eventType = SapApplicationCreateSessionEvent
	case SapApplicationDestroySessionEvent:
		eventType = SapApplicationDestroySessionEvent
	case SapApplicationErrorEvent:
		eventType = SapApplicationErrorEvent
	case SapApplicationIgnoreSessionEvent:
		eventType = SapApplicationIgnoreSessionEvent
	case SapSessionStartRequestEvent:
		eventType = SapSessionStartRequestEvent
	case SapSessionEndRequestEvent:
		eventType = SapSessionEndRequestEvent
	case SapSessionErrorEvent:
		eventType = SapSessionErrorEvent
	case SapSessionProgressIndicatorEvent:
		eventType = SapSessionProgressIndicatorEvent
	case SapSessionAbapScriptingEvent:
		eventType = SapSessionAbapScriptingEvent
	default:
		return uintptr(ole.S_OK) // 非支持 dispid 静默忽略
	}
	s.handler(eventType, extractDispatchArgs(dispparams))
	return uintptr(ole.S_OK)
}

// dispParamsView 是 ole.DISPPARAMS 的本地视图：把 rgvarg 从 uintptr 重解释为
// *ole.VARIANT，避免 unsafe.Pointer(uintptr) 直转（go vet unsafeptr 报错）。
// 布局与 ole.DISPPARAMS 逐字段一致（uintptr 与 *ole.VARIANT 均指针宽度）。
type dispParamsView struct {
	rgvarg            *ole.VARIANT
	rgdispidNamedArgs uintptr
	cArgs             uint32
	cNamedArgs        uint32
}

// 预期字段顺序与 ole.DISPPARAMS 一致：rgvarg、rgdispidNamedArgs、cArgs、
// cNamedArgs。尺寸相等只能捕获布局大小变化，不能证明字段顺序相同。
var _ [unsafe.Sizeof(dispParamsView{})]byte = [unsafe.Sizeof(ole.DISPPARAMS{})]byte{}

// extractDispatchArgs 从 DISPPARAMS 按位置提取参数。
// COM 位置参数在 rgvarg 中逆序存放（rgvarg[0]=末参），故 args[i]=vargs[cArgs-1-i]。
// args[i] 优先取 *ole.IDispatch（Session），否则取 VARIANT 标量值。
//
// ole.DISPPARAMS 的字段均为未导出（小写，定义在 ole 包），跨包无法直接访问
// cArgs/rgvarg，故经 dispParamsView 本地视图重解释后访问。
func extractDispatchArgs(dp *ole.DISPPARAMS) []interface{} {
	if dp == nil {
		return nil
	}
	view := (*dispParamsView)(unsafe.Pointer(dp))
	// cArgs 上限 16：SAP Application 事件最多 5 参，16 已是宽松上限；
	// 垃圾 cArgs 会让 vargs[cArgs-1-i] 越界 OOB 读，故早退。
	if view.cArgs == 0 || view.cArgs > 16 || view.rgvarg == nil {
		return nil
	}
	vargs := (*[1 << 20]ole.VARIANT)(unsafe.Pointer(view.rgvarg))
	args := make([]interface{}, view.cArgs)
	for i := uint32(0); i < view.cArgs; i++ {
		v := &vargs[view.cArgs-1-i]
		if disp := v.ToIDispatch(); disp != nil {
			// ToIDispatch 不执行 AddRef。该裸指针只在同步 handler 执行期间有效；
			// 需要跨出 handler 时必须自行 AddRef/Release，或先读取标量再传递。
			args[i] = disp
		} else {
			args[i] = v.Value()
		}
	}
	return args
}

// AdviseOn 在 STA 线程内把 sink 绑定到 ScriptingEngine 的 outgoing dispinterface。
// engine 必须来自 ReplaceSTAEventSink 捕获的同一个 STA state。返回的 sink/cp/cookie
// 由调用方立即组成 registration，sink 自身不缓存连接点或 cookie。
//
// IID 取法：优先运行时 EnumConnectionPoints 发现（go-ole wrapper 是 E_NOTIMPL 桩，
// 故裸 vtable syscall）。若 spike（Task 3）表明发现不可靠，在此插入 IProvideClassInfo
// 回退或硬编码常量（届时由 spike 结论决定，本 change 默认走运行时发现）。
func (s *GuiEventSink) AdviseOn(engine *ole.IDispatch) (cookie uint32, cp *ole.IConnectionPoint, err error) {
	containerUnknown, err := engine.QueryInterface(ole.IID_IConnectionPointContainer)
	if err != nil {
		return 0, nil, fmt.Errorf("QI IConnectionPointContainer: %w", err)
	}
	container := (*ole.IConnectionPointContainer)(unsafe.Pointer(containerUnknown))
	defer container.Release()

	iid, derr := discoverEventIID(container)
	if derr != nil {
		return 0, nil, fmt.Errorf("discoverEventIID: %w (go-ole EnumConnectionPoints 是桩，用裸 syscall)", derr)
	}
	slog.Info("GuiEventSink discovered outgoing IID", "iid", iid.String())
	// eventIID 的写入严格早于 Advise；Advise 是 sink 首次发布给 COM 的动作。
	// 发布后该字段不再修改，因此 QueryInterface 可无锁读取。
	s.eventIID = iid

	if err = container.FindConnectionPoint(iid, &cp); err != nil {
		return 0, nil, fmt.Errorf("FindConnectionPoint(%s): %w", iid.String(), err)
	}
	if cookie, err = cp.Advise(s.COMIdentity()); err != nil {
		cp.Release()
		return 0, nil, fmt.Errorf("Advise: %w", err)
	}
	slog.Info("GuiEventSink advised", "iid", iid.String(), "cookie", cookie)
	return cookie, cp, nil
}

// discoverEventIID 经 IConnectionPointContainer.EnumConnectionPoints 运行时发现
// outgoing dispinterface IID。go-ole 的 EnumConnectionPoints/GetConnectionInterface
// wrapper是 E_NOTIMPL/Release 桩，故直接对 vtable 槽做 syscall。
func discoverEventIID(container *ole.IConnectionPointContainer) (*ole.GUID, error) {
	enum, err := rawEnumConnectionPoints(container)
	if err != nil {
		return nil, err
	}
	defer enum.Release()

	const maxConnectionPoints = 16
	candidates := make([]*ole.GUID, 0, 1)
	for index := 0; index < maxConnectionPoints; index++ {
		cp, done, nextErr := rawEnumNext(enum)
		if nextErr != nil {
			if len(candidates) == 0 {
				return nil, fmt.Errorf("enumerate connection points: %w", nextErr)
			}
			slog.Warn("GuiEventSink connection point enumeration stopped after error",
				"candidate_count", len(candidates),
				"error", nextErr,
			)
			break
		}
		if done {
			break
		}
		iid, iidErr := rawGetConnectionInterface(cp)
		cp.Release()
		if iidErr != nil {
			slog.Warn("GuiEventSink failed to read connection point IID", "connection_point_index", index, "error", iidErr)
		} else {
			candidates = append(candidates, iid)
			slog.Info("GuiEventSink discovered outgoing IID candidate",
				"candidate_index", len(candidates)-1,
				"iid", iid.String(),
			)
		}
		if index == maxConnectionPoints-1 {
			slog.Warn("GuiEventSink connection point enumeration reached limit",
				"limit", maxConnectionPoints,
				"candidate_count", len(candidates),
			)
		}
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no connection point IID discovered")
	}
	if len(candidates) > 1 {
		slog.Warn("GuiEventSink discovered multiple outgoing IID candidates",
			"candidate_count", len(candidates),
			"selected_iid", candidates[0].String(),
		)
	}
	return candidates[0], nil
}

// IConnectionPointContainerVtbl: {QI=0, AddRef=1, Release=2, EnumConnectionPoints=3, FindConnectionPoint=4}
func rawEnumConnectionPoints(container *ole.IConnectionPointContainer) (*ole.IUnknown, error) {
	slots := (*[8]uintptr)(unsafe.Pointer(container.RawVTable))
	var enum *ole.IUnknown
	hr, _, _ := syscall.Syscall(slots[3], 2,
		uintptr(unsafe.Pointer(container)),
		uintptr(unsafe.Pointer(&enum)),
		0)
	if hr != 0 {
		return nil, ole.NewError(hr)
	}
	return enum, nil
}

const hresultSFalse uintptr = 1

// IEnumConnectionPoints vtable: {QI=0, AddRef=1, Release=2, Next=3, Skip=4, Reset=5, Clone=6}
func rawEnumNext(enum *ole.IUnknown) (cp *ole.IConnectionPoint, done bool, err error) {
	slots := (*[8]uintptr)(unsafe.Pointer(enum.RawVTable))
	var fetched uint32
	hr, _, _ := syscall.Syscall6(slots[3], 4,
		uintptr(unsafe.Pointer(enum)),
		1,
		uintptr(unsafe.Pointer(&cp)),
		uintptr(unsafe.Pointer(&fetched)),
		0, 0)
	if hr == hresultSFalse {
		if cp != nil {
			cp.Release()
		}
		return nil, true, nil
	}
	if hr != uintptr(ole.S_OK) {
		if cp != nil {
			cp.Release()
		}
		return nil, false, ole.NewError(hr)
	}
	if fetched == 0 {
		if cp != nil {
			cp.Release()
		}
		return nil, true, nil
	}
	if cp == nil {
		return nil, false, fmt.Errorf("IEnumConnectionPoints.Next returned nil connection point")
	}
	return cp, false, nil
}

// IConnectionPointVtbl: {QI=0, AddRef=1, Release=2, GetConnectionInterface=3, ...}
func rawGetConnectionInterface(cp *ole.IConnectionPoint) (*ole.GUID, error) {
	slots := (*[8]uintptr)(unsafe.Pointer(cp.RawVTable))
	var iid ole.GUID
	hr, _, _ := syscall.Syscall(slots[3], 2,
		uintptr(unsafe.Pointer(cp)),
		uintptr(unsafe.Pointer(&iid)),
		0)
	if hr != 0 {
		return nil, ole.NewError(hr)
	}
	return &iid, nil
}
