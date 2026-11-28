//go:build windows
// +build windows

package utils

import (
	"fmt"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// callPipeline 承载七步 STA 调用管道与四份策略描述符。
// 自身无状态，只持协作者引用：执行器负责派发与令牌，busy 负责 Busy 门控绑定。
type callPipeline struct {
	executor *staExecutor
	busy     *busyBinding
}

func newCallPipeline(executor *staExecutor, busy *busyBinding) *callPipeline {
	return &callPipeline{executor: executor, busy: busy}
}

// comLogVerbosity 控制 STA 调用管道的日志详细度。
//
// 零值是 logErrorOnly 而非"静默"：遗漏该选项会退化为记录失败阶段，而不是
// 悄悄丢掉全部诊断。重构前的 int 型有第三个取值 0=silent，但四份策略从未
// 使用它（实取 1,1,1,2），因此该取值随本次改动删除——`>= 1` 的判定也随之恒真，
// 五处条件包裹一并消除。
type comLogVerbosity uint8

const (
	// logErrorOnly 只记录失败阶段。
	logErrorOnly comLogVerbosity = iota
	// logAllPhases 记录全部阶段，含 start 与 success。
	logAllPhases
)

// staCallInvoker 是一次具体 COM 成员调用的执行闭包。
type staCallInvoker func(disp *ole.IDispatch, name string, resolvedParams []interface{}) (*ole.VARIANT, error)

// staCallPolicy 描述一次 STA COM 调用的策略，显式承载 design.md 差异表的各个维度。
type staCallPolicy struct {
	// baseKind 是分类基线，在编译期携带；用于替代按操作标签字符串匹配的分类
	baseKind comOperationKind
	// retainResult 决定是否在 convert 前对 res AddRef（locator 需要，其他不需要）
	retainResult bool
	// markMutating 决定是否调用 markMutatingOperationOnCOMThread
	markMutating bool
	// memberKindOverride 决定成员名特征是否可以覆盖 baseKind。
	// put 为 false：属性写入恒为 mutating（design.md 差异表「硬编码 Mutating」），
	// 不允许 Is*/Get* 前缀的可写属性被降级为 readOnly 而跳过 mutating 标记。
	memberKindOverride bool
	// logVerbosity 控制日志详细度，零值为 logErrorOnly
	logVerbosity comLogVerbosity
	// checkScopeInvalid 决定 scope 失效判定采用哪种口径：
	// true=按属性名白名单（put），false=按精化后的 kind（call）
	checkScopeInvalid bool
	// invoke 是实际的 COM 调用闭包
	invoke staCallInvoker
}

// logsAllPhases 报告本策略是否记录成功阶段。
func (p staCallPolicy) logsAllPhases() bool { return p.logVerbosity == logAllPhases }

// staCallOptions 承载策略的可选维度。必填维度（baseKind、invoke）是
// newSTACallPolicy 的形参，遗漏它们是编译错误——这取代了重构前 init() 的
// 运行时 panic 守卫，把零值约束从运行时移到编译期。
type staCallOptions struct {
	retainResult       bool
	markMutating       bool
	memberKindOverride bool
	checkScopeInvalid  bool
	logVerbosity       comLogVerbosity
}

// newSTACallPolicy 构造策略描述符。baseKind 与 invoke 是必填形参。
func newSTACallPolicy(baseKind comOperationKind, invoke staCallInvoker, opts staCallOptions) staCallPolicy {
	return staCallPolicy{
		baseKind:           baseKind,
		retainResult:       opts.retainResult,
		markMutating:       opts.markMutating,
		memberKindOverride: opts.memberKindOverride,
		logVerbosity:       opts.logVerbosity,
		checkScopeInvalid:  opts.checkScopeInvalid,
		invoke:             invoke,
	}
}

// staCallContext 承载管道已算出、convert 闭包需要复用的中间量，避免调用点重复计算。
type staCallContext struct {
	kind      comOperationKind
	execution *ComExecutionContext
	// state 是 STA 能力令牌，转发给 convert 闭包内需要访问作用域缓存的操作。
	state *comSTAState
}

// 四份策略经构造器创建，逐字段对照 design.md 差异表。
// baseKind 与 invoke 为必填形参；其余维度的零值即为该策略的取值。
var (
	policyCallMethod = newSTACallPolicy(
		comOperationMutating, // call 默认 mutating（除非成员名特征覆盖）
		func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error) {
			return oleutil.CallMethod(disp, name, params...)
		},
		staCallOptions{
			markMutating:       true,
			memberKindOverride: true,
			// checkScopeInvalid 零值 false：call 按精化后的 kind 判定 scope 失效
			// logVerbosity 零值 logErrorOnly
		},
	)

	policyGetProperty = newSTACallPolicy(
		comOperationReadOnly,
		func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error) {
			return oleutil.GetProperty(disp, name, params...)
		},
		staCallOptions{
			memberKindOverride: true,
		},
	)

	policyPutProperty = newSTACallPolicy(
		comOperationMutating,
		func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error) {
			return oleutil.PutProperty(disp, name, params...)
		},
		staCallOptions{
			markMutating: true,
			// memberKindOverride 零值 false：put 恒为 mutating
			checkScopeInvalid: true, // put 按属性名白名单判定 scope 失效
		},
	)

	policyGetLocatorProperty = newSTACallPolicy(
		comOperationReadOnly,
		func(disp *ole.IDispatch, name string, params []interface{}) (*ole.VARIANT, error) {
			return oleutil.GetProperty(disp, name, params...)
		},
		staCallOptions{
			retainResult:       true, // 唯一需要 AddRef 的策略
			memberKindOverride: true,
			logVerbosity:       logAllPhases, // 显式保留全阶段日志含 success
		},
	)
)

// runSTACallWithPolicy 是单一参数化 STA 调用管道，覆盖
// resolve-target → resolve-params → busy-guard → invoke → retain → clear → convert 七步，
// 保持既有 defer 注册顺序。
func (p *callPipeline) runSTACallWithPolicy(
	policy staCallPolicy,
	operationLabel string, // 用于日志和错误，如 "CallMethod(MethodName)"
	target interface{},
	memberName string,
	params []interface{},
	convert func(res *ole.VARIANT, cc staCallContext) (interface{}, error),
) (interface{}, error) {
	targetSummary := describeCOMTarget(target)
	execution := comExecutionContextForTarget(target)

	result, err := runInSTAWithExecutionContext(p.executor, execution, operationLabel, func(state *comSTAState) (interface{}, error) {
		return func() (interface{}, error) {
			// Step 1: resolve-target
			if policy.logsAllPhases() {
				logCOMPhase(operationLabel, memberName, targetSummary, "resolve_target", "start", nil)
			}
			disp, releaseTarget, err := resolveCOMTargetOnCOMThread(state, target)
			if err != nil {
				logCOMPhase(operationLabel, memberName, targetSummary, "resolve_target", "failed", err)
				return nil, err
			}
			defer releaseTarget()

			// Step 2: resolve-params
			if policy.logsAllPhases() {
				logCOMPhase(operationLabel, memberName, targetSummary, "resolve_params", "start", nil)
			}
			resolvedParams, releaseParams, err := resolveCOMParams(state, params)
			if err != nil {
				logCOMPhase(operationLabel, memberName, targetSummary, "resolve_params", "failed", err)
				return nil, err
			}
			defer releaseParams()

			// Step 3: busy-guard
			// baseKind 是编译期携带的分类基线；memberKindOverride 允许成员名特征覆盖它
			// （"Busy" → busyProbe、"Id"/"Parent" 等 → resolverMeta、get*/is* → readOnly、findBy* → resolverMeta）。
			// put 的 memberKindOverride 为 false：属性写入恒按 baseKind=mutating 处理。
			finalKind := policy.baseKind
			if policy.memberKindOverride {
				if kind, ok := classifyMemberName(memberName); ok {
					finalKind = kind
				}
			}
			if err := p.busy.checkBusyGuardOnCOMThread(state, target, disp, memberName, finalKind); err != nil {
				logCOMPhase(operationLabel, memberName, targetSummary, "busy_guard", "failed", err)
				return nil, err
			}

			// Step 4: invoke
			if policy.logsAllPhases() {
				logCOMPhase(operationLabel, memberName, targetSummary, "invoke", "start", nil)
			}
			res, err := policy.invoke(disp, memberName, resolvedParams)
			if err != nil {
				logCOMPhase(operationLabel, memberName, targetSummary, "invoke", "failed", err)
				return nil, err
			}

			// Step 5: retain（仅 locator 需要）
			if res != nil && policy.retainResult {
				if resDisp := res.ToIDispatch(); resDisp != nil {
					resDisp.AddRef()
				}
			}

			// Step 6: clear（defer 在 retain 之后，retain 前 AddRef 过的不受影响）
			if res != nil {
				defer res.Clear()
			}

			// Step 7: convert
			if policy.logsAllPhases() {
				logCOMPhase(operationLabel, memberName, targetSummary, "convert", "start", nil)
			}
			value, err := convert(res, staCallContext{kind: finalKind, execution: execution, state: state})
			if err != nil {
				logCOMPhase(operationLabel, memberName, targetSummary, "convert", "failed", err)
				return nil, err
			}
			if policy.logsAllPhases() {
				logCOMPhase(operationLabel, memberName, targetSummary, "convert", "success", nil)
			}

			// Step 8: markMutating（仅 call/put 需要）
			// kind 传精化后的 finalKind：markMutatingOperationOnCOMThread 以 kind 做早退门闩，
			// readOnly/resolverMeta 不应标记会话为 uncertain。
			if policy.markMutating {
				// scope 失效判定两种口径：put 按属性名白名单，call 按精化后的 kind。
				scopeInvalid := finalKind == comOperationMutating || finalKind == comOperationUnknown
				if policy.checkScopeInvalid {
					scopeInvalid = propertyInvalidatesRequestScope(memberName)
				}
				p.busy.markMutatingOperationOnCOMThread(state, target, disp, memberName, finalKind, scopeInvalid)
			}

			return value, nil
		}()
	})

	if err != nil {
		return nil, formatError(operationLabel, err)
	}
	return result, nil
}

// comConvertFunc 把 COM 调用结果转换为最终返回值。
// state 是 STA 能力令牌，仅少数需要访问作用域缓存的转换器会用到（其余以 _ 忽略）。
type comConvertFunc func(res *ole.VARIANT, fallback *ComLocator, state *comSTAState) (interface{}, error)

// callMethodConverted 调用 COM 方法并用 convert 函数转换结果。
// 这是所有 CallMethod* 函数的内部实现基础。
func (p *callPipeline) callMethodConverted(target interface{}, name string, params []interface{}, convert comConvertFunc) (interface{}, error) {
	result, err := p.runSTACallWithPolicy(
		policyCallMethod,
		"CallMethod("+name+")",
		target,
		name,
		params,
		func(res *ole.VARIANT, cc staCallContext) (interface{}, error) {
			// retain 口径与重构前一致：readOnly/resolverMeta 才 retain。
			// kind 直接复用管道 Step 3 的判定结果，不重复计算。
			resultLocator := newComLocatorMethod(locatorFallbackTarget(target), name, params...)
			if cc.kind == comOperationReadOnly || cc.kind == comOperationResolverMeta {
				p.retainCOMResultOnSTA(cc.state, cc.execution, resultLocator, res)
			}

			return convert(res, resultLocator, cc.state)
		},
	)

	return result, err
}

// CallVoidMethod 调用不返回值的 COM 方法。
func (p *callPipeline) CallVoidMethod(target interface{}, name string, params ...interface{}) error {
	_, err := p.callMethodConverted(target, name, params, func(*ole.VARIANT, *ComLocator, *comSTAState) (interface{}, error) {
		return struct{}{}, nil
	})
	return err
}

// CallMethodValue 调用 COM 方法并返回原始 interface{} 值。
func (p *callPipeline) CallMethodValue(target interface{}, name string, params ...interface{}) (interface{}, error) {
	return p.callMethodConverted(target, name, params, func(res *ole.VARIANT, fallback *ComLocator, _ *comSTAState) (interface{}, error) {
		return variantValueOnCOMThread(res, fallback)
	})
}

// callMethodString 调用 COM 方法并返回字符串。
func (p *callPipeline) callMethodString(target interface{}, name string, params ...interface{}) (string, error) {
	value, err := p.callMethodConverted(target, name, params, func(res *ole.VARIANT, _ *ComLocator, _ *comSTAState) (interface{}, error) {
		return variantToString(res), nil
	})
	if err != nil {
		return "", err
	}
	return value.(string), nil
}

// CallLocatorMethod 调用返回 COM 对象的方法，并把结果转换为 ComLocator。
// 返回的 locator 只保存 Id，不持有返回对象的 live COM proxy。
func (p *callPipeline) CallLocatorMethod(target interface{}, name string, params ...interface{}) (*ComLocator, error) {
	execution := comExecutionContextForTarget(target)
	result, err := p.callMethodConverted(target, name, params, func(res *ole.VARIANT, _ *ComLocator, state *comSTAState) (interface{}, error) {
		return p.resolveRequestLocatorIDOnSTA(state, execution, res)
	})
	if err != nil {
		return nil, err
	}
	return NewComLocatorByIDWithContext(result.(string), execution), nil
}

// CallMethodStringSlice 调用 COM 方法并把返回的字符串集合解码为 []string。
// 支持 SAFEARRAY 和 GuiCollection 两种 SAP 返回形态。
func (p *callPipeline) callMethodStringSlice(target interface{}, name string, params ...interface{}) ([]string, error) {
	result, err := p.callMethodConverted(target, name, params, func(res *ole.VARIANT, _ *ComLocator, _ *comSTAState) (interface{}, error) {
		return variantToStringSliceOnCOMThread(res)
	})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.([]string), nil
}

// getPropertyConverted 读取 COM 属性并用 convert 函数转换结果。
// 这是所有 GetProperty* 函数的内部实现基础。
func (p *callPipeline) getPropertyConverted(target interface{}, name string, params []interface{}, convert comConvertFunc) (interface{}, error) {
	result, err := p.runSTACallWithPolicy(
		policyGetProperty,
		"GetProperty("+name+")",
		target,
		name,
		params,
		func(res *ole.VARIANT, cc staCallContext) (interface{}, error) {
			resultLocator := NewComLocatorProperty(locatorFallbackTarget(target), name)
			p.retainCOMResultOnSTA(cc.state, cc.execution, resultLocator, res)
			p.busy.recordBusyProbeResultOnCOMThread(cc.state, target, nil, name, res)

			return convert(res, resultLocator, cc.state)
		},
	)

	return result, err
}

func (p *callPipeline) retainCOMResultOnSTA(state *comSTAState, execution *ComExecutionContext, locator *ComLocator, result *ole.VARIANT) {
	if locator == nil || result == nil {
		return
	}
	state.retainDispatch(execution, locator.cacheKey(), result.ToIDispatch())
}

func (p *callPipeline) resolveRequestLocatorIDOnSTA(state *comSTAState, execution *ComExecutionContext, result *ole.VARIANT) (string, error) {
	if result == nil || result.ToIDispatch() == nil {
		return "", fmt.Errorf("resolve COM dispatch id: %s", ErrComObjNil)
	}
	dispatch := result.ToIDispatch()
	id, err := rawPropertyString(dispatch, "Id")
	if err != nil {
		return "", fmt.Errorf("resolve COM dispatch id: %w", err)
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return "", fmt.Errorf("resolve COM dispatch id: empty id")
	}
	state.retainDispatch(execution, "id:"+id, dispatch)
	return id, nil
}

// GetPropertyValue 读取 COM 属性并返回原始 interface{} 值。
func (p *callPipeline) GetPropertyValue(target interface{}, name string, params ...interface{}) (interface{}, error) {
	return p.getPropertyConverted(target, name, params, func(res *ole.VARIANT, fallback *ComLocator, _ *comSTAState) (interface{}, error) {
		return variantValueOnCOMThread(res, fallback)
	})
}

// getPropertyBool 读取 COM 属性并转换为 bool。
func (p *callPipeline) getPropertyBool(target interface{}, name string, params ...interface{}) (bool, error) {
	value, err := p.getPropertyConverted(target, name, params, func(res *ole.VARIANT, _ *ComLocator, _ *comSTAState) (interface{}, error) {
		return variantToBool(res)
	})
	if err != nil {
		return false, err
	}
	return value.(bool), nil
}

// getPropertyInt32 读取 COM 属性并转换为 int32。
func (p *callPipeline) getPropertyInt32(target interface{}, name string, params ...interface{}) (int32, error) {
	value, err := p.getPropertyConverted(target, name, params, func(res *ole.VARIANT, _ *ComLocator, _ *comSTAState) (interface{}, error) {
		return variantToInt32(res)
	})
	if err != nil {
		return 0, err
	}
	return value.(int32), nil
}

// getPropertyString 读取 COM 属性并转换为字符串。
func (p *callPipeline) getPropertyString(target interface{}, name string, params ...interface{}) (string, error) {
	value, err := p.getPropertyConverted(target, name, params, func(res *ole.VARIANT, _ *ComLocator, _ *comSTAState) (interface{}, error) {
		return variantToString(res), nil
	})
	if err != nil {
		return "", err
	}
	return value.(string), nil
}

// getLocatorProperty 读取返回 COM 对象的属性，并转换为 ComLocator。
// 结果对象只用于读取 Id，读取后立即释放。
func (p *callPipeline) getLocatorProperty(target interface{}, name string, params ...interface{}) (*ComLocator, error) {
	execution := comExecutionContextForTarget(target)

	id, err := p.runSTACallWithPolicy(
		policyGetLocatorProperty,
		"GetLocatorProperty("+name+")",
		target,
		name,
		params,
		func(res *ole.VARIANT, cc staCallContext) (interface{}, error) {
			id, err := p.resolveRequestLocatorIDOnSTA(cc.state, cc.execution, res)
			if err != nil {
				return "", err
			}
			return id, nil
		},
	)

	if err != nil {
		return nil, err
	}
	return NewComLocatorByIDWithContext(id.(string), execution), nil
}

// PutVoidProperty 设置 COM 属性，不返回值。
func (p *callPipeline) PutVoidProperty(target interface{}, name string, params ...interface{}) error {
	_, err := p.runSTACallWithPolicy(
		policyPutProperty,
		"PutProperty("+name+")",
		target,
		name,
		params,
		func(res *ole.VARIANT, cc staCallContext) (interface{}, error) {
			return struct{}{}, nil
		},
	)
	return err
}

func propertyInvalidatesRequestScope(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "firstvisiblerow", "firstvisiblecolumn", "position", "topnode", "selectedtab":
		return true
	default:
		return false
	}
}
