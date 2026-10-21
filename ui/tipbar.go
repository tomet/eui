package ui

import (
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
	"github.com/tomet/eui/theme"
)

type tipBar struct {
	tip      string
	shortcut keys.Key
}

func (tb *tipBar) IsVisible() bool {
	return tb.tip != "" || tb.shortcut.IsSome()
}

func (tb *tipBar) Update(tip string, shortcut keys.Key) {
	if tip != tb.tip || shortcut != tb.shortcut {
		tb.tip = tip
		tb.shortcut = shortcut
		App().RequestRedraw()
	}
}

func (tb *tipBar) Reset() {
	tb.tip = ""
	tb.shortcut = keys.NoKey
}

func (tb *tipBar) Draw(c *Canvas, area geo.Area) {
	hasText := tb.tip != ""
	hasShortcut := tb.shortcut.IsSome()

	var (
		shortcutArea geo.Area
		shortcutText string
		textArea     geo.Area
	)

	contentW := 0.0

	if hasShortcut {
		shortcutText = tb.shortcut.String()
		shortcutArea = geo.AreaOfSize(theme.SmallFont.MeasureLine(shortcutText)).
			GrowAll(theme.SmallSpace)
		contentW += shortcutArea.W
	}

	if hasText {
		textArea = geo.AreaOfSize(theme.SmallFont.MeasureLine(tb.tip))
		contentW += textArea.W
	}

	if hasText && hasShortcut {
		contentW += theme.Space
	}

	contentH := geo.Max(textArea.H, shortcutArea.H)

	tipArea := geo.AreaOfSize(contentW, contentH).
		GrowAll(theme.SmallSpace).
		AlignInsideOf(area, geo.BottomLeft)

	c.SetFillColor(theme.DarkGray.WithAlpha(0xc0)).
		FillArea(tipArea)

	contentArea := tipArea.ShrinkAll(theme.SmallSpace)

	if hasShortcut {
		shortcutArea = shortcutArea.AlignInsideOf(contentArea, geo.CenterLeft)
		c.SetFillColor(theme.SecondaryBlue).
			FillRoundArea(shortcutArea, theme.CornerRadius)
		c.SetFont(theme.SmallFont).
			SetPrintColor(theme.White).
			SetAlign(geo.Center).
			PrintInsideOf(shortcutArea, shortcutText)
	}

	if hasText {
		textArea = textArea.AlignInsideOf(contentArea, geo.CenterRight)
		c.SetFont(theme.SmallFont).
			SetPrintColor(theme.White).
			SetAlign(geo.CenterLeft).
			PrintInsideOf(textArea, tb.tip)
	}
}
