package sapgui

// ContainerType 表示容器的类型。
// 字母取值 (L,T,G,S,R,B,E,F) 与 SAP GUI Scripting API 8.00 PL08 第 142 页
// "Attributes of containers in general" 一致，用于列表结构（如 GetListProperty）等场景。
// 注意：GuiComponent.ContainerType 属性在 API 中为 Byte (TRUE/FALSE)，表示是否为容器，
// 返回值为 "0"/"1" 时对应该属性，非字母码。
type ContainerType string

const (
	ContainerTypeList     ContainerType = "L" // Entire list
	ContainerTypeTable    ContainerType = "T" // A table
	ContainerTypeGroup    ContainerType = "G" // A group inside a table
	ContainerTypeSubgroup ContainerType = "S" // A subgroup (inside a group)
	ContainerTypeRow      ContainerType = "R" // A line in the body of a table
	ContainerTypeTextBox  ContainerType = "B" // A text box
	ContainerTypeTree     ContainerType = "E" // A tree
	ContainerTypeFreeText ContainerType = "F" // Simple "free" text outside any box
)

// String 返回容器类型的可读描述
func (c ContainerType) String() string {
	switch c {
	case ContainerTypeList:
		return "Entire List"
	case ContainerTypeTable:
		return "Table"
	case ContainerTypeGroup:
		return "Group"
	case ContainerTypeSubgroup:
		return "Subgroup"
	case ContainerTypeRow:
		return "Row"
	case ContainerTypeTextBox:
		return "Text Box"
	case ContainerTypeTree:
		return "Tree"
	case ContainerTypeFreeText:
		return "Free Text"
	default:
		return "Unknown (" + string(c) + ")"
	}
}
