package handle

import (
	"errors"
	"testing"
)

type fakeTextTarget struct {
	changeable    bool
	changeableErr error
	setErr        error
	readValue     string
	readErr       error
	setCalls      int
	lastSet       string
}

func (f *fakeTextTarget) Changeable() (bool, error) { return f.changeable, f.changeableErr }
func (f *fakeTextTarget) SetText(value string) error {
	f.setCalls++
	f.lastSet = value
	return f.setErr
}
func (f *fakeTextTarget) Text() (string, error) { return f.readValue, f.readErr }

func TestTextSetTypeAllowlist(t *testing.T) {
	allowed := []string{"GuiTextField", "GuiCTextField", "GuiOkCodeField"}
	for _, typ := range allowed {
		if !isTextSetType(typ, typ) {
			t.Fatalf("%s should be allowed", typ)
		}
	}
	rejected := []string{"", "GuiLabel", "GuiButton", "GuiShell", "GuiCustomControl", "GuiCheckBox", "GuiPasswordField"}
	for _, typ := range rejected {
		if isTextSetType(typ, typ) {
			t.Fatalf("%s should be rejected", typ)
		}
	}
	if !isPasswordTextType("GuiTextField", "GuiPasswordField") {
		t.Fatal("effective GuiPasswordField was not recognized")
	}
}

func TestSetTextVerifiedTarget(t *testing.T) {
	t.Run("readback must match", func(t *testing.T) {
		target := &fakeTextTarget{changeable: true, readValue: "NEW"}
		actual, err := setTextVerifiedTarget(target, "NEW", true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if actual != "NEW" || target.setCalls != 1 {
			t.Fatalf("actual=%q setCalls=%d", actual, target.setCalls)
		}
	})

	t.Run("read-only is rejected before write", func(t *testing.T) {
		target := &fakeTextTarget{changeable: false, readValue: "OLD"}
		_, err := setTextVerifiedTarget(target, "NEW", true)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "not_changeable" {
			t.Fatalf("unexpected error: %#v", err)
		}
		if target.setCalls != 0 {
			t.Fatalf("SetText called %d times", target.setCalls)
		}
	})

	t.Run("changeable read failure is rejected", func(t *testing.T) {
		target := &fakeTextTarget{changeableErr: errors.New("COM")}
		_, err := setTextVerifiedTarget(target, "NEW", true)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "changeable_read" || stageErr.ResultUnknown {
			t.Fatalf("unexpected error: %#v", err)
		}
		if target.setCalls != 0 {
			t.Fatalf("SetText called %d times", target.setCalls)
		}
	})

	t.Run("set failure is an unknown result", func(t *testing.T) {
		target := &fakeTextTarget{changeable: true, setErr: errors.New("RPC")}
		_, err := setTextVerifiedTarget(target, "NEW", true)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "set_text" || !stageErr.ResultUnknown {
			t.Fatalf("unexpected error: %#v", err)
		}
	})

	t.Run("readback failure is unverified", func(t *testing.T) {
		target := &fakeTextTarget{changeable: true, readErr: errors.New("COM")}
		_, err := setTextVerifiedTarget(target, "NEW", true)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "readback" || !stageErr.ResultUnknown {
			t.Fatalf("unexpected error: %#v", err)
		}
	})

	t.Run("mismatch fails closed", func(t *testing.T) {
		target := &fakeTextTarget{changeable: true, readValue: "OLD"}
		actual, err := setTextVerifiedTarget(target, "NEW", true)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "verification_mismatch" {
			t.Fatalf("unexpected error: %#v", err)
		}
		if actual != "OLD" {
			t.Fatalf("actual=%q, want OLD", actual)
		}
	})

	t.Run("unverifiable target write is unknown", func(t *testing.T) {
		target := &fakeTextTarget{changeable: true, readValue: ""}
		_, err := setTextVerifiedTarget(target, "SECRET", false)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "verification_unsupported" || !stageErr.ResultUnknown {
			t.Fatalf("unexpected error: %#v", err)
		}
		if target.setCalls != 1 {
			t.Fatalf("SetText calls = %d, want 1", target.setCalls)
		}
	})
}
