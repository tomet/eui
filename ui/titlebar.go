package ui

import (
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
	"github.com/tomet/inline"
)

type titleBar struct {
	area    geo.Area
	btnArea geo.Area

	title    string
	closable bool

	windowIsFocused bool
	closeHovered    bool
	closePressed    bool
	closeClicked    bool
}

func newTitleBar() *titleBar {
	return &titleBar{}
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
			ev.Consume()
		}
	case *evt.ButtonEvent:
		if ev.IsLeftClickedOn(t.btnArea) {
			t.closePressed = true
			t.closeHovered = false
			App.windowCloseRequested()
		} else {
			t.closePressed = false
			t.closeHovered = false
		}
	}
}

func (t *titleBar) Draw(c *Canvas, area geo.Area) {
	t.area = area
	
	c.SetFillColor(inline.If(t.windowIsFocused, theme.PrimaryBlue, theme.Gray)).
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

	c.SetStrokeColor(inline.If(t.closable, theme.White, theme.SecondaryBlue)).
		SetStrokeWidth(2).
		StrokeLine(crossArea.X, crossArea.Y, crossArea.RightX(), crossArea.BottomY()).
		StrokeLine(crossArea.X, crossArea.BottomY(), crossArea.RightX(), crossArea.Y)

	c.SetFont(theme.Font).
		SetPrintColor(theme.White).
		SetAlign(geo.CenterLeft).
		PrintInsideOf(area, t.title)
}
