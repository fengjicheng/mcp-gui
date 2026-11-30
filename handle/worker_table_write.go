package handle

import (
	"errors"
	"fmt"
	"strings"

	"sap-gui-mcp/sapgui"
)

type tableWriteSpec struct {
	row         int
	column      string
	colIndex    int
	hasColIndex bool
	hasValue    bool
	value       string
	hasChecked  bool
	checked     bool
}

func tableWriteContractData(elementID string) map[string]interface{} {
	return map[string]interface{}{
		"element_id":         elementID,
		"success":            false,
		"write_applied":      false,
		"dispatch_accepted":  false,
		"business_success":   false,
		"pending":            false,
		"verified":           false,
		"verification_state": "not_performed",
		"retry_safe":         true,
		"operation_state":    "failed",
		"error_code":         "table_write_failed",
	}
}

func tableWriteFailure(data map[string]interface{}, code, message string, resultUnknown bool) (map[string]interface{}, error) {
	data["success"] = false
	data["business_success"] = false
	data["pending"] = resultUnknown
	data["retry_safe"] = !resultUnknown
	data["error_code"] = code
	data["message"] = message
	data["operation_state"] = "failed"
	if resultUnknown {
		data["pending"] = true
		data["action_result_unknown"] = true
		data["operation_state"] = "pending"
	}
	return data, &pipeWorkerDataError{Err: fmt.Errorf("%s", message), Data: data}
}

func parseTableWriteSpec(payload map[string]interface{}) (tableWriteSpec, error) {
	var spec tableWriteSpec
	row, hasRow, err := tableIntegerField(payload, "row_index")
	if err != nil {
		return spec, err
	}
	if !hasRow {
		return spec, fmt.Errorf("row_index is required for table write")
	}
	spec.row = row
	colIndex, hasColIndex, err := tableIntegerField(payload, "col_index")
	if err != nil {
		return spec, err
	}
	spec.colIndex = colIndex
	spec.hasColIndex = hasColIndex
	spec.column = strings.TrimSpace(stringPayload(payload, "column"))
	_, spec.hasValue = payload["value"]
	_, spec.hasChecked = payload["checked"]
	if spec.hasValue && spec.hasChecked {
		return spec, fmt.Errorf("provide either value or checked for table write, not both")
	}
	if !spec.hasValue && !spec.hasChecked {
		return spec, fmt.Errorf("value or checked is required for table write")
	}
	if spec.hasValue {
		spec.value, err = tableCellText(payload["value"])
		if err != nil {
			return spec, err
		}
	}
	if spec.hasChecked {
		checked, ok := payload["checked"].(bool)
		if !ok {
			return spec, fmt.Errorf("checked must be a boolean for table write")
		}
		spec.checked = checked
	}
	return spec, nil
}

// The writers below require a live SAP GUI COM session. Their pure validation
// and readback rules (bounds, numeric preservation, mismatch detection) are
// covered by table_write_contract_test.go; the COM behavior itself is not
// exercised by unit tests.
func writeGridViewCell(gridView *sapgui.GuiGridView, elementID string, spec tableWriteSpec) (map[string]interface{}, error) {
	data := tableWriteContractData(elementID)
	if spec.hasChecked {
		if spec.column == "" {
			return tableWriteFailure(data, "column_required", "column is required for GridView checkbox write", false)
		}
	} else if spec.column == "" {
		return tableWriteFailure(data, "column_required", "column is required for GridView table write", false)
	}

	rowCount, err := gridView.RowCount()
	if err != nil {
		return tableWriteFailure(data, "row_count_unavailable", fmt.Sprintf("read GridView row count: %v", err), false)
	}
	if err := validateTableRowIndex(spec.row, rowCount); err != nil {
		return tableWriteFailure(data, "row_out_of_range", err.Error(), false)
	}
	if spec.column != "" {
		position, err := gridView.ColumnPosition(spec.column)
		if err != nil {
			return tableWriteFailure(data, "column_not_found", fmt.Sprintf("resolve GridView column %q: %v", spec.column, err), false)
		}
		if position < 1 {
			return tableWriteFailure(data, "column_out_of_range", fmt.Sprintf("GridView column %q is out of range", spec.column), false)
		}
	}
	changeable, err := gridView.CellChangeable(spec.row, spec.column)
	if err != nil {
		return tableWriteFailure(data, "cell_changeable_unavailable", fmt.Sprintf("read cell changeable state: %v", err), false)
	}
	if !changeable {
		return tableWriteFailure(data, "cell_not_changeable", "target table cell is read-only", false)
	}

	if spec.hasChecked {
		if err := gridView.ModifyCheckBox(spec.row, spec.column, spec.checked); err != nil {
			return tableWriteFailure(data, "write_failed", fmt.Sprintf("modify checkbox: %v", err), true)
		}
		actual, err := gridView.CellCheckBoxChecked(spec.row, spec.column)
		data["expected_checked"] = spec.checked
		data["actual_checked"] = actual
		data["write_applied"] = true
		data["dispatch_accepted"] = true
		if err != nil {
			return tableWriteFailure(data, "readback", fmt.Sprintf("read back checkbox: %v", err), true)
		}
		if actual != spec.checked {
			data["verification_state"] = "mismatch"
			failure, failureErr := tableWriteFailure(data, "verification_mismatch",
				fmt.Sprintf("checkbox readback mismatch: expected %v, got %v", spec.checked, actual), false)
			failure["retry_safe"] = false
			return failure, failureErr
		}
		return tableWriteSuccess(data), nil
	}

	if err := gridView.ModifyCell(spec.row, spec.column, spec.value); err != nil {
		return tableWriteFailure(data, "write_failed", fmt.Sprintf("modify cell: %v", err), true)
	}
	actual, readErr := gridView.CellValue(spec.row, spec.column)
	data["expected_value"] = spec.value
	data["actual_value"] = actual
	data["write_applied"] = true
	data["dispatch_accepted"] = true
	if err := verifyTableCellWrite(spec.value, actual, readErr); err != nil {
		if readErr != nil {
			data["verification_state"] = "unavailable"
		} else {
			data["verification_state"] = "mismatch"
		}
		failure, failureErr := tableWriteFailure(data, stageErrorCode(err, "readback"), err.Error(), isUnknownWriteError(err))
		failure["retry_safe"] = false
		return failure, failureErr
	}
	return tableWriteSuccess(data), nil
}

func writeTableControlCell(tableControl *sapgui.GuiTableControl, elementID string, spec tableWriteSpec) (map[string]interface{}, error) {
	data := tableWriteContractData(elementID)
	if spec.hasChecked {
		return tableWriteFailure(data, "unsupported_write", "GuiTableControl does not support checkbox writes", false)
	}
	if !spec.hasColIndex {
		return tableWriteFailure(data, "col_index_required", "col_index is required for TableControl table write", false)
	}
	rowCount, err := tableControl.RowCount()
	if err != nil {
		return tableWriteFailure(data, "row_count_unavailable", fmt.Sprintf("read table row count: %v", err), false)
	}
	columns, err := tableControl.Columns()
	if err != nil {
		return tableWriteFailure(data, "column_count_unavailable", fmt.Sprintf("read table columns: %v", err), false)
	}
	defer columns.Release()
	columnCount, err := columns.Count()
	if err != nil {
		return tableWriteFailure(data, "column_count_unavailable", fmt.Sprintf("read table column count: %v", err), false)
	}
	if err := validateTableCellBounds(spec.row, spec.colIndex, rowCount, columnCount); err != nil {
		return tableWriteFailure(data, "cell_out_of_range", err.Error(), false)
	}

	if err := tableControl.SetCellValue(spec.row, spec.colIndex, spec.value); err != nil {
		return tableWriteFailure(data, "write_failed", fmt.Sprintf("set cell value: %v", err), true)
	}
	actual, readErr := tableControl.GetCellValue(spec.row, spec.colIndex)
	data["expected_value"] = spec.value
	data["actual_value"] = actual
	data["write_applied"] = true
	data["dispatch_accepted"] = true
	if err := verifyTableCellWrite(spec.value, actual, readErr); err != nil {
		if readErr != nil {
			data["verification_state"] = "unavailable"
		} else {
			data["verification_state"] = "mismatch"
		}
		failure, failureErr := tableWriteFailure(data, stageErrorCode(err, "readback"), err.Error(), isUnknownWriteError(err))
		failure["retry_safe"] = false
		return failure, failureErr
	}
	return tableWriteSuccess(data), nil
}

func tableWriteSuccess(data map[string]interface{}) map[string]interface{} {
	data["success"] = true
	data["write_applied"] = true
	data["dispatch_accepted"] = true
	data["business_success"] = true
	data["pending"] = false
	data["verified"] = true
	data["verification_state"] = "verified"
	data["retry_safe"] = false
	data["operation_state"] = "completed"
	data["message"] = "table cell written and read back"
	return data
}

func stageErrorCode(err error, fallback string) string {
	var stageErr *writeStageError
	if errors.As(err, &stageErr) {
		return firstNonEmpty(stageErr.Stage, fallback)
	}
	return fallback
}

func isUnknownWriteError(err error) bool {
	var stageErr *writeStageError
	return errors.As(err, &stageErr) && stageErr.ResultUnknown
}
