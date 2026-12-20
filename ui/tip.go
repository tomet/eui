package ui

import (
	"fmt"

	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
)

type Tip struct {
	text       string
	shortcut   keys.Key
	location       TipLocation
	locationIsSet  bool
	widgetArea geo.Area
}

func NewTip(widgetArea geo.Area) *Tip {
	return &Tip{widgetArea: widgetArea}
}

func (tip *Tip) SetText(text string) *Tip {
	tip.text = text
	return tip
}

func (tip *Tip) SetLocation(location TipLocation) *Tip {
	tip.location = location
	tip.locationIsSet = true
	return tip
}

func (tip *Tip) Location() TipLocation {
	return tip.location
}

func (tip *Tip) LocationIsSet() bool {
	return tip.locationIsSet
}

func (tip *Tip) SetShortcut(shortcut keys.Key) *Tip {
	tip.shortcut = shortcut
	return tip
}

func (tip *Tip) WidgetArea() geo.Area {
	return tip.widgetArea
}

func (tip *Tip) HasText() bool {
	return tip != nil && tip.text != ""
}

func (tip *Tip) HasShortcut() bool {
	return tip != nil && tip.shortcut.IsSome()
}

func (tip *Tip) Shortcut() keys.Key {
	return tip.shortcut
}

func (tip *Tip) Text() string {
	return tip.text
}

func (tip *Tip) String() string {
	if tip == nil {
		return "<nil>"
	}
	return fmt.Sprintf("Tip(Text=%q Shortcut=%s WidgetArea=%s", tip.text, tip.shortcut, tip.widgetArea)
}
