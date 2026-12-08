package handle

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// strictInteger converts an MCP JSON number without silently truncating a
// fractional value. It accepts integral JSON numbers and integral numeric
// strings, including forms such as 2.0, but rejects 2.5, NaN and Inf.
func strictInteger(value interface{}) (int, error) {
	switch typed := value.(type) {
	case int:
		return typed, nil
	case int8:
		return int(typed), nil
	case int16:
		return int(typed), nil
	case int32:
		return int(typed), nil
	case int64:
		if int64(int(typed)) != typed {
			return 0, fmt.Errorf("integer %d is out of range", typed)
		}
		return int(typed), nil
	case uint:
		if uint64(typed) > uint64(maxIntValue()) {
			return 0, fmt.Errorf("integer %d is out of range", typed)
		}
		return int(typed), nil
	case uint8:
		return int(typed), nil
	case uint16:
		return int(typed), nil
	case uint32:
		if uint64(typed) > uint64(maxIntValue()) {
			return 0, fmt.Errorf("integer %d is out of range", typed)
		}
		return int(typed), nil
	case uint64:
		if typed > uint64(maxIntValue()) {
			return 0, fmt.Errorf("integer %d is out of range", typed)
		}
		return int(typed), nil
	case float32:
		return integerFromFloat(float64(typed))
	case float64:
		return integerFromFloat(typed)
	case json.Number:
		return integerFromNumericString(typed.String())
	case string:
		return integerFromNumericString(typed)
	default:
		return 0, fmt.Errorf("expected an integer, got %T", value)
	}
}

func integerFromNumericString(text string) (int, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, fmt.Errorf("expected an integer, got an empty string")
	}
	if parsed, err := strconv.ParseInt(text, 10, 64); err == nil {
		return strictInteger(parsed)
	}
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("expected an integer, got %q", text)
	}
	return integerFromFloat(parsed)
}

func integerFromFloat(value float64) (int, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) {
		return 0, fmt.Errorf("expected an integer, got %v", value)
	}
	limit := math.Ldexp(1, strconv.IntSize-1)
	if value < -limit || value >= limit {
		return 0, fmt.Errorf("integer %v is out of range", value)
	}
	return int(value), nil
}

func maxIntValue() int {
	return int(^uint(0) >> 1)
}

func busyTimeoutSeconds(args map[string]interface{}) (int, error) {
	value, exists := args["busy_timeout"]
	if !exists || value == nil {
		return 10, nil
	}
	seconds, err := strictInteger(value)
	if err != nil {
		return 0, fmt.Errorf("busy_timeout must be a whole number of seconds: %w", err)
	}
	if seconds <= 0 {
		return 0, fmt.Errorf("busy_timeout must be greater than zero seconds")
	}
	if seconds > 86400 {
		return 0, fmt.Errorf("busy_timeout must not exceed 86400 seconds")
	}
	return seconds, nil
}
