package sapgui

import "fmt"

// GuiEventType 定义了 SAP GUI 的事件类型
type GuiEventType int

const (
	SapDefaultEvent                   GuiEventType = 0    // Default
	SapSessionStartRequestEvent       GuiEventType = 514  // SessionStartRequest
	SapSessionEndRequestEvent         GuiEventType = 515  // SessionEndRequest
	SapSessionErrorEvent              GuiEventType = 516  // SessionError
	SapCustomDataChangedEvent         GuiEventType = 1280 // CustomDataChanged
	SapHitSelectEvent                 GuiEventType = 1281 // Hit
	SapContextMenuEvent               GuiEventType = 1282 // ContextMenu
	SapSessionDestroyEvent            GuiEventType = 1283 // SessionDestroy
	SapSessionAutoFCodeEvent          GuiEventType = 1284 // SessionAutoFCode
	SapSessionActivatedEvent          GuiEventType = 1285 // SessionActivated
	SapSessionFocusChangedEvent       GuiEventType = 1286 // SessionFocusChanged
	SapSessionHistoryOpenedEvent      GuiEventType = 1287 // SessionHistoryOpened
	SapSessionProgressIndicatorEvent  GuiEventType = 1288 // ProgressIndicatorOpened
	SapSessionAbapScriptingEvent      GuiEventType = 1289 // AbapScriptingEvent
	SapApplicationCreateSessionEvent  GuiEventType = 2002 // ApplicationCreateSession
	SapApplicationDestroySessionEvent GuiEventType = 2003 // ApplicationDestroySession
	SapApplicationErrorEvent          GuiEventType = 2004 // ApplicationErrorEvent
	SapApplicationIgnoreSessionEvent  GuiEventType = 2005 // ApplicationIgnoreSession
)

// String 返回事件的描述性名称
func (e GuiEventType) String() string {
	switch e {
	case SapDefaultEvent:
		return "Default"
	case SapSessionStartRequestEvent:
		return "SessionStartRequest"
	case SapSessionEndRequestEvent:
		return "SessionEndRequest"
	case SapSessionErrorEvent:
		return "SessionError"
	case SapCustomDataChangedEvent:
		return "CustomDataChanged"
	case SapHitSelectEvent:
		return "Hit"
	case SapContextMenuEvent:
		return "ContextMenu"
	case SapSessionDestroyEvent:
		return "SessionDestroy"
	case SapSessionAutoFCodeEvent:
		return "SessionAutoFCode"
	case SapSessionActivatedEvent:
		return "SessionActivated"
	case SapSessionFocusChangedEvent:
		return "SessionFocusChanged"
	case SapSessionHistoryOpenedEvent:
		return "SessionHistoryOpened"
	case SapSessionProgressIndicatorEvent:
		return "ProgressIndicatorOpened"
	case SapSessionAbapScriptingEvent:
		return "AbapScriptingEvent"
	case SapApplicationCreateSessionEvent:
		return "ApplicationCreateSession"
	case SapApplicationDestroySessionEvent:
		return "ApplicationDestroySession"
	case SapApplicationErrorEvent:
		return "ApplicationErrorEvent"
	case SapApplicationIgnoreSessionEvent:
		return "ApplicationIgnoreSession"
	default:
		return fmt.Sprintf("UnknownEvent(%d)", e)
	}
}
