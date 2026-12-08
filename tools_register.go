package main

import (
	"log/slog"

	"sap-gui-mcp/handle"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerTools registers every MCP tool provided by this server.
// Consolidated from 101 tools to 33 unified tools for reduced token overhead.
func registerTools(s *server.MCPServer, handleServer *handle.Server) {
	// ==================== 1. open_sap_logon_pad ====================
	s.AddTool(mcp.NewTool("open_sap_logon_pad",
		mcp.WithDescription("Open the SAP Logon pad. (1) Check whether SAP GUI is already running; (2) launch it if not; (3) optionally auto-login. Run `get_system_search` first to see available systems. For systems returned with Source='config', prefer this tool with auto_login=true and system=<Sid>; config passwords are used internally and are never exposed."),
		mcp.WithInteger("launch_wait_seconds", mcp.DefaultNumber(30), mcp.Description("Seconds to wait after launch. Default: 30.")),
		mcp.WithBoolean("auto_login", mcp.DefaultBool(true), mcp.Description("Whether to auto-login using config.yaml credentials. Default: true.")),
		mcp.WithString("system", mcp.Description("Exact configured system SID. Required when auto_login=true; no default target is used.")),
		mcp.WithBoolean("force", mcp.DefaultBool(false), mcp.Description("Open a new connection even if the same system already has a session.")),
	), handleServer.OpenSapLogonPadHandler)

	// ==================== 2. login_to_sap ====================
	s.AddTool(mcp.NewTool("login_to_sap",
		mcp.WithDescription("Log into a configured SAP system. Credentials are resolved server-side from config.yaml or passwordEnv and never cross the MCP boundary. The SID must exactly match a configured system."),
		mcp.WithString("system", mcp.Required(), mcp.Description("Exact configured SAP system SID.")),
		mcp.WithString("language", mcp.Description("Optional SAP language override.")),
	), handleServer.LoginToSapHandler)

	// ==================== 3. sap_gui_get_session_info ====================
	s.AddTool(mcp.NewTool("sap_gui_get_session_info",
		mcp.WithDescription("Return detailed information for one SAP GUI session, including statusbar and titlebar. This is a deep diagnostic tool, not the normal safety precheck. If check_gui_busy scope=all_sessions returned session_info_equivalent=true and do_not_call_session_info=true, do not call this unless you specifically need statusbar/titlebar details or single-session diagnostics."),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only.")),
	), handleServer.GetSessionInfoHandler)

	// ==================== 4. get_system_search ====================
	s.AddTool(mcp.NewTool("get_system_search",
		mcp.WithDescription("List SAP systems and current SAP GUI login state. status=logged_in returns sessions[]; use sessions[].session_id and do not login again. status=login_screen returns login_pages[] for SAP GUI sessions sitting on the login page. status=login_required returns systems[].login; for source=config use login.tool=open_sap_logon_pad with login.args auto_login=true and system=<sid>."),
		mcp.WithString("keyword", mcp.Description("Optional keyword filter (case-insensitive substring match on SID/description/connection).")),
	), handleServer.GetSystemSearchHandler)

	// ==================== 5. send_command ====================
	s.AddTool(mcp.NewTool("send_command",
		mcp.WithDescription("Execute a SAP OKCode command. Bare transaction codes like `ST03` are auto-normalized to `/nST03`. Destructive commands (`/n...`, `/i`, `/$...`) are rejected unless confirm=true. By default returns a lightweight dispatch/window/status/transaction summary. Set get_gui_dom_tree=true only when you explicitly need the post-dispatch GUI DOM tree. If the command navigates to a selection screen, always check important_fields in the response to identify required fields before pressing Execute (F8) - required fields must be filled before execution."),
		mcp.WithString("command", mcp.Required(), mcp.Description("OKCode command string.")),
		mcp.WithInteger("wait_time", mcp.DefaultNumber(1000), mcp.Description("Post-dispatch wait in ms. Default 1000, min 500.")),
		mcp.WithInteger("busy_timeout", mcp.DefaultNumber(10), mcp.Description("Seconds to wait for GUI idle after dispatch. Default 10; failure is reported, never treated as success.")),
		mcp.WithBoolean("confirm", mcp.DefaultBool(false), mcp.Description("Explicitly authorize destructive commands (`/n...`, `/i`, `/$...`) that can discard unsaved work or reset shared state. Default false.")),
		mcp.WithBoolean("get_gui_dom_tree", mcp.DefaultBool(false), mcp.Description("Include post-dispatch GUI DOM tree. Default false.")),
		mcp.WithBoolean("get_title", mcp.DefaultBool(true), mcp.Description("Include window title. Default true.")),
		mcp.WithString("window_id", mcp.Description("Optional target window id for post-command inspection.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only.")),
	), handleServer.SendCommandHandler)

	// ==================== 6. sap_send_key ====================
	s.AddTool(mcp.NewTool("sap_send_key",
		mcp.WithDescription("Send a virtual key to the active SAP GUI window. Ordinary keys return a lightweight post-send status probe: statusbar, active window, transaction change, modal popup, and processing state; this does not include the full GUI DOM, so call inspect_sap_gui views=[tree] only when page details are needed. Pre-checks `IsVKeyAllowed` when the coordinator has a safe session. Shortcut aliases: BACK=F3, EXIT=Shift+F3, CANCEL=F12. Supported keys: ENTER, F1-F10, F12, BACK, EXIT, CANCEL, CTRL+S/C/V/Z, SHIFT+F1-F12, CTRL+F1-F12, PAGEUP, PAGEDOWN, CTRL+PAGEUP/PAGEDOWN."),
		mcp.WithString("key", mcp.Required(), mcp.Description("Key name: ENTER, F1-F12, BACK, EXIT, CANCEL, CTRL+S, SHIFT+F1-F12, CTRL+F1-F12, PAGEUP, PAGEDOWN, etc.")),
		mcp.WithInteger("wait_time", mcp.DefaultNumber(1000), mcp.Description("Post-send wait in ms. Default 1000, min 500.")),
		mcp.WithBoolean("confirm", mcp.Description("Confirm F8 execution. Requires the server-issued confirmation_token from the preceding confirmation_required response.")),
		mcp.WithString("confirmation_token", mcp.Description("Single-use server-issued token bound to session/system/window/action. Repeat the same F8 call with confirm=true after reviewing the challenge.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1.")),
	), handleServer.SendKeyHandler)

	// ==================== 6a. inspect_sap_gui ====================
	s.AddTool(mcp.NewTool("inspect_sap_gui",
		mcp.WithDescription("Unified read-only SAP GUI inspection entry point. Default view=screen returns a compact screen snapshot with important_fields and required_fields_summary. The required_fields_summary shows total_required, filled, missing counts and missing_list to help identify unfilled mandatory fields before executing selection screens. Use views for combinations such as [screen,statusbar,menus,windows]. Full DOM is returned only when view/tree is explicitly requested. statusbar mode=wait_message must be requested alone because it blocks."),
		mcp.WithString("view", mcp.DefaultString("screen"), mcp.Enum("screen", "tree", "menus", "statusbar", "windows", "element", "session"), mcp.Description("Single view shortcut. Ignored when views is provided. Default: screen.")),
		mcp.WithArray("views", mcp.WithStringItems(mcp.Enum("screen", "tree", "menus", "statusbar", "windows", "element", "session")), mcp.Description("Optional list of views to combine. Supported: screen, tree, menus, statusbar, windows, element, session.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1.")),
		mcp.WithString("window_id", mcp.Description("Optional SAP window id such as wnd[0] or wnd[1].")),
		mcp.WithObject("options", mcp.Description("Per-view options. screen: include_actions. tree: root/depth/filter/max_nodes/force_full_tree. statusbar: mode(message|pane|panes|wait_message), pane_index, message_type, timeout. element: element_id, raise_error. windows: mode(list|current).")),
		mcp.WithString("root", mcp.Description("Tree root shortcut for view=tree.")),
		mcp.WithString("element_id", mcp.Description("Element id shortcut for view=element.")),
		mcp.WithInteger("depth", mcp.DefaultNumber(6), mcp.Description("Tree depth shortcut for view=tree. Default 6.")),
		mcp.WithString("filter", mcp.DefaultString("actionable"), mcp.Enum("all", "actionable"), mcp.Description("Tree filter shortcut for view=tree. Default actionable.")),
		mcp.WithInteger("max_nodes", mcp.DefaultNumber(200), mcp.Description("Max DOM nodes returned for view=tree. Default 200.")),
		mcp.WithString("mode", mcp.Description("Shortcut mode for statusbar/windows/session. For statusbar: message, pane, panes, wait_message.")),
		mcp.WithInteger("pane_index", mcp.Description("Statusbar pane index shortcut for mode=pane.")),
		mcp.WithString("message_type", mcp.Description("Statusbar wait_message filter: S/E/W/I/A.")),
		mcp.WithInteger("timeout", mcp.DefaultNumber(10), mcp.Description("Statusbar wait_message timeout in seconds. Default 10.")),
		mcp.WithBoolean("force_full_tree", mcp.DefaultBool(false), mcp.Description("Deprecated and ignored; retained only for backward compatibility and has no effect.")),
		mcp.WithBoolean("include_actions", mcp.DefaultBool(false), mcp.Description("For view=screen: include the full actions array. Default false; action_count remains in screen.stats.")),
		mcp.WithBoolean("raise_error", mcp.DefaultBool(true), mcp.Description("For view=element: error when element_id is missing or not found. Default true.")),
	), handleServer.InspectSapGuiHandler)

	// ==================== 8. find_by_id ====================
	s.AddTool(mcp.NewTool("find_by_id",
		mcp.WithDescription("Find a SAP GUI element by exact id. Returns element_type, effective_type, shell_sub_type, wrapper_hint, and type-specific details (button info, tab info, window info, shell info) when applicable. Use this to confirm the real control type before calling a tool; do not guess from the element name alone. If the result is GuiCustomControl or GuiShell, follow the wrapper hints instead of calling a specific tool by name."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Exact SAP GUI element id.")),
		mcp.WithBoolean("raise_error", mcp.DefaultBool(true), mcp.Description("Whether to error when element is missing. Default: true.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1.")),
	), handleServer.FindByIdHandler)

	// ==================== 10. check_gui_busy ====================
	s.AddTool(mcp.NewTool("check_gui_busy",
		mcp.WithDescription("Diagnose SAP GUI Busy state through an isolated worker. Use this when you specifically need all-session Busy/status diagnostics or a Busy check for one explicit session. It is not the normal safety precheck; most action tools already wait or route safely. With no session_id, defaults to scope=all_sessions and returns all sessions, usable_session_id, and safety_verified_fields. When session_info_equivalent=true and do_not_call_session_info=true, do not call sap_gui_get_session_info as a second safety confirmation."),
		mcp.WithString("session_id", mcp.Description("Explicit direct session alias required when scope=session; omit for scope=all_sessions.")),
		mcp.WithString("scope", mcp.DefaultString("all_sessions"), mcp.Enum("all_sessions", "session"), mcp.Description("`all_sessions` (default) or `session`.")),
	), handleServer.CheckGuiBusyHandler)

	// ==================== 11. text ====================
	s.AddTool(mcp.NewTool("text",
		mcp.WithDescription("Read or write single-value text fields (GuiTextField, GuiCTextField, GuiOkCodeField). action=`get` reads the value. action=`set` accepts only writable non-password text component types, writes the Text property, reads it back and fails when the value cannot be verified. GuiPasswordField is inspectable but never writable through MCP. It does not send Enter or execute an OKCode. action=`press_f4_help` opens F4 search help for GuiCTextField."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Text element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("get", "set", "press_f4_help"), mcp.Description("`get`, `set`, or `press_f4_help`.")),
		mcp.WithString("value", mcp.Description("Text value to set (required for action=set).")),
		mcp.WithInteger("wait_time", mcp.DefaultNumber(300), mcp.Description("Post-set wait in ms. Default 300.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.TextHandler)

	// ==================== 12. element_cursor ====================
	s.AddTool(mcp.NewTool("element_cursor",
		mcp.WithDescription("Manage element focus and caret position. action=`focus` sets focus, `set_caret` sets cursor position, `get_caret` reads cursor position."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("focus", "set_caret", "get_caret"), mcp.Description("`focus`, `set_caret`, or `get_caret`.")),
		mcp.WithInteger("position", mcp.Description("Zero-based caret position (required for set_caret).")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.ElementCursorHandler)

	// ==================== 13. checkbox ====================
	s.AddTool(mcp.NewTool("checkbox",
		mcp.WithDescription("Get or set a GuiCheckBox state. action=`get` reads, action=`set` writes."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("CheckBox element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("get", "set"), mcp.Description("`get` or `set`.")),
		mcp.WithBoolean("checked", mcp.Description("Target state (required for action=set).")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.CheckboxHandler)

	// ==================== 14. combo_box ====================
	s.AddTool(mcp.NewTool("combo_box",
		mcp.WithDescription("Get or set a GuiComboBox value. action=`get` reads current selection, action=`set` writes."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("ComboBox element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("get", "set"), mcp.Description("`get` or `set`.")),
		mcp.WithString("value", mcp.Description("Value to set (required for action=set).")),
		mcp.WithString("value_type", mcp.DefaultString("key"), mcp.Enum("key", "text"), mcp.Description("`key` or `text`. Default: key.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.ComboBoxHandler)

	// ==================== 15. radio_button ====================
	s.AddTool(mcp.NewTool("radio_button",
		mcp.WithDescription("Get state or select a GuiRadioButton. action=`get` reads, action=`select` activates."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("RadioButton element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("get", "select"), mcp.Description("`get` or `select`.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.RadioButtonHandler)

	// ==================== 16. press_button ====================
	s.AddTool(mcp.NewTool("press_button",
		mcp.WithDescription("Press a SAP GUI button. Every press requires a server-issued confirmation challenge: call once, review confirmation.session_id/system/element_id/action, then repeat the same call with confirm=true and confirmation_token. Use only with a concrete GuiButton element_id, not a container, user area, modal root, or shell wrapper. Ordinary buttons return a lightweight post-press status probe: statusbar, active window, transaction change, modal popup, and processing state; this does not include the full GUI DOM, so call inspect_sap_gui views=[tree] only when page details are needed. Pre-checks `Changeable`. When pressing Execute (F8) buttons on selection screens, the tool automatically validates that all required fields (required: true in important_fields) are filled. If required fields are missing, the tool returns error_code='required_fields_missing' with a list of missing fields and does not execute the action. Set skip_required_check: true to bypass this validation."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Button element id. Verify the current gui_dom_tree action tooltip/text; do not assume a button id from position alone.")),
		mcp.WithInteger("wait_time", mcp.DefaultNumber(1500), mcp.Description("Post-press wait in ms. Default 1500, min 500.")),
		mcp.WithBoolean("skip_required_check", mcp.DefaultBool(false), mcp.Description("Skip required field validation for Execute buttons. Default: false.")),
		mcp.WithBoolean("confirm", mcp.Description("Confirm a dangerous button press. Requires the server-issued confirmation_token from the preceding confirmation_required response.")),
		mcp.WithString("confirmation_token", mcp.Description("Single-use server-issued token bound to session/system/element/action. Repeat the same call with confirm=true after reviewing the challenge.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.PressButtonHandler)

	// ==================== 17. select_menu ====================
	s.AddTool(mcp.NewTool("select_menu",
		mcp.WithDescription("Select a SAP menu item. Pre-checks Enabled. Dispatched via pipe worker; returns the dispatch result (dispatch/worker/next_step_hint)."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Menu element id, e.g. `wnd[0]/mbar/menu[0]/menu[1]`.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.SelectMenuHandler)

	// ==================== 19. tab ====================
	s.AddTool(mcp.NewTool("tab",
		mcp.WithDescription("Tab operations. action=`select` activates a tab (returns dispatch result), `scroll_left` scrolls hidden tabs into view, `get_info` returns tab details. Accepts both GuiTab (specific tab) and GuiTabStrip (tab container) element_ids. When using a GuiTabStrip element_id, provide `tab_name` to specify which tab to select. Do not use this for non-tab shells or generic containers."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Tab or TabStrip element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("select", "scroll_left", "get_info"), mcp.Description("`select`, `scroll_left`, or `get_info`.")),
		mcp.WithString("tab_name", mcp.Description("Tab name to select within a TabStrip (required for action=select when element_id is a GuiTabStrip). Matches by tab Name or Text.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.TabHandler)

	// ==================== 21. wait_for_processing ====================
	s.AddTool(mcp.NewTool("wait_for_processing",
		mcp.WithDescription("Block until SAP GUI is no longer busy. USE SPARINGLY: most action tools already wait internally."),
		mcp.WithInteger("timeout", mcp.DefaultNumber(30), mcp.Description("Max seconds to wait. Default 30.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only.")),
	), handleServer.WaitForProcessingHandler)

	// ==================== 22. scrollbar ====================
	s.AddTool(mcp.NewTool("scrollbar",
		mcp.WithDescription("Unified scrollbar operations. Accepts GuiScrollbar (prefix `scr`), GuiTableControl (prefix `tbl`), or GuiUserArea elements. action: up/down/to_top/to_bottom/set_position/get_info."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Scrollbar, TableControl, or UserArea element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("up", "down", "to_top", "to_bottom", "set_position", "get_info"), mcp.Description("`up`, `down`, `to_top`, `to_bottom`, `set_position`, or `get_info`.")),
		mcp.WithInteger("position", mcp.Description("Target position (required for action=set_position).")),
		mcp.WithString("scroll_type", mcp.DefaultString("vertical"), mcp.Enum("vertical", "horizontal"), mcp.Description("`vertical` or `horizontal`. Default: vertical.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.ScrollbarHandler)

	// ==================== 23. window ====================
	s.AddTool(mcp.NewTool("window",
		mcp.WithDescription("Window management. action: close/maximize/minimize/restore/resize/screenshot/get_info."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Window element id (prefix `wnd` or `shellcont`).")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("close", "maximize", "minimize", "restore", "resize", "screenshot", "get_info"), mcp.Description("`close`, `maximize`, `minimize`, `restore`, `resize`, `screenshot`, or `get_info`.")),
		mcp.WithInteger("width", mcp.Description("Working pane width in chars (required for resize).")),
		mcp.WithInteger("height", mcp.Description("Working pane height in chars (required for resize).")),
		mcp.WithString("filename", mcp.Description("File path to save screenshot (required for screenshot). Supports .png/.bmp/.jpg.")),
		mcp.WithInteger("image_type", mcp.Description("Image format for screenshot: 0=BMP, 1=JPG, 2=PNG (default), 3=GIF, 4=TIFF.")),
		mcp.WithBoolean("throw_on_fail", mcp.DefaultBool(false), mcp.Description("For resize: throw if window doesn't support resizing.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.WindowHandler)

	// ==================== 24. table_read ====================
	s.AddTool(mcp.NewTool("table_read",
		mcp.WithDescription("Read data from tables (both GuiGridView ALV and GuiTableControl). action=`info` returns row/col count + visible range, `rows` reads one page and reports truncated/next_start_row, `cell` reads a single cell value, `cell_info` returns cell metadata. Dispatches automatically based on control type."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Table element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("info", "rows", "cell", "cell_info"), mcp.Description("`info`, `rows`, `cell`, or `cell_info`.")),
		mcp.WithInteger("start_row", mcp.DefaultNumber(0), mcp.Description("Start row for action=rows. Default: 0.")),
		mcp.WithInteger("max_rows", mcp.DefaultNumber(100), mcp.Description("Max rows for action=rows. Default: 100.")),
		mcp.WithInteger("row_index", mcp.Description("Row index for action=cell.")),
		mcp.WithString("column", mcp.Description("Column name (GridView) for action=cell.")),
		mcp.WithInteger("col_index", mcp.Description("Column index (TableControl) for action=cell.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.TableReadHandler)

	// ==================== 25. table_select ====================
	s.AddTool(mcp.NewTool("table_select",
		mcp.WithDescription("Select a row in a table. Supports both GuiGridView (ALV) and GuiTableControl; dispatches based on control type."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Table element id.")),
		mcp.WithInteger("row_index", mcp.Required(), mcp.Description("Zero-based row index.")),
		mcp.WithString("mode", mcp.DefaultString("visible"), mcp.Enum("visible", "absolute"), mcp.Description("`visible` (default) or `absolute` (for TableControl getAbsoluteRow).")),
		mcp.WithBoolean("selected", mcp.DefaultBool(true), mcp.Description("Whether to select or deselect. Default: true.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.TableSelectHandler)

	// ==================== 26. table_write ====================
	s.AddTool(mcp.NewTool("table_write",
		mcp.WithDescription("Write a value to a table cell. Supports both GuiGridView (by column name) and GuiTableControl (by col_index). For GridView checkboxes, use `checked` param instead of `value`. row_index and col_index must be whole numbers inside the current table bounds; numeric values keep their decimals. The cell is read back and success=false when the target cell is read-only or the readback cannot be verified."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Table element id.")),
		mcp.WithInteger("row_index", mcp.Required(), mcp.Description("Zero-based row index; must be a non-negative whole number within the current row count.")),
		mcp.WithString("column", mcp.Description("Column name (for GridView).")),
		mcp.WithInteger("col_index", mcp.Description("Zero-based column index (for TableControl); must be a whole number within the current column count.")),
		mcp.WithAny("value", mcp.Description("Cell value to set: string or JSON number. Numeric values are converted without truncating decimals.")),
		mcp.WithBoolean("checked", mcp.Description("Checkbox state (for GridView checkbox columns).")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.TableWriteHandler)

	// ==================== 27. table_scroll ====================
	s.AddTool(mcp.NewTool("table_scroll",
		mcp.WithDescription("Scroll a table (GuiGridView ALV). action: up/down/page_up/page_down/top/bottom/set/get. up/down/page_up/page_down scroll by one page (VisibleRowCount rows). For GuiTableControl scrolling, use the `scrollbar` tool with the table's element_id instead."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("ALV GuiGridView element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("up", "down", "page_up", "page_down", "top", "bottom", "set", "get"), mcp.Description("`up`, `down`, `page_up`, `page_down`, `top`, `bottom`, `set`, or `get`.")),
		mcp.WithInteger("row_index", mcp.Description("Target first visible row (required for action=set).")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.TableScrollHandler)

	// ==================== 28. grid_view ====================
	s.AddTool(mcp.NewTool("grid_view",
		mcp.WithDescription("Unified ALV GuiGridView operations. operation=action uses action click/double_click/press_button/is_hotspot/enter/f4/column_header/double_click_current/context_menu. operation=selection uses action all/column/set_rows/get_rows/set_cell/get_cell/set_cell_row/insert/delete/duplicate. operation=toolbar uses action press/context/select_menu/list_buttons/list_menu_items/column_order/selection_mode/title/set_column_width/sort; list_menu_items opens the toolbar context menu, then call grid_view operation=toolbar action=select_menu or context_menu_select. operation=export exports to a local CSV/TXT file and does not require action."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("ALV GuiGridView element id.")),
		mcp.WithString("operation", mcp.Required(), mcp.Enum("action", "selection", "toolbar", "export"), mcp.Description("`action`, `selection`, `toolbar`, or `export`.")),
		mcp.WithString("action", mcp.Description("Action name for operation=action, operation=selection, or operation=toolbar. Not required for operation=export.")),
		mcp.WithInteger("row_index", mcp.Description("Zero-based row index (for action click/double_click/press_button/is_hotspot, selection set_cell/set_cell_row).")),
		mcp.WithString("column", mcp.Description("Column name (for cell actions, column_header, selection column/set_cell, toolbar set_column_width/sort).")),
		mcp.WithString("rows", mcp.Description("Comma-separated row indices/ranges, e.g. `1,2,4-8` (for selection set_rows/insert/delete/duplicate).")),
		mcp.WithString("button_id", mcp.Description("Toolbar button id (for toolbar press/context/list_menu_items).")),
		mcp.WithString("menu_item_id", mcp.Description("Menu item id (for toolbar select_menu).")),
		mcp.WithInteger("width", mcp.Description("Column width in chars (for toolbar set_column_width).")),
		mcp.WithString("directory", mcp.Description("Target directory for export. Default: configured exportRootDir; paths outside it are rejected.")),
		mcp.WithString("filename", mcp.Description("Target export filename, e.g. `data.csv` or `report.txt`. Default: `export_<timestamp>.txt`.")),
		mcp.WithString("encoding", mcp.DefaultString("4110"), mcp.Description("SAP export code page. `4110`=UTF-8, `1100`=ISO-8859-1, `1160`=Windows-1252. Default: `4110`.")),
		mcp.WithBoolean("confirm", mcp.Description("Confirm grid action=press_button or toolbar action=press. Requires the server-issued confirmation_token.")),
		mcp.WithString("confirmation_token", mcp.Description("Single-use server-issued token bound to session/system/grid/button/action and row/column parameters.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.GridViewHandler)

	// ==================== 29. tree ====================
	s.AddTool(mcp.NewTool("tree",
		mcp.WithDescription("Unified tree control tool. Required operation: read/node/item/context_menu. Read actions: info (tree metadata), nodes (get multiple nodes with text), node_info (single node metadata), children (get child nodes WITH TEXT - use this instead of item_detail for listing children), selected, columns, find_by_path, item_detail (get single item's text + style). Common pattern: use children to list child nodes with their text, then use node actions (expand/select/double_click) to interact. node actions: expand,collapse,select,double_click,set_top,get_top. item actions: select,double_click,press_button,click_link,checkbox,ensure_visible. context_menu targets: default,node,item,header. IMPORTANT: node_key contains leading spaces (e.g. '         24'). You MUST pass node_key exactly as returned including all leading spaces; do NOT trim."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Tree element id.")),
		mcp.WithString("operation", mcp.Required(), mcp.Enum("read", "node", "item", "context_menu"), mcp.Description("`read`, `node`, `item`, or `context_menu`.")),
		mcp.WithString("action", mcp.Description("Action for operation=read/node/item. Required except operation=context_menu.")),
		mcp.WithString("target", mcp.Enum("default", "node", "item", "header"), mcp.Description("Context-menu target for operation=context_menu: `default`, `node`, `item`, or `header`.")),
		mcp.WithString("node_key", mcp.Description("Node key. Required for most node/item/read/context_menu actions except node get_top, read info/nodes/selected/columns, and context_menu default/header. MUST include leading spaces exactly as returned.")),
		mcp.WithString("item_name", mcp.Description("Column/item name. Required for operation=item, read item_detail, and context_menu item/header.")),
		mcp.WithBoolean("checked", mcp.Description("Checkbox state (required for operation=item action=checkbox).")),
		mcp.WithString("path", mcp.Description("Tree path (required for operation=read action=find_by_path).")),
		mcp.WithInteger("max_nodes", mcp.DefaultNumber(200), mcp.Description("Max nodes for operation=read action=nodes. Default: 200.")),
		mcp.WithBoolean("include_items", mcp.DefaultBool(false), mcp.Description("Include item text for operation=read action=nodes.")),
		mcp.WithBoolean("confirm", mcp.Description("Confirm item press_button. Requires the server-issued confirmation_token.")),
		mcp.WithString("confirmation_token", mcp.Description("Single-use server-issued token bound to session/system/tree/node/item/action.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.TreeHandler)
	// ==================== 30. context_menu_select ====================
	s.AddTool(mcp.NewTool("context_menu_select",
		mcp.WithDescription("Select a context-menu entry on Shell/Tree/ALV. The context menu must already be open. by=`func_code` selects by function code, by=`text` selects by visible text."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("Shell, Tree, or ALV element id.")),
		mcp.WithString("by", mcp.Required(), mcp.Enum("func_code", "text"), mcp.Description("`func_code` or `text`.")),
		mcp.WithString("value", mcp.Required(), mcp.Description("Function code or visible text to select.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.ContextMenuSelectHandler)

	// ==================== 31. textedit ====================
	s.AddTool(mcp.NewTool("textedit",
		mcp.WithDescription("Multi-line text editor (GuiTextedit) operations. action: get (read selected text or all lines)/set (write text)/get_line/set_part/press_f4/info. Use only for GuiTextedit. Do not use for GuiAbapEditor, GuiCustomControl, or GuiShell wrappers; those controls must go through abap_editor after wrapper resolution. action=press_f4 opens the editor's F4 search help."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("GuiTextedit element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("get", "set", "get_line", "set_part", "press_f4", "info"), mcp.Description("`get`, `set`, `get_line`, `set_part`, `press_f4`, or `info`.")),
		mcp.WithString("value", mcp.Description("Text value (required for set/set_part).")),
		mcp.WithInteger("line", mcp.Description("Line number (required for get_line).")),
		mcp.WithInteger("part", mcp.Description("Unprotected text part index (for set_part). Default: 0.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.TexteditHandler)

	// ==================== 32. calendar ====================
	s.AddTool(mcp.NewTool("calendar",
		mcp.WithDescription("Calendar control (GuiCalendar) operations. action: select_date/select_range/select_month/select_week/info. Dates use YYYYMMDD format."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("GuiCalendar element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("select_date", "select_range", "select_month", "select_week", "info"), mcp.Description("`select_date`, `select_range`, `select_month`, `select_week`, or `info`.")),
		mcp.WithString("date", mcp.Description("Date in YYYYMMDD format (for select_date).")),
		mcp.WithString("from", mcp.Description("Range start date YYYYMMDD (for select_range).")),
		mcp.WithString("to", mcp.Description("Range end date YYYYMMDD (for select_range).")),
		mcp.WithInteger("month", mcp.Description("Month number 1-12 (for select_month).")),
		mcp.WithInteger("week", mcp.Description("Week number (for select_week).")),
		mcp.WithInteger("year", mcp.Description("Year (for select_month/select_week).")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.CalendarHandler)

	// ==================== 33. abap_editor ====================
	s.AddTool(mcp.NewTool("abap_editor",
		mcp.WithDescription("ABAP editor (GuiAbapEditor) operations. Use only for GuiAbapEditor in SE38/SE80/SE24 editor screens. For multi-location source edits, first call `outline`, then call `apply_edits` once; it resolves all targets against one source snapshot and applies edits in reverse order to avoid line drift. Use single-line actions only for small local fixes. `get_range` reads compact context. `set_breakpoint` is idempotent: it verifies the line first and does not press SAP's Set/Delete Session Breakpoint toggle when the breakpoint already exists. `open_reference` focuses the editor and sends F2 on the current cursor token, matching SAP GUI double-click/navigation behavior for classes, functions, tables, structures, and other ABAP references; it returns cursor/token/status/window diagnostics when SAP does not navigate. Save/check/activate use SAP GUI standard VKeys (Ctrl+S/Ctrl+F2/Ctrl+F3) and return statusbar, diagnostics, diagnostic_context, final_diagnostics, business_success, and ABAP check/activation ALV message-list diagnostics when SAP shows them in a result grid. For activate, pass confirm=true only when object_type and object_name match exactly one candidate in the activation modal; confirmation explicitly selects that activation table row before continuing. If a tree node resolves to GuiCustomControl or GuiShell, inspect `effective_type`, `shell_sub_type`, or `inner_shell_id` before choosing this tool."),
		mcp.WithString("element_id", mcp.Required(), mcp.Description("GuiAbapEditor element id.")),
		mcp.WithString("action", mcp.Required(), mcp.Enum("get_text", "set_text", "get_line", "get_range", "outline", "apply_edits", "insert", "delete", "replace_line", "insert_line", "insert_after_line", "delete_line", "replace_range", "cursor", "info", "undo", "open_reference", "save", "execute", "check", "check_and_diagnose", "activate", "set_breakpoint", "remove_breakpoint", "is_breakpoint_set", "remove_all_breakpoints"), mcp.Description("`get_text`, `set_text`, `get_line`, `get_range`, `outline`, `apply_edits`, `insert`, `delete`, `replace_line`, `insert_line`, `insert_after_line`, `delete_line`, `replace_range`, `cursor`, `info`, `undo`, `open_reference`, `save`, `execute`, `check`, `check_and_diagnose`, `activate`, `set_breakpoint`, `remove_breakpoint`, `is_breakpoint_set`, or `remove_all_breakpoints`.")),
		mcp.WithString("value", mcp.Description("Text value (for set_text/insert/replace_line/insert_line/insert_after_line/replace_range).")),
		mcp.WithInteger("line", mcp.Description("1-based line number (for get_line/edit/cursor/breakpoint actions).")),
		mcp.WithInteger("col", mcp.Description("0-based column number (for insert/delete/cursor).")),
		mcp.WithInteger("length", mcp.Description("Number of characters to delete on one line (for delete).")),
		mcp.WithInteger("end_line", mcp.Description("End line for range delete or replace_range.")),
		mcp.WithInteger("end_col", mcp.Description("End column for low-level range delete.")),
		mcp.WithArray("edits", mcp.Description("For action=apply_edits. Array of edit objects. Supported ops: replace_range, insert_before_line, insert_after_line, delete_range, replace_block, insert_before_block, insert_after_block. Block target_kind values: form, event, selection_screen_block, class_definition, class_implementation, method, data_block."), mcp.Items(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"op":          map[string]any{"type": "string"},
				"target_kind": map[string]any{"type": "string"},
				"target_name": map[string]any{"type": "string"},
				"line":        map[string]any{"type": "integer"},
				"end_line":    map[string]any{"type": "integer"},
				"value":       map[string]any{"type": "string"},
			},
		})),
		mcp.WithBoolean("check_after", mcp.DefaultBool(false), mcp.Description("For safe edit actions: run check_and_diagnose after applying the edit. Default false.")),
		mcp.WithBoolean("confirm", mcp.Description("For activate: confirm activation modal only when object_type and object_name uniquely match one activation candidate; the matching table row is explicitly selected before confirmation.")),
		mcp.WithString("object_type", mcp.Description("For activate confirm: expected SAP object type, e.g. PROG, REPS, CLAS, FUGR, FUNC, METH, INCL. PROG is accepted as an alias for SAP activation type REPS.")),
		mcp.WithString("object_name", mcp.Description("For activate confirm: expected object name in activation modal.")),
		mcp.WithString("execute_okcode", mcp.DefaultString("=ONLI"), mcp.Description("For execute: OKCode dispatched asynchronously. Default =ONLI.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Explicit direct session alias such as con[0]/ses[1] or 0:1; raw GuiSession.Id and Info.SystemSessionId are for diagnostics only."))), handleServer.AbapEditorHandler)

	// ==================== 34. session_manage ====================
	s.AddTool(mcp.NewTool("session_manage",
		mcp.WithDescription("Safe entry point for SAP GUI sessions. action=list reads the session registry; create opens a new SAP session."),
		mcp.WithString("action", mcp.Required(), mcp.Enum("list", "create"), mcp.Description("`list` or `create`.")),
		mcp.WithString("session_id", mcp.Description("Explicit direct session alias required for create; omit for list. Do not use raw/system ids.")),
	), handleServer.SessionManageHandler)

	// ==================== 35. abap_debugger ====================
	s.AddTool(mcp.NewTool("abap_debugger",
		mcp.WithDescription("ABAP debugger actions run through the isolated debugger pipe worker. Read actions need no confirmation. Mutating/control actions require a server-issued challenge: call once, review confirmation.session_id/system/element_id/action, then repeat the same call with confirm=true and confirmation_token. info returns the current debugger context; explicit reads return only the requested data and pagination; control actions return the action and execution state."),
		mcp.WithString("action", mcp.Required(), mcp.Enum("info", "step_into", "step_over", "step_out", "continue", "stop", "get_variables", "get_variable", "set_variable", "add_variable_watch", "get_call_stack", "select_stack_frame", "get_breakpoints", "set_breakpoint", "delete_breakpoint"), mcp.Description("Debugger action. Every action requires a canonical session_id from a verified debugger handoff.")),
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Canonical SAP session alias such as con[0]/ses[1] or 0:1. After a verified F8 handoff, use debug_session_id.")),
		mcp.WithString("element_id", mcp.Description("Explicit debugger control/editor element id. Required for get_breakpoints and set_breakpoint/delete_breakpoint; pass info.source_editor_id for source breakpoints.")),
		mcp.WithInteger("line", mcp.Description("1-based source line for set_breakpoint/delete_breakpoint; required for those mutations.")),
		mcp.WithString("name", mcp.Description("Variable or watch name. Required for get_variable, set_variable, and add_variable_watch.")),
		mcp.WithString("value", mcp.Description("Variable value. Required for set_variable; an empty string is a valid value.")),
		mcp.WithInteger("frame", mcp.Description("Zero-based call-stack frame index for select_stack_frame (range 0..199).")),
		mcp.WithInteger("context_lines", mcp.Description("Source context lines before and after the current line for info (default 2, range 0..10).")),
		mcp.WithInteger("max_stack_frames", mcp.Description("Maximum stack frames returned by info (default 5, range 1..20).")),
		mcp.WithInteger("max_variables", mcp.Description("Maximum non-empty variables returned by info (default 8, range 0..20).")),
		mcp.WithInteger("max_rows", mcp.Description("Maximum rows for explicit variable/stack/breakpoint reads (default 20; worker applies its layout limit).")),
		mcp.WithInteger("start_row", mcp.Description("Zero-based start row for paged variable/stack/breakpoint reads (default 0).")),
		mcp.WithBoolean("confirm", mcp.Description("Confirm a dangerous debugger mutation/control action. Requires the server-issued confirmation_token from the preceding confirmation_required response.")),
		mcp.WithString("confirmation_token", mcp.Description("Single-use server-issued token bound to session/system/element/action and mutation parameters. Repeat the same call with confirm=true after reviewing the challenge.")),
	), handleServer.AbapDebuggerHandler)

	// ==================== 36. worker_diagnostics ====================
	s.AddTool(mcp.NewTool("worker_diagnostics",
		mcp.WithDescription("Return diagnostic information about all managed pipe workers, including health status, heartbeat timing, and process info. Use this to diagnose worker health issues, identify unresponsive workers, or monitor worker lifecycle. Health status: healthy (recent heartbeat), degraded (heartbeat delayed), failed (heartbeat timeout), closed (worker terminated).")),
		handleServer.HandleWorkerDiagnostics)

	slog.Info("Registered all MCP tools", "count", 33)
}
