package main

import (
	"fmt"
	"time"

	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

func login(app *sapgui.GuiApplication, connStr, client, user, password, lang string) (*sapgui.GuiSession, error) {
	var (
		conn *sapgui.GuiConnection
		err  error
	)
	if utils.IsSAPConnectionStringValid(connStr) {
		conn, err = app.OpenConnectionByConnectionString(connStr, true, true)
	} else {
		conn, err = app.OpenConnection(connStr, true, true)
	}
	if err != nil {
		return nil, err
	}

	time.Sleep(time.Second)
	sessions, err := conn.Sessions()
	if err != nil {
		return nil, err
	}
	defer sessions.Release()
	sessionCount, err := sessions.Count()
	if err != nil {
		return nil, fmt.Errorf("count connection sessions: %w", err)
	}
	if sessionCount == 0 {
		return nil, fmt.Errorf("connection opened but no session is available")
	}
	sessionObj, err := sessions.ElementAt(0)
	if err != nil {
		return nil, err
	}

	session := &sapgui.GuiSession{
		GuiContainer: sapgui.GuiContainer{
			GuiComponent: *sessionObj,
		},
	}
	if err := session.SetField("wnd[0]/usr/txtRSYST-MANDT", client); err != nil {
		return nil, err
	}
	if err := session.SetField("wnd[0]/usr/txtRSYST-BNAME", user); err != nil {
		return nil, err
	}
	if err := session.SetField("wnd[0]/usr/pwdRSYST-BCODE", password); err != nil {
		return nil, err
	}
	if err := session.SetField("wnd[0]/usr/txtRSYST-LANGU", lang); err != nil {
		return nil, err
	}
	if err := session.SendVKey("wnd[0]", 0); err != nil {
		return nil, err
	}
	return session, nil
}
