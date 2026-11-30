package handle

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func tableIntegerField(payload map[string]interface{}, key string) (int, bool, error) {
	value, exists := payload[key]
	if !exists || value == nil {
		return 0, false, nil
	}
	parsed, err := strictInteger(value)
	if err != nil {
		return 0, true, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return parsed, true, nil
}

// tableCellText converts a JSON scalar to the string SAP expects without
// dropping decimals or reformatting an existing string.
func tableCellText(value interface{}) (string, error) {
	switch typed := value.(type) {
	case string:
		return typed, nil
	case json.Number:
		text := typed.String()
		parsed, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return "", fmt.Errorf("cell value %q is not a finite number", text)
		}
		return text, nil
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return "", fmt.Errorf("cell value must be a finite number")
		}
		return strconv.FormatFloat(typed, 'f', -1, 64), nil
	case float32:
		value := float64(typed)
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return "", fmt.Errorf("cell value must be a finite number")
		}
		return strconv.FormatFloat(value, 'f', -1, 32), nil
	case int:
		return strconv.FormatInt(int64(typed), 10), nil
	case int8:
		return strconv.FormatInt(int64(typed), 10), nil
	case int16:
		return strconv.FormatInt(int64(typed), 10), nil
	case int32:
		return strconv.FormatInt(int64(typed), 10), nil
	case int64:
		return strconv.FormatInt(typed, 10), nil
	case uint:
		return strconv.FormatUint(uint64(typed), 10), nil
	case uint8:
		return strconv.FormatUint(uint64(typed), 10), nil
	case uint16:
		return strconv.FormatUint(uint64(typed), 10), nil
	case uint32:
		return strconv.FormatUint(uint64(typed), 10), nil
	case uint64:
		return strconv.FormatUint(typed, 10), nil
	case nil:
		return "", fmt.Errorf("cell value is required")
	default:
		return "", fmt.Errorf("cell value must be a string or number, got %T", value)
	}
}

func validateTableCellBounds(row, column, rowCount, columnCount int) error {
	if row < 0 {
		return fmt.Errorf("row_index must be non-negative, got %d", row)
	}
	if column < 0 {
		return fmt.Errorf("col_index must be non-negative, got %d", column)
	}
	if row >= rowCount {
		return fmt.Errorf("row_index %d is out of range: table has %d rows", row, rowCount)
	}
	if column >= columnCount {
		return fmt.Errorf("col_index %d is out of range: table has %d columns", column, columnCount)
	}
	return nil
}

func validateTableRowIndex(row, rowCount int) error {
	if row < 0 {
		return fmt.Errorf("row_index must be non-negative, got %d", row)
	}
	if row >= rowCount {
		return fmt.Errorf("row_index %d is out of range: table has %d rows", row, rowCount)
	}
	return nil
}

func verifyTableCellWrite(expected, actual string, readErr error) error {
	if readErr != nil {
		return &writeStageError{Stage: "readback", ResultUnknown: true, Err: fmt.Errorf("read back cell value: %w", readErr)}
	}
	if strings.TrimSpace(actual) != strings.TrimSpace(expected) {
		return &writeStageError{
			Stage: "verification_mismatch",
			Err:   fmt.Errorf("cell readback mismatch: expected %q, got %q", expected, actual),
		}
	}
	return nil
}
