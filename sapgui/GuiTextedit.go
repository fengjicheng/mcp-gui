package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiTextedit 多行文本编辑控件
// GuiTextedit extends GuiShell
// 类型前缀: txted
// 描述: TextEdit控件是一个多行编辑控件，支持保护部分文本不被编辑
type GuiTextedit struct {
	GuiShell
}

// NewGuiTexteditFromComponent 将 GuiComponent 转换为 GuiTextedit
func NewGuiTexteditFromComponent(comp *GuiComponent) *GuiTextedit {
	return &GuiTextedit{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *comp,
				},
			},
		},
	}
}

// ContextMenu 模拟上下文菜单请求
func (t *GuiTextedit) ContextMenu() error {
	err := utils.CallVoidMethod(t.comObj, "ContextMenu")
	return err
}

// DoubleClick 模拟鼠标双击
func (t *GuiTextedit) DoubleClick() error {
	err := utils.CallVoidMethod(t.comObj, "DoubleClick")
	return err
}

// GetLineText 获取指定行的文本
// nLine: 行号（从0开始）
func (t *GuiTextedit) GetLineText(nLine int32) (string, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetLineText", nLine)
	if err != nil {
		return "", fmt.Errorf("GetLineText failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetUnprotectedTextPart 获取未保护文本部分的内容
// part: 零基索引
func (t *GuiTextedit) GetUnprotectedTextPart(part int32) (string, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetUnprotectedTextPart", part)
	if err != nil {
		return "", fmt.Errorf("GetUnprotectedTextPart failed: %v", err)
	}
	return utils.VariantValueToString(res), nil
}

// IsBreakpointLine 检查指定行是否包含断点
func (t *GuiTextedit) IsBreakpointLine(nLine int32) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "IsBreakpointLine", nLine)
	if err != nil {
		return false, fmt.Errorf("IsBreakpointLine failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsCommentLine 检查指定行是否为注释行
func (t *GuiTextedit) IsCommentLine(nLine int32) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "IsCommentLine", nLine)
	if err != nil {
		return false, fmt.Errorf("IsCommentLine failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsHighlightedLine 检查指定行是否高亮
func (t *GuiTextedit) IsHighlightedLine(nLine int32) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "IsHighlightedLine", nLine)
	if err != nil {
		return false, fmt.Errorf("IsHighlightedLine failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsProtectedLine 检查指定行是否受保护
func (t *GuiTextedit) IsProtectedLine(nLine int32) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "IsProtectedLine", nLine)
	if err != nil {
		return false, fmt.Errorf("IsProtectedLine failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsSelectedLine 检查指定行是否被选中
func (t *GuiTextedit) IsSelectedLine(nLine int32) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "IsSelectedLine", nLine)
	if err != nil {
		return false, fmt.Errorf("IsSelectedLine failed: %v", err)
	}
	return utils.ToBool(res)
}

// ModifiedStatusChanged 模拟修改状态变更
func (t *GuiTextedit) ModifiedStatusChanged(status bool) error {
	err := utils.CallVoidMethod(t.comObj, "ModifiedStatusChanged", status)
	return err
}

// MultipleFilesDropped 模拟多文件拖放
func (t *GuiTextedit) MultipleFilesDropped() error {
	err := utils.CallVoidMethod(t.comObj, "MultipleFilesDropped")
	return err
}

// PressF1 模拟按下F1键
func (t *GuiTextedit) PressF1() error {
	err := utils.CallVoidMethod(t.comObj, "PressF1")
	return err
}

// PressF4 模拟按下F4键
func (t *GuiTextedit) PressF4() error {
	err := utils.CallVoidMethod(t.comObj, "PressF4")
	return err
}

// SetSelectionIndexes 设置选中文本范围
// start: 开始位置（零基字符索引）
// end: 结束位置（第一个不选中字符的位置）
func (t *GuiTextedit) SetSelectionIndexes(start int32, end int32) error {
	err := utils.CallVoidMethod(t.comObj, "SetSelectionIndexes", start, end)
	return err
}

// SetUnprotectedTextPart 设置未保护文本部分的内容
// part: 零基索引
// text: 要设置的文本
func (t *GuiTextedit) SetUnprotectedTextPart(part int32, text string) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "SetUnprotectedTextPart", part, text)
	if err != nil {
		return false, fmt.Errorf("SetUnprotectedTextPart failed: %v", err)
	}
	return utils.ToBool(res)
}

// SingleFileDropped 模拟单文件拖放
func (t *GuiTextedit) SingleFileDropped(filename string) error {
	err := utils.CallVoidMethod(t.comObj, "SingleFileDropped", filename)
	return err
}

// --- 属性 (Properties) ---

// CurrentColumn 获取当前光标所在列号
func (t *GuiTextedit) CurrentColumn() (int32, error) {
	return utils.GetInt32Property(t.comObj, "CurrentColumn")
}

// CurrentLine 获取当前光标所在行号
func (t *GuiTextedit) CurrentLine() (int32, error) {
	return utils.GetInt32Property(t.comObj, "CurrentLine")
}

// FirstVisibleLine 获取/设置第一个可见行
func (t *GuiTextedit) FirstVisibleLine() (int32, error) {
	return utils.GetInt32Property(t.comObj, "FirstVisibleLine")
}

func (t *GuiTextedit) SetFirstVisibleLine(line int32) error {
	err := utils.PutVoidProperty(t.comObj, "FirstVisibleLine", line)
	return err
}

// LastVisibleLine 获取最后一个可见行号
func (t *GuiTextedit) LastVisibleLine() (int32, error) {
	return utils.GetInt32Property(t.comObj, "LastVisibleLine")
}

// LineCount 获取总行数
func (t *GuiTextedit) LineCount() (int32, error) {
	return utils.GetInt32Property(t.comObj, "LineCount")
}

// NumberOfUnprotectedTextParts 获取未保护文本部分数量
func (t *GuiTextedit) NumberOfUnprotectedTextParts() (int32, error) {
	return utils.GetInt32Property(t.comObj, "NumberOfUnprotectedTextParts")
}

// SelectedText 获取当前选中的文本
func (t *GuiTextedit) SelectedText() (string, error) {
	return utils.GetStringProperty(t.comObj, "SelectedText")
}

// SelectionEndColumn 获取选中区域结束列号
func (t *GuiTextedit) SelectionEndColumn() (int32, error) {
	return utils.GetInt32Property(t.comObj, "SelectionEndColumn")
}

// SelectionEndLine 获取选中区域结束行号
func (t *GuiTextedit) SelectionEndLine() (int32, error) {
	return utils.GetInt32Property(t.comObj, "SelectionEndLine")
}

// SelectionIndexEnd 获取选中区域结束字符索引
func (t *GuiTextedit) SelectionIndexEnd() (int32, error) {
	return utils.GetInt32Property(t.comObj, "SelectionIndexEnd")
}

// SelectionIndexStart 获取选中区域开始字符索引
func (t *GuiTextedit) SelectionIndexStart() (int32, error) {
	return utils.GetInt32Property(t.comObj, "SelectionIndexStart")
}

// SelectionStartColumn 获取选中区域开始列号
func (t *GuiTextedit) SelectionStartColumn() (int32, error) {
	return utils.GetInt32Property(t.comObj, "SelectionStartColumn")
}

// SelectionStartLine 获取选中区域开始行号
func (t *GuiTextedit) SelectionStartLine() (int32, error) {
	return utils.GetInt32Property(t.comObj, "SelectionStartLine")
}
