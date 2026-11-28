package sapgui

import (
	"fmt"
	"strings"

	"sap-gui-mcp/utils"
)

// GuiAbapEditor 表示 ABAP 编辑器控件。
// API: GuiAbapEditor Object, extends GuiShell.
// SAP GUI Scripting API 8.00 PL07: 1.2.1 GuiAbapEditor Object.
type GuiAbapEditor struct {
	GuiShell
}

// NewGuiAbapEditorFromComponent 将 GuiComponent 转换为 GuiAbapEditor
func NewGuiAbapEditorFromComponent(comp *GuiComponent) *GuiAbapEditor {
	return &GuiAbapEditor{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *comp,
				},
			},
		},
	}
}

// DeleteText 删除从指定位置开始、指定长度的文本。
// API: Public Sub DeleteRange(LineStart As Long, ColumnStart As Long, LineEnd As Long, ColumnEnd As Long)
func (e *GuiAbapEditor) DeleteText(line, col, length int32) error {
	if length < 0 {
		return fmt.Errorf("length must be non-negative")
	}
	if err := e.validateLineColumn(line, col, false); err != nil {
		return err
	}
	return e.DeleteRange(line, col, line, col+length)
}

func (e *GuiAbapEditor) DeleteRange(lineStart, colStart, lineEnd, colEnd int32) error {
	if err := e.validateRange(lineStart, colStart, lineEnd, colEnd); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "DeleteRange", lineStart, colStart, lineEnd, colEnd)
	return err
}

// AutoBrace 获取自动大括号是否启用。API: AutoBraceEnabled() As Byte。
func (e *GuiAbapEditor) AutoBrace() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "AutoBraceEnabled")
	if err != nil {
		return false, fmt.Errorf("AutoBraceEnabled failed: %v", err)
	}
	return utils.ToBool(res)
}

// AutoBraceEnabled 返回自动大括号功能是否启用。
// API: Public Function AutoBraceEnabled() As Byte
func (e *GuiAbapEditor) AutoBraceEnabled() (bool, error) {
	return e.AutoBrace()
}

// AutoComplete 执行自动完成。
// API: Public Sub AutoComplete()
func (e *GuiAbapEditor) AutoComplete() error {
	err := utils.CallVoidMethod(e.comObj, "AutoComplete")
	return err
}

// AutoCorrectEnabled 返回自动纠错功能是否启用。
// API: Public Function AutoCorrectEnabled() As Byte
func (e *GuiAbapEditor) AutoCorrectEnabled() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "AutoCorrectEnabled")
	if err != nil {
		return false, fmt.Errorf("AutoCorrectEnabled failed: %v", err)
	}
	return utils.ToBool(res)
}

// AutoExpand 执行自动展开。
// API: Public Sub AutoExpand()
func (e *GuiAbapEditor) AutoExpand() error {
	err := utils.CallVoidMethod(e.comObj, "AutoExpand")
	return err
}

// AutoIndentEnabled 返回自动缩进功能是否启用。
// API: Public Function AutoIndentEnabled() As Byte
func (e *GuiAbapEditor) AutoIndentEnabled() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "AutoIndentEnabled")
	if err != nil {
		return false, fmt.Errorf("AutoIndentEnabled failed: %v", err)
	}
	return utils.ToBool(res)
}

// Capitalize 将选中文本转换为首字母大写形式。
// API: Public Sub Capitalize()
func (e *GuiAbapEditor) Capitalize() error {
	err := utils.CallVoidMethod(e.comObj, "Capitalize")
	return err
}

// ClipboardCopy 将当前选择复制到剪贴板。
// API: Public Sub ClipboardCopy()
func (e *GuiAbapEditor) ClipboardCopy() error {
	err := utils.CallVoidMethod(e.comObj, "ClipboardCopy")
	return err
}

// ClipboardCut 将当前选择剪切到剪贴板。
// API: Public Sub ClipboardCut()
func (e *GuiAbapEditor) ClipboardCut() error {
	err := utils.CallVoidMethod(e.comObj, "ClipboardCut")
	return err
}

// ClipboardPaste 将剪贴板内容粘贴到当前光标位置。
// API: Public Sub ClipboardPaste()
func (e *GuiAbapEditor) ClipboardPaste() error {
	err := utils.CallVoidMethod(e.comObj, "ClipboardPaste")
	return err
}

// ClipboardRingPaste 从剪贴板环粘贴指定条目。
// API: Public Sub ClipboardRingPaste(Entry As Long)
func (e *GuiAbapEditor) ClipboardRingPaste(entry int32) error {
	err := utils.CallVoidMethod(e.comObj, "ClipboardRingPaste", entry)
	return err
}

// CodeHintsEnabled 返回代码提示功能是否启用。
// API: Public Function CodeHintsEnabled() As Byte
func (e *GuiAbapEditor) CodeHintsEnabled() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "CodeHintsEnabled")
	if err != nil {
		return false, fmt.Errorf("CodeHintsEnabled failed: %v", err)
	}
	return utils.ToBool(res)
}

// CommentSelectedLines 注释当前选中的行。
// API: Public Sub CommentSelectedLines()
func (e *GuiAbapEditor) CommentSelectedLines() error {
	err := utils.CallVoidMethod(e.comObj, "CommentSelectedLines")
	return err
}

// CorrectCapsEnabled 返回自动大小写纠正功能是否启用。
// API: Public Function CorrectCapsEnabled() As Byte
func (e *GuiAbapEditor) CorrectCapsEnabled() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "CorrectCapsEnabled")
	if err != nil {
		return false, fmt.Errorf("CorrectCapsEnabled failed: %v", err)
	}
	return utils.ToBool(res)
}

// Delete 删除当前光标后的字符。
// API: Public Sub Delete()
func (e *GuiAbapEditor) Delete() error {
	err := utils.CallVoidMethod(e.comObj, "Delete")
	return err
}

// DeleteBack 删除当前光标前的字符。
// API: Public Sub DeleteBack()
func (e *GuiAbapEditor) DeleteBack() error {
	err := utils.CallVoidMethod(e.comObj, "DeleteBack")
	return err
}

// DeleteSelection 删除当前选择。
// API: Public Sub DeleteSelection()
func (e *GuiAbapEditor) DeleteSelection() error {
	err := utils.CallVoidMethod(e.comObj, "DeleteSelection")
	return err
}

// DeleteWord 删除当前光标后的单词。
// API: Public Sub DeleteWord()
func (e *GuiAbapEditor) DeleteWord() error {
	err := utils.CallVoidMethod(e.comObj, "DeleteWord")
	return err
}

// DeleteWordBack 删除当前光标前的单词。
// API: Public Sub DeleteWordBack()
func (e *GuiAbapEditor) DeleteWordBack() error {
	err := utils.CallVoidMethod(e.comObj, "DeleteWordBack")
	return err
}

// DuplicateLine 复制当前行。
// API: Public Sub DuplicateLine()
func (e *GuiAbapEditor) DuplicateLine() error {
	err := utils.CallVoidMethod(e.comObj, "DuplicateLine")
	return err
}

// FormatSelectedLines 格式化当前选中行。
// API: Public Sub FormatSelectedLines()
func (e *GuiAbapEditor) FormatSelectedLines() error {
	err := utils.CallVoidMethod(e.comObj, "FormatSelectedLines")
	return err
}

// GetBookmark 返回指定行是否有标准书签（非编号）。API: IsBookmark(Line As Long) As Byte。
func (e *GuiAbapEditor) GetBookmark(line int32) (bool, error) {
	if err := e.validateLine(line, false); err != nil {
		return false, err
	}
	res, err := utils.CallMethodValue(e.comObj, "IsBookmark", line)
	if err != nil {
		return false, fmt.Errorf("IsBookmark failed: %v", err)
	}
	return utils.ToBool(res)
}

// GetBreakpoint 返回指定行是否设置断点。API: IsBreakpointSet(Line As Long) As Byte。
func (e *GuiAbapEditor) GetBreakpoint(line int32) (bool, error) {
	if err := e.validateLine(line, false); err != nil {
		return false, err
	}
	res, err := utils.CallMethodValue(e.comObj, "IsBreakpointSet", line)
	if err != nil {
		return false, fmt.Errorf("IsBreakpointSet failed: %v", err)
	}
	return utils.ToBool(res)
}

func (e *GuiAbapEditor) IsBreakpointSet(line int32) (bool, error) {
	return e.GetBreakpoint(line)
}

// IsBookmark 返回指定行是否有标准书签。
// API: Public Function IsBookmark(Line As Long) As Byte
func (e *GuiAbapEditor) IsBookmark(line int32) (bool, error) {
	return e.GetBookmark(line)
}

// CursorPosition 获取光标位置（行、列）。API 另有 GetCursorLinePosition()、GetCursorColumnPosition() 分别返回行/列。
func (e *GuiAbapEditor) CursorPosition() (line, col int32, err error) {
	lineRes, err := utils.CallMethodValue(e.comObj, "GetCursorLinePosition")
	if err != nil {
		return 0, 0, fmt.Errorf("GetCursorLinePosition failed: %v", err)
	}
	colRes, err := utils.CallMethodValue(e.comObj, "GetCursorColumnPosition")
	if err != nil {
		return 0, 0, fmt.Errorf("GetCursorColumnPosition failed: %v", err)
	}
	line, err = utils.ToInt32(lineRes)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid cursor line format: %w", err)
	}
	col, err = utils.ToInt32(colRes)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid cursor column format: %w", err)
	}
	return line, col, nil
}

// GetFirstVisibleLine 获取第一个可见行
func (e *GuiAbapEditor) FirstVisibleLine() (int32, error) {
	res, err := utils.CallMethodValue(e.comObj, "GetFirstVisibleLine")
	if err != nil {
		return 0, fmt.Errorf("GetFirstVisibleLine failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetFirstVisibleLine 返回第一个可见行。
// API: Public Function GetFirstVisibleLine() As Long
func (e *GuiAbapEditor) GetFirstVisibleLine() (int32, error) {
	return e.FirstVisibleLine()
}

// GetLastVisibleLine 获取最后一个可见行
func (e *GuiAbapEditor) LastVisibleLine() (int32, error) {
	res, err := utils.CallMethodValue(e.comObj, "GetLastVisibleLine")
	if err != nil {
		return 0, fmt.Errorf("GetLastVisibleLine failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetLastVisibleLine 返回最后一个可见行。
// API: Public Function GetLastVisibleLine() As Long
func (e *GuiAbapEditor) GetLastVisibleLine() (int32, error) {
	return e.LastVisibleLine()
}

// GetLine 获取指定行内容。API: GetLineText(Line As Long) As String；若 COM 支持 GetLine 则与之等价。
func (e *GuiAbapEditor) GetLine(line int32) (string, error) {
	return e.GetLineText(line)
}

// GetLineCount 获取行数
func (e *GuiAbapEditor) LineCount() (int32, error) {
	res, err := utils.CallMethodValue(e.comObj, "GetLineCount")
	if err != nil {
		return 0, fmt.Errorf("GetLineCount failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetLineCount 返回编辑器行数。
// API: Public Function GetLineCount() As Long
func (e *GuiAbapEditor) GetLineCount() (int32, error) {
	return e.LineCount()
}

// GetLineText 获取行文本
// line: 行号
func (e *GuiAbapEditor) GetLineText(line int32) (string, error) {
	if err := e.validateLine(line, false); err != nil {
		return "", err
	}
	res, err := utils.CallMethodValue(e.comObj, "GetLineText", line)
	if err != nil {
		return "", fmt.Errorf("GetLineText failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetSelection 获取选择
// 返回: 起始行, 起始列, 结束行, 结束列, 错误
func (e *GuiAbapEditor) Selection() (lineStart, colStart, lineEnd, colEnd int32, err error) {
	res, err := utils.CallMethodValue(e.comObj, "GetSelection")
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("GetSelection failed: %v", err)
	}
	arr, ok := utils.VariantAs[[]int32](res)
	if !ok || len(arr) < 4 {
		return 0, 0, 0, 0, fmt.Errorf("invalid selection format")
	}
	return arr[0], arr[1], arr[2], arr[3], nil
}

// GetSelectionMode 获取选择模式
func (e *GuiAbapEditor) SelectionMode() (int32, error) {
	res, err := utils.CallMethodValue(e.comObj, "GetSelectionMode")
	if err != nil {
		return 0, fmt.Errorf("GetSelectionMode failed: %v", err)
	}
	return utils.ToInt32(res)
}

// SelectedText returns the currently highlighted text in the ABAP editor.
func (e *GuiAbapEditor) SelectedText() (string, error) {
	res, err := utils.CallMethodValue(e.comObj, "GetSelectedText")
	if err != nil {
		return "", fmt.Errorf("GetSelectedText failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetSelectedText 返回当前选中文本。
// API: Public Function GetSelectedText() As String
func (e *GuiAbapEditor) GetSelectedText() (string, error) {
	return e.SelectedText()
}

// GetText 获取文本
func (e *GuiAbapEditor) Text() (string, error) {
	lineCount, err := e.LineCount()
	if err != nil {
		return "", err
	}
	lines := make([]string, 0, lineCount)
	for line := int32(1); line <= lineCount; line++ {
		text, err := e.GetLineText(line)
		if err != nil {
			return "", err
		}
		lines = append(lines, text)
	}
	return strings.Join(lines, "\n"), nil
}

// GetUndoPosition 获取撤销位置
func (e *GuiAbapEditor) UndoPosition() (int32, error) {
	res, err := utils.CallMethodValue(e.comObj, "GetUndoPosition")
	if err != nil {
		return 0, fmt.Errorf("GetUndoPosition failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetUndoPosition 返回当前撤销位置。
// API: Public Function GetUndoPosition() As Long
func (e *GuiAbapEditor) GetUndoPosition() (int32, error) {
	return e.UndoPosition()
}

// GetWordWrapMode 返回自动换行模式。
// API: Public Function GetWordWrapMode() As Long
func (e *GuiAbapEditor) GetWordWrapMode() (int32, error) {
	res, err := utils.CallMethodValue(e.comObj, "GetWordWrapMode")
	if err != nil {
		return 0, fmt.Errorf("GetWordWrapMode failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetWordWrapPosition 返回自动换行位置。
// API: Public Function GetWordWrapPosition() As Long
func (e *GuiAbapEditor) GetWordWrapPosition() (int32, error) {
	res, err := utils.CallMethodValue(e.comObj, "GetWordWrapPosition")
	if err != nil {
		return 0, fmt.Errorf("GetWordWrapPosition failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GoNextBookMark 跳转到下一个书签。
// API: Public Sub GoNextBookMark()
func (e *GuiAbapEditor) GoNextBookMark() error {
	err := utils.CallVoidMethod(e.comObj, "GoNextBookMark")
	return err
}

// GoNumberedBookmark 跳转到指定编号书签。
// API: Public Sub GoNumberedBookmark(Mark As Long)
func (e *GuiAbapEditor) GoNumberedBookmark(mark int32) error {
	err := utils.CallVoidMethod(e.comObj, "GoNumberedBookmark", mark)
	return err
}

// GoPreviousBookMark 跳转到上一个书签。
// API: Public Sub GoPreviousBookMark()
func (e *GuiAbapEditor) GoPreviousBookMark() error {
	err := utils.CallVoidMethod(e.comObj, "GoPreviousBookMark")
	return err
}

// InsertTab 插入制表符。
// API: Public Sub InsertTab()
func (e *GuiAbapEditor) InsertTab() error {
	err := utils.CallVoidMethod(e.comObj, "InsertTab")
	return err
}

// InsertText 插入文本
// text: 要插入的文本
// line: 行号
// col: 列号
func (e *GuiAbapEditor) InsertText(text string, line, col int32) error {
	if err := e.validateLineColumn(line, col, true); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "InsertText", text, line, col)
	return err
}

// IsModified 检查是否已修改
func (e *GuiAbapEditor) IsModified() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "IsModified")
	if err != nil {
		return false, fmt.Errorf("IsModified failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsAutoCompleteOpen 返回自动完成窗口是否打开。
// API: Public Function IsAutoCompleteOpen() As Byte
func (e *GuiAbapEditor) IsAutoCompleteOpen() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "IsAutoCompleteOpen")
	if err != nil {
		return false, fmt.Errorf("IsAutoCompleteOpen failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsLineCollapsed 返回指定行是否折叠。
// API: Public Function IsLineCollapsed(Line As Long) As Byte
func (e *GuiAbapEditor) IsLineCollapsed(line int32) (bool, error) {
	if err := e.validateLine(line, false); err != nil {
		return false, err
	}
	res, err := utils.CallMethodValue(e.comObj, "IsLineCollapsed", line)
	if err != nil {
		return false, fmt.Errorf("IsLineCollapsed failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsLineComment 返回指定行是否为注释行。
// API: Public Function IsLineComment(Line As Long) As Byte
func (e *GuiAbapEditor) IsLineComment(line int32) (bool, error) {
	if err := e.validateLine(line, false); err != nil {
		return false, err
	}
	res, err := utils.CallMethodValue(e.comObj, "IsLineComment", line)
	if err != nil {
		return false, fmt.Errorf("IsLineComment failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsLineModified 返回指定行是否已修改。
// API: Public Function IsLineModified(Line As Long) As Byte
func (e *GuiAbapEditor) IsLineModified(line int32) (bool, error) {
	if err := e.validateLine(line, false); err != nil {
		return false, err
	}
	res, err := utils.CallMethodValue(e.comObj, "IsLineModified", line)
	if err != nil {
		return false, fmt.Errorf("IsLineModified failed: %v", err)
	}
	return utils.ToBool(res)
}

// JoinSelectedLines 合并当前选中行。
// API: Public Sub JoinSelectedLines()
func (e *GuiAbapEditor) JoinSelectedLines() error {
	err := utils.CallVoidMethod(e.comObj, "JoinSelectedLines")
	return err
}

// LowerCase 将选中文本转换为小写。
// API: Public Sub LowerCase()
func (e *GuiAbapEditor) LowerCase() error {
	err := utils.CallVoidMethod(e.comObj, "LowerCase")
	return err
}

// MoveCursorDocumentEnd 将光标移动到文档末尾。
// API: Public Sub MoveCursorDocumentEnd()
func (e *GuiAbapEditor) MoveCursorDocumentEnd() error {
	err := utils.CallVoidMethod(e.comObj, "MoveCursorDocumentEnd")
	return err
}

// MoveCursorLineDown 将光标下移一行。
// API: Public Sub MoveCursorLineDown()
func (e *GuiAbapEditor) MoveCursorLineDown() error {
	err := utils.CallVoidMethod(e.comObj, "MoveCursorLineDown")
	return err
}

// MoveCursorLineEnd 将光标移动到当前行末尾。
// API: Public Sub MoveCursorLineEnd()
func (e *GuiAbapEditor) MoveCursorLineEnd() error {
	err := utils.CallVoidMethod(e.comObj, "MoveCursorLineEnd")
	return err
}

// MoveCursorLineHome 将光标移动到当前行开头。
// API: Public Sub MoveCursorLineHome()
func (e *GuiAbapEditor) MoveCursorLineHome() error {
	err := utils.CallVoidMethod(e.comObj, "MoveCursorLineHome")
	return err
}

// MoveCursorLineUp 将光标上移一行。
// API: Public Sub MoveCursorLineUp()
func (e *GuiAbapEditor) MoveCursorLineUp() error {
	err := utils.CallVoidMethod(e.comObj, "MoveCursorLineUp")
	return err
}

// MoveLineDown 向下移动一行
func (e *GuiAbapEditor) MoveLineDown() error {
	err := utils.CallVoidMethod(e.comObj, "MoveLineDown")
	return err
}

// MoveLineUp 向上移动一行
func (e *GuiAbapEditor) MoveLineUp() error {
	err := utils.CallVoidMethod(e.comObj, "MoveLineUp")
	return err
}

// MoveWordLeft 向左移动一个词
func (e *GuiAbapEditor) MoveWordLeft() error {
	err := utils.CallVoidMethod(e.comObj, "MoveWordLeft")
	return err
}

// MoveWordRight 向右移动一个词
func (e *GuiAbapEditor) MoveWordRight() error {
	err := utils.CallVoidMethod(e.comObj, "MoveWordRight")
	return err
}

// OverwriteModeEnabled 检查是否启用覆盖模式
func (e *GuiAbapEditor) OverwriteModeEnabled() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "OverwriteModeEnabled")
	if err != nil {
		return false, fmt.Errorf("OverwriteModeEnabled failed: %v", err)
	}
	return utils.ToBool(res)
}

// RemoveAllBookmarks 移除所有书签
func (e *GuiAbapEditor) RemoveAllBookmarks() error {
	err := utils.CallVoidMethod(e.comObj, "RemoveAllBookmarks")
	return err
}

// RemoveAllBreakpoints 移除所有断点
func (e *GuiAbapEditor) RemoveAllBreakpoints() error {
	err := utils.CallVoidMethod(e.comObj, "RemoveAllBreakpoints")
	return err
}

// RemoveBookmarks 移除书签
// bookmarks: 书签字符串
func (e *GuiAbapEditor) RemoveBookmarks(bookmarks string) error {
	err := utils.CallVoidMethod(e.comObj, "RemoveBookmarks", bookmarks)
	return err
}

// RemoveBreakpoint 移除断点
// line: 行号
func (e *GuiAbapEditor) RemoveBreakpoint(line int32) error {
	if err := e.validateLine(line, false); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "RemoveBreakpoint", line)
	return err
}

// ReplaceSelection 替换选中的文本
// text: 替换文本
func (e *GuiAbapEditor) ReplaceSelection(text string) error {
	err := utils.CallVoidMethod(e.comObj, "ReplaceSelection", text)
	return err
}

// SaveToFile 保存到文件
// filename: 文件名
func (e *GuiAbapEditor) SaveToFile(filename string) error {
	err := utils.CallVoidMethod(e.comObj, "SaveToFile", filename)
	return err
}

// ScrollToLine 滚动到指定行
// line: 行号
func (e *GuiAbapEditor) ScrollToLine(line int32) error {
	if err := e.validateLine(line, false); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "ScrollToLine", line)
	return err
}

// SelectAll 选择全部文本
func (e *GuiAbapEditor) SelectAll() error {
	err := utils.CallVoidMethod(e.comObj, "SelectAll")
	return err
}

// SelectBlockRange 选择块范围
// lineStart: 起始行
// colStart: 起始列
// lineEnd: 结束行
// colEnd: 结束列
func (e *GuiAbapEditor) SelectBlockRange(lineStart, colStart, lineEnd, colEnd int32) error {
	if err := e.validateRange(lineStart, colStart, lineEnd, colEnd); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "SelectBlockRange", lineStart, colStart, lineEnd, colEnd)
	return err
}

// SelectRange 选择范围
// lineStart: 起始行
// colStart: 起始列
// lineEnd: 结束行
// colEnd: 结束列
func (e *GuiAbapEditor) SelectRange(lineStart, colStart, lineEnd, colEnd int32) error {
	if err := e.validateRange(lineStart, colStart, lineEnd, colEnd); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "SelectRange", lineStart, colStart, lineEnd, colEnd)
	return err
}

// SelectWordLeft 选择左边的词
func (e *GuiAbapEditor) SelectWordLeft() error {
	err := utils.CallVoidMethod(e.comObj, "SelectWordLeft")
	return err
}

// SelectWordRight 选择右边的词
func (e *GuiAbapEditor) SelectWordRight() error {
	err := utils.CallVoidMethod(e.comObj, "SelectWordRight")
	return err
}

// Sentencize 将每个句子的首字母大写
func (e *GuiAbapEditor) Sentencize() error {
	err := utils.CallVoidMethod(e.comObj, "Sentencize")
	return err
}

// SetAutoBrace 设置自动大括号开关。API: SetAutoBrace(Status As Byte)。
func (e *GuiAbapEditor) SetAutoBrace(enabled bool) error {
	err := utils.CallVoidMethod(e.comObj, "SetAutoBrace", enabled)
	return err
}

// SetAutoCorrect 设置自动更正开关。
// API: Public Sub SetAutoCorrect(Status As Byte)
func (e *GuiAbapEditor) SetAutoCorrect(enabled bool) error {
	err := utils.CallVoidMethod(e.comObj, "SetAutoCorrect", enabled)
	return err
}

// SetAutoIndent 设置自动缩进开关。
// API: Public Sub SetAutoIndent(Status As Byte)
func (e *GuiAbapEditor) SetAutoIndent(enabled bool) error {
	err := utils.CallVoidMethod(e.comObj, "SetAutoIndent", enabled)
	return err
}

// SetBookmarks 设置书签
// bookmarks: 书签字符串
func (e *GuiAbapEditor) SetBookmarks(bookmarks string) error {
	err := utils.CallVoidMethod(e.comObj, "SetBookmarks", bookmarks)
	return err
}

// SetBreakpoint 设置断点
// line: 行号
func (e *GuiAbapEditor) SetBreakpoint(line int32) error {
	if err := e.validateLine(line, false); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "SetBreakpoint", line)
	return err
}

// SetCodeHints 设置代码提示开关。
// API: Public Sub SetCodeHints(Status As Byte)
func (e *GuiAbapEditor) SetCodeHints(enabled bool) error {
	err := utils.CallVoidMethod(e.comObj, "SetCodeHints", enabled)
	return err
}

// SetCorrectCaps 设置大小写自动校正开关。
// API: Public Sub SetCorrectCaps(Status As Byte)
func (e *GuiAbapEditor) SetCorrectCaps(enabled bool) error {
	err := utils.CallVoidMethod(e.comObj, "SetCorrectCaps", enabled)
	return err
}

// SetCursorPosition 设置光标位置
// line: 行号
// col: 列号
func (e *GuiAbapEditor) SetCursorPosition(line, col int32) error {
	if err := e.validateLineColumn(line, col, false); err != nil {
		return err
	}
	return e.SetSelectionPosInLine(line, col)
}

// SetLineFeedStyle 设置换行符样式。
// API: Public Sub SetLineFeedStyle(p1 As Long)
func (e *GuiAbapEditor) SetLineFeedStyle(style int32) error {
	err := utils.CallVoidMethod(e.comObj, "SetLineFeedStyle", style)
	return err
}

// SetOverwriteMode 设置插入/覆盖模式。
// API: Public Sub SetOverwriteMode(Status As Byte)
func (e *GuiAbapEditor) SetOverwriteMode(enabled bool) error {
	err := utils.CallVoidMethod(e.comObj, "SetOverwriteMode", enabled)
	return err
}

// SetSelection 设置选择
// lineStart: 起始行
// colStart: 起始列
// lineEnd: 结束行
// colEnd: 结束列
func (e *GuiAbapEditor) SetSelection(lineStart, colStart, lineEnd, colEnd int32) error {
	if err := e.validateRange(lineStart, colStart, lineEnd, colEnd); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "SetSelection", lineStart, colStart, lineEnd, colEnd)
	return err
}

// SetSelectionPosInLine 在行中设置选择位置
// line: 行号
// pos: 位置
func (e *GuiAbapEditor) SetSelectionPosInLine(line, pos int32) error {
	if err := e.validateLineColumn(line, pos, false); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "SetSelectionPosInLine", line, pos)
	return err
}

// SetSmartTab 设置智能 Tab 开关。
// API: Public Sub SetSmartTab(Status As Byte)
func (e *GuiAbapEditor) SetSmartTab(enabled bool) error {
	err := utils.CallVoidMethod(e.comObj, "SetSmartTab", enabled)
	return err
}

// SetText 设置文本
// text: 文本内容
func (e *GuiAbapEditor) SetText(text string) error {
	if err := e.SelectAll(); err != nil {
		return err
	}
	return e.ReplaceSelection(text)
}

// SetWordWrapMode 设置自动换行模式。
// API: Public Sub SetWordWrapMode(Mode As Long)
func (e *GuiAbapEditor) SetWordWrapMode(mode int32) error {
	err := utils.CallVoidMethod(e.comObj, "SetWordWrapMode", mode)
	return err
}

// SetWordWrapPosition 设置自动换行位置。
// API: Public Sub SetWordWrapPosition(Pos As Long)
func (e *GuiAbapEditor) SetWordWrapPosition(pos int32) error {
	err := utils.CallVoidMethod(e.comObj, "SetWordWrapPosition", pos)
	return err
}

// SmartTabEnabled 返回智能 Tab 功能是否启用。
// API: Public Function SmartTabEnabled() As Byte
func (e *GuiAbapEditor) SmartTabEnabled() (bool, error) {
	res, err := utils.CallMethodValue(e.comObj, "SmartTabEnabled")
	if err != nil {
		return false, fmt.Errorf("SmartTabEnabled failed: %v", err)
	}
	return utils.ToBool(res)
}

// SortSelectedLines 按字母数字顺序重排选中的行。
// API: Public Sub SortSelectedLines()
func (e *GuiAbapEditor) SortSelectedLines() error {
	err := utils.CallVoidMethod(e.comObj, "SortSelectedLines")
	return err
}

// SwapCase 反转选中文本的大小写。
// API: Public Sub SwapCase()
func (e *GuiAbapEditor) SwapCase() error {
	err := utils.CallVoidMethod(e.comObj, "SwapCase")
	return err
}

// ToggleCapsLock 切换大写锁定。
// API: Public Sub ToggleCapsLock()
func (e *GuiAbapEditor) ToggleCapsLock() error {
	err := utils.CallVoidMethod(e.comObj, "ToggleCapsLock")
	return err
}

// ToggleNumberedBookmark 切换指定行上的编号书签。
// API: Public Sub ToggleNumberedBookmark(Mark As Long, Line As Long)
func (e *GuiAbapEditor) ToggleNumberedBookmark(mark, line int32) error {
	if err := e.validateLine(line, false); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "ToggleNumberedBookmark", mark, line)
	return err
}

// ToggleStructureBlock 切换结构块
// line: 行号
func (e *GuiAbapEditor) ToggleStructureBlock(line int32) error {
	if err := e.validateLine(line, false); err != nil {
		return err
	}
	err := utils.CallVoidMethod(e.comObj, "ToggleStructureBlock", line)
	return err
}

// TransposeLine 将光标所在行与上一行交换。
// API: Public Sub TransposeLine()
func (e *GuiAbapEditor) TransposeLine() error {
	err := utils.CallVoidMethod(e.comObj, "TransposeLine")
	return err
}

// UncommentSelectedLines 移除当前选中行的注释。
// API: Public Sub UncommentSelectedLines()
func (e *GuiAbapEditor) UncommentSelectedLines() error {
	err := utils.CallVoidMethod(e.comObj, "UncommentSelectedLines")
	return err
}

// Undo 撤销
// undoPosition: 撤销位置（-1 表示单步撤销）
func (e *GuiAbapEditor) Undo(undoPosition int32) error {
	err := utils.CallVoidMethod(e.comObj, "Undo", undoPosition)
	return err
}

// UnTab 在当前光标位置移除一个制表缩进。
// API: Public Sub UnTab()
func (e *GuiAbapEditor) UnTab() error {
	err := utils.CallVoidMethod(e.comObj, "UnTab")
	return err
}

// UpperCase 将选中文本转换为大写。
// API: Public Sub UpperCase()
func (e *GuiAbapEditor) UpperCase() error {
	err := utils.CallVoidMethod(e.comObj, "UpperCase")
	return err
}

func (e *GuiAbapEditor) validateLine(line int32, allowAppend bool) error {
	lineCount, err := e.LineCount()
	if err != nil {
		return err
	}
	maxLine := lineCount
	if allowAppend {
		maxLine++
	}
	if line < 1 || line > maxLine {
		return fmt.Errorf("line must be in range 1..%d", maxLine)
	}
	return nil
}

func (e *GuiAbapEditor) validateLineColumn(line, col int32, allowAppend bool) error {
	if err := e.validateLine(line, allowAppend); err != nil {
		return err
	}
	if col < 0 {
		return fmt.Errorf("column must be non-negative")
	}
	return nil
}

func (e *GuiAbapEditor) validateRange(lineStart, colStart, lineEnd, colEnd int32) error {
	if err := e.validateLineColumn(lineStart, colStart, false); err != nil {
		return err
	}
	if err := e.validateLineColumn(lineEnd, colEnd, false); err != nil {
		return err
	}
	if lineStart > lineEnd || (lineStart == lineEnd && colStart > colEnd) {
		return fmt.Errorf("range start must be before or equal to range end")
	}
	return nil
}
