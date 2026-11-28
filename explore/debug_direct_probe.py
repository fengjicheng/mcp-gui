"""
SAP Debug Session Probe.

The probe mirrors every screen update into debuglog.txt as Markdown and reads
visible debugger values from text fields, grids, tables, trees, and source
editors using the SAP GUI Scripting API.
"""

from __future__ import annotations

import datetime as _dt
import pathlib
import time
from typing import Any, Iterable

import win32com.client


SCRIPT_DIR = pathlib.Path(__file__).resolve().parent
LOG_PATH = SCRIPT_DIR / "debuglog.txt"
SOURCE_CONTEXT_LINES = 10
SOURCE_FALLBACK_LINES = SOURCE_CONTEXT_LINES * 2 + 1
MAX_DATA_ROWS = 40


class MarkdownLog:
    def __init__(self, path: pathlib.Path):
        self.path = path
        self.path.parent.mkdir(parents=True, exist_ok=True)
        self._fh = path.open("w", encoding="utf-8", newline="\n")
        self.line("# SAP ABAP Debug Probe Log")
        self.line()
        self.line(f"- Started: {_dt.datetime.now().isoformat(timespec='seconds')}")
        self.line(f"- Script: `{__file__}`")
        self.line()

    def close(self) -> None:
        self._fh.close()

    def line(self, text: str = "") -> None:
        print(text)
        self._fh.write(text + "\n")
        self._fh.flush()

    def section(self, title: str, level: int = 2) -> None:
        self.line()
        self.line(f"{'#' * level} {title}")
        self.line()

    def code(self, text: str, lang: str = "") -> None:
        self.line(f"```{lang}")
        for line in text.splitlines():
            self.line(line)
        self.line("```")


log: MarkdownLog | None = None


def emit(text: str = "") -> None:
    if log is None:
        print(text)
    else:
        log.line(text)


def section(title: str, level: int = 2) -> None:
    if log is None:
        print(f"\n{title}\n")
    else:
        log.section(title, level)


def get_engine():
    sap_gui = win32com.client.GetObject("SAPGUI")
    return sap_gui.GetScriptingEngine


def safe_get(obj: Any, prop: str, default: Any = "") -> Any:
    try:
        return getattr(obj, prop)
    except Exception:
        return default


def safe_call(obj: Any, method: str, *args: Any, default: Any = "") -> Any:
    try:
        return getattr(obj, method)(*args)
    except Exception:
        return default


def safe_text(value: Any) -> str:
    if value is None:
        return ""
    text = str(value).replace("\r\n", "\n").replace("\r", "\n")
    return text.strip()


def md_escape(value: Any) -> str:
    text = safe_text(value)
    text = text.replace("\\", "\\\\").replace("|", "\\|")
    text = text.replace("\n", "<br>")
    return text


def short_id(component_id: str) -> str:
    if "/usr/" in component_id:
        return component_id.split("/usr/", 1)[1]
    return component_id


def collect_all_children(component: Any, max_depth: int = 12, depth: int = 0) -> list[dict[str, Any]]:
    results: list[dict[str, Any]] = []
    if depth > max_depth:
        return results

    children = safe_get(component, "Children")
    count = safe_get(children, "Count", 0)
    for i in range(int(count or 0)):
        try:
            child = children(i)
        except Exception:
            continue

        info = {
            "obj": child,
            "depth": depth,
            "type": safe_get(child, "Type", "?"),
            "id": safe_get(child, "Id", "?"),
            "name": safe_get(child, "Name", ""),
            "text": safe_get(child, "Text", ""),
            "top": safe_get(child, "ScreenTop", safe_get(child, "Top", 0)),
            "left": safe_get(child, "ScreenLeft", safe_get(child, "Left", 0)),
            "width": safe_get(child, "Width", 0),
            "height": safe_get(child, "Height", 0),
        }
        results.append(info)
        results.extend(collect_all_children(child, max_depth, depth + 1))
    return results


def first_value(obj: Any, props: Iterable[str]) -> tuple[str, str]:
    for prop in props:
        value = safe_get(obj, prop, "")
        text = safe_text(value)
        if text:
            return prop, text
    return "", ""


def read_control_value(obj: Any, ctype: str) -> dict[str, str]:
    value: dict[str, str] = {}
    for prop in [
        "Text",
        "DisplayedText",
        "Key",
        "Selected",
        "AccText",
        "Tooltip",
        "DefaultTooltip",
        "Title",
    ]:
        raw = safe_get(obj, prop, "")
        text = safe_text(raw)
        if text:
            value[prop] = text

    if ctype == "GuiComboBox":
        entries = safe_get(obj, "Entries")
        count = safe_get(entries, "Count", 0)
        if count:
            value["Entries"] = str(count)
    return value


def find_nearest_label(info: dict[str, Any], all_children: list[dict[str, Any]]) -> str:
    row = int(info.get("top") or 0)
    left = int(info.get("left") or 0)
    candidates: list[tuple[int, str]] = []
    for other in all_children:
        if other["type"] not in {"GuiLabel", "GuiTextField", "GuiCTextField"}:
            continue
        if other is info:
            continue
        text = safe_text(safe_get(other["obj"], "Text", ""))
        if not text:
            text = safe_text(safe_get(other["obj"], "DisplayedText", ""))
        if not text:
            text = safe_text(safe_get(other["obj"], "AccText", ""))
        if not text:
            continue
        other_row = int(other.get("top") or 0)
        other_left = int(other.get("left") or 0)
        if abs(other_row - row) <= 12 and other_left < left:
            candidates.append((left - other_left, text))
    candidates.sort(key=lambda item: item[0])
    return candidates[0][1] if candidates else ""


def print_markdown_table(headers: list[str], rows: list[list[Any]], empty: str = "_none_") -> None:
    if not rows:
        emit(empty)
        return
    emit("| " + " | ".join(headers) + " |")
    emit("| " + " | ".join(["---"] * len(headers)) + " |")
    for row in rows:
        emit("| " + " | ".join(md_escape(cell) for cell in row) + " |")


def read_grid_columns(grid: Any) -> list[str]:
    columns: list[str] = []
    order = safe_get(grid, "ColumnOrder")
    count = safe_get(order, "Count", 0)
    for i in range(int(count or 0)):
        col = safe_text(safe_call(order, "__call__", i, default=""))
        if not col:
            try:
                col = safe_text(order(i))
            except Exception:
                col = ""
        if col:
            columns.append(col)
    return columns


def grid_column_label(grid: Any, col: str) -> str:
    for method in ("GetColumnTitle", "GetColumnTooltip", "GetColumnDescription"):
        title = safe_call(grid, method, col, default="")
        if safe_text(title):
            return f"{col} ({safe_text(title)})"
    return col


def read_grid_data(grid: Any, max_rows: int = MAX_DATA_ROWS) -> tuple[list[str], list[dict[str, str]]]:
    columns = read_grid_columns(grid)
    row_count = int(safe_get(grid, "RowCount", 0) or 0)
    rows: list[dict[str, str]] = []
    for r in range(min(row_count, max_rows)):
        row_data: dict[str, str] = {}
        for col in columns:
            value = safe_text(safe_call(grid, "GetCellValue", r, col, default=""))
            if value:
                row_data[col] = value
        if row_data:
            rows.append(row_data)
    return columns, rows


def read_table_data(table: Any, max_rows: int = MAX_DATA_ROWS) -> tuple[list[str], list[dict[str, str]]]:
    cols = safe_get(table, "Columns")
    col_count = int(safe_get(cols, "Count", 0) or 0)
    row_count = int(safe_get(table, "VisibleRowCount", 0) or 0)

    col_names: list[str] = []
    for c in range(col_count):
        col = safe_call(cols, "__call__", c, default="")
        if not col:
            try:
                col = cols(c)
            except Exception:
                col = None
        title = safe_get(col, "Title", "") if col else ""
        name = safe_get(col, "Name", "") if col else ""
        col_names.append(safe_text(title) or safe_text(name) or f"col_{c}")

    rows: list[dict[str, str]] = []
    for r in range(min(row_count, max_rows)):
        row_data: dict[str, str] = {}
        for c, col_name in enumerate(col_names):
            cell = safe_call(table, "GetCell", r, c, default=None)
            if cell is None:
                continue
            _, value = first_value(cell, ("Text", "DisplayedText", "AccText", "Key"))
            if value:
                row_data[col_name] = value
        if row_data:
            rows.append(row_data)
    return col_names, rows


def classify_data_control(info: dict[str, Any], columns: Iterable[str] | None = None) -> str:
    table_id = short_id(safe_text(info.get("id"))).rsplit("/", 1)[-1]
    haystack = " ".join(
        [
            safe_text(info.get("type")),
            safe_text(info.get("name")),
            table_id,
            safe_text(safe_get(info["obj"], "Title", "")),
            safe_text(safe_get(info["obj"], "Tooltip", "")),
            " ".join(safe_text(col) for col in (columns or [])),
        ]
    ).lower()
    if any(k in haystack for k in ("stacktc_stack", "stack_line", "call", "aufruf", "calls", "堆栈")):
        return "Call stack"
    if any(k in haystack for k in ("quick_vars", "variable", "locals", "global", "watch", "field", "value", "变量", "值")):
        return "Variables"
    if any(k in haystack for k in ("break", "source", "program")):
        return "Source related"
    return "Other data"


def source_identity(info: dict[str, Any]) -> str:
    obj = info["obj"]
    parts = [
        f"type={info['type']}",
        f"subtype={safe_get(obj, 'SubType', '')}",
        f"name={info.get('name', '')}",
        f"id={short_id(info.get('id', ''))}",
    ]
    return ", ".join(p for p in parts if not p.endswith("="))


def read_abap_editor_lines(obj: Any) -> tuple[int, int, int, int, list[tuple[int, str]]]:
    line_count = safe_call(obj, "GetLineCount", default="")
    if line_count == "":
        line_count = safe_get(obj, "LineCount", 0)
    line_count = int(line_count or 0)

    first_visible = safe_call(obj, "GetFirstVisibleLine", default="")
    if first_visible == "":
        first_visible = safe_get(obj, "FirstVisibleLine", 0)
    first_visible = int(first_visible or 0)

    last_visible = safe_call(obj, "GetLastVisibleLine", default="")
    if last_visible == "":
        last_visible = safe_get(obj, "LastVisibleLine", first_visible + 30)
    last_visible = int(last_visible or first_visible + 30)

    cursor = safe_call(obj, "GetCursorLinePosition", default="")
    if cursor == "":
        cursor = safe_get(obj, "CurrentLine", first_visible)
    cursor = int(cursor or first_visible)

    start = max(0, cursor - SOURCE_CONTEXT_LINES)
    end = min(line_count or cursor + SOURCE_CONTEXT_LINES + 1, cursor + SOURCE_CONTEXT_LINES + 1)

    lines: list[tuple[int, str]] = []
    for line_no in range(start, end):
        text = safe_call(obj, "GetLineText", line_no, default=None)
        if text is None:
            text = safe_call(obj, "GetLineText", line_no + 1, default="")
        lines.append((line_no, safe_text(text)))
    return line_count, first_visible, last_visible, cursor, lines


def print_source_code(all_children: list[dict[str, Any]]) -> None:
    section("Source Code", 3)

    candidates = []
    for info in all_children:
        obj = info["obj"]
        ctype = info["type"]
        subtype = safe_text(safe_get(obj, "SubType", ""))
        if ctype == "GuiAbapEditor" or "abap" in subtype.lower():
            candidates.insert(0, info)
        elif ctype == "GuiTextedit":
            candidates.append(info)

    if not candidates:
        emit("_No GuiAbapEditor or GuiTextedit source control found._")
        return

    for info in candidates[:3]:
        obj = info["obj"]
        emit(f"**Control:** `{source_identity(info)}`")
        try:
            line_count, first_visible, last_visible, cursor, lines = read_abap_editor_lines(obj)
            emit(
                f"- Lines: `{line_count}`; visible: `{first_visible}-{last_visible}`; "
                f"cursor line: `{cursor}`"
            )
            emit()
            emit("```abap")
            for line_no, text in lines:
                marker = ">>" if line_no == cursor else "  "
                emit(f"{marker} {line_no + 1:5d} | {text}")
            emit("```")
            return
        except Exception as exc:
            emit(f"- Line API failed: `{exc}`")

        text = safe_text(safe_get(obj, "Text", ""))
        if text:
            log.code("\n".join(text.splitlines()[:SOURCE_FALLBACK_LINES]), "abap")  # type: ignore[union-attr]
            return

    emit("_Source control was found, but no source text could be read._")


def print_navigation(all_children: list[dict[str, Any]]) -> None:
    section("Navigation And Current Values", 3)
    rows: list[list[Any]] = []
    for info in all_children:
        cid = safe_text(info.get("id"))
        name = safe_text(info.get("name"))
        if "/tbl" in cid or "/ssubTOOL_BAR:" in cid:
            continue
        if name.startswith(("OK_", "TOOL_", "TEXT_SEP")):
            continue
        if not (
            "/subSUB_PRG_INFO:" in cid
            or "/subSUB_SYST:" in cid
            or name.startswith(("PROGRAM_INFO-", "DISPLAY_"))
            or info["type"] in {"GuiComboBox", "GuiCTextField"}
        ):
            continue
        if info["type"] not in {"GuiComboBox", "GuiCTextField", "GuiTextField", "GuiPasswordField"}:
            continue
        obj = info["obj"]
        values = read_control_value(obj, info["type"])
        if not values:
            continue
        label = find_nearest_label(info, all_children)
        primary_prop, primary = first_value(
            obj, ("Text", "DisplayedText", "Key", "AccText", "Tooltip", "DefaultTooltip")
        )
        rows.append(
            [
                info["type"],
                label,
                info.get("name", ""),
                primary_prop,
                primary,
                "; ".join(f"{k}={v}" for k, v in values.items() if k != primary_prop),
                short_id(info.get("id", "")),
            ]
        )
    print_markdown_table(
        ["Type", "Nearest label", "Name", "Value prop", "Value", "Other props", "Id"],
        rows,
        "_No text, combo, or label values found._",
    )


def print_data_controls(all_children: list[dict[str, Any]]) -> None:
    section("Data Controls", 3)
    found = False
    for info in all_children:
        obj = info["obj"]
        ctype = info["type"]
        if ctype not in {"GuiGridView", "GuiTableControl", "GuiTree"}:
            continue

        found = True
        title = safe_text(safe_get(obj, "Title", ""))
        columns: list[str] = []
        rows: list[dict[str, str]] = []
        if ctype == "GuiGridView":
            columns, rows = read_grid_data(obj)
        elif ctype == "GuiTableControl":
            columns, rows = read_table_data(obj)
        kind = classify_data_control(info, columns)
        emit(f"#### {kind}: `{ctype}`")
        emit(f"- Title: `{title}`")
        emit(f"- Name: `{info.get('name', '')}`")
        emit(f"- Id: `{short_id(info.get('id', ''))}`")

        if ctype == "GuiGridView":
            emit(f"- RowCount: `{safe_get(obj, 'RowCount', '?')}`")
            emit()
            if columns:
                table_rows = []
                labels = [grid_column_label(obj, col) for col in columns]
                for idx, row in enumerate(rows):
                    table_rows.append([idx] + [row.get(col, "") for col in columns])
                print_markdown_table(["Row"] + labels, table_rows, "_Grid has no readable non-empty cells._")
            else:
                emit("_No grid columns could be read._")

        elif ctype == "GuiTableControl":
            emit()
            table_rows = []
            for idx, row in enumerate(rows):
                table_rows.append([idx] + [row.get(col, "") for col in columns])
            print_markdown_table(["Row"] + columns, table_rows, "_Table has no readable non-empty cells._")

        elif ctype == "GuiTree":
            tree_rows: list[list[Any]] = []
            keys = safe_call(obj, "GetAllNodeKeys", default=None)
            if keys is not None:
                count = int(safe_get(keys, "Count", 0) or 0)
                if count:
                    iterable = [keys(i) for i in range(min(count, MAX_DATA_ROWS))]
                else:
                    try:
                        iterable = list(keys)[:MAX_DATA_ROWS]
                    except Exception:
                        iterable = []
                for idx, key in enumerate(iterable):
                    text = safe_call(obj, "GetNodeTextByKey", key, default="")
                    tree_rows.append([idx, key, text])
            print_markdown_table(["Index", "Key", "Text"], tree_rows, "_Tree has no readable nodes._")
        emit()

    if not found:
        emit("_No grid, table, or tree controls found._")


def discover_all_controls(sess: Any) -> None:
    section("All Controls Dump")
    usr = safe_call(sess, "FindById", "wnd[0]/usr", default=None)
    if usr is None:
        emit("_Cannot access `wnd[0]/usr`._")
        return

    rows: list[list[Any]] = []
    for info in collect_all_children(usr):
        values = read_control_value(info["obj"], info["type"])
        rows.append(
            [
                info["depth"],
                info["type"],
                info.get("name", ""),
                "; ".join(f"{k}={v}" for k, v in values.items()),
                short_id(info.get("id", "")),
            ]
        )
    print_markdown_table(["Depth", "Type", "Name", "Values", "Id"], rows)


def print_debug_context(sess: Any, reason: str = "Manual probe") -> None:
    timestamp = _dt.datetime.now().isoformat(timespec="seconds")
    section(f"Debug Context - {reason} - {timestamp}")

    print_session_info(sess, "Selected debug session", heading_level=3)
    usr = safe_call(sess, "FindById", "wnd[0]/usr", default=None)
    if usr is None:
        emit("_Cannot access `wnd[0]/usr`._")
        return

    all_children = collect_all_children(usr)
    print_navigation(all_children)
    print_source_code(all_children)
    print_data_controls(all_children)


def print_session_info(sess: Any, label: str, heading_level: int = 2) -> None:
    section(label, heading_level)
    info = safe_get(sess, "Info")
    sbar = safe_call(sess, "FindById", "wnd[0]/sbar", default=None)
    rows = [
        ["Session ID", safe_get(sess, "Id", "")],
        ["Busy", safe_get(sess, "Busy", "")],
        ["Transaction", safe_get(info, "Transaction", "")],
        ["Program", safe_get(info, "Program", "")],
        ["Screen", safe_get(info, "ScreenNumber", "")],
        ["User", safe_get(info, "User", "")],
        ["System", safe_get(info, "SystemName", "")],
        ["Window", safe_get(safe_get(sess, "ActiveWindow"), "Text", "")],
        ["Statusbar", safe_get(sbar, "Text", "") if sbar is not None else ""],
    ]
    print_markdown_table(["Field", "Value"], rows)


def scan_and_print(engine: Any) -> list[dict[str, Any]]:
    section("Scanning All Sessions")
    all_sessions: list[dict[str, Any]] = []
    for ci in range(engine.Connections.Count):
        conn = engine.Connections(ci)
        for si in range(conn.Sessions.Count):
            sess = conn.Sessions(si)
            if safe_get(sess, "Busy", False):
                continue
            label = f"Connection[{ci}] Session[{si}] ({safe_get(conn, 'Description', '')})"
            try:
                print_session_info(sess, label, heading_level=3)
                
                # 添加状态栏信息获取
                sbar = safe_call(sess, "FindById", "wnd[0]/sbar", default=None)
                if sbar is not None:
                    status_text = safe_get(sbar, "Text", "")
                    if status_text:
                        emit(f"- Status Bar: `{status_text}`")
                
                all_sessions.append({"sess": sess, "ci": ci, "si": si})
            except Exception as exc:
                emit(f"- `{label}`: ERROR `{exc}`")
    return all_sessions


def find_debug_session(all_sessions: list[dict[str, Any]]) -> tuple[Any | None, int]:
    for i, session_ref in enumerate(all_sessions):
        try:
            title = safe_text(session_ref["sess"].ActiveWindow.Text).lower()
            if any(k in title for k in ("debug", "debugger", "调试", "璋冭瘯")):
                return session_ref["sess"], i
        except Exception:
            pass
    return None, -1


def rebind_debug_session(engine: Any) -> Any | None:
    for ci in range(engine.Connections.Count):
        conn = engine.Connections(ci)
        for si in range(conn.Sessions.Count):
            sess = conn.Sessions(si)
            if safe_get(sess, "Busy", False):
                continue
            title = safe_text(safe_get(safe_get(sess, "ActiveWindow"), "Text", "")).lower()
            if any(k in title for k in ("debug", "debugger", "调试", "璋冭瘯")):
                return sess
    return None


def main() -> None:
    global log
    log = MarkdownLog(LOG_PATH)
    try:
        emit("SAP Debug Session Probe")
        emit(f"Log file: `{LOG_PATH}`")

        engine = get_engine()
        all_sessions = scan_and_print(engine)
        if not all_sessions:
            emit("_No SAP GUI sessions found._")
            return

        debug_sess, debug_idx = find_debug_session(all_sessions)
        if debug_sess:
            ref = all_sessions[debug_idx]
            emit(f"Selected debug session: `Connection[{ref['ci']}] Session[{ref['si']}]`")
        else:
            emit("No debug session was detected automatically.")
            for i, session_ref in enumerate(all_sessions):
                emit(f"- `{i}` = con[{session_ref['ci']}]/ses[{session_ref['si']}]")
            idx = int(input("Select session index: ").strip())
            debug_sess = all_sessions[idx]["sess"]

        print_debug_context(debug_sess, "Initial display")

        while True:
            emit()
            emit("## Actions")
            emit()
            emit("- `1` = F5 Step Into")
            emit("- `2` = F6 Step Over")
            emit("- `3` = F7 Step Out")
            emit("- `4` = F8 Continue")
            emit("- `d` = Dump all controls")
            emit("- `c` = Show debug context")
            emit("- `r` = Rescan sessions")
            emit("- `q` = Quit")
            choice = input("> ").strip()

            if choice == "q":
                break
            if choice == "d":
                discover_all_controls(debug_sess)
                continue
            if choice == "c":
                print_debug_context(debug_sess, "Manual display")
                continue
            if choice == "r":
                engine = get_engine()
                all_sessions = scan_and_print(engine)
                debug_sess = rebind_debug_session(engine)
                if debug_sess:
                    print_debug_context(debug_sess, "After rescan")
                continue

            vkey_map = {"1": 5, "2": 6, "3": 7, "4": 8}
            label_map = {
                "1": "F5 Step Into",
                "2": "F6 Step Over",
                "3": "F7 Step Out",
                "4": "F8 Continue",
            }
            if choice not in vkey_map:
                emit("_Invalid input._")
                continue

            label = label_map[choice]
            section(f"Action - {label}")
            try:
                debug_sess.FindById("wnd[0]").SendVKey(vkey_map[choice])
                time.sleep(0.5)
                emit(f"Sent `{label}`.")
            except Exception as exc:
                emit(f"Send failed: `{exc}`")
                continue

            engine = get_engine()
            rebound = rebind_debug_session(engine)
            if rebound is None:
                emit("_Debug session closed. Execution may be complete._")
                scan_and_print(engine)
                break
            debug_sess = rebound
            print_debug_context(debug_sess, f"After {label}")
    finally:
        if log is not None:
            log.close()


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        emit()
        emit("_Interrupted by user._")
