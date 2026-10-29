package ui

import (
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
)

type titleBar struct {
	area    geo.Area
	btnArea geo.Area

	title    string
	closable bool

	closeHovered bool
	closePressed bool
	closeClicked bool
}

func (t *titleBar) PreferredSize() (w, h float64) {
	return -1, theme.RowHeight
}

func (t *titleBar) HandleEvent(event evt.Event) {
	if !t.closable {
		return
	}

	switch ev := event.(type) {
	case *evt.MouseMovedEvent:
		t.closePressed = false
		if ev.IsOver(t.area) {
			t.closeHovered = ev.IsOver(t.btnArea)
			App().RequestRedraw()
			ev.Consume()
		}
	case *evt.ButtonEvent:
		if ev.IsLeftSingleClickedOn(t.btnArea) {
			// nach zweitem Cancel bricht App nach durch auf X ab!
			t.closePressed = true
			t.closeHovered = false
			App().AddCallback(func() {
				App().requestWindowClose()
			}).RequestUpdate().RequestRedraw()
		} else {
			t.closePressed = false
			t.closeHovered = false
		}
	}
}

func (t *titleBar) Draw(c *Canvas, area geo.Area) {
	t.area = area

	c.SetFillColor(theme.PrimaryBlue).
		FillArea(area)

	area = area.ShrinkLeft(theme.Space).ShrinkRight(theme.Space)

	t.btnArea = geo.SquareOfSize(theme.IconSize).AlignInsideOf(area, geo.CenterRight)

	if t.closeHovered || t.closePressed {
		if t.closePressed {
			c.SetFillColor(theme.PrimaryBlue.ScaleBrightness(0.8))
		} else {
			c.SetFillColor(theme.PrimaryBlue.ScaleBrightness(1.2))
		}
		c.FillArea(t.btnArea)
	}

	crossArea := t.btnArea.ShrinkAll(theme.SmallSpace)

	if t.closable {
		c.SetStrokeColor(theme.White)
	} else {
		c.SetStrokeColor(theme.SecondaryBlue)
	}

	c.SetStrokeWidth(2.0).
		StrokeRoundLine(crossArea.X, crossArea.Y, crossArea.RightX(), crossArea.BottomY()).
		StrokeRoundLine(crossArea.X, crossArea.BottomY(), crossArea.RightX(), crossArea.Y)

	c.SetFont(theme.Font).
		SetPrintColor(theme.White).
		SetAlign(geo.CenterLeft).
		PrintInsideOf(area, t.title)
}
