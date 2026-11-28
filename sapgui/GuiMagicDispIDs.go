package sapgui

import "fmt"

type GuiMagicDispID struct {
	Member     string
	Value      int32
	BaseObject string
	Name       string
}

func (d GuiMagicDispID) String() string {
	return fmt.Sprintf(
		"%s (%d) | %s.%s",
		d.Member,
		d.Value,
		d.BaseObject,
		d.Name,
	)
}

var GuiMagicDispIDs = []GuiMagicDispID{
	{"GuiDispIDBTPress", 32200, "GuiButton", "Press"},
	{"GuiDispIDButtonEmphasized", 34402, "GuiButton", "Emphasized"},
	{"GuiDispIDCBChecked", 32011, "GuiCheckBox", "Checked"},
	{"GuiDispIDCBCurListBoxEntry", 32305, "GuiComboBox", "CurListBoxEntry"},
	{"GuiDispIDCBEntries", 32302, "GuiComboBox", "Entries"},
	{"GuiDispIDCBEntryKey", 33800, "GuiComboBoxEntry", "Key"},
	{"GuiDispIDCBEntryPos", 33802, "GuiComboBoxEntry", "Pos"},
	{"GuiDispIDCBEntryValue", 33801, "GuiComboBoxEntry", "Value"},
	{"GuiDispIDCBIsListBoxActive", 32304, "GuiComboBox", "IsListBoxActive"},
	{"GuiDispIDCBKey", 32300, "GuiComboBox", "Key"},
	{"GuiDispIDCBKeySpace", 32303, "GuiComboBox", "SetKeySpace"},
	{"GuiDispIDCBShowKey", 32306, "GuiComboBox", "ShowKey"},
	{"GuiDispIDCBValue", 32301, "GuiComboBox", "Value"},
	{"GuiDispIDCollAdd", 33103, "GuiConnection", "Add"},
	{"GuiDispIDCollCount", 33100, "GuiConnection", "Count"},
	{"GuiDispIDCollElAt", 33102, "GuiConnection", "ElementAt"},
	{"GuiDispIDCollLength", 33101, "GuiConnection", "Length"},
	{"GuiDispIDConConnString", 33003, "GuiConnection", "ConnectionString"},
	{"GuiDispIDConDescription", 33002, "GuiConnection", "Description"},
	{"GuiDispIDConDisabled", 33001, "GuiConnection", "DisabledByServer"},
	{"GuiDispIDConnClose", 32831, "GuiConnection", "CloseConnection"},
	{"GuiDispIDConSessions", 33000, "GuiConnection", "Sessions"},
	{"GuiDispIDCTFindAllByName", 32035, "GuiVContainer", "FindAllByName"},
	{"GuiDispIDCTFindAllByNameEx", 32036, "GuiContainer", "FindAllByNameEx"},
	{"GuiDispIDCTFindById", 32029, "GuiContainer", "FindById"},
	{"GuiDispIDCTFindByLabel", 32027, "GuiUserArea", "FindByLabel"},
	{"GuiDispIDCTFindByName", 32026, "GuiVContainer / GuiUserArea", "FindByName"},
	{"GuiDispIDCTFindByNameEx", 32034, "GuiVContainer", "FindByNameEx"},
	{"GuiDispIDDockerIsVertical", 34301, "GuiDockShell", "DockerIsVertical"},
	{"GuiDispIDDockerPixelSize", 34300, "GuiDockShell", "DockerPixelSize"},
	{"GuiDispIDEngAddHist", 32913, "GuiApplication", "AddHistoryEntry"},
	{"GuiDispIDEngButtonB", 32903, "GuiApplication", "ButtonbarVisible"},
	{"GuiDispIDEngCon", 32900, "GuiApplication", "Connections"},
	{"GuiDispIDEngConnErr", 32924, "GuiApplication", "ConnectionErrorText"},
	{"GuiDispIDEngCrColl", 32911, "GuiApplication", "CreateGuiCollection"},
	{"GuiDispIDEngDropHist", 32914, "GuiApplication", "DropHistory"},
	{"GuiDispIDEngHistEnabled", 32916, "GuiApplication", "HistoryEnabled"},
	{"GuiDispIDEngIgnore", 32908, "GuiApplication", "Ignore"},
	{"GuiDispIDEngInplace", 32907, "GuiApplication", "Inplace"},
	{"GuiDispIDEngMajor", 32909, "GuiApplication", "MajorVersion"},
	{"GuiDispIDEngMinor", 32910, "GuiApplication", "MinorVersion"},
	{"GuiDispIDEngNoSysMsg", 32925, "GuiApplication", "AllowSystemMessages"},
	{"GuiDispIDEngOpenCon", 32905, "GuiApplication", "OpentConnection"},
	{"GuiDispIDEngOpenConEx", 32918, "GuiApplication", "OpenConnectionByConnectionString"},
	{"GuiDispIDEngPatchlevel", 32919, "GuiApplication", "PatchLevel"},
	{"GuiDispIDEngRegister", 32921, "GuiApplication", "RegisterROT"},
	{"GuiDispIDEngRevision", 32920, "GuiApplication", "Revision"},
	{"GuiDispIDEngRevoke", 32923, "GuiApplication", "RevokeROT"},
	{"GuiDispIDEngStatusB", 32902, "GuiApplication", "StatusbarVisible"},
	{"GuiDispIDEngTheme", 32912, "GuiApplication", "NewVisualDesign"},
	{"GuiDispIDEngTitleB", 32904, "GuiApplication", "TitlebarVisible"},
	{"GuiDispIDEngToolB", 32901, "GuiApplication", "ToolbarVisible"},
	{"GuiDispIDEngUtils", 32917, "GuiApplication", "Utils"},
	{"GuiDispIDGActiveSession", 32049, "GuiApplication", "ActiveSession"},
	{"GuiDispIDGCAccDescription", 33703, "GuiShell", "AccDescription"},
	{"GuiDispIDGCAccLabelCol", 32043, "GuiVComponent", "AccLabelCollection"},
	{"GuiDispIDGCAccText", 32044, "GuiVComponent", "AccText"},
	{"GuiDispIDGCAccTextOnReq", 32045, "GuiVComponent", "AccTextOnRequest"},
	{"GuiDispIDGCAccTooltip", 32042, "GuiVComponent", "AccTooltip"},
	{"GuiDispIDGCChangeable", 32009, "GuiVComponent", "Changeable"},
	{"GuiDispIDGCCharHeight", 32073, "GuiCheckBox and various others", "CharHeight"},
	{"GuiDispIDGCCharLeft", 32070, "GuiCheckBox and various others", "CharLeft"},
	{"GuiDispIDGCCharTop", 32071, "GuiCheckBox and various others", "CharTop"},
	{"GuiDispIDGCCharWidth", 32072, "GuiCheckBox and various others", "CharWidth"},
	{"GuiDispIDGCChildren", 32019, "GuiContainer", "Children"},
	{"GuiDispIDGCColorIndex", 32058, "GuiCheckBox", "ColorIndex"},
	{"GuiDispIDGCColorIntensified", 32059, "GuiCheckBox", "ColorIntensified"},
	{"GuiDispIDGCColorInverse", 32060, "GuiCheckBox", "ColorInverse"},
	{"GuiDispIDGCCtxMnu", 33701, "", "CurrentContextMenu"},
	{"GuiDispIDGCDefaultTooltip", 32069, "GuiVComponent", "DefaultTooltip"},
	{"GuiDispIDGCDisplayedText", 32074, "GuiTextField / GuiLabel", "DisplayedText"},
	{"GuiDispIDGCDragDrop", 33706, "GuiShell", "DragDropSupported"},
	{"GuiDispIDGCDumpState", 31194, "GuiVComponent", "Dump State"},
	{"GuiDispIDGCFlushing", 33704, "GuiCheckBox / GuiComboBox / GuiRadioButton", "Flushing"},
	{"GuiDispIDGCHeight", 32006, "GuiVComponent", "Hight"},
	{"GuiDispIDGCHwnd", 33702, "GuiShell", "Handle"},
	{"GuiDispIDGCIcon", 32037, "GuiVComponent", "IconName"},
	{"GuiDispIDGCId", 32025, "GuiComponent", "Id"},
	{"GuiDispIDGCIsContainer", 32033, "GuiComponent", "ContainerType"},
	{"GuiDispIDGCIsHotspot", 32051, "GuiTextField", "IsHotspot"},
	{"GuiDispIDGCIsList", 32052, "GuiCheckBox", "IsListElement"},
	{"GuiDispIDGCIsStepLoop", 32062, "GuiSimpleContainer", "IsStepLoop"},
	{"GuiDispIDGCIsStepLoopInTableStructure", 32078, "GuiSimpleContainer", "IsStepLoopInTableStructure"},
	{"GuiDispIDGCIsSymbolFont", 32061, "GuiVComponen", "IsSymbolFont"},
	{"GuiDispIDGCLeft", 32003, "GuiVComponent", "Left"},
	{"GuiDispIDGCLeftLabel", 32040, "GuiCheckBox", "LeftLable"},
	{"GuiDispIDGCLoopCurrentCol", 32065, "GuiSimpleContainer", "LoopCurrentCol"},
	{"GuiDispIDGCLoopCurrentColCount", 32077, "GuiSimpleContainer", "LoopCurrentColCount"},
	{"GuiDispIDGCLoopCurrentRow", 32066, "GuiSimpleContaine", "LoopCurrentRow"},
	{"GuiDispIDGCLoopHeight", 32064, "GuiSimpleContainer", "LoopRowCount"},
	{"GuiDispIDGCLoopWidth", 32063, "GuiSimpleContainer", "LoopColCount"},
	{"GuiDispIDGCModified", 32030, "GuiVComponent", "Modified"},
	{"GuiDispIDGCName", 32001, "GuiComponent", "Name"},
	{"GuiDispIDGCOcxEvents", 33705, "GuiShell", "OcxEvents"},
	{"GuiDispIDGCParent", 32038, "GuiComponent", "Parent"},
	{"GuiDispIDGCParentFrame", 32050, "GuiVComponent", "ParentFrame"},
	{"GuiDispIDGCRightLabel", 32041, "GuiCheckBox", "RightLabel"},
	{"GuiDispIDGCRowText", 32053, "GuiCheckBox", "RowText"},
	{"GuiDispIDGCScreenLeft", 32046, "GuiVComponent", "ScreenLeft"},
	{"GuiDispIDGCScreenTop", 32047, "GuiVComponent", "ScreenTop"},
	{"GuiDispIDGCSetFocus", 32024, "GuiVComponent", "SetFocus"},
	{"GuiDispIDGCShowContextMenu", 32068, "GuiVComponent", "ShowContextMenu"},
	{"GuiDispIDGCSubType", 33700, "GuiShell", "SubType"},
	{"GuiDispIDGCText", 32000, "GuiVComponent", "Text"},
	{"GuiDispIDGCTitle", 32048, "GuiVComponent", "Title"},
	{"GuiDispIDGCTooltip", 32008, "GuiVComponent", "Tooltip"},
	{"GuiDispIDGCTop", 32004, "GuiVComponent", "Top"},
	{"GuiDispIDGCType", 32015, "GuiComponent", "Type"},
	{"GuiDispIDGCTypeAsNum", 32032, "GuiComponent", "TypeAsNumber"},
	{"GuiDispIDGCVisualize", 32039, "GuiVComponent", "Visualize"},
	{"GuiDispIDGCWidth", 32005, "GuiVComponent", "Width"},
	{"GuiDispIDGetAbsoluteRow", 33407, "GuiTableControl", "GetAbsoluteRow"},
	{"GuiDispIDGMSelect", 33300, "GuiMenu", "Select"},
	{"GuiDispIDGMWFocusedButton", 32433, "GuiMessageWindow", "FocusedButton"},
	{"GuiDispIDGMWHelpButtonHelpText", 32440, "OKButtonHelpText", "HelpButtonHelpText"},
	{"GuiDispIDGMWHelpButtonText", 32435, "GuiMessageWindow", "HelpButtonText"},
	{"GuiDispIDGMWMessageText", 32437, "GuiMessageWindow", "MessageText"},
	{"GuiDispIDGMWMessageType", 32436, "GuiMessageWindow", "MessageTyp"},
	{"GuiDispIDGMWOKButtonHelpText", 32439, "GuiMessageWindow", "OKButtonHelpText"},
	{"GuiDispIDGMWOKButtonText", 32434, "GuiMessageWindow", "OkButtonText"},
	{"GuiDispIDGMWVisible", 32438, "GuiMessageWindow", "Visible"},
	{"GuiDispIDGUHorizontalScrollbar", 32600, "GuiUserArea", "HorizontalScrollbar"},
	{"GuiDispIDGUListNav", 32605, "GuiUserArea", "ListNavigate"},
	{"GuiDispIDGUOTFPreview", 32606, "GuiUserArea", "IsOTFPreview"},
	{"GuiDispIDGUVerticalScrollbar", 32601, "GuiUserArea", "VerticalScrollbar"},
	{"GuiDispIDGWButtonB", 32425, "GuiMainWindow", "ButtonVisible"},
	{"GuiDispIDGWClose", 32414, "GuiFrameWindow", "Close"},
	{"GuiDispIDGWCompBitmap", 32443, "GuiFrameWindow", "CompBitmap"},
	{"GuiDispIDGWGuiFocus", 32422, "GuiFrameWindow", "GuiFocus"},
	{"GuiDispIDGWHandle", 32420, "GuiFrameWindow", "Handle"},
	{"GuiDispIDGWHardCopy", 32415, "GuiFrameWindow", "HardCopy"},
	{"GuiDispIDGWHardCopyMem", 32441, "GuiFrameWindow", "HardCopyToMemory"},
	{"GuiDispIDGWIconic", 32400, "GuiFrameWindow", "Iconic"},
	{"GuiDispIDGWIconify", 32408, "GuiFrameWindow", "Iconify"},
	{"GuiDispIDGWIsPopupDialog", 32427, "GuiModalWindow", "IsPopupDialog"},
	{"GuiDispIDGWJumpBackward", 32432, "GuiFrameWindow", "JumpBackward"},
	{"GuiDispIDGWJumpForward", 32431, "GuiFrameWindow", "JumpForward"},
	{"GuiDispIDGWMaximize", 32410, "GuiFrameWindow", "Maximize"},
	{"GuiDispIDGWPopupDialogText", 32428, "GuiModalWindow", "PopupDialogText"},
	{"GuiDispIDGWRestore", 32409, "GuiFrameWindow", "Restore"},
	{"GuiDispIDGWSpyMode", 32413, "GuiFrameWindow", "ElementVisualizationMode"},
	{"GuiDispIDGWStatusB", 32424, "GuiMainWindow", "StatusbarVisible"},
	{"GuiDispIDGWSysFocus", 32421, "GuiFrameWindow", "SystemFocus"},
	{"GuiDispIDGWTabBackward", 32430, "GuiFrameWindow", "TabBackward"},
	{"GuiDispIDGWTabForward", 32429, "GuiFrameWindow", "TabForward"},
	{"GuiDispIDGWTitleB", 32426, "GuiMainWindow", "TitlebarVisible"},
	{"GuiDispIDGWToolB", 32423, "GuiMainWindow", "ToolbarVisible"},
	{"GuiDispIDGWVKAllowed", 32412, "GuiFrameWindow", "IsKeyAllowed"},
	{"GuiDispIDGWWPHeight", 32417, "GuiFrameWindow", "WorkingPaneHeight"},
	{"GuiDispIDGWWPMsgBox", 32419, "GuiFrameWindow", "ShowMessageBox"},
	{"GuiDispIDGWWPResize", 32418, "GuiMainWindow", "ResizeWorkingPane"},
	{"GuiDispIDGWWPResizeEx", 32442, "GuiMainWindow", "ResizeWorkingPaneEx"},
	{"GuiDispIDGWWPWidth", 32416, "GuiFrameWindow", "WorkingPaneWidth"},
	{"GuiDispIDIsListBoxActive", 32840, "GuiSession", "IsListBoxActive"},
	{"GuiDispIDLCursor", 32022, "GuiLabel", "CaretPosition"},
	{"GuiDispIDLHighlighted", 32100, "GuiLabel", "Highlighted"},
	{"GuiDispIDLIsLeftLabel", 32101, "GuiLabel", "IsLeftLabel"},
	{"GuiDispIDLIsRightLabel", 32102, "GuiLabel", "IsRightLabel"},
	{"GuiDispIDListBoxCurrEntry", 32849, "GuiSession", "ListBoxCurrEntry"},
	{"GuiDispIDListBoxCurrEntryHeight", 32848, "GuiSession", "ListBoxCurrEntryHeight"},
	{"GuiDispIDListBoxCurrEntryLeft", 32846, "GuiSession", "ListBoxCurrEntryLeft"},
	{"GuiDispIDListBoxCurrEntryTop", 32845, "GuiSession", "ListBoxCurrEntryTop"},
	{"GuiDispIDListBoxCurrEntryWidth", 32847, "GuiSession", "ListBoxCurrEntryWidth"},
	{"GuiDispIDListBoxHeight", 32844, "GuiSession", "ListBoxHeight"},
	{"GuiDispIDListBoxLeft", 32842, "GuiSession", "ListBoxLeft"},
	{"GuiDispIDListBoxTop", 32841, "GuiSession", "ListBoxTop"},
	{"GuiDispIDListBoxWidth", 32843, "GuiSession", "ListBoxWidth"},
	{"GuiDispIDLListProperty", 32103, "GuiSimpleContainer", "GetListProperty"},
	{"GuiDispIDLMaxLength", 32012, "GuiTextField", "MaxLength"},
	{"GuiDispIDLNumerical", 32013, "GuiTextFieldl", "Numerical"},
	{"GuiDispIDLSimpleListProperty", 32104, "GuiSimpleContainer", "GetListPropertyNonRec"},
	{"GuiDispIDMsgAsPopup", 34004, "GuiStatusbar", "MessageAsPopup"},
	{"GuiDispIDMsgHasLongText", 34005, "GuiStatusbar", "MessageHasLongText"},
	{"GuiDispIDMsgId", 34001, "GuiStatusbar", "MessageId"},
	{"GuiDispIDMsgNumber", 34002, "GuiStatusbar", "MessageNumber"},
	{"GuiDispIDMsgPar", 34003, "GuiStatusbar", "MessageParameter"},
	{"GuiDispIDMsgType", 34000, "GuiStatusbar", "MessageType"},
	{"GuiDispIDOcxCallbackChange", 200889, "", ""},
	{"GuiDispIDOcxControl", 271062, "", "Control"},
	{"GuiDispIDOcxIsReadOnlyCall", 31191, "", "Can be called to check if this OCX method/property is readonly"},
	{"GuiDispIDOKF1", 32351, "GuiOkCodeField", "PressF1"},
	{"GuiDispIDOKOpened", 32350, "GuiOkCodeField", "Opened"},
	{"GuiDispIDRBGroupColl", 32504, "GuiRadioButton", "GroupMembers"},
	{"GuiDispIDRBGroupCount", 32502, "GuiRadioButton", "GroupCount"},
	{"GuiDispIDRBGroupPos", 32503, "GuiRadioButton", "GrouPos"},
	{"GuiDispIDRBSelect", 32501, "GuiRadioButton", "Select"},
	{"GuiDispIDRBSelected", 32500, "GuiRadioButton", "Selected"},
	{"GuiDispIDSBDblClick", 32750, "GuiStatusbar", "DoubleClick"},
	{"GuiDispIDSBServiceReq", 32751, "GuiStatusbar", "ServiceRequestClick"},
	{"GuiDispIDSBSuppMessage", 32752, "GuiStatusbar", "CreateSupportMessageClick"},
	{"GuiDispIDScrollMax", 33904, "GuiScrollbar", "Maximum"},
	{"GuiDispIDScrollMin", 33905, "GuiScrollbar", "Minimum"},
	{"GuiDispIDScrollPage", 33903, "GuiScrollbar", "PageSize"},
	{"GuiDispIDScrollPos", 33902, "GuiScrollbar", "Position"},
	{"GuiDispIDScrollRange", 33900, "GuiScrollbar", "Range"},
	{"GuiDispIDSesActivWin", 32800, "GuiSession", "ActiveWindow"},
	{"GuiDispIDSesBusy", 32803, "GuiSession", "Busy"},
	{"GuiDispIDSesClearErrorList", 32825, "GuiSession", "ClearErrorList"},
	{"GuiDispIDSesClose", 32811, "GuiConnection", "CloseSession"},
	{"GuiDispIDSesCmd", 32805, "GuiSession", "SendCommand"},
	{"GuiDispIDSesCmdAsync", 32806, "GuiSession", "SendCommandAsync"},
	{"GuiDispIDSesCreate", 32812, "GuiSession", "CreateSession"},
	{"GuiDispIDSesEnableAccSymbols", 32830, "GuiSession", "AccSymbolReplacement"},
	{"GuiDispIDSesEnableAccTabChain", 32829, "GuiSession", "AccEnhancedTabChain"},
	{"GuiDispIDSesEnableJaws", 32828, "GuiSession", "EnableJawsEvents"},
	{"GuiDispIDSesEndT", 32810, "GuiSession", "EndTransaction"},
	{"GuiDispIDSesErrorList", 32824, "GuiSession", "ErrorList"},
	{"GuiDispIDSesFindByPos", 32818, "GuiSession", "FindByPosition"},
	{"GuiDispIDSesGetObjectTree", 32835, "GuiSession", "GetObjectTree"},
	{"GuiDispIDSesIconDesc", 33525, "GuiSession", "GetIconResourceName"},
	{"GuiDispIDSesInfo", 32802, "GuiSession", "Info"},
	{"GuiDispIDSesInfoAppSr", 33508, "GuiSessionInfo", "ApplicationServer"},
	{"GuiDispIDSesInfoCl", 33509, "GuiSessionInfo", "Client"},
	{"GuiDispIDSesInfoCP", 33512, "GuiSessionInfo", "Codepage"},
	{"GuiDispIDSesInfoDisRec", 33521, "GuiSessionInfo", "ScriptingModeRecordingDisabled"},
	{"GuiDispIDSesInfoDynp", 33506, "GuiSessionInfo", "ScreenNumber"},
	{"GuiDispIDSesInfoFlush", 33503, "GuiSessionInfo", "Flushes"},
	{"GuiDispIDSesInfoForceNot", 33522, "GuiSessionInfo", "ScriptingModeForceNotification"},
	{"GuiDispIDSesInfoGrpN", 33515, "GuiSessionInfo", "Group"},
	{"GuiDispIDSesInfoGuiCP", 33523, "GuiSessionInfo", "GuiCodepage"},
	{"GuiDispIDSesInfoI18N", 33524, "GuiSessionInfo", "I18NMode"},
	{"GuiDispIDSesInfoITime", 33501, "GuiSessionInfo", "IntepretationTime"},
	{"GuiDispIDSesInfoLang", 33511, "GuiSessionInfo", "Language"},
	{"GuiDispIDSesInfoModeNo", 33517, "GuiSessionInfo", "SessionNumber"},
	{"GuiDispIDSesInfoMsgSrv", 33513, "GuiSessionInfo", "MessageServer"},
	{"GuiDispIDSesInfoProg", 33505, "GuiSessionInfo", "Program"},
	{"GuiDispIDSesInfoReadOnly", 33520, "GuiSessionInfo", "ScriptingModeReadOnly"},
	{"GuiDispIDSesInfoRound", 33504, "GuiSessionInfo", "RoundTrips"},
	{"GuiDispIDSesInfoRTime", 33500, "GuiSessionInfo", "ResponseTime"},
	{"GuiDispIDSesInfoSesCtx", 33518, "GuiSessionInfo", "SystemSessionId"},
	{"GuiDispIDSesInfoSysN", 33507, "GuiSessionInfo", "SystemName"},
	{"GuiDispIDSesInfoSysNo", 33516, "GuiSessionInfo", "SystemNumber"},
	{"GuiDispIDSesInfoTrans", 33502, "GuiSessionInfo", "Transaction"},
	{"GuiDispIDSesInfoUI", 33528, "GuiSessionInfo", "UI_GUIDELINE"},
	{"GuiDispIDSesInfoUser", 33510, "GuiSessionInfo", "User"},
	{"GuiDispIDSesInfoWAN", 33519, "GuiSessionInfo", "IsLowSpeedConnection"},
	{"GuiDispIDSesIsActive", 32819, "GuiSession", "IsActive"},
	{"GuiDispIDSesLockSessionUI", 32826, "GuiSession", "LockSessionUI"},
	{"GuiDispIDSesPPPSyId", 32821, "GuiSession", "PassportPreSystemId"},
	{"GuiDispIDSesPPSyId", 32822, "GuiSession", "PassportSystemId"},
	{"GuiDispIDSesPPTaId", 32820, "GuiSession", "PassportTransactionId"},
	{"GuiDispIDSesProgressPercent", 32832, "GuiSession", "ProgressPercent"},
	{"GuiDispIDSesProgressText", 32833, "GuiSession", "ProgressText"},
	{"GuiDispIDSesRecFile", 32814, "GuiSession", "RecordFile"},
	{"GuiDispIDSesRecord", 32804, "GuiSession", "Record"},
	{"GuiDispIDSesSaveAsUnicode", 32823, "GuiSession", "SaveAsUnicode"},
	{"GuiDispIDSesShowKeys", 33527, "GuiSession", "ShowDropdownKeys"},
	{"GuiDispIDSesStartT", 32809, "GuiSession", "StartTransaction"},
	{"GuiDispIDSesStdNumFmt", 33526, "GuiSession", "AsStdNumberFormat"},
	{"GuiDispIDSesSuppressBackendPopups", 32834, "GuiSession", "SuppressBackendPopups"},
	{"GuiDispIDSesTestTool", 32813, "GuiSession", "TestToolMode"},
	{"GuiDispIDSesUnlockSessionUI", 32827, "GuiSession", "UnlockSessionUI"},
	{"GuiDispIDSesVKey", 32808, "GuiFrameWindow", "SendVKey"},
	{"GuiDispIDSesVKeyDesc", 32817, "GuiSession", "GetVKeyDescription"},
	{"GuiDispIDSHSelCtxtMenIt", 34100, "GuiShell", "SelectContextMenuItem"},
	{"GuiDispIDSHSelCtxtMenItPos", 34102, "GuiShell", "SelectContextMenuItemByPosition"},
	{"GuiDispIDSHSelCtxtMenItTxt", 34101, "GuiShell", "SelectContextMenuItemByText"},
	{"GuiDispIDSplitterIsVertical", 34400, "GuiSplit / GuiSplitterContainer", "IsVertical"},
	{"GuiDispIDSplitterSashPosition", 34401, "GuiSplitterContainer", "SashPosition"},
	{"GuiDispIDTableColFixed", 33421, "GuiTableControl", "Fixed"},
	{"GuiDispIDTableColSelected", 33422, "GuiTableControl", "Selected"},
	{"GuiDispIDTableColSelectMode", 33401, "GuiTableControl", "ColSelectMode"},
	{"GuiDispIDTableColTitle", 33420, "GuiTableControl", "Title"},
	{"GuiDispIDTableColumns", 33402, "GuiTableControl", "Columns"},
	{"GuiDispIDTableConfigureLayout", 33406, "GuiTableControl", "ConfigureLayout"},
	{"GuiDispIDTableCurrentCol", 33410, "GuiTableControl", "CurrentCol"},
	{"GuiDispIDTableCurrentRow", 33411, "GuiTableControl", "CurrentRow"},
	{"GuiDispIDTableDeselAllCols", 33414, "GuiTableControl", "DeselectAllColumns"},
	{"GuiDispIDTableFieldName", 33409, "GuiTableControl", "TableFieldName"},
	{"GuiDispIDTabLeftTab", 33200, "GuiTabStrip", "LeftTab"},
	{"GuiDispIDTableGetCell", 33415, "GuiTableControl", "GetCell"},
	{"GuiDispIDTableReorderTable", 33405, "GuiTableControl", "RecorderTable"},
	{"GuiDispIDTableRowCount", 33412, "GuiTableControl", "RowCount"},
	{"GuiDispIDTableRows", 33404, "GuiTableControl", "Rows"},
	{"GuiDispIDTableRowSelectable", 33431, "GuiTableRow", "Selectable"},
	{"GuiDispIDTableRowSelected", 33430, "GuiTableRow", "Selected"},
	{"GuiDispIDTableRowSelectMode", 33403, "GuiTableControl", "RowSelectMode"},
	{"GuiDispIDTableSelAllCols", 33408, "GuiTableControl", "SelectAllColumns"},
	{"GuiDispIDTableVisRowCount", 33413, "GuiTableControl", "VisibleRowCount"},
	{"GuiDispIDTabSelTab", 33201, "GuiTabStrip", "SelectedTab"},
	{"GuiDispIDTBSelect", 32700, "GuiTab", "Select"},
	{"GuiDispIDTBToLeft", 32701, "GuiTab", "ScrollToLeft"},
	{"GuiDispIDTHistoryCurEntry", 32057, "GuiTextField", "HistoryCurEntry"},
	{"GuiDispIDTHistoryCurIndex", 32056, "GuiTextField", "HistoryCurIndex"},
	{"GuiDispIDTHistoryIsActive", 32054, "GuiTextField", "HistoryIsActive"},
	{"GuiDispIDTHistoryList", 32055, "GuiTextField", "HistoryList"},
	{"GuiDispIDTIsOField", 32067, "GuiTextField", "IsOField"},
	{"GuiDispIDTRequired", 32014, "GuiTextField", "Required"},
	{"GuiDispIDUtilCloseFile", 34202, "GuiUtils", "CloseFile"},
	{"GuiDispIDUtilMsgBox", 34200, "GuiUtils", "ShowMessageBox"},
	{"GuiDispIDUtilMsgOptOK", 34220, "GuiUtils", "MESSAGE_OPTION_OK"},
	{"GuiDispIDUtilMsgOptOKCan", 34222, "GuiUtils", "MESSAGE_TYPE_OKCANCEL"},
	{"GuiDispIDUtilMsgOptYesNo", 34221, "GuiUtils", "MESSAGE_TYPE_YESNO"},
	{"GuiDispIDUtilMsgResCancel", 34230, "GuiUtils", "MESSAGE_RESULT_CANCEL"},
	{"GuiDispIDUtilMsgResNo", 34233, "GuiUtils", "MESSAGE_RESULT_NO"},
	{"GuiDispIDUtilMsgResOK", 34231, "GuiUtils", "MESSAGE_TYPE_OK"},
	{"GuiDispIDUtilMsgResYes", 34232, "GuiUtils", "MESSAGE_TYPE_YES"},
	{"GuiDispIDUtilMsgTypeE", 34208, "GuiUtils", "MESSAGE_TYPE_ERROR"},
	{"GuiDispIDUtilMsgTypeI", 34205, "GuiUtils", "MESSAGE_TYPE_INFORMATION"},
	{"GuiDispIDUtilMsgTypeP", 34209, "GuiUtils", "MESSAGE_TYPE_PLAIN"},
	{"GuiDispIDUtilMsgTypeQ", 34206, "GuiUtils", "MESSAGE_TYPE_QUESTION"},
	{"GuiDispIDUtilMsgTypeW", 34207, "GuiUtils", "MESSAGE_TYPE_WARNING"},
	{"GuiDispIDUtilOpenFile", 34201, "GuiUtils", "OpenFile"},
	{"GuiDispIDUtilWriteFile", 34203, "GuiUtils", "Write"},
	{"GuiDispIDUtilWriteLnFile", 34204, "GuiUtils", "WriteLine"},
}

const (
	GuiDispIDBTPress           int32 = 32200
	GuiDispIDButtonEmphasized  int32 = 34402
	GuiDispIDCBChecked         int32 = 32011
	GuiDispIDCBCurListBoxEntry int32 = 32305
	GuiDispIDCBEntries         int32 = 32302
	GuiDispIDCBEntryKey        int32 = 33800
	GuiDispIDCBEntryPos        int32 = 33802
	GuiDispIDCBEntryValue      int32 = 33801
	GuiDispIDCBIsListBoxActive int32 = 32304
	GuiDispIDCBKey             int32 = 32300
	GuiDispIDCBKeySpace        int32 = 32303
	GuiDispIDCBShowKey         int32 = 32306
	GuiDispIDCBValue           int32 = 32301

	GuiDispIDCollAdd    int32 = 33103
	GuiDispIDCollCount  int32 = 33100
	GuiDispIDCollElAt   int32 = 33102
	GuiDispIDCollLength int32 = 33101

	GuiDispIDConConnString  int32 = 33003
	GuiDispIDConDescription int32 = 33002
	GuiDispIDConDisabled    int32 = 33001
	GuiDispIDConnClose      int32 = 32831
	GuiDispIDConSessions    int32 = 33000

	GuiDispIDCTFindAllByName   int32 = 32035
	GuiDispIDCTFindAllByNameEx int32 = 32036
	GuiDispIDCTFindById        int32 = 32029
	GuiDispIDCTFindByLabel     int32 = 32027
	GuiDispIDCTFindByName      int32 = 32026
	GuiDispIDCTFindByNameEx    int32 = 32034

	GuiDispIDDockerIsVertical int32 = 34301
	GuiDispIDDockerPixelSize  int32 = 34300

	GuiDispIDEngGetEng int32 = 1

	GuiDispIDGCText    int32 = 32000
	GuiDispIDGCName    int32 = 32001
	GuiDispIDGCType    int32 = 32015
	GuiDispIDGCId      int32 = 32025
	GuiDispIDGCParent  int32 = 32038
	GuiDispIDGCWidth   int32 = 32005
	GuiDispIDGCHeight  int32 = 32006
	GuiDispIDGCLeft    int32 = 32003
	GuiDispIDGCTop     int32 = 32004
	GuiDispIDGCTooltip int32 = 32008

	GuiDispIDGMWMessageText  int32 = 32437
	GuiDispIDGMWMessageType  int32 = 32436
	GuiDispIDGMWOKButtonText int32 = 32434
	GuiDispIDGMWVisible      int32 = 32438

	GuiDispIDGWClose    int32 = 32414
	GuiDispIDGWMaximize int32 = 32410
	GuiDispIDGWRestore  int32 = 32409
	GuiDispIDGWIconify  int32 = 32408

	GuiDispIDSesBusy             int32 = 32803
	GuiDispIDSesActiveWindow     int32 = 32800
	GuiDispIDSesStartT           int32 = 32809
	GuiDispIDSesEndT             int32 = 32810
	GuiDispIDSesSendCommand      int32 = 32805
	GuiDispIDSesSendCommandAsync int32 = 32806
	GuiDispIDSesFindByPos        int32 = 32818
	GuiDispIDSesInfo             int32 = 32802

	GuiDispIDTableRowCount int32 = 33412
	GuiDispIDTableRows     int32 = 33404
	GuiDispIDTableColumns  int32 = 33402
	GuiDispIDTableGetCell  int32 = 33415

	GuiDispIDUtilMsgBox      int32 = 34200
	GuiDispIDUtilOpenFile    int32 = 34201
	GuiDispIDUtilCloseFile   int32 = 34202
	GuiDispIDUtilWriteFile   int32 = 34203
	GuiDispIDUtilWriteLnFile int32 = 34204
)
