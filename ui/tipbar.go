package ui

import (
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
	"github.com/tomet/must"
)

type tipBar struct {
	defaultMode TipLocation
	tip         *Tip
}

func (tb *tipBar) Update(tip *Tip) {
	tb.tip = tip
}

func (tb *tipBar) Reset() {
	tb.tip = nil
}

func (tb *tipBar) Draw(c *Canvas, area geo.Area) {
	var (
		shortcutArea geo.Area
		shortcutText string
		textArea     geo.Area
		contentW     = 0
	)

	if tb.tip.HasShortcut() {
		shortcutText = tb.tip.Shortcut().String()
		shortcutArea = geo.AreaOfSize(theme.SmallFont.MeasureLine(shortcutText)).
			Grow(theme.Tip_Shortcut_Padding)
		contentW += shortcutArea.W
	}

	if tb.tip.HasText() {
		textArea = geo.AreaOfSize(theme.SmallFont.MeasureLine(tb.tip.Text()))
		if contentW > 0 {
			contentW += theme.Space
		}
		contentW += textArea.W
	}

	if contentW == 0 {
		return
	}

	contentH := max(textArea.H, shortcutArea.H)

	windowArea := App.WindowContentArea()
	contentArea := geo.AreaOfSize(contentW, contentH)
	widgetArea := tb.tip.WidgetArea()
	tipArea := contentArea.Grow(theme.Tip_Padding)

	location := App.config.tipLocation

	if tb.tip.LocationIsSet() {
		location = tb.tip.Location()
	}

	tipArea = placeTipArea(tipArea, widgetArea, location)

	if !windowArea.ContainsArea(tipArea) || widgetArea.Overlaps(tipArea) {
		oppositeArea := placeTipArea(tipArea, widgetArea, location.Opposite())
		if windowArea.ContainsArea(oppositeArea) && !widgetArea.Overlaps(oppositeArea) {
			tipArea = oppositeArea
		}
	}

	c.SetFillColor(theme.Tip_Background_Color).
		FillArea(tipArea)

	contentArea = contentArea.CenterInsideOf(tipArea)

	if tb.tip.HasShortcut() {
		shortcutArea = shortcutArea.AlignInsideOf(contentArea, geo.CenterLeft)
		c.SetFillColor(theme.Tip_Shortcut_Background_Color).
			FillRoundArea(shortcutArea, theme.Tip_Shortcut_CornerRadius)
		c.SetFont(theme.Tip_Shortcut_Font).
			SetPrintColor(theme.Tip_Shortcut_Text_Color).
			SetAlign(geo.Center).
			PrintInsideOf(shortcutArea, shortcutText)
	}

	if tb.tip.HasText() {
		textArea = textArea.AlignInsideOf(contentArea, geo.CenterRight)
		c.SetFont(theme.Tip_Font).
			SetPrintColor(theme.White).
			SetAlign(geo.CenterLeft).
			PrintInsideOf(textArea, tb.tip.Text())
	}
}

func placeTipArea(tipArea, widgetArea geo.Area, mode TipLocation) geo.Area {
	switch mode {
	case TipBottomLeft:
		return tipArea.AlignInsideOf(App.WindowContentArea(), geo.BottomLeft)
	case TipBottomRight:
		return tipArea.AlignInsideOf(App.WindowContentArea(), geo.BottomRight)
	case TipBelow:
		tipArea = alignLeftTo(tipArea, widgetArea)
		return tipArea.MoveBelowOf(widgetArea).MoveDown(1)
	case TipAbove:
		tipArea = alignLeftTo(tipArea, widgetArea)
		return tipArea.MoveAboveOf(widgetArea).MoveUp(1)
	}

	must.NotReach()

	return tipArea
}

func alignLeftTo(tipArea, widgetArea geo.Area) geo.Area {
	tipArea.X = widgetArea.X
	windowArea := App.WindowContentArea()
	if tipArea.RightX() > windowArea.RightX() {
		tipArea.SetRightX(windowArea.RightX())
		if tipArea.X < 0 {
			tipArea.X = 0
		}
	}
	return tipArea
}
