package sapgui

import (
	"fmt"
	"log/slog"

	"sap-gui-mcp/utils"
)

// GuiUtils 工具类，提供访问文件与显示消息框等方法。
// GuiUtils is a utility class that offers some methods for accessing files or showing message boxes.
// 参考 SAP GUI Scripting API 8.00 PL08 第 279 页。
type GuiUtils struct {
	comObj                   *utils.ComLocator
	MESSAGE_TYPE_WARNING     int
	MESSAGE_OPTION_OK        int
	MESSAGE_OPTION_OKCANCEL  int
	MESSAGE_OPTION_YESNO     int
	MESSAGE_RESULT_CANCEL    int
	MESSAGE_RESULT_NO        int
	MESSAGE_RESULT_OK        int
	MESSAGE_TYPE_ERROR       int
	MESSAGE_RESULT_YES       int
	MESSAGE_TYPE_INFORMATION int
	MESSAGE_TYPE_PLAIN       int
	MESSAGE_TYPE_QUESTION    int
}

// 保证init方法只执行一次

// 创建一个GuiUtils对象
func newGuiUtilsFromCOMRef(obj *utils.ComLocator) (*GuiUtils, error) {
	return NewGuiUtilsFromRef(newComLocatorFromCOMRef(obj))
}

func NewGuiUtilsFromRef(ref *utils.ComLocator) (*GuiUtils, error) {
	if ref == nil {
		return nil, fmt.Errorf("COM object is nil")
	}
	utilsObj := &GuiUtils{comObj: ref}
	if err := utilsObj.init(); err != nil {
		return nil, err
	}
	return utilsObj, nil
}
func (g *GuiUtils) init() error {
	g.MESSAGE_OPTION_OK = g.Get_MESSAGE_OPTION_OK()
	if g.MESSAGE_OPTION_OK == -1 {
		return fmt.Errorf("failed to get MESSAGE_OPTION_OK")
	}
	g.MESSAGE_OPTION_OKCANCEL = g.Get_MESSAGE_OPTION_OKCANCEL()
	if g.MESSAGE_OPTION_OKCANCEL == -1 {
		return fmt.Errorf("failed to get MESSAGE_OPTION_OKCANCEL")
	}
	g.MESSAGE_OPTION_YESNO = g.Get_MESSAGE_OPTION_YESNO()
	if g.MESSAGE_OPTION_YESNO == -1 {
		return fmt.Errorf("failed to get MESSAGE_OPTION_YESNO")
	}
	g.MESSAGE_RESULT_CANCEL = g.Get_MESSAGE_RESULT_CANCEL()
	if g.MESSAGE_RESULT_CANCEL == -1 {
		return fmt.Errorf("failed to get MESSAGE_RESULT_CANCEL")
	}
	g.MESSAGE_RESULT_NO = g.Get_MESSAGE_RESULT_NO()
	if g.MESSAGE_RESULT_NO == -1 {
		return fmt.Errorf("failed to get MESSAGE_RESULT_NO")
	}
	g.MESSAGE_RESULT_OK = g.Get_MESSAGE_RESULT_OK()
	if g.MESSAGE_RESULT_OK == -1 {
		return fmt.Errorf("failed to get MESSAGE_RESULT_OK")
	}
	g.MESSAGE_TYPE_WARNING = g.Get_MESSAGE_TYPE_WARNING()
	if g.MESSAGE_TYPE_WARNING == -1 {
		return fmt.Errorf("failed to get MESSAGE_TYPE_WARNING")
	}
	g.MESSAGE_TYPE_ERROR = g.Get_MESSAGE_TYPE_ERROR()
	if g.MESSAGE_TYPE_ERROR == -1 {
		return fmt.Errorf("failed to get MESSAGE_TYPE_ERROR")
	}
	g.MESSAGE_RESULT_YES = g.Get_MESSAGE_RESULT_YES()
	if g.MESSAGE_RESULT_YES == -1 {
		return fmt.Errorf("failed to get MESSAGE_RESULT_YES")
	}
	g.MESSAGE_TYPE_INFORMATION = g.Get_MESSAGE_TYPE_INFORMATION()
	if g.MESSAGE_TYPE_INFORMATION == -1 {
		return fmt.Errorf("failed to get MESSAGE_TYPE_INFORMATION")
	}
	g.MESSAGE_TYPE_PLAIN = g.Get_MESSAGE_TYPE_PLAIN()
	if g.MESSAGE_TYPE_PLAIN == -1 {
		return fmt.Errorf("failed to get MESSAGE_TYPE_PLAIN")
	}
	g.MESSAGE_TYPE_QUESTION = g.Get_MESSAGE_TYPE_QUESTION()
	if g.MESSAGE_TYPE_QUESTION == -1 {
		return fmt.Errorf("failed to get MESSAGE_TYPE_QUESTION")
	}
	return nil
}

// OpenFile 创建/打开文本文件，返回文件句柄。文件创建于 SAP GUI Documents 文件夹；名称不得包含路径（安全限制）。API: OpenFile(Name As String) As Long。
func (g *GuiUtils) OpenFile(p_name string) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "OpenFile", p_name)
	if err != nil {
		slog.Error("call function OpenFile error")
		return -1, err
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val, nil
	} else {
		return -1, fmt.Errorf("invalid return type from OpenFile")
	}
}

// CloseFile 关闭由 OpenFile 打开的文件。API: CloseFile(File As Long)。
func (g *GuiUtils) CloseFile(p_file int) error {
	err := utils.CallVoidMethod(g.comObj, "CloseFile", p_file)
	if err != nil {
		slog.Error(err.Error())
		return err
	}
	return nil
}

// ShowMessageBox 显示消息框。Title/Text 为标题与正文；MsgIcon 使用 MESSAGE_TYPE_*，MsgType 使用 MESSAGE_OPTION_*；返回 MESSAGE_RESULT_*。API: ShowMessageBox(Title, Text, MsgIcon, MsgType) As Long。
func (g *GuiUtils) ShowMessageBox(p_title string, p_text string, p_msg_icon int, p_msg_type int) (int, error) {
	res, err := utils.CallMethodValue(g.comObj, "ShowMessageBox", p_title, p_text, p_msg_icon, p_msg_type)
	if err != nil {
		slog.Error("call function ShowMessageBox error")
		return -1, err
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val, nil
	} else {
		return -1, fmt.Errorf("invalid return type from ShowMessageBox")
	}
}

// Write 向已打开的文件写入文本，末尾不换行。API: Write(File As Long, Text As String)。
func (g *GuiUtils) Write(p_file int, p_text string) error {
	err := utils.CallVoidMethod(g.comObj, "Write", p_file, p_text)
	if err != nil {
		slog.Error("call function Write error")
		return err
	}
	return nil
}

// WriteLine 向已打开的文件写入文本并在末尾换行。API: WriteLine(File As Long, Text As String)。
func (g *GuiUtils) WriteLine(p_file int, p_text string) error {
	err := utils.CallVoidMethod(g.comObj, "WriteLine", p_file, p_text)
	if err != nil {
		slog.Error("call function WriteLine error")
		return err
	}
	return nil
}

func (g *GuiUtils) Get_MESSAGE_OPTION_OK() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_OPTION_OK")
	if err != nil {
		slog.Error("call Property MESSAGE_OPTION_OK error")
		return -1
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_OPTION_OKCANCEL() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_OPTION_OKCANCEL")
	if err != nil {
		slog.Error("call Property MESSAGE_OPTION_OKCANCEL error")
		return -1
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_OPTION_YESNO() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_OPTION_YESNO")
	if err != nil {
		slog.Error("call Property MESSAGE_OPTION_YESNO error")
		return -1
	}
	val, ok := utils.VariantAs[int](res)
	if ok {
		return val
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_RESULT_CANCEL() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_RESULT_CANCEL")
	if err != nil {
		slog.Error("call Property MESSAGE_RESULT_CANCEL error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}

func (g *GuiUtils) Get_MESSAGE_RESULT_NO() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_RESULT_NO")
	if err != nil {
		slog.Error("call Property MESSAGE_RESULT_NO error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_RESULT_OK() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_RESULT_OK")
	if err != nil {
		slog.Error("call Property MESSAGE_RESULT_OK error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_RESULT_YES() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_RESULT_YES")
	if err != nil {
		slog.Error("call Property MESSAGE_RESULT_YES error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_TYPE_ERROR() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_TYPE_ERROR")
	if err != nil {
		slog.Error("call Property MESSAGE_TYPE_ERROR error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_TYPE_INFORMATION() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_TYPE_INFORMATION")
	if err != nil {
		slog.Error("call Property MESSAGE_TYPE_INFORMATION error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_TYPE_PLAIN() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_TYPE_PLAIN")
	if err != nil {
		slog.Error("call Property MESSAGE_TYPE_PLAIN error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}

func (g *GuiUtils) Get_MESSAGE_TYPE_QUESTION() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_TYPE_QUESTION")
	if err != nil {
		slog.Error("call Property MESSAGE_TYPE_QUESTION error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}
func (g *GuiUtils) Get_MESSAGE_TYPE_WARNING() int {
	res, err := utils.GetPropertyValue(g.comObj, "MESSAGE_TYPE_WARNING")
	if err != nil {
		slog.Error("call Property MESSAGE_TYPE_WARNING error")
		return -1
	}
	result, ok := utils.VariantAs[int](res)
	if ok {
		return result
	}
	return -1
}
