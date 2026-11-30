package handle

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
)

// strictIntFromAny accepts only numeric values that can be represented as int
// without truncation. JSON strings and booleans are not numbers.
func strictIntFromAny(value interface{}) (int, bool) {
	maxInt := int64(^uint(0) >> 1)
	minInt := -maxInt - 1
	switch v := value.(type) {
	case int:
		return v, true
	case int8:
		return int(v), true
	case int16:
		return int(v), true
	case int32:
		return int(v), true
	case int64:
		if v < minInt || v > maxInt {
			return 0, false
		}
		return int(v), true
	case uint:
		if uint64(v) > uint64(maxInt) {
			return 0, false
		}
		return int(v), true
	case uint8:
		return int(v), true
	case uint16:
		return int(v), true
	case uint32:
		if uint64(v) > uint64(maxInt) {
			return 0, false
		}
		return int(v), true
	case uint64:
		if v > uint64(maxInt) {
			return 0, false
		}
		return int(v), true
	case float32:
		return strictFloatInt(float64(v))
	case float64:
		return strictFloatInt(v)
	case json.Number:
		if !json.Valid([]byte(v.String())) {
			return 0, false
		}
		rational, ok := new(big.Rat).SetString(v.String())
		if !ok || !rational.IsInt() || !rational.Num().IsInt64() {
			return 0, false
		}
		i := rational.Num().Int64()
		if i < minInt || i > maxInt {
			return 0, false
		}
		return int(i), true
	default:
		return 0, false
	}
}

func strictFloatInt(value float64) (int, bool) {
	limit := math.Ldexp(1, strconv.IntSize-1)
	if math.IsNaN(value) || math.IsInf(value, 0) || math.Trunc(value) != value || value < -limit || value >= limit {
		return 0, false
	}
	return int(value), true
}

func requireStrictInt(request mcp.CallToolRequest, key string) (int, error) {
	value, exists := request.GetArguments()[key]
	if !exists {
		return 0, fmt.Errorf("required argument %q not found", key)
	}
	integer, ok := strictIntFromAny(value)
	if !ok {
		return 0, fmt.Errorf("argument %q must be an integer", key)
	}
	return integer, nil
}
