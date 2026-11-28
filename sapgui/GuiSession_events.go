package sapgui

import (
	"sap-gui-mcp/utils"

	"github.com/go-ole/go-ole"
)

// AdviseEvents subscribes to the documented GuiSession outgoing events. The
// handler runs synchronously on the ComManager STA thread and must not re-enter
// SAP GUI or retain borrowed callback arguments.
func (s *GuiSession) AdviseEvents(handler EventHandler) (uint32, error) {
	mgr := utils.GetComManager()
	return mgr.ReplaceSTAEventSinkForLocator(s.comObj, func(session *ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error) {
		sink := NewGuiEventSink(handler)
		cookie, cp, err := sink.AdviseOn(session)
		return sink, cp, cookie, err
	})
}

// UnadviseEvents disconnects the active STA event subscription.
func (s *GuiSession) UnadviseEvents(cookie uint32) error {
	_ = cookie
	return utils.GetComManager().ClearSTAEventSink()
}
