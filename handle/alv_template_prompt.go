package handle

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

const alvTemplateTpl = `REPORT zkirodemo NO STANDARD PAGE HEADING.

TYPE-POOLS slis.
TABLES: zilogc.
DATA: gt_fldct TYPE lvc_t_fcat WITH HEADER LINE,
      gs_slayt TYPE lvc_s_layo,
      gs_varnt TYPE disvariant,
      gv_title TYPE sy-title.
DATA: BEGIN OF gt_out OCCURS 0,
        fmnam TYPE zilogc-fmnam,
        stext TYPE tftit-stext,
      END OF gt_out.

SELECTION-SCREEN BEGIN OF BLOCK b1 WITH FRAME TITLE btxt01.
SELECT-OPTIONS: s_fmnam FOR zilogc-fmnam MEMORY ID lib,
                s_ernam FOR zilogc-ernam.
SELECTION-SCREEN END OF BLOCK b1.

AT SELECTION-SCREEN OUTPUT.
  btxt01 = 'Selection Criteria'(t01).
  %_s_fmnam_%_app_%-text = 'Function'(t02).
  %_s_ernam_%_app_%-text = 'User'(t03).

START-OF-SELECTION.
  PERFORM getdata.
  PERFORM outdata.

*&---------------------------------------------------------------------*
*& GETDATA
*&---------------------------------------------------------------------*
FORM getdata.
  CLEAR gt_out[].
  SELECT zilogc~fmnam
         tftit~stext
    INTO CORRESPONDING FIELDS OF TABLE gt_out
    FROM zilogc LEFT JOIN tftit ON tftit~funcname = zilogc~fmnam AND
                                   tftit~spras = sy-langu
    WHERE zilogc~fmnam IN s_fmnam AND
          zilogc~ernam IN s_ernam.
ENDFORM.                    "GETDATA

*&---------------------------------------------------------------------*
*& OUTDATA
*&---------------------------------------------------------------------*
FORM outdata.
  gs_slayt-zebra  = 'X'.
  gs_varnt-report = sy-repid.
  gs_varnt-handle = 1.

  PERFORM catset TABLES gt_fldct
                 USING: 'FMNAM' 'ZILOGC' 'FMNAM' 'Function'(f01),
                        'STEXT' 'TFTIT ' 'STEXT' 'Description'(f02).

  CALL FUNCTION 'REUSE_ALV_GRID_DISPLAY_LVC'
    EXPORTING
      it_fieldcat_lvc          = gt_fldct[]
      i_save                   = 'A'
      is_variant               = gs_varnt
      is_layout_lvc            = gs_slayt
      i_callback_program       = sy-repid
      i_callback_user_command  = 'USER_COMMAND'
      i_callback_pf_status_set = 'SET_STATUS'
    TABLES
      t_outtab                 = gt_out.
ENDFORM.                    " OUTDATA

*&--------------------------------------------------------------------*
*&      FORM  SET_STATUS
*&--------------------------------------------------------------------*
FORM set_status USING rt_extab TYPE slis_t_extab.
  SET PF-STATUS 'STD_FULL' EXCLUDING rt_extab.
ENDFORM.                    "SET_STATUS

*&---------------------------------------------------------------------*
*&      FORM  CATSET
*&---------------------------------------------------------------------*
FORM catset TABLES fldcat USING pv_field pv_reftab pv_reffld pv_text.
  DATA: ls_fldcat TYPE lvc_s_fcat.

  ls_fldcat-fieldname  = pv_field.
  ls_fldcat-reptext    = pv_text.
  ls_fldcat-coltext    = pv_text.
  ls_fldcat-colddictxt = 'R'.
  ls_fldcat-selddictxt = 'R'.
  ls_fldcat-ref_table  = pv_reftab.
  ls_fldcat-ref_field  = pv_reffld.
  ls_fldcat-col_opt    = 'A'.

  APPEND ls_fldcat TO fldcat .
  CLEAR ls_fldcat .
ENDFORM.                    "CATSET

*&--------------------------------------------------------------------*
*&      FORM  USER_COMMAND
*&--------------------------------------------------------------------*
FORM user_command USING r_ucomm LIKE sy-ucomm
                        r_field TYPE slis_selfield.

  CASE r_ucomm.
    WHEN '&IC1'. "Double click
      CHECK r_field-tabindex <> 0 .
      READ TABLE gt_out INDEX r_field-tabindex.
      CASE r_field-fieldname.
        WHEN 'FMNAM' OR 'STEXT'.
          PERFORM skip_se37(zilogread) USING gt_out-fmnam.
      ENDCASE.
    WHEN 'REFR'.
      PERFORM getdata.
      r_field-row_stable = 'X'.
      r_field-col_stable = 'X'.
      r_field-refresh    = 'X'.
  ENDCASE.
ENDFORM.                    "USER_COMMAND`

func (s *Server) AlvTemplateHandler(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	reportName := request.Params.Arguments["report_name"]
	tableName := request.Params.Arguments["table_name"]
	fields := request.Params.Arguments["fields"]
	description := request.Params.Arguments["description"]

	var missing []string
	if reportName == "" {
		missing = append(missing, "report_name")
	}
	if tableName == "" {
		missing = append(missing, "table_name")
	}
	if fields == "" {
		missing = append(missing, "fields")
	}

	if len(missing) > 0 {
		msg := fmt.Sprintf("Missing required parameters: %s\n\nPlease provide:\n- report_name: ABAP report name (e.g. zsd_order_list)\n- table_name: main database table (e.g. vbak)\n- fields: comma-separated field list (e.g. vbeln,erdat,ernam,netwr)", strings.Join(missing, ", "))
		messages := []mcp.PromptMessage{
			mcp.NewPromptMessage(mcp.RoleAssistant, mcp.NewTextContent(msg)),
		}
		return mcp.NewGetPromptResult("ALV template - missing parameters", messages), nil
	}

	userMsg := fmt.Sprintf("Generate an ABAP ALV report: report_name=%s, table=%s, fields=[%s]", reportName, tableName, fields)
	if description != "" {
		userMsg += fmt.Sprintf(", description: %s", description)
	}

	assistantMsg := fmt.Sprintf("Reference ABAP ALV template (using REUSE_ALV_GRID_DISPLAY_LVC):\n\n```abap\n%s\n```\n\n---\n%s", alvTemplateTpl, buildAlvInstructions(reportName, tableName, fields, description))

	messages := []mcp.PromptMessage{
		mcp.NewPromptMessage(mcp.RoleUser, mcp.NewTextContent(userMsg)),
		mcp.NewPromptMessage(mcp.RoleAssistant, mcp.NewTextContent(assistantMsg)),
	}

	return mcp.NewGetPromptResult("ABAP ALV report template with customization instructions", messages), nil
}

func buildAlvInstructions(reportName, tableName, fields, description string) string {
	fieldList := strings.Split(fields, ",")
	for i := range fieldList {
		fieldList[i] = strings.TrimSpace(fieldList[i])
	}

	var sb strings.Builder
	sb.WriteString("Adapt the template above with these changes:\n\n")
	sb.WriteString(fmt.Sprintf("1. REPORT name: `%s`\n", reportName))
	sb.WriteString(fmt.Sprintf("2. TABLES declaration: `%s`\n", tableName))
	sb.WriteString(fmt.Sprintf("3. Output structure (gt_out): fields = %s (use `%s-fieldname` typing)\n", strings.Join(fieldList, ", "), tableName))
	sb.WriteString(fmt.Sprintf("4. SELECT statement: query from `%s`\n", tableName))
	sb.WriteString(fmt.Sprintf("5. SELECT-OPTIONS: create selection criteria for key fields of `%s`\n", tableName))
	sb.WriteString(fmt.Sprintf("6. Field catalog: one PERFORM catset call per field: %s\n", strings.Join(fieldList, ", ")))
	sb.WriteString("7. AT SELECTION-SCREEN OUTPUT: set text elements for selection fields\n")
	sb.WriteString("8. USER_COMMAND: handle double-click navigation and refresh\n")
	if description != "" {
		sb.WriteString(fmt.Sprintf("\nProgram purpose: %s\nAdapt SELECT logic and JOIN conditions accordingly.\n", description))
	}
	return sb.String()
}
