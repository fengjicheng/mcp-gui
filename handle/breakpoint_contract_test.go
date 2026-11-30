package handle

import (
	"errors"
	"testing"
)

type scriptedBreakpointEditor struct {
	readStates  []bool
	readErrors  []error
	readCalls   int
	setCalls    int
	removeCalls int
	setErr      error
	removeErr   error
}

func (e *scriptedBreakpointEditor) IsBreakpointSet(int32) (bool, error) {
	index := e.readCalls
	e.readCalls++
	var state bool
	if index < len(e.readStates) {
		state = e.readStates[index]
	}
	var err error
	if index < len(e.readErrors) {
		err = e.readErrors[index]
	}
	return state, err
}

func (e *scriptedBreakpointEditor) SetBreakpoint(int32) error {
	e.setCalls++
	return e.setErr
}

func (e *scriptedBreakpointEditor) RemoveBreakpoint(int32) error {
	e.removeCalls++
	return e.removeErr
}

func TestBreakpointMutationRequiresSuccessfulPreAndPostVerification(t *testing.T) {
	tests := []struct {
		name       string
		set        bool
		readStates []bool
		readErrors []error
		setErr     error
		removeErr  error
		wantPhase  string
		wantSet    int
		wantRemove int
		wantFinal  bool
		wantVerify bool
	}{
		{name: "set verified", set: true, readStates: []bool{false, true}, wantSet: 1, wantFinal: true, wantVerify: true},
		{name: "set already present", set: true, readStates: []bool{true, true}, wantFinal: true, wantVerify: true},
		{name: "remove verified", set: false, readStates: []bool{true, false}, wantRemove: 1, wantFinal: false, wantVerify: true},
		{name: "remove already absent", set: false, readStates: []bool{false, false}, wantFinal: false, wantVerify: true},
		{name: "pre read failure", set: true, readErrors: []error{errors.New("pre read failed")}, wantPhase: "pre_verify"},
		{name: "post read failure", set: true, readStates: []bool{false}, readErrors: []error{nil, errors.New("post read failed")}, wantPhase: "post_verify", wantSet: 1},
		{name: "set post mismatch", set: true, readStates: []bool{false, false}, wantPhase: "post_verify", wantSet: 1},
		{name: "remove post mismatch", set: false, readStates: []bool{true, true}, wantPhase: "post_verify", wantRemove: 1, wantFinal: true},
		{name: "set mutation failure", set: true, readStates: []bool{false}, setErr: errors.New("set failed"), wantPhase: "mutation", wantSet: 1},
		{name: "remove mutation failure", set: false, readStates: []bool{true}, removeErr: errors.New("remove failed"), wantPhase: "mutation", wantRemove: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := &scriptedBreakpointEditor{
				readStates: tt.readStates,
				readErrors: tt.readErrors,
				setErr:     tt.setErr,
				removeErr:  tt.removeErr,
			}
			data, phase, err := mutateAbapBreakpoint(editor, 10, tt.set)
			if (err == nil) != (tt.wantPhase == "") {
				t.Fatalf("error = %v, phase = %q; want phase %q", err, phase, tt.wantPhase)
			}
			if phase != tt.wantPhase {
				t.Errorf("phase = %q, want %q", phase, tt.wantPhase)
			}
			if editor.setCalls != tt.wantSet || editor.removeCalls != tt.wantRemove {
				t.Errorf("mutation calls set=%d remove=%d, want set=%d remove=%d", editor.setCalls, editor.removeCalls, tt.wantSet, tt.wantRemove)
			}
			if tt.wantPhase == "" {
				if got := data["breakpoint_set"]; got != tt.wantFinal {
					t.Errorf("breakpoint_set = %#v, want %t", got, tt.wantFinal)
				}
				if got := data["breakpoint_verified"]; got != tt.wantVerify {
					t.Errorf("breakpoint_verified = %#v, want %t", got, tt.wantVerify)
				}
			}
		})
	}
}
