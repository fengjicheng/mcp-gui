package sapgui

import "fmt"

// GuiImageType 定义了 GUI 支持的图像格式
type GuiImageType int

const (
	GuiImageBMP  GuiImageType = 0
	GuiImageJPEG GuiImageType = 1
	GuiImageGIF  GuiImageType = 2
	GuiImagePNG  GuiImageType = 2 // 注意：与 GIF 值相同
)

// String 返回图像格式的名称
func (i GuiImageType) String() string {
	switch i {
	case GuiImageBMP:
		return "BMP"
	case GuiImageJPEG:
		return "JPEG"
	case GuiImageGIF:
		// 由于 GIF 和 PNG 值相同，此处返回两者皆可
		// 但在逻辑上，switch 会命中第一个匹配到的常量
		return "GIF/PNG"
	default:
		return fmt.Sprintf("UnknownImageType(%d)", i)
	}
}
