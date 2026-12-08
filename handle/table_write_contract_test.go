package handle

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestTableCellTextPreservesNumbers(t *testing.T) {
	tests := []struct {
		name    string
		value   interface{}
		want    string
		wantErr bool
	}{
		{name: "json decimal", value: json.Number("1.25"), want: "1.25"},
		{name: "json whole decimal", value: json.Number("1.20"), want: "1.20"},
		{name: "float decimal", value: 1.25, want: "1.25"},
		{name: "integer", value: 7, want: "7"},
		{name: "string unchanged", value: "001.20", want: "001.20"},
		{name: "empty string allowed", value: "", want: ""},
		{name: "bool rejected", value: true, wantErr: true},
		{name: "nil rejected", value: nil, wantErr: true},
		{name: "map rejected", value: map[string]interface{}{"x": 1}, wantErr: true},
		{name: "NaN rejected", value: math.NaN(), wantErr: true},
		{name: "Inf rejected", value: math.Inf(1), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tableCellText(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("tableCellText(%#v) error = %v, wantErr %v", tt.value, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Fatalf("tableCellText(%#v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestTableIntegerFieldRejectsFractions(t *testing.T) {
	if _, _, err := tableIntegerField(map[string]interface{}{"row_index": 1.5}, "row_index"); err == nil {
		t.Fatal("fractional row_index was accepted")
	}
	if got, ok, err := tableIntegerField(map[string]interface{}{"row_index": float64(2)}, "row_index"); err != nil || !ok || got != 2 {
		t.Fatalf("whole row_index = %d, %v, %v", got, ok, err)
	}
	if _, ok, err := tableIntegerField(map[string]interface{}{}, "row_index"); err != nil || ok {
		t.Fatalf("missing row_index = %v, %v", ok, err)
	}
}

func TestValidateTableCellBounds(t *testing.T) {
	if err := validateTableCellBounds(0, 0, 3, 4); err != nil {
		t.Fatalf("valid bounds rejected: %v", err)
	}
	tests := []struct {
		name                 string
		row, col, rows, cols int
	}{
		{name: "negative row", row: -1, col: 0, rows: 3, cols: 4},
		{name: "negative column", row: 0, col: -1, rows: 3, cols: 4},
		{name: "row out of range", row: 3, col: 0, rows: 3, cols: 4},
		{name: "column out of range", row: 0, col: 4, rows: 3, cols: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateTableCellBounds(tt.row, tt.col, tt.rows, tt.cols); err == nil {
				t.Fatal("expected bounds error")
			}
		})
	}
}

func TestVerifyTableCellWrite(t *testing.T) {
	if err := verifyTableCellWrite("1.25", "1.25", nil); err != nil {
		t.Fatalf("matching readback rejected: %v", err)
	}

	err := verifyTableCellWrite("1.25", "1.2", nil)
	var stageErr *writeStageError
	if !errors.As(err, &stageErr) || stageErr.Stage != "verification_mismatch" {
		t.Fatalf("unexpected mismatch error: %#v", err)
	}

	err = verifyTableCellWrite("1.25", "", errors.New("COM"))
	if !errors.As(err, &stageErr) || stageErr.Stage != "readback" || !stageErr.ResultUnknown {
		t.Fatalf("unexpected readback error: %#v", err)
	}
}

func TestTableWriteHandlerRejectsInvalidInputBeforeDispatch(t *testing.T) {
	server := &Server{}
	tests := []struct {
		name string
		args map[string]interface{}
	}{
		{name: "fractional row", args: map[string]interface{}{"row_index": 1.5, "column": "MATNR", "value": "X"}},
		{name: "negative row", args: map[string]interface{}{"row_index": -1, "column": "MATNR", "value": "X"}},
		{name: "fractional column", args: map[string]interface{}{"row_index": 0, "col_index": 1.5, "value": "X"}},
		{name: "negative column", args: map[string]interface{}{"row_index": 0, "col_index": -1, "value": "X"}},
		{name: "value and checked", args: map[string]interface{}{"row_index": 0, "column": "SEL", "value": "X", "checked": true}},
		{name: "invalid checked", args: map[string]interface{}{"row_index": 0, "column": "SEL", "checked": "true"}},
		{name: "missing value", args: map[string]interface{}{"row_index": 0, "column": "MATNR"}},
		{name: "non scalar value", args: map[string]interface{}{"row_index": 0, "column": "MATNR", "value": map[string]interface{}{"x": 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := map[string]interface{}{
				"session_id": "con[0]/ses[1]",
				"element_id": "wnd[0]/usr/cntlGRID/shellcont/shell",
			}
			for key, value := range tt.args {
				args[key] = value
			}
			result, err := server.TableWriteHandler(context.Background(), mcp.CallToolRequest{
				Params: mcp.CallToolParams{Name: "table_write", Arguments: args},
			})
			if err != nil {
				t.Fatalf("unexpected handler error: %v", err)
			}
			if result == nil || !result.IsError {
				t.Fatalf("invalid table_write input was not rejected: %#v", result)
			}
		})
	}
}
