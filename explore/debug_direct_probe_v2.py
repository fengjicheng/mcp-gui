"""
Read-only SAP GUI debugger session probe.

This script is a baseline for comparing Python COM enumeration with the Go MCP
worker. It only reads current SAP GUI state; it does not press buttons, send
VKeys, set OKCode, or change SAP state.
"""

from __future__ import annotations

import json
import argparse
import time
from typing import Any

import win32com.client


DEBUG_TITLE_MARKERS = ("debug", "debugger", "调试", "璋冭瘯", "鐠嬪啳鐦?")


def safe_text(value: Any) -> str:
    if value is None:
        return ""
    return str(value).strip()


def safe_get(obj: Any, name: str, default: Any = "") -> Any:
    try:
        return getattr(obj, name)
    except Exception as exc:
        return default if default != "" else f"<error: {exc}>"


def timed_get(obj: Any, name: str, default: Any = "") -> tuple[Any, int, str]:
    start = time.perf_counter()
    try:
        value = getattr(obj, name)
        return value, int((time.perf_counter() - start) * 1000), ""
    except Exception as exc:
        return default, int((time.perf_counter() - start) * 1000), str(exc)


def session_ref_from_indexes(connection_index: int, session_index: int) -> str:
    return f"con[{connection_index}]/ses[{session_index}]"


def session_ref_from_id(session_id: str) -> str:
    session_id = safe_text(session_id)
    marker = "/app/"
    if marker in session_id:
        return session_id.split(marker, 1)[1]
    if session_id.startswith("con["):
        return session_id
    return ""


def debugger_reason(item: dict[str, Any]) -> str:
    title = safe_text(item.get("title")).lower()
    if any(marker in title for marker in DEBUG_TITLE_MARKERS):
        return "window_title"

    active_window_text = safe_text(item.get("active_window_text")).lower()
    if any(marker in active_window_text for marker in DEBUG_TITLE_MARKERS):
        return "window_title"

    program = safe_text(item.get("program")).upper()
    if program == "RSTPDAMAIN" or "SAPLSTPDA" in program:
        return "debugger_program"

    transaction = safe_text(item.get("transaction")).upper()
    screen = safe_text(item.get("screen_number"))
    if transaction == "S000" and (screen == "100" or program == "RSTPDAMAIN"):
        return "debugger_transaction_screen"

    return ""


def get_engine() -> Any:
    sap_gui = win32com.client.GetObject("SAPGUI")
    return sap_gui.GetScriptingEngine


def read_session(connection_index: int, session_index: int, sess: Any, extended: bool) -> dict[str, Any]:
    item: dict[str, Any] = {
        "session_ref": session_ref_from_indexes(connection_index, session_index),
        "connection_index": connection_index,
        "session_index": session_index,
        "timings_ms": {},
        "errors": {},
    }

    busy, elapsed, err = timed_get(sess, "Busy", "")
    item["timings_ms"]["busy"] = elapsed
    if err:
        item["errors"]["busy"] = err
    item["busy"] = bool(busy) if isinstance(busy, bool) else busy

    if item["busy"] is True:
        item["hint"] = "Session is busy; skipped deep properties to match debug_direct_probe.py."
        return item

    session_id, elapsed, err = timed_get(sess, "Id", "")
    item["timings_ms"]["id"] = elapsed
    if err:
        item["errors"]["id"] = err
    item["id"] = safe_text(session_id)
    derived_ref = session_ref_from_id(item["id"])
    if derived_ref:
        item["session_ref"] = derived_ref

    info, elapsed, err = timed_get(sess, "Info", None)
    item["timings_ms"]["info"] = elapsed
    if err:
        item["errors"]["info"] = err
    if info is not None:
        for source_name, output_name in (
            ("Transaction", "transaction"),
            ("Program", "program"),
            ("ScreenNumber", "screen_number"),
            ("User", "user"),
            ("SystemName", "system"),
            ("Client", "client"),
        ):
            value, field_elapsed, field_err = timed_get(info, source_name, "")
            item["timings_ms"][output_name] = field_elapsed
            if field_err:
                item["errors"][output_name] = field_err
            item[output_name] = safe_text(value)

    active_window, elapsed, err = timed_get(sess, "ActiveWindow", None)
    item["timings_ms"]["active_window"] = elapsed
    if err:
        item["errors"]["active_window"] = err
    if active_window is not None:
        active_text, text_elapsed, text_err = timed_get(active_window, "Text", "")
        item["timings_ms"]["active_window_text"] = text_elapsed
        if text_err:
            item["errors"]["active_window_text"] = text_err
        item["active_window_text"] = safe_text(active_text)
        if item["active_window_text"]:
            item["title"] = item["active_window_text"]

        if extended:
            active_title, title_elapsed, title_err = timed_get(active_window, "Title", "")
            item["timings_ms"]["active_window_title"] = title_elapsed
            if title_err:
                item["errors"]["active_window_title"] = title_err
            item["active_window_title"] = safe_text(active_title)

            active_id, id_elapsed, id_err = timed_get(active_window, "Id", "")
            item["timings_ms"]["active_window_id"] = id_elapsed
            if id_err:
                item["errors"]["active_window_id"] = id_err
            item["active_window_id"] = safe_text(active_id)

    if extended:
        for source_name, output_name in (
            ("Title", "session_title"),
            ("WindowText", "window_text"),
            ("ProgressText", "progress_text"),
            ("TestToolMode", "test_tool_mode"),
        ):
            value, elapsed, err = timed_get(sess, source_name, "")
            item["timings_ms"][output_name] = elapsed
            if err:
                item["errors"][output_name] = err
            item[output_name] = safe_text(value)
            if output_name == "session_title" and item[output_name] and not item.get("title"):
                item["title"] = item[output_name]
            if output_name == "window_text" and item[output_name] and not item.get("title"):
                item["title"] = item[output_name]

    reason = debugger_reason(item)
    item["debugger_candidate"] = bool(reason)
    item["debugger_reason"] = reason
    if not item["errors"]:
        item.pop("errors", None)
    return item


def scan_sessions(engine: Any, extended: bool) -> list[dict[str, Any]]:
    sessions: list[dict[str, Any]] = []
    connection_count = engine.Connections.Count
    for ci in range(connection_count):
        conn = engine.Connections(ci)
        session_count = conn.Sessions.Count
        for si in range(session_count):
            sess = conn.Sessions(si)
            sessions.append(read_session(ci, si, sess, extended))
    return sessions


def main() -> None:
    parser = argparse.ArgumentParser(description="Read-only SAP GUI debugger session probe.")
    parser.add_argument(
        "--extended",
        action="store_true",
        help="Also read higher-risk supplementary window/session properties to isolate blocking fields.",
    )
    args = parser.parse_args()

    started = time.perf_counter()
    engine = get_engine()
    sessions = scan_sessions(engine, args.extended)
    debugger_sessions = [item for item in sessions if item.get("debugger_candidate")]
    output = {
        "success": True,
        "mode": "extended" if args.extended else "baseline",
        "elapsed_ms": int((time.perf_counter() - started) * 1000),
        "session_count": len(sessions),
        "debugger_session_count": len(debugger_sessions),
        "debugger_sessions": debugger_sessions,
        "sessions": sessions,
    }
    print(json.dumps(output, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
