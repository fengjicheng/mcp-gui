//go:build spike

// spike/event-sink 是独立进程小程序，验证 go-ole 自建 IDispatch sink + 消息泵能收到
// 真实 SAP GUI Application 级 CreateSession 事件。不进默认 build（go build ./... 跳过），
// 用 `go build -tags spike ./spike/event-sink` 构建。不依赖 worker/ComManager。
package main

import (
	"fmt"
	"log"
	"syscall"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"

	sapgui "sap-gui-mcp/sapgui"
)

// spikeSink 是自建 IDispatch 事件接收器（参考 go-ole _example/winsock EventReceiver）。
// 首字段 lpVtbl 即 COM IUnknown 指针（struct 首地址 = COM 对象指针）。
type spikeSink struct {
	lpVtbl  *spikeSinkVtbl
	ref     int32
	handler func(dispid int32, args []interface{})
}

type spikeSinkVtbl struct {
	pQueryInterface   uintptr
	pAddRef           uintptr
	pRelease          uintptr
	pGetTypeInfoCount uintptr
	pGetTypeInfo      uintptr
	pGetIDsOfNames    uintptr
	pInvoke           uintptr
}

func newSpikeSink(handler func(dispid int32, args []interface{})) *spikeSink {
	s := &spikeSink{handler: handler}
	s.lpVtbl = &spikeSinkVtbl{
		pQueryInterface:   syscall.NewCallback(spikeQueryInterface),
		pAddRef:           syscall.NewCallback(spikeAddRef),
		pRelease:          syscall.NewCallback(spikeRelease),
		pGetTypeInfoCount: syscall.NewCallback(spikeGetTypeInfoCount),
		pGetTypeInfo:      syscall.NewCallback(spikeGetTypeInfo),
		pGetIDsOfNames:    syscall.NewCallback(spikeGetIDsOfNames),
		pInvoke:           syscall.NewCallback(spikeInvoke),
	}
	return s
}

// COMIdentity 返回 sink 的 COM IUnknown 身份指针（sink 首地址）。
func (s *spikeSink) COMIdentity() *ole.IUnknown {
	return (*ole.IUnknown)(unsafe.Pointer(s))
}

// --- IDispatch vtable 回调（均在 STA 线程内触发）---

// spikeQueryInterface / spikeAddRef / spikeRelease 返回 uintptr 而非 uint32/int32：
// syscall.NewCallback 在 GOARCH=amd64 下要求回调返回无值或一个 uintptr-sized
// （sizeof(uintptr)==8）结果；4B 返回类型（uint32/int32, Size()==4）会触发
// "compileCallback: expected function with one uintptr-sized result" 启动 panic。
// COM ABI：IUnknown 三方法返 HRESULT/ULONG（32-bit，仅低 32 位即 EAX 有意义），
// 返 uintptr 写满 RAX，COM 只读 EAX，高 32 位忽略。uintptr(uint32) 零扩展、
// uintptr(int32) 符号扩展——对正 refcount 与 HRESULT 均正确。
func spikeQueryInterface(this *ole.IUnknown, iid *ole.GUID, punk **ole.IUnknown) uintptr {
	// 防御性 nil 守卫：COM QI 契约保证非空，但 nil 会让 *punk=nil 与
	// IsEqualGUID 解引用 panic STA 线程。返回 E_POINTER 与生产 sink 一致。
	if punk == nil || iid == nil {
		return uintptr(ole.E_POINTER)
	}
	*punk = nil
	if ole.IsEqualGUID(iid, ole.IID_IUnknown) || ole.IsEqualGUID(iid, ole.IID_IDispatch) {
		spikeAddRef(this)
		*punk = this
		return uintptr(ole.S_OK)
	}
	return uintptr(ole.E_NOINTERFACE)
}

func spikeAddRef(this *ole.IUnknown) uintptr {
	s := (*spikeSink)(unsafe.Pointer(this))
	s.ref++
	return uintptr(s.ref)
}

func spikeRelease(this *ole.IUnknown) uintptr {
	s := (*spikeSink)(unsafe.Pointer(this))
	s.ref--
	return uintptr(s.ref)
}

func spikeGetTypeInfoCount(this *ole.IUnknown, pcount *uint32) uintptr {
	if pcount != nil {
		*pcount = 0
	}
	return uintptr(ole.S_OK)
}

func spikeGetTypeInfo(this *ole.IUnknown, ptypeif *uintptr) uintptr {
	return uintptr(ole.E_NOTIMPL)
}

// spikeGetIDsOfNames 参数用 C ABI 裸类型（**uint16 / uint32 / *int32），禁用 Go by-value
// slice（24B > x64 PtrSize 8B，NewCallback assignArg panic "argument size is larger
// than uintptr"）。go-ole _example/winsock 用 slice 签名是 32-bit 时代遗留，x64 会 panic。
func spikeGetIDsOfNames(this *ole.IUnknown, iid *ole.GUID, wnames **uint16, namelen uint32, lcid uint32, pdisp *int32) uintptr {
	return uintptr(ole.E_NOTIMPL)
}

func spikeInvoke(this *ole.IDispatch, dispid int32, riid *ole.GUID, lcid int, flags int16, dispparams *ole.DISPPARAMS, result *ole.VARIANT, pexcepinfo *ole.EXCEPINFO, nerr *uint) uintptr {
	s := (*spikeSink)(unsafe.Pointer(this))
	if s.handler == nil || dispparams == nil {
		return uintptr(ole.S_OK)
	}
	s.handler(dispid, extractSpikeArgs(dispparams))
	return uintptr(ole.S_OK)
}

// spikeDispParams 是 ole.DISPPARAMS 的本地视图：把 rgvarg 从 uintptr 重解释为
// *ole.VARIANT，避免 unsafe.Pointer(uintptr) 直转（go vet unsafeptr 报错）。
type spikeDispParams struct {
	rgvarg            *ole.VARIANT
	rgdispidNamedArgs uintptr
	cArgs             uint32
	cNamedArgs        uint32
}

// extractSpikeArgs 从 DISPPARAMS 按位置提取参数。
// COM 位置参数在 rgvarg 中逆序（rgvarg[0]=末参），故 args[i]=vargs[cArgs-1-i]。
// ole.DISPPARAMS 的字段均为未导出（小写，定义在 ole 包），跨包无法直接访问 cArgs/rgvarg，
// 故经 spikeDispParams 本地视图重解释后访问——该视图即为此而设，设计不变。
func extractSpikeArgs(dp *ole.DISPPARAMS) []interface{} {
	if dp == nil {
		return nil
	}
	view := (*spikeDispParams)(unsafe.Pointer(dp))
	// cArgs 上限 16：SAP Application 事件最多 4 参，16 已是宽松上限；
	// 垃圾 cArgs 会让 vargs[cArgs-1-i] 越界 OOB 读，故早退。
	if view.cArgs == 0 || view.cArgs > 16 || view.rgvarg == nil {
		return nil
	}
	vargs := (*[1 << 20]ole.VARIANT)(unsafe.Pointer(view.rgvarg))
	args := make([]interface{}, view.cArgs)
	for i := uint32(0); i < view.cArgs; i++ {
		v := &vargs[view.cArgs-1-i]
		if disp := v.ToIDispatch(); disp != nil {
			args[i] = disp
		} else {
			args[i] = v.Value()
		}
	}
	return args
}

// spikeMsg 是 Windows x64 MSG 的正确布局。go-ole ole.Msg 字段过窄（Hwnd/Wparam/Lparam
// 均为 4B，struct 共 28B），ole.GetMessage/DispatchMessage 把 28B 局部变量地址传给期望
// 48B 的 GetMessageW/DispatchMessageW，每轮溢出 20B 破坏相邻栈槽，且 wParam/lParam 按
// 错误偏移读取。故本地定义 x64 正确布局并直调 user32，绕开 go-ole 的 Msg 类型。
//
// x64 MSG 偏移（核实自 Win32 tagMSG / winuser.h）：
//
//	hwnd    0..7   (HWND = pointer, 8B)
//	message 8..11  (UINT, 4B)
//	[pad]   12..15 (对齐 WPARAM 至 8B 边界)
//	wParam  16..23 (WPARAM = UINT_PTR, 8B)
//	lParam  24..31 (LPARAM = LONG_PTR, 8B)
//	time    32..35 (DWORD, 4B)
//	pt      36..43 (POINT = {LONG X; LONG Y}, 8B)
//	[pad]   44..47 (尾部对齐到 struct 对齐 8B → 总 48B)
type spikeMsg struct {
	Hwnd    uintptr
	Message uint32
	_       [4]byte
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      [2]int32
	_       [4]byte
}

var (
	procGetMessageW      = syscall.NewLazyDLL("user32.dll").NewProc("GetMessageW")
	procDispatchMessageW = syscall.NewLazyDLL("user32.dll").NewProc("DispatchMessageW")
)

// getMessage 取下一条窗口消息。返回值语义（Win32 GetMessageW）：
//
//	-1 = 错误（如 hwnd 无效）；0 = 取到 WM_QUIT；>0 = 取到其他消息。
//
// 第二返回值 err 为 LazyProc 经 GetLastError 取得（interface error，底层多为
// syscall.Errno），GetMessage 正常路径不设 last error，故仅作诊断用；循环是否继续一律
// 以 r 为准。
func getMessage(msg *spikeMsg) (r int32, err error) {
	r0, _, err := procGetMessageW.Call(uintptr(unsafe.Pointer(msg)), 0, 0, 0)
	return int32(r0), err
}

// dispatchMessage 把消息派发给窗口过程（COM sink 回调在此触发）。
func dispatchMessage(msg *spikeMsg) {
	procDispatchMessageW.Call(uintptr(unsafe.Pointer(msg)))
}

func main() {
	if err := ole.CoInitialize(0); err != nil {
		log.Fatalf("CoInitialize: %v", err)
	}
	defer ole.CoUninitialize()

	unk, err := ole.GetObject("SAPGUI", nil, ole.IID_IUnknown)
	if err != nil {
		log.Fatalf("GetObject(SAPGUI): %v (SAP Logon 是否启动且开启 Scripting?)", err)
	}
	sap, err := unk.QueryInterface(ole.IID_IDispatch)
	unk.Release()
	if err != nil {
		log.Fatalf("QI IDispatch: %v", err)
	}
	defer sap.Release()

	engineVar, err := oleutil.CallMethod(sap, "GetScriptingEngine")
	if err != nil {
		log.Fatalf("GetScriptingEngine: %v", err)
	}
	engine := engineVar.ToIDispatch()
	if engine == nil {
		log.Fatal("GetScriptingEngine 返回 nil dispatch")
	}
	defer engine.Release()

	handler := func(dispid int32, args []interface{}) {
		var sessionID string
		if len(args) > 0 {
			if disp, ok := args[0].(*ole.IDispatch); ok && disp != nil {
				if v, e := oleutil.GetProperty(disp, "Id"); e == nil && v != nil {
					sessionID = fmt.Sprint(v.Value())
					_ = v.Clear()
				}
			}
		}
		var name string
		switch sapgui.GuiEventType(dispid) {
		case sapgui.SapApplicationCreateSessionEvent:
			name = "CreateSession"
		case sapgui.SapApplicationDestroySessionEvent:
			name = "DestroySession"
		case sapgui.SapApplicationErrorEvent:
			name = "Error"
		case sapgui.SapApplicationIgnoreSessionEvent:
			name = "IgnoreSession"
		default:
			name = fmt.Sprintf("dispid_%d", dispid)
		}
		log.Printf("EVENT %s dispid=%d session_id=%s argc=%d", name, dispid, sessionID, len(args))
	}
	sink := newSpikeSink(handler)
	log.Printf("spike: ROT 绑定成功 engine=%p，sink built identity=%p", engine, sink.COMIdentity())

	// QI IConnectionPointContainer
	cpUnk, err := engine.QueryInterface(ole.IID_IConnectionPointContainer)
	if err != nil {
		log.Fatalf("QI IConnectionPointContainer: %v", err)
	}
	container := (*ole.IConnectionPointContainer)(unsafe.Pointer(cpUnk))
	defer container.Release()

	// IID 发现：go-ole EnumConnectionPoints 是 E_NOTIMPL 桩，用裸 vtable syscall
	iid, err := discoverEventIID(container)
	if err != nil {
		log.Fatalf("discoverEventIID: %v (确认裸 syscall 路径；若 SAP 不支持枚举则需硬编码 IID)", err)
	}
	log.Printf("spike: discovered outgoing IID %s", iid.String())

	var cp *ole.IConnectionPoint
	if err := container.FindConnectionPoint(iid, &cp); err != nil {
		log.Fatalf("FindConnectionPoint(%s): %v", iid.String(), err)
	}
	defer cp.Release()
	cookie, err := cp.Advise(sink.COMIdentity())
	if err != nil {
		log.Fatalf("Advise: %v", err)
	}
	defer func() { _ = cp.Unadvise(cookie) }()
	log.Printf("spike: advised cookie=%d。现在在 SAP 里执行 /o 新建 session，观察 EVENT CreateSession", cookie)

	// 阻塞消息泵（spike 无 task 通道，直调 user32）。
	// 用 spikeMsg（x64 正确 48B 布局）而非 ole.Msg（28B，会栈溢出）。
	var m spikeMsg
	for sink.ref > 0 {
		r, _ := getMessage(&m)
		if r <= 0 { // 0 = WM_QUIT，-1 = error；任一情况退出泵
			if r == -1 {
				log.Printf("GetMessage returned -1 (error); exiting pump")
			}
			break
		}
		dispatchMessage(&m)
	}
}

// discoverEventIID 经 IConnectionPointContainer.EnumConnectionPoints 运行时发现
// outgoing dispinterface IID。go-ole 的 EnumConnectionPoints/GetConnectionInterface
// wrapper 是 E_NOTIMPL/Release 桩（iconnectionpointcontainer_windows.go:10 /
// iconnectionpoint_windows.go:10），故直接对 vtable 槽做 syscall。
func discoverEventIID(container *ole.IConnectionPointContainer) (*ole.GUID, error) {
	enum, err := rawEnumConnectionPoints(container)
	if err != nil {
		return nil, err
	}
	defer enum.Release()
	for {
		cp, err := rawEnumNext(enum)
		if err != nil || cp == nil {
			break
		}
		iid, err := rawGetConnectionInterface(cp)
		cp.Release()
		if err == nil && iid != nil {
			return iid, nil
		}
	}
	return nil, fmt.Errorf("no connection point IID discovered")
}

// IConnectionPointContainerVtbl: {QI=0, AddRef=1, Release=2, EnumConnectionPoints=3, FindConnectionPoint=4}
// RawVTable 是 go-ole IUnknown 的首字段（*interface{}，指向 COM vtable 内存），
// 经 unsafe.Pointer 重解释为 [8]uintptr 取槽位。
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

// IEnumConnectionPoints vtable: {QI=0, AddRef=1, Release=2, Next=3, Skip=4, Reset=5, Clone=6}
func rawEnumNext(enum *ole.IUnknown) (*ole.IConnectionPoint, error) {
	slots := (*[8]uintptr)(unsafe.Pointer(enum.RawVTable))
	var cp *ole.IConnectionPoint
	var fetched uint32
	hr, _, _ := syscall.Syscall6(slots[3], 4,
		uintptr(unsafe.Pointer(enum)),
		1,
		uintptr(unsafe.Pointer(&cp)),
		uintptr(unsafe.Pointer(&fetched)),
		0, 0)
	if hr != 0 || fetched == 0 {
		return nil, fmt.Errorf("IEnumConnectionPoints.Next: hr=0x%x fetched=%d", hr, fetched)
	}
	return cp, nil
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
