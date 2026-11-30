package handle

import (
	"encoding/json"
	"math"
	"strconv"
	"testing"
)

func TestIntPayloadRejectsLossyConversions(t *testing.T) {
	tests := []struct {
		name  string
		value interface{}
		want  int
		ok    bool
	}{
		{name: "integer float", value: float64(2), want: 2, ok: true},
		{name: "fractional float", value: float64(2.9), ok: false},
		{name: "negative fraction", value: float64(-2.9), ok: false},
		{name: "NaN", value: math.NaN(), ok: false},
		{name: "positive infinity", value: math.Inf(1), ok: false},
		{name: "integer json number", value: json.Number("2"), want: 2, ok: true},
		{name: "integral decimal json number", value: json.Number("2.0"), want: 2, ok: true},
		{name: "integral exponent json number", value: json.Number("2e3"), want: 2000, ok: true},
		{name: "fractional json number", value: json.Number("2.5"), ok: false},
		{name: "fraction syntax", value: json.Number("2/1"), ok: false},
		{name: "numeric string", value: "2", ok: false},
		{name: "boolean", value: true, ok: false},
		{name: "nil", value: nil, ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := intPayload(map[string]interface{}{"row_index": tt.value}, "row_index")
			if ok != tt.ok || (ok && got != tt.want) {
				t.Fatalf("intPayload(%#v) = %d, %t; want %d, %t", tt.value, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestIntPayloadRejectsOutOfRangeValues(t *testing.T) {
	maxInt := int64(^uint64(0) >> 1)
	for _, value := range []interface{}{
		json.Number("9223372036854775808"),
		float64(math.Ldexp(1, strconv.IntSize-1)),
	} {
		if got, ok := intPayload(map[string]interface{}{"line": value}, "line"); ok {
			t.Errorf("intPayload(%#v) = %d, true; want out-of-range rejection", value, got)
		}
	}
	if strconv.IntSize == 64 {
		// Keep the platform bound explicit: float64(maxInt) rounds to 2^63.
		if got, ok := intPayload(map[string]interface{}{"line": float64(maxInt)}, "line"); ok {
			t.Errorf("intPayload(float64(maxInt)) = %d, true; want out-of-range rejection", got)
		}
	}
}
