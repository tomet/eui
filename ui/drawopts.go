package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/tomet/buttons/clr"
	"github.com/tomet/buttons/geo"
)

type drawOpts struct {
	textOpts   text.DrawOptions
	pathOpts   vector.DrawPathOptions
	strokeOpts vector.StrokeOptions
}

func newDrawOpts() *drawOpts {
	return &drawOpts{}
}

func (d *drawOpts) imageOpts() *ebiten.DrawImageOptions {
	return &d.textOpts.DrawImageOptions
}

func (d *drawOpts) layoutOpts() *text.LayoutOptions {
	return &d.textOpts.LayoutOptions
}

func (d *drawOpts) at(x, y float64) *drawOpts {
	d.textOpts.GeoM.Translate(x, y)
	return d
}

func (d *drawOpts) setLineSpacing(px float64) *drawOpts {
	d.textOpts.LineSpacing = px
	return d
}

func (d *drawOpts) setStrokeWidth(w float64) *drawOpts {
	d.strokeOpts.Width = float32(w)
	return d
}

func (d *drawOpts) setColor(color clr.Color) *drawOpts {
	d.textOpts.ColorScale.ScaleWithColor(color)
	d.pathOpts.ColorScale.ScaleWithColor(color)
	return d
}

func (d *drawOpts) setAntiAlias(enabled bool) *drawOpts {
	d.pathOpts.AntiAlias = enabled
	return d
}

func (d *drawOpts) setRoundLineEnds(enabled bool) *drawOpts {
	if enabled {
		d.strokeOpts.LineCap = vector.LineCapRound
	} else {
		d.strokeOpts.LineCap = vector.LineCapButt
	}
	return d
}

func (d *drawOpts) alignInside(align geo.Align, area geo.Area) *drawOpts {
	layoutOpts := d.layoutOpts()

	x := area.X
	y := area.Y

	if align.IsHCenter() {
		layoutOpts.PrimaryAlign = text.AlignCenter
		x += (area.W / 2.0)
	} else if align.IsRight() {
		layoutOpts.PrimaryAlign = text.AlignEnd
		x += area.W
	} else {
		layoutOpts.PrimaryAlign = text.AlignStart
	}

	if align.IsVCenter() {
		layoutOpts.SecondaryAlign = text.AlignCenter
		y += (area.H / 2.0)
	} else if align.IsBottom() {
		layoutOpts.SecondaryAlign = text.AlignEnd
		y += area.H
	} else {
		layoutOpts.SecondaryAlign = text.AlignStart
	}

	return d.at(x, y)
}
