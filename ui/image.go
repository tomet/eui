package ui

import (
	"image"
	"image/color"

	"github.com/gogpu/gg"
)

// Enthält ein Pixel-Bild. [Image] basiert auf [github.com/gogpu/gg.ImageBuf] und
// implementiert das [image.Image] Interface.
//
// [Image] wird sowohl für normale Bilder als auch für Icons verwendet.
//
// Mit dem Tool `eui-icons(1)` können SVG-Icons in go-Code umgewandelt und im Package `icons` des
// jeweiligen Projekts gespeichert werden. So sind die Icons sofort nach dem Programmstart
// verfügbar und müssen auch nicht gecacht werden.
type Image struct {
	imageBuf   *gg.ImageBuf
	colorModel color.Model
	w, h       int
}

func NewImageFromBytes(w, h int, data []byte) *Image {
	return &Image{
		imageBuf: gg.ImageBufFromImage(
			&image.RGBA{
				Pix:    data,
				Stride: w * 4,
				Rect:   image.Rect(0, 0, w, h),
			},
		),
		colorModel: color.RGBAModel,
		w:          w,
		h:          h,
	}
}

func (img *Image) WidthAndHeight() (w, h float64) {
	return float64(img.w), float64(img.h)
}

//--------------------------------------------------------------------------------
// image.Image Interface
//--------------------------------------------------------------------------------

// [image.Image] Interface.
// func (img *Image) At(x, y int) color.Color {
// r, g, b, a := img.imageBuf.GetRGBA(x, y)
// return color.RGBA{R: r, G: g, B: b, A: a}
// }

// [image.Image] Inteface.
// func (img *Image) Bounds() image.Rectangle {
// w, h := img.imageBuf.Bounds()
// return image.Rect(0, 0, w, h)
// }

// [image.Image] Interface.
// func (img *Image) ColorModel() color.Model {
// return img.image.ColorModel()
// }
