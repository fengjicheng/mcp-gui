package sapgui

import "fmt"

// GuiErrorType 定义了 SAP GUI 的错误码类型
type GuiErrorType int

const (
	Gui_Err_Init                          GuiErrorType = 601  // Sapgui scriptingEngine cannot be initialized.
	Gui_Err_Front_Module                  GuiErrorType = 602  // The path of the 'sapfront.dll' could not be determined.
	Gui_Err_Invalid_Context               GuiErrorType = 603  // Function called in invalid thread context
	Gui_Err_Logon_Module                  GuiErrorType = 604  // The 'Sapgui Logon Component' could not be instantiated.
	Gui_Err_Sapgui_Module                 GuiErrorType = 605  // The 'Sapgui Component' could not be instantiated.
	Gui_Err_Session_Index                 GuiErrorType = 606  // The session index is out of range.
	Gui_Err_No_Memory                     GuiErrorType = 607  // The system is out of memory.
	Gui_Err_Control_Name                  GuiErrorType = 608  // The control could not be found by name.
	Gui_Err_Property_Readonly             GuiErrorType = 609  // The property is readonly.
	Gui_Err_Not_Implemented               GuiErrorType = 610  // The method or property is currently not implemented.
	Gui_Err_Invalid_Window                GuiErrorType = 611  // The required window is invalid.
	Gui_Err_Enumerator_Reset              GuiErrorType = 612  // The enumerator of the collection cannot be reset.
	Gui_Err_Invalid_Argument              GuiErrorType = 613  // The method got an invalid argument.
	Gui_Err_Enumerator_Index              GuiErrorType = 614  // The enumerator of the collection cannot find an element with the specified index.
	Gui_Err_Control_Label                 GuiErrorType = 615  // The control could not be found by label.
	Gui_Err_Control_Position              GuiErrorType = 616  // The control could not be found by position.
	Gui_Err_VKey_Disabled                 GuiErrorType = 617  // The virtual key is not enabled.
	Gui_Err_Bad_Index_Type                GuiErrorType = 618  // Bad index type for collection access.
	Gui_Err_FindById                      GuiErrorType = 619  // The control could not be found by id.
	Gui_Err_FindByName                    GuiErrorType = 620  // The control could not be found by name.
	Gui_Err_Disconnected                  GuiErrorType = 621  // The object invoked has disconnected from its clients.
	Gui_Err_No_Wrapper                    GuiErrorType = 622  // No wrapper available for this control.
	Gui_Err_Menu_Disabled                 GuiErrorType = 623  // The menu item is disabled.
	Gui_Err_Scripting_Disabled_Srv        GuiErrorType = 624  // Scripting is disabled by the server.
	Gui_Err_Int_GetCtrl_Failed            GuiErrorType = 625  // Could not get ctrl (Internal Error)
	Gui_Err_Int_GetSesFromCtrl_Failed     GuiErrorType = 626  // Could not get session from ctrl (Internal Error)
	Gui_Err_Int_GetFocusManFromSes_Failed GuiErrorType = 627  // Could not get focus manager from session (Internal Error)
	Gui_Err_Int_Invalid_TestToolMode      GuiErrorType = 628  // Invalid test tool mode
	Gui_Err_Int_Get_Session_Failed        GuiErrorType = 629  // Can not get session from TLS
	Gui_Err_Int_View_Not_Set              GuiErrorType = 630  // View not set (Internal Error)
	Gui_Err_Resize_Failed                 GuiErrorType = 631  // Resize failed.
	Gui_Err_FindByPos                     GuiErrorType = 632  // The control could not be found by position.
	Gui_Err_AccessDenied                  GuiErrorType = 633  // Access denied.
	Gui_Err_Bad_Focus                     GuiErrorType = 634  // Can not set focus to this object.
	Gui_Err_Save_Image                    GuiErrorType = 635  // Error saving image.
	Gui_Err_Shortcut_Evaluation           GuiErrorType = 636  // Shortcut evaluation failed.
	Gui_Err_Permission_Denied             GuiErrorType = 637  // Permission denied.
	Gui_Err_No_ListBox                    GuiErrorType = 638  // No ListBox is active
	Gui_Err_Column_Name                   GuiErrorType = 639  // Wrong column name.
	Gui_Err_Row_Index                     GuiErrorType = 640  // The row index is out of range.
	Gui_Err_SL_No_Entry                   GuiErrorType = 1000 // Not a valid SAPLogon entry
)

// String 方法用于获取错误名称 (如 "Gui_Err_AccessDenied")
func (e GuiErrorType) String() string {
	switch e {
	case Gui_Err_Init:
		return "Gui_Err_Init"
	case Gui_Err_Front_Module:
		return "Gui_Err_Front_Module"
	case Gui_Err_Invalid_Context:
		return "Gui_Err_Invalid_Context"
	case Gui_Err_Logon_Module:
		return "Gui_Err_Logon_Module"
	case Gui_Err_Sapgui_Module:
		return "Gui_Err_Sapgui_Module"
	case Gui_Err_Session_Index:
		return "Gui_Err_Session_Index"
	case Gui_Err_No_Memory:
		return "Gui_Err_No_Memory"
	case Gui_Err_Control_Name:
		return "Gui_Err_Control_Name"
	case Gui_Err_Property_Readonly:
		return "Gui_Err_Property_Readonly"
	case Gui_Err_Not_Implemented:
		return "Gui_Err_Not_Implemented"
	case Gui_Err_Invalid_Window:
		return "Gui_Err_Invalid_Window"
	case Gui_Err_Enumerator_Reset:
		return "Gui_Err_Enumerator_Reset"
	case Gui_Err_Invalid_Argument:
		return "Gui_Err_Invalid_Argument"
	case Gui_Err_Enumerator_Index:
		return "Gui_Err_Enumerator_Index"
	case Gui_Err_Control_Label:
		return "Gui_Err_Control_Label"
	case Gui_Err_Control_Position:
		return "Gui_Err_Control_Position"
	case Gui_Err_VKey_Disabled:
		return "Gui_Err_VKey_Disabled"
	case Gui_Err_Bad_Index_Type:
		return "Gui_Err_Bad_Index_Type"
	case Gui_Err_FindById:
		return "Gui_Err_FindById"
	case Gui_Err_FindByName:
		return "Gui_Err_FindByName"
	case Gui_Err_Disconnected:
		return "Gui_Err_Disconnected"
	case Gui_Err_No_Wrapper:
		return "Gui_Err_No_Wrapper"
	case Gui_Err_Menu_Disabled:
		return "Gui_Err_Menu_Disabled"
	case Gui_Err_Scripting_Disabled_Srv:
		return "Gui_Err_Scripting_Disabled_Srv"
	case Gui_Err_Int_GetCtrl_Failed:
		return "Gui_Err_Int_GetCtrl_Failed"
	case Gui_Err_Int_GetSesFromCtrl_Failed:
		return "Gui_Err_Int_GetSesFromCtrl_Failed"
	case Gui_Err_Int_GetFocusManFromSes_Failed:
		return "Gui_Err_Int_GetFocusManFromSes_Failed"
	case Gui_Err_Int_Invalid_TestToolMode:
		return "Gui_Err_Int_Invalid_TestToolMode"
	case Gui_Err_Int_Get_Session_Failed:
		return "Gui_Err_Int_Get_Session_Failed"
	case Gui_Err_Int_View_Not_Set:
		return "Gui_Err_Int_View_Not_Set"
	case Gui_Err_Resize_Failed:
		return "Gui_Err_Resize_Failed"
	case Gui_Err_FindByPos:
		return "Gui_Err_FindByPos"
	case Gui_Err_AccessDenied:
		return "Gui_Err_AccessDenied"
	case Gui_Err_Bad_Focus:
		return "Gui_Err_Bad_Focus"
	case Gui_Err_Save_Image:
		return "Gui_Err_Save_Image"
	case Gui_Err_Shortcut_Evaluation:
		return "Gui_Err_Shortcut_Evaluation"
	case Gui_Err_Permission_Denied:
		return "Gui_Err_Permission_Denied"
	case Gui_Err_No_ListBox:
		return "Gui_Err_No_ListBox"
	case Gui_Err_Column_Name:
		return "Gui_Err_Column_Name"
	case Gui_Err_Row_Index:
		return "Gui_Err_Row_Index"
	case Gui_Err_SL_No_Entry:
		return "Gui_Err_SL_No_Entry"
	default:
		return fmt.Sprintf("GuiError(%d)", e)
	}
}

// Error 方法实现了 error 接口，返回具体的错误描述
func (e GuiErrorType) Error() string {
	switch e {
	case Gui_Err_Init:
		return "Sapgui scriptingEngine cannot be initialized."
	case Gui_Err_Front_Module:
		return "The path of the 'sapfront.dll' could not be determined."
	case Gui_Err_Invalid_Context:
		return "Function called in invalid thread context"
	case Gui_Err_Logon_Module:
		return "The 'Sapgui Logon Component' could not be instantiated."
	case Gui_Err_Sapgui_Module:
		return "The 'Sapgui Component' could not be instantiated."
	case Gui_Err_Session_Index:
		return "The session index is out of range."
	case Gui_Err_No_Memory:
		return "The system is out of memory."
	case Gui_Err_Control_Name:
		return "The control could not be found by name."
	case Gui_Err_Property_Readonly:
		return "The property is readonly."
	case Gui_Err_Not_Implemented:
		return "The method or property is currently not implemented."
	case Gui_Err_Invalid_Window:
		return "The required window is invalid."
	case Gui_Err_Enumerator_Reset:
		return "The enumerator of the collection cannot be reset."
	case Gui_Err_Invalid_Argument:
		return "The method got an invalid argument."
	case Gui_Err_Enumerator_Index:
		return "The enumerator of the collection cannot find an element with the specified index."
	case Gui_Err_Control_Label:
		return "The control could not be found by label."
	case Gui_Err_Control_Position:
		return "The control could not be found by position."
	case Gui_Err_VKey_Disabled:
		return "The virtual key is not enabled."
	case Gui_Err_Bad_Index_Type:
		return "Bad index type for collection access."
	case Gui_Err_FindById:
		return "The control could not be found by id."
	case Gui_Err_FindByName:
		return "The control could not be found by name."
	case Gui_Err_Disconnected:
		return "The object invoked has disconnected from its clients."
	case Gui_Err_No_Wrapper:
		return "No wrapper available for this control."
	case Gui_Err_Menu_Disabled:
		return "The menu item is disabled."
	case Gui_Err_Scripting_Disabled_Srv:
		return "Scripting is disabled by the server."
	case Gui_Err_Int_GetCtrl_Failed:
		return "Could not get ctrl (Internal Error)"
	case Gui_Err_Int_GetSesFromCtrl_Failed:
		return "Could not get session from ctrl (Internal Error)"
	case Gui_Err_Int_GetFocusManFromSes_Failed:
		return "Could not get focus manager from session (Internal Error)"
	case Gui_Err_Int_Invalid_TestToolMode:
		return "Invalid test tool mode"
	case Gui_Err_Int_Get_Session_Failed:
		return "Can not get session from TLS"
	case Gui_Err_Int_View_Not_Set:
		return "View not set (Internal Error)"
	case Gui_Err_Resize_Failed:
		return "Resize failed."
	case Gui_Err_FindByPos:
		return "The control could not be found by position."
	case Gui_Err_AccessDenied:
		return "Access denied."
	case Gui_Err_Bad_Focus:
		return "Can not set focus to this object."
	case Gui_Err_Save_Image:
		return "Error saving image."
	case Gui_Err_Shortcut_Evaluation:
		return "Shortcut evaluation failed."
	case Gui_Err_Permission_Denied:
		return "Permission denied."
	case Gui_Err_No_ListBox:
		return "No ListBox is active"
	case Gui_Err_Column_Name:
		return "Wrong column name."
	case Gui_Err_Row_Index:
		return "The row index is out of range."
	case Gui_Err_SL_No_Entry:
		return "Not a valid SAPLogon entry"
	default:
		return e.String()
	}
}
