package handle

import "fmt"

const maxABAPSourceLine = int64(1<<31 - 1)

type abapBreakpointEditorer interface {
	IsBreakpointSet(int32) (bool, error)
	SetBreakpoint(int32) error
	RemoveBreakpoint(int32) error
}

// mutateAbapBreakpoint performs an idempotent breakpoint mutation only when
// both the pre-state and post-state are observable. The returned phase tells
// the worker which contract failed without losing the verification evidence.
func mutateAbapBreakpoint(editor abapBreakpointEditorer, line int, set bool) (map[string]interface{}, string, error) {
	data := map[string]interface{}{
		"line":                line,
		"breakpoint_verified": false,
	}
	if line < 1 || int64(line) > maxABAPSourceLine {
		return data, "invalid_line", fmt.Errorf("line must be in range 1..%d", maxABAPSourceLine)
	}
	before, err := editor.IsBreakpointSet(int32(line))
	if err != nil {
		data["breakpoint_check_error"] = err.Error()
		return data, "pre_verify", fmt.Errorf("verify breakpoint state before mutation: %w", err)
	}
	data["breakpoint_preexisting"] = before

	if before != set {
		if set {
			err = editor.SetBreakpoint(int32(line))
		} else {
			err = editor.RemoveBreakpoint(int32(line))
		}
		if err != nil {
			data["breakpoint_check_error"] = err.Error()
			return data, "mutation", err
		}
	}

	after, err := editor.IsBreakpointSet(int32(line))
	data["breakpoint_set"] = after
	if err != nil {
		data["breakpoint_check_error"] = err.Error()
		return data, "post_verify", fmt.Errorf("verify breakpoint state after mutation: %w", err)
	}
	if after != set {
		return data, "post_verify", fmt.Errorf("breakpoint verification returned set=%t, want %t", after, set)
	}
	data["breakpoint_verified"] = true
	return data, "", nil
}
