package ui

import (
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
)

func Field(labelWidth int, labelText string, widgets ...Widget) Widget {
	return Row().
		Add(NewLabel(labelText).
			SetWidth(labelWidth).
			SetFont(theme.SmallFont).
			SetFg(theme.DarkWhite).
			SetAlign(geo.CenterLeft),
		).
		Add(widgets...)
}
