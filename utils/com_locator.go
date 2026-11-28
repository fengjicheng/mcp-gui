//go:build windows
// +build windows

package utils

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// ComLocator 是稳定的 SAP GUI COM 定位器。
// 它只保存组件 Id、父定位器和访问路径元数据；live IDispatch 仅能在所属请求中复用。
type ComLocator struct {
	id        string
	parent    *ComLocator
	execution *ComExecutionContext
	property  string
	method    string
	args      []interface{}
	replayAdd *[]interface{}
}

// NewComLocatorByID 基于 SAP GUI 组件 Id 创建定位器。
// 空白 Id 返回 nil，调用方不能把返回值当作已解析的 COM proxy 使用。
func NewComLocatorByID(id string) *ComLocator {
	return NewComLocatorByIDWithContext(id, nil)
}

// NewComLocatorByIDWithContext creates a root locator with an explicit COM
// execution policy. A blank Id returns nil.
func NewComLocatorByIDWithContext(id string, execution *ComExecutionContext) *ComLocator {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	return &ComLocator{id: id, execution: snapshotComExecutionContext(execution)}
}

// ExecutionContext returns the execution context inherited from the root
// locator. Derived locators keep only their parent link.
func (r *ComLocator) ExecutionContext() *ComExecutionContext {
	for current := r; current != nil; current = current.parent {
		if current.execution != nil {
			return snapshotComExecutionContext(current.execution)
		}
	}
	return nil
}

func (r *ComLocator) cacheKey() string {
	if r == nil || r.replayAdd != nil {
		return ""
	}
	if r.id != "" {
		return "id:" + strings.TrimSpace(r.id)
	}
	parentKey := r.parent.cacheKey()
	if parentKey == "" {
		return ""
	}
	if r.property != "" {
		return parentKey + "|property:" + strings.TrimSpace(r.property)
	}
	if r.method == "" {
		return ""
	}
	argsKey := cacheKeyForArgs(r.args)
	if len(r.args) > 0 && argsKey == "" {
		return ""
	}
	return parentKey + "|method:" + strings.TrimSpace(r.method) + "|args:" + argsKey
}

func cacheKeyForArgs(args []interface{}) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		switch typed := arg.(type) {
		case *ComLocator:
			key := typed.cacheKey()
			if key == "" {
				return ""
			}
			parts = append(parts, "locator("+key+")")
		case string:
			parts = append(parts, "string("+typed+")")
		case int:
			parts = append(parts, fmt.Sprintf("int(%d)", typed))
		case int32:
			parts = append(parts, fmt.Sprintf("int32(%d)", typed))
		case bool:
			parts = append(parts, fmt.Sprintf("bool(%t)", typed))
		default:
			return ""
		}
	}
	return strings.Join(parts, ",")
}

func (r *ComLocator) sessionKey() string {
	for current := r; current != nil; current = current.parent {
		if sessionKey, ok := sessionPrefixFromComponentID(current.id); ok {
			return sessionKey
		}
	}
	execution := r.ExecutionContext()
	if execution == nil {
		return ""
	}
	return execution.sessionID()
}

// sessionPrefixFromComponentID extracts the owning session ID for Busy guards
// that already have the target component dispatch. Locator resolution itself
// must not perform a second FindById solely to probe Busy.
func sessionPrefixFromComponentID(id string) (string, bool) {
	id = strings.TrimSpace(id)
	lower := strings.ToLower(id)
	sesStart := strings.Index(lower, "/ses[")
	if sesStart < 0 {
		return "", false
	}
	afterSes := lower[sesStart+len("/ses["):]
	closeOffset := strings.Index(afterSes, "]")
	if closeOffset < 0 {
		return "", false
	}
	sessionEnd := sesStart + len("/ses[") + closeOffset + 1
	return strings.TrimPrefix(id[:sessionEnd], "/app/"), true
}

// NewComLocatorProperty 创建通过父对象属性访问子对象的定位器。
// 只记录属性名，不立即访问 COM。
func NewComLocatorProperty(parent *ComLocator, property string) *ComLocator {
	if parent == nil || strings.TrimSpace(property) == "" {
		return nil
	}
	return &ComLocator{parent: parent, property: property}
}

// newComLocatorMethod 创建通过父对象方法访问子对象的定位器。
// 参数中的 ComLocator 会在真正调用时再解析。
func newComLocatorMethod(parent *ComLocator, method string, args ...interface{}) *ComLocator {
	if parent == nil || strings.TrimSpace(method) == "" {
		return nil
	}
	return &ComLocator{parent: parent, method: method, args: args}
}

// NewComLocatorMethodWithAddReplay 创建方法定位器，并记录需要重放的 Add 参数。
// 用于 SAP 集合对象需要通过 Add 逐项还原临时内容的场景。
func NewComLocatorMethodWithAddReplay(parent *ComLocator, method string, replayAdd *[]interface{}, args ...interface{}) *ComLocator {
	ref := newComLocatorMethod(parent, method, args...)
	if ref == nil {
		return nil
	}
	ref.replayAdd = replayAdd
	return ref
}

// replayAddItems 在已解析的集合 dispatch 上重放 Add 调用。
// 参数里的 locator 会临时解析，所有临时 COM proxy 都会在每次 Add 后释放。
func (r *ComLocator) replayAddItems(state *comSTAState, dispatch *ole.IDispatch) error {
	if r.replayAdd == nil {
		return nil
	}
	for _, item := range *r.replayAdd {
		params, releaseParams, err := resolveCOMParams(state, []interface{}{item})
		if err != nil {
			return err
		}
		_, err = oleutil.CallMethod(dispatch, "Add", params...)
		releaseParams()
		if err != nil {
			return err
		}
	}
	return nil
}

// resolveOnCOMThread 在当前 STA 线程内把定位器解析为 IDispatch。
// 返回的 dispatch 归调用方所有，必须在当前 COM 任务结束前 Release。
//
// state 是 STA 能力令牌：只有 staExecutor 派发的任务闭包能拿到它，因此本函数
// 无法在 STA 之外被调用。
func (r *ComLocator) resolveOnCOMThread(state *comSTAState) (*ole.IDispatch, error) {
	if r == nil {
		return nil, errors.New(ErrComObjNil)
	}
	execution := r.ExecutionContext()
	return state.cacheDispatch(execution, r.cacheKey(), func() (*ole.IDispatch, error) {
		if r.id != "" {
			return GetComManager().executor.resolveDispatchByID(state, r.id)
		}
		parent, err := r.parent.resolveOnCOMThread(state)
		if err != nil {
			return nil, err
		}
		defer parent.Release()

		var res *ole.VARIANT
		if r.property != "" {
			res, err = oleutil.GetProperty(parent, r.property)
		} else {
			resolvedArgs, releaseArgs, resolveErr := resolveCOMParams(state, r.args)
			if resolveErr != nil {
				return nil, resolveErr
			}
			defer releaseArgs()
			res, err = oleutil.CallMethod(parent, r.method, resolvedArgs...)
		}
		if err != nil {
			return nil, err
		}
		dispatch := detachDispatch(res)
		if dispatch == nil {
			return nil, errors.New(ErrComObjNil)
		}
		if err := r.replayAddItems(state, dispatch); err != nil {
			dispatch.Release()
			return nil, err
		}
		return dispatch, nil
	})
}
