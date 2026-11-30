package handle

import (
	"errors"
	"testing"
)

type fakeButtonTarget struct {
	changeable    bool
	changeableErr error
	pressErr      error
	pressCalls    int
}

func (f *fakeButtonTarget) Changeable() (bool, error) {
	return f.changeable, f.changeableErr
}

func (f *fakeButtonTarget) Press() error {
	f.pressCalls++
	return f.pressErr
}

func TestPressVerifiedButtonTarget(t *testing.T) {
	t.Run("read only button is not pressed", func(t *testing.T) {
		target := &fakeButtonTarget{changeable: false}
		err := pressVerifiedButtonTarget(target)
		if err == nil {
			t.Fatal("expected read-only button to fail")
		}
		if target.pressCalls != 0 {
			t.Fatalf("Press called %d times for read-only button", target.pressCalls)
		}
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "not_changeable" || stageErr.ResultUnknown {
			t.Fatalf("unexpected staged error: %#v", err)
		}
	})

	t.Run("changeable read failure is closed", func(t *testing.T) {
		target := &fakeButtonTarget{changeableErr: errors.New("COM failure")}
		err := pressVerifiedButtonTarget(target)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "changeable_read" {
			t.Fatalf("unexpected staged error: %#v", err)
		}
		if target.pressCalls != 0 {
			t.Fatalf("Press called %d times after Changeable failure", target.pressCalls)
		}
	})

	t.Run("press COM error has unknown result", func(t *testing.T) {
		target := &fakeButtonTarget{changeable: true, pressErr: errors.New("RPC failed")}
		err := pressVerifiedButtonTarget(target)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || stageErr.Stage != "press" || !stageErr.ResultUnknown {
			t.Fatalf("unexpected staged error: %#v", err)
		}
		if target.pressCalls != 1 {
			t.Fatalf("Press calls = %d, want 1", target.pressCalls)
		}
	})

	t.Run("changeable button is pressed", func(t *testing.T) {
		target := &fakeButtonTarget{changeable: true}
		if err := pressVerifiedButtonTarget(target); err != nil {
			t.Fatalf("pressVerifiedButtonTarget() error = %v", err)
		}
		if target.pressCalls != 1 {
			t.Fatalf("Press calls = %d, want 1", target.pressCalls)
		}
	})
}

func TestValidateActionSnapshot(t *testing.T) {
	good := map[string]interface{}{
		"busy":      false,
		"window":    map[string]interface{}{"id": "wnd[0]"},
		"statusbar": map[string]interface{}{"text": ""},
	}
	if err := validateActionSnapshot(good); err != nil {
		t.Fatalf("good snapshot rejected: %v", err)
	}

	tests := []struct {
		name string
		data map[string]interface{}
	}{
		{name: "busy unknown", data: map[string]interface{}{"window": map[string]interface{}{}}},
		{name: "busy true", data: map[string]interface{}{"busy": true, "window": map[string]interface{}{}}},
		{name: "busy read error", data: map[string]interface{}{"busy": false, "busy_error": "COM", "window": map[string]interface{}{}}},
		{name: "window unavailable", data: map[string]interface{}{"busy": false}},
		{name: "window read error", data: map[string]interface{}{"busy": false, "window": map[string]interface{}{}, "window_error": "COM"}},
		{name: "statusbar read error", data: map[string]interface{}{"busy": false, "window": map[string]interface{}{}, "statusbar_error": "COM"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateActionSnapshot(tt.data); err == nil {
				t.Fatal("expected snapshot validation error")
			}
		})
	}
}

func TestFinalizePressButtonPostState(t *testing.T) {
	t.Run("idle verified state keeps business outcome explicit", func(t *testing.T) {
		result := map[string]interface{}{"pressed": true}
		after := map[string]interface{}{
			"busy":           false,
			"window":         map[string]interface{}{"id": "wnd[0]"},
			"statusbar":      map[string]interface{}{"text": "", "message_type": ""},
			"active_windows": []map[string]interface{}{{"id": "wnd[0]"}},
		}
		if err := finalizePressButtonPostState(result, after); err != nil {
			t.Fatalf("finalize error = %v", err)
		}
		assertResultBool(t, result, "success", true)
		assertResultBool(t, result, "pressed", true)
		assertResultBool(t, result, "dispatch_accepted", true)
		assertResultBool(t, result, "business_success", false)
		assertResultBool(t, result, "pending", false)
		assertResultBool(t, result, "verified", true)
	})

	t.Run("still busy is pending and not retry safe", func(t *testing.T) {
		result := map[string]interface{}{"pressed": true}
		after := map[string]interface{}{
			"busy":           true,
			"window":         map[string]interface{}{"id": "wnd[0]"},
			"statusbar":      map[string]interface{}{},
			"active_windows": []map[string]interface{}{{"id": "wnd[0]"}},
		}
		err := finalizePressButtonPostState(result, after)
		var stageErr *writeStageError
		if !errors.As(err, &stageErr) || !stageErr.ResultUnknown {
			t.Fatalf("unexpected error: %#v", err)
		}
		assertResultBool(t, result, "success", false)
		assertResultBool(t, result, "pending", true)
		assertResultBool(t, result, "retry_safe", false)
	})

	t.Run("missing post state is pending", func(t *testing.T) {
		result := map[string]interface{}{"pressed": true}
		after := map[string]interface{}{"window_error": "COM failed"}
		if err := finalizePressButtonPostState(result, after); err == nil {
			t.Fatal("expected post-state error")
		}
		assertResultBool(t, result, "success", false)
		assertResultBool(t, result, "pending", true)
		assertResultBool(t, result, "retry_safe", false)
	})

	t.Run("statusbar error is a business failure", func(t *testing.T) {
		result := map[string]interface{}{"pressed": true}
		after := map[string]interface{}{
			"busy":           false,
			"window":         map[string]interface{}{"id": "wnd[0]"},
			"statusbar":      map[string]interface{}{"text": "Not authorized", "message_type": "E"},
			"active_windows": []map[string]interface{}{{"id": "wnd[0]"}},
		}
		if err := finalizePressButtonPostState(result, after); err == nil {
			t.Fatal("expected SAP failure")
		}
		assertResultBool(t, result, "success", false)
		assertResultBool(t, result, "business_success", false)
		assertResultBool(t, result, "pending", false)
	})

	t.Run("modal is pending", func(t *testing.T) {
		result := map[string]interface{}{"pressed": true}
		after := map[string]interface{}{
			"busy":           false,
			"window":         map[string]interface{}{"id": "wnd[1]"},
			"statusbar":      map[string]interface{}{},
			"active_windows": []map[string]interface{}{{"id": "wnd[1]", "is_modal": true, "title": "Confirm"}},
		}
		if err := finalizePressButtonPostState(result, after); err == nil {
			t.Fatal("expected modal failure")
		}
		assertResultBool(t, result, "pending", true)
		assertResultBool(t, result, "retry_safe", false)
	})
}

func TestCleanPressButtonResultMapKeepsVerifiedContract(t *testing.T) {
	cleaned := cleanPressButtonResultMap(map[string]interface{}{
		"success":               true,
		"pressed":               true,
		"verified":              true,
		"business_success":      false,
		"pending":               false,
		"action_result_unknown": false,
	})
	if _, exists := cleaned["pressed"]; !exists {
		t.Fatal("pressed field missing")
	}
	for _, key := range []string{"verified", "business_success", "pending", "action_result_unknown"} {
		if _, exists := cleaned[key]; !exists {
			t.Fatalf("%s field missing from press response", key)
		}
	}

	unverified := cleanPressButtonResultMap(map[string]interface{}{"success": true})
	assertResultBool(t, unverified, "pressed", false)

	failed := cleanPressButtonResultMap(map[string]interface{}{
		"success":                  false,
		"pressed":                  true,
		"pending":                  true,
		"business_success":         false,
		"requires_modal_dismissal": true,
		"statusbar_after":          map[string]interface{}{"text": "Confirm", "message_type": "W"},
	})
	assertResultBool(t, failed, "pressed", true)
	assertResultBool(t, failed, "pending", true)
	assertResultBool(t, failed, "requires_modal_dismissal", true)
	if _, exists := failed["statusbar"]; !exists {
		t.Fatal("failed press lost its post-press statusbar")
	}
}
