//go:build windows
// +build windows

package utils

import (
	"fmt"
	"log/slog"
	"unicode/utf16"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
)

var procSysStringLen = windows.NewLazySystemDLL("oleaut32.dll").NewProc("SysStringLen")

// BSTR 兜底读取的安全上限。两者都是防御性上限而非可调参数：需要调整它们
// 意味着遇到了损坏的 BSTR，属缺陷而非配置不当，因此不进配置。
const (
	// maxBSTRLength 是接受 SysStringLen 结果的上限；超出视为长度字段已损坏。
	maxBSTRLength = 65536
	// bstrFallbackScanLength 是 SysStringLen 不可用时，按 NUL 结尾扫描的缓冲上限。
	bstrFallbackScanLength = 4096
)

// isVariantNull 判断 VARIANT 是否为 nil、VT_NULL 或 VT_EMPTY。
func isVariantNull(res *ole.VARIANT) bool {
	return res == nil || res.VT == ole.VT_NULL || res.VT == ole.VT_EMPTY
}

// variantToString 从 VARIANT 提取字符串，并对 BSTR 做兜底读取。
// 部分 SAP GUI 控件的 VT_BSTR 调用 ToString 返回空串，但 Val 仍指向有效 UTF-16 数据。
func variantToString(res *ole.VARIANT) string {
	if res == nil {
		return ""
	}
	text := res.ToString()
	if text == "" && res.VT == ole.VT_BSTR && res.Val != 0 {
		text = bstrFromVariantVal(res.Val)
	}
	return text
}

func variantValueOnCOMThread(res *ole.VARIANT, fallback *ComLocator) (interface{}, error) {
	if res == nil || isVariantNull(res) {
		return nil, nil
	}
	if res.VT == ole.VT_BSTR {
		return variantToString(res), nil
	}
	if res.ToIDispatch() != nil {
		if fallback != nil {
			return fallback, nil
		}
		return nil, fmt.Errorf("COM dispatch result has no locator fallback")
	}
	return res.Value(), nil
}

// variantToBool 从 VARIANT 提取布尔语义值。
// 空 VARIANT 返回错误；具体数值转换规则由 ToBool 统一处理。
func variantToBool(res *ole.VARIANT) (bool, error) {
	if isVariantNull(res) {
		return false, fmt.Errorf("variant is null")
	}
	return ToBool(res.Value())
}

// variantToInt32 从 VARIANT 提取 int32 语义值。
// 空 VARIANT 返回错误；具体数值转换规则由 ToInt32 统一处理。
func variantToInt32(res *ole.VARIANT) (int32, error) {
	if isVariantNull(res) {
		return 0, fmt.Errorf("variant is null")
	}
	return ToInt32(res.Value())
}

// bstrFromVariantVal 尝试从 VARIANT.Val 指向的 BSTR 直接读取字符串。
// BSTR 为 NULL、已释放或长度为 0 时返回空串；这是兜底能力，首选仍是在 COM 线程内提取。
func bstrFromVariantVal(val int64) string {
	ptr := uintptr(val)
	if ptr == 0 {
		return ""
	}

	defer func() {
		if r := recover(); r != nil {
			slog.Debug("bstrFromVariantVal: panic during memory read", "ptr", fmt.Sprintf("0x%X", ptr), "recover", r)
		}
	}()

	lenResult, _, _ := procSysStringLen.Call(ptr)
	length := int(lenResult)
	if length > 0 && length < maxBSTRLength {
		a := make([]uint16, length)
		if readCurrentProcessMemory(ptr, a) {
			return string(utf16.Decode(a))
		}
	}

	// Try null-terminated read (safe, limited to bstrFallbackScanLength chars)
	a := make([]uint16, bstrFallbackScanLength)
	if !readCurrentProcessMemory(ptr, a) {
		return ""
	}
	n := 0
	for n < len(a) && a[n] != 0 {
		n++
	}
	if n == 0 {
		return ""
	}
	return string(utf16.Decode(a[:n]))
}

// readCurrentProcessMemory 从当前进程地址空间读取 UTF-16 缓冲区。
// 读取失败、地址为空或目标切片为空时返回 false。
func readCurrentProcessMemory(address uintptr, out []uint16) bool {
	if address == 0 || len(out) == 0 {
		return false
	}
	var bytesRead uintptr
	err := windows.ReadProcessMemory(
		windows.CurrentProcess(),
		address,
		(*byte)(unsafe.Pointer(&out[0])),
		uintptr(len(out))*2,
		&bytesRead,
	)
	return err == nil && bytesRead > 0
}

// detachDispatch 从 VARIANT 取出 IDispatch，并 AddRef 后清理 VARIANT。
// 返回的 dispatch 归调用方所有，必须在使用完成后 Release。
func detachDispatch(res *ole.VARIANT) *ole.IDispatch {
	if res == nil {
		return nil
	}
	dispatch := res.ToIDispatch()
	if dispatch != nil {
		dispatch.AddRef()
	}
	_ = res.Clear()
	return dispatch
}

// detachIDispatch 对现有 IDispatch 执行 AddRef 并返回同一指针。
// 用于调用方需要显式接管引用并负责后续 Release 的场景。
func detachIDispatch(disp *ole.IDispatch) *ole.IDispatch {
	if disp != nil {
		disp.AddRef()
	}
	return disp
}

// variantToStringSliceWith 使用传入的 COM 访问函数展开字符串集合。
// 该函数既可在普通路径调用，也可在 STA 线程内用原始 oleutil 调用避免重复入队。
func variantToStringSliceWith(
	res *ole.VARIANT,
	getProperty func(*ole.IDispatch, string) (*ole.VARIANT, error),
	callMethod func(*ole.IDispatch, string, ...interface{}) (*ole.VARIANT, error),
) ([]string, error) {
	if res == nil {
		return nil, nil
	}

	if res.VT == ole.VT_ARRAY|ole.VT_BSTR {
		safeArray := res.ToArray()
		if safeArray == nil {
			return []string{}, nil
		}
		raw := safeArray.ToValueArray()
		out := make([]string, 0, len(raw))
		for _, v := range raw {
			if s, ok := v.(string); ok {
				out = append(out, s)
			}
		}
		return out, nil
	}

	if disp := res.ToIDispatch(); disp != nil {
		countVar, err := getProperty(disp, "Count")
		if err != nil {
			return nil, fmt.Errorf("collection Count failed: %w", err)
		}
		if countVar != nil {
			defer countVar.Clear()
		}
		count, err := variantToInt32(countVar)
		if err != nil {
			return nil, fmt.Errorf("collection Count not numeric: %w", err)
		}
		out := make([]string, 0, count)
		for i := int32(0); i < count; i++ {
			elem, err := callMethod(disp, "ElementAt", i)
			if err != nil {
				return nil, fmt.Errorf("ElementAt(%d) failed: %w", i, err)
			}
			text, err := variantElemToStringWith(elem, getProperty)
			if elem != nil {
				elem.Clear()
			}
			if err != nil {
				return nil, fmt.Errorf("ElementAt(%d) value failed: %w", i, err)
			}
			out = append(out, text)
		}
		return out, nil
	}

	// A VT_DISPATCH VARIANT whose pointer is null (Val == 0) is how SAP GUI returns
	// an empty collection: e.g. GuiTree.GetSubNodesCol on a node with no subnodes
	// yields a null Object reference rather than an empty GuiCollection. go-ole's
	// ToIDispatch returns nil precisely in this case (it dereferences Val only for a
	// non-null VT_DISPATCH), so the collection branch above is skipped. Decode this as
	// the empty key set — the semantically correct "no children" result. This is not
	// error-swallowing: it is scoped to the one proven form (VT_DISPATCH + null
	// pointer); any other VARIANT shape still returns the unsupported-type error below.
	if res.VT == ole.VT_DISPATCH && res.Val == 0 {
		return []string{}, nil
	}

	return nil, fmt.Errorf("VariantToStringSlice: unsupported VARIANT type VT=%d", res.VT)
}

// variantElemToStringWith 使用指定属性读取函数提取集合元素字符串。
// 调用方负责在本函数返回后 Clear 原始 elem。
func variantElemToStringWith(elem *ole.VARIANT, getProperty func(*ole.IDispatch, string) (*ole.VARIANT, error)) (string, error) {
	if elem == nil {
		return "", nil
	}
	if elem.VT == ole.VT_BSTR {
		return variantToString(elem), nil
	}
	if inner := elem.ToIDispatch(); inner != nil {
		if v, err := getProperty(inner, "Value"); err == nil {
			if v != nil {
				defer v.Clear()
			}
			return variantToString(v), nil
		}
	}
	return variantToString(elem), nil
}

// VariantAs 尝试将 interface{} 值转换为类型 T。
// 这是类型断言 + ok-check 模式的便捷包装。
// 返回转换后的值和表示转换是否成功的布尔值。
//
// 示例：
//
//	val, ok := VariantAs[int32](result)
//	if !ok {
//	    // 处理转换失败
//	}
func VariantAs[T any](value interface{}) (T, bool) {
	var zero T
	if value == nil {
		return zero, false
	}
	v, ok := value.(T)
	return v, ok
}

// VariantValueToString 将已提取的 interface{} 值转换为字符串。
//
// 注意：此函数与 VariantToString 不同，后者直接处理 VARIANT。
// 当你已经从 VARIANT 中提取出 interface{} 值时使用此函数。
//
// nil 值返回空字符串，已是字符串则直接返回，否则使用 fmt.Sprint 转换。
func VariantValueToString(value interface{}) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

// variantToStringSliceOnCOMThread 在 STA 线程内解码字符串集合 VARIANT。
// 使用 oleutil 直接访问，避免从 STA 任务里再次进入 ComManager。
func variantToStringSliceOnCOMThread(res *ole.VARIANT) ([]string, error) {
	return variantToStringSliceWith(res, func(disp *ole.IDispatch, name string) (*ole.VARIANT, error) {
		return oleutil.GetProperty(disp, name)
	}, func(disp *ole.IDispatch, name string, params ...interface{}) (*ole.VARIANT, error) {
		return oleutil.CallMethod(disp, name, params...)
	})
}

// rawPropertyString 在当前 COM 线程读取属性并转换为字符串。
// 产生的 VARIANT 会在函数内 Clear。
func rawPropertyString(disp *ole.IDispatch, name string) (string, error) {
	res, err := oleutil.GetProperty(disp, name)
	if err != nil {
		return "", err
	}
	if res != nil {
		defer res.Clear()
	}
	return variantToString(res), nil
}
