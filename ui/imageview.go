package ui

import (
	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
)

// Zum Darstellen eines [Image].
type ImageView struct {
	area geo.Area

	w, h int

	borderColor     clr.Color
	backgroundColor clr.Color
	borders         geo.Sides

	align geo.Align

	image *Image

	// Default ist KeepAspectRatio | GrowToFit | ShrinkToFit
	DrawFlags DrawImageFlags
}

func NewImageView() *ImageView {
	return &ImageView{
		w:               -1,
		h:               -1,
		align:           geo.Center,
		DrawFlags:       KeepAspectRatio | GrowToFit | ShrinkToFit,
		borders:         theme.ImageView_Borders,
		backgroundColor: theme.ImageView_Background_Color,
		borderColor:     theme.ImageView_Border_Color,
	}
}

//--------------------------------------------------------------------------------
// Eigenschaften
//--------------------------------------------------------------------------------

func (iv *ImageView) SetImage(img *Image) *ImageView {
	iv.image = img
	return iv
}

func (iv *ImageView) Image() *Image {
	return iv.image
}

func (iv *ImageView) SetWidth(sizeOrWeight int) *ImageView {
	iv.w = sizeOrWeight
	return iv
}

func (iv *ImageView) SetHeight(sizeOrWeight int) *ImageView {
	iv.h = sizeOrWeight
	return iv
}

func (iv *ImageView) SetBorders(borders geo.Sides) *ImageView {
	iv.borders = borders
	return iv
}

func (iv *ImageView) SetBorderColor(color clr.Color) *ImageView {
	iv.borderColor = color
	return iv
}

func (iv *ImageView) SetBackgroundColor(color clr.Color) *ImageView {
	iv.backgroundColor = color
	return iv
}

// Setzt die Ausrichtung des Bildes innerhalb des ImageViews.
func (iv *ImageView) SetAlign(align geo.Align) *ImageView {
	iv.align = align
	return iv
}

// Setzt [ImageView.DrawFlags].
//
// Default ist [KeepAspectRatio] | [ShrinkToFit] | [GrowToFit].
func (iv *ImageView) SetDrawFlags(flags DrawImageFlags) *ImageView {
	iv.DrawFlags = flags
	return iv
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (iv *ImageView) PreferredSize() (w, h int) {
	return iv.w, iv.h
}

func (iv *ImageView) Draw(c *Canvas, a geo.Area) {
	iv.area = a

	if !iv.borders.IsZero() {
		c.SetStrokeColor(iv.borderColor).
			StrokeBorders(a, iv.borders)
		a = a.Shrink(iv.borders)
	}

	if iv.backgroundColor.IsVisible() {
		c.SetFillColor(iv.backgroundColor).
			FillArea(a)
	}

	if iv.image != nil {
		c.DrawImageInsideOf(iv.image, a, iv.align, iv.DrawFlags)
	}
}

func (iv *ImageView) HandleEvent(e evt.Event) {

}
