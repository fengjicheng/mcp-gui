package sapgui

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"sap-gui-mcp/utils"
)

type GuiSessionInfo struct {
	comObj     *utils.ComLocator
	sessionRef *utils.ComLocator
}

func newGuiSessionInfoFromRef(ref *utils.ComLocator, sessionRef *utils.ComLocator) *GuiSessionInfo {
	if ref == nil {
		return nil
	}
	return &GuiSessionInfo{
		comObj:     ref,
		sessionRef: sessionRef,
	}
}

func (g *GuiSessionInfo) getProperty(name string) (interface{}, error) {
	if g == nil || g.comObj == nil {
		return nil, errors.New(utils.ErrComObjNil)
	}
	if g.sessionRef != nil && !isSessionInfoRoutingProperty(name) {
		busy, err := utils.GetBoolProperty(g.sessionRef, "Busy")
		if err != nil {
			return nil, fmt.Errorf("check SAP GUI session Busy: %w", err)
		}
		if busy {
			return nil, fmt.Errorf("sap gui session is busy")
		}
	}

	return utils.GetPropertyValue(g.comObj, name)
}

func isSessionInfoRoutingProperty(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "systemsessionid":
		return true
	default:
		return false
	}
}

func (g *GuiSessionInfo) ApplicationServer() string {
	res, err := g.getProperty("ApplicationServer")
	if err != nil {
		slog.Error("call Property ApplicationServer error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}
func (g *GuiSessionInfo) Client() string {
	res, err := g.getProperty("Client")
	if err != nil {
		slog.Error("call Property Client error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}
func (g *GuiSessionInfo) Codepage() int {
	res, err := g.getProperty("Codepage")
	if err != nil {
		slog.Error("call Property Codepage error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}
func (g *GuiSessionInfo) Flushes() int {
	res, err := g.getProperty("Flushes")
	if err != nil {
		slog.Error("call Property Flushes error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}

func (g *GuiSessionInfo) Group() string {
	res, err := g.getProperty("Group")
	if err != nil {
		slog.Error("call Property Group error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}

func (g *GuiSessionInfo) GuiCodepage() int {
	res, err := g.getProperty("GuiCodepage")
	if err != nil {
		slog.Error("call Property GuiCodepage error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}
func (g *GuiSessionInfo) I18NMode() byte {
	res, err := g.getProperty("I18NMode")
	if err != nil {
		slog.Error("call Property I18NMode  error")
	}
	val, ok := utils.VariantAs[byte](res)
	if ok {
		return val
	}
	return 0
}

func (g *GuiSessionInfo) InterpretationTime() int {
	res, err := g.getProperty("InterpretationTime")
	if err != nil {
		slog.Error("call Property InterpretationTime error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}

func (g *GuiSessionInfo) IsLowSpeedConnection() byte {
	res, err := g.getProperty("IsLowSpeedConnection")
	if err != nil {
		slog.Error("call Property IsLowSpeedConnection  error")
	}
	val, ok := utils.VariantAs[byte](res)
	if ok {
		return val
	}
	return 0
}

func (g *GuiSessionInfo) Language() string {
	res, err := g.getProperty("Language")
	if err != nil {
		slog.Error("call Property Language error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}
func (g *GuiSessionInfo) MessageServer() string {
	res, err := g.getProperty("MessageServer")
	if err != nil {
		slog.Error("call Property MessageServer error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}

func (g *GuiSessionInfo) Program() string {
	res, err := g.getProperty("Program")
	if err != nil {
		slog.Error("call Property Program error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}

func (g *GuiSessionInfo) ResponseTime() int {
	res, err := g.getProperty("ResponseTime")
	if err != nil {
		slog.Error("call Property ResponseTime error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}

func (g *GuiSessionInfo) RoundTrips() int {
	res, err := g.getProperty("RoundTrips")
	if err != nil {
		slog.Error("call Property RoundTrips error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}

// 屏幕号
func (g *GuiSessionInfo) ScreenNumber() int {
	res, err := g.getProperty("ScreenNumber")
	if err != nil {
		slog.Error("call Property ScreenNumber error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}

func (g *GuiSessionInfo) ScriptingModeReadOnly() byte {
	res, err := g.getProperty("ScriptingModeReadOnly")
	if err != nil {
		slog.Error("call Property ScriptingModeReadOnly  error")
	}
	val, ok := utils.VariantAs[byte](res)
	if ok {
		return val
	}
	return 0
}

func (g *GuiSessionInfo) ScriptingModeRecordingDisabled() byte {
	res, err := g.getProperty("ScriptingModeRecordingDisabled")
	if err != nil {
		slog.Error("call Property ScriptingModeRecordingDisabled  error")
	}
	val, ok := utils.VariantAs[byte](res)
	if ok {
		return val
	}
	return 0
}

// session 编号
func (g *GuiSessionInfo) SessionNumber() int {
	res, err := g.getProperty("SessionNumber")
	if err != nil {
		slog.Error("call Property SessionNumber  error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}
func (g *GuiSessionInfo) SystemName() string {
	res, err := g.getProperty("SystemName")
	if err != nil {
		slog.Error("call Property SystemName error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}
func (g *GuiSessionInfo) SystemNumber() int {
	res, err := g.getProperty("SystemNumber")
	if err != nil {
		slog.Error("call Property SystemNumber  error")
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}
func (g *GuiSessionInfo) SystemSessionId() string {
	res, err := g.getProperty("SystemSessionId")
	if err != nil {
		slog.Error("call Property SystemSessionId error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}

// 获取事务代码
func (g *GuiSessionInfo) Transaction() string {
	res, err := g.getProperty("Transaction")
	if err != nil {
		slog.Error("call Property Transaction error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}

// 是否启用SAP Fiori
func (g *GuiSessionInfo) UI_GUIDELINE() string {
	res, err := g.getProperty("UI_GUIDELINE")
	if err != nil {
		slog.Error("call Property UI_GUIDELINE error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}

// 用户
func (g *GuiSessionInfo) User() string {
	res, err := g.getProperty("User")
	if err != nil {
		slog.Error("call Property User  error")
	}
	val, ok := utils.VariantAs[string](res)
	if ok {
		return val
	}
	return ""
}

// Release 释放 COM 对象引用
func (g *GuiSessionInfo) Release() {
	g.comObj = nil
	g.sessionRef = nil
}
