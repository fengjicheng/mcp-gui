//go:build windows

package handle

import (
	"fmt"
	"strings"

	"sap-gui-mcp/sapgui"
)

type debuggerRequestContext struct {
	Session     *sapgui.GuiSession
	Window      *sapgui.GuiFrameWindow
	SessionID   string
	WindowID    string
	WindowTitle string
}

func openDebuggerRequestContext(req pipeWorkerRequest) (*debuggerRequestContext, error) {
	session, sessionID, err := workerServerSession(req)
	if err != nil {
		return nil, fmt.Errorf("resolve debugger session: %w", err)
	}

	window, windowInfo, err := activeWindowViaSapgui(session)
	if err != nil {
		session.Release()
		return nil, fmt.Errorf("read debugger active window: %w", err)
	}

	ctx := &debuggerRequestContext{
		Session:     session,
		Window:      window,
		SessionID:   sessionID,
		WindowID:    debuggerMapString(windowInfo, "id"),
		WindowTitle: debuggerMapString(windowInfo, "title"),
	}
	if !isDebuggerWindowTitle(ctx.WindowTitle) {
		ctx.Close()
		return nil, &debuggerContextError{
			Code:      "debugger_not_verified",
			WaitState: "debugger_not_verified",
			Message:   "active window is not an observable ABAP Debugger",
			Data: map[string]interface{}{
				"window_id":    ctx.WindowID,
				"window_title": ctx.WindowTitle,
			},
		}
	}
	return ctx, nil
}

func (c *debuggerRequestContext) Close() {
	if c == nil {
		return
	}
	if c.Window != nil {
		c.Window.Release()
		c.Window = nil
	}
	if c.Session != nil {
		c.Session.Release()
		c.Session = nil
	}
}

func (c *debuggerRequestContext) findNamedText(name string) (*sapgui.GuiComponent, error) {
	if c == nil || c.Window == nil {
		return nil, fmt.Errorf("debugger request context is closed")
	}
	component, err := c.Window.FindByName(strings.TrimSpace(name), "GuiTextField")
	if err != nil {
		return nil, fmt.Errorf("find %s: %w", name, err)
	}
	if component == nil {
		return nil, fmt.Errorf("find %s: component not found", name)
	}
	return component, nil
}

func (c *debuggerRequestContext) readNamedText(name string) (string, error) {
	component, err := c.findNamedText(name)
	if err != nil {
		return "", err
	}
	defer component.Release()
	visual := sapgui.NewGuiVComponentFromComponent(component)
	return visual.Text()
}
