package ui

import (
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/theme"
)

type titleBar struct {
	area    geo.Area
	btnArea geo.Area

	closeHovered bool
	closePressed bool
	closeClicked bool
}

func (t *titleBar) PreferredSize() (w, h float64) {
	return -1, theme.RowHeight
}

func (t *titleBar) HandleEvent(event evt.Event) (handled bool) {
	if !Win.closeable{
		return false
	}

	switch ev := event.(type) {
	case *evt.MouseMovedEvent:
		t.closeHovered = false
		if ev.IsOver(t.area) {
			if ev.IsOver(t.btnArea) {
				t.closeHovered = true
			}
			return true
		}
	case *evt.ButtonEvent:
		t.closePressed = false
		if ev.LeftPressedWithin(t.btnArea) {
			t.closePressed = true
			return true
		}
	case *evt.ClickEvent:
		if ev.LeftClickedWithin(t.btnArea) {
			t.closePressed = false
			t.closeClicked = true
			return true
		}
	}
	return false
}

func (t *titleBar) Draw(c *Canvas, area geo.Area) {
	t.area = area

	c.SetFillColor(theme.Blue).
		FillArea(area)

	area = area.ShrinkLeft(theme.Space).ShrinkRight(theme.Space)

	t.btnArea = geo.SquareOfSize(theme.IconSize).AlignInsideOf(area, geo.CenterRight)

	if t.closeHovered || t.closePressed {
		if t.closePressed {
			c.SetFillColor(theme.Blue.ScaleBrightness(0.8))
		} else {
			c.SetFillColor(theme.Blue.ScaleBrightness(1.2))
		}
		c.FillArea(t.btnArea)
	}

	crossArea := t.btnArea.ShrinkAll(theme.SmallSpace)
	
	if Win.closeable {
		c.SetStrokeColor(theme.White)
	} else {
		c.SetStrokeColor(theme.Gray)
	}
	
	c.SetStrokeWidth(2.0).
		StrokeRoundLine(crossArea.X, crossArea.Y, crossArea.X2(), crossArea.Y2()).
		StrokeRoundLine(crossArea.X, crossArea.Y2(), crossArea.X2(), crossArea.Y)

	c.SetFont(theme.Font).
		SetPrintColor(theme.White).
		SetAlign(geo.CenterLeft).
		PrintInsideOf(area, Win.title)
}
