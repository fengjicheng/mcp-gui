package handle

import (
	"errors"
	"testing"
)

func TestFinalizeSendCommandResult(t *testing.T) {
	t.Run("verified dispatch is business success", func(t *testing.T) {
		result := map[string]interface{}{
			"success": true,
			"screen": map[string]interface{}{
				"statusbar": map[string]interface{}{"text": "Transaction entered", "message_type": "S"},
			},
		}
		finalizeSendCommandResult(result, nil)
		assertResultBool(t, result, "success", true)
		assertResultBool(t, result, "dispatch_accepted", true)
		assertResultBool(t, result, "business_success", true)
		assertResultBool(t, result, "pending", false)
		assertResultBool(t, result, "retry_safe", false)
	})

	t.Run("post action snapshot failure is not success", func(t *testing.T) {
		result := map[string]interface{}{
			"success":           true,
			"post_action_state": "unavailable",
			"post_action_errors": []map[string]interface{}{
				{"error_code": "snapshot_unavailable", "message": "COM timeout"},
			},
			"screen": emptySendCommandScreen(),
		}
		finalizeSendCommandResult(result, nil)
		assertResultBool(t, result, "success", false)
		assertResultBool(t, result, "dispatch_accepted", true)
		assertResultBool(t, result, "business_success", false)
		assertResultBool(t, result, "pending", true)
		assertResultBool(t, result, "retry_safe", false)
		assertResultBool(t, result, "action_result_unknown", true)
	})

	t.Run("statusbar error is a known business failure", func(t *testing.T) {
		result := map[string]interface{}{
			"success": true,
			"screen": map[string]interface{}{
				"statusbar": map[string]interface{}{"text": "Not authorized", "message_type": "E"},
			},
		}
		finalizeSendCommandResult(result, nil)
		assertResultBool(t, result, "success", false)
		assertResultBool(t, result, "dispatch_accepted", true)
		assertResultBool(t, result, "business_success", false)
		assertResultBool(t, result, "pending", false)
		assertResultBool(t, result, "retry_safe", false)
	})

	t.Run("modal outcome stays pending", func(t *testing.T) {
		result := map[string]interface{}{
			"success": true,
			"modals": map[string]interface{}{
				"has_modal_window": true,
				"windows":          []map[string]interface{}{{"title": "Confirm"}},
			},
		}
		finalizeSendCommandResult(result, nil)
		assertResultBool(t, result, "success", false)
		assertResultBool(t, result, "pending", true)
		assertResultBool(t, result, "retry_safe", false)
	})

	t.Run("dispatch failure is safely retryable", func(t *testing.T) {
		result := map[string]interface{}{"success": true}
		finalizeSendCommandResult(result, errors.New("pipe closed"))
		assertResultBool(t, result, "success", false)
		assertResultBool(t, result, "dispatch_accepted", false)
		assertResultBool(t, result, "business_success", false)
		assertResultBool(t, result, "pending", false)
		assertResultBool(t, result, "retry_safe", true)
	})
}

func TestBusyTimeoutSeconds(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]interface{}
		want    int
		wantErr bool
	}{
		{name: "default", args: map[string]interface{}{}, want: 10},
		{name: "number", args: map[string]interface{}{"busy_timeout": float64(7)}, want: 7},
		{name: "numeric string", args: map[string]interface{}{"busy_timeout": "7"}, want: 7},
		{name: "fractional seconds rejected", args: map[string]interface{}{"busy_timeout": 1.5}, wantErr: true},
		{name: "zero rejected", args: map[string]interface{}{"busy_timeout": 0}, wantErr: true},
		{name: "negative rejected", args: map[string]interface{}{"busy_timeout": -1}, wantErr: true},
		{name: "bool rejected", args: map[string]interface{}{"busy_timeout": true}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := busyTimeoutSeconds(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("busyTimeoutSeconds() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Fatalf("busyTimeoutSeconds() = %d, want %d", got, tt.want)
			}
		})
	}
}

func assertResultBool(t *testing.T, result map[string]interface{}, key string, want bool) {
	t.Helper()
	got, ok := result[key].(bool)
	if !ok {
		t.Fatalf("%s = %#v, want bool %v", key, result[key], want)
	}
	if got != want {
		t.Fatalf("%s = %v, want %v", key, got, want)
	}
}
