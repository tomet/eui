package ui

import "github.com/tomet/buttons/geo"
import "github.com/tomet/buttons/evt"

type Widget interface {
	PreferredSize() (w, h float64)
	Draw(c *Canvas, area geo.Area)
	HandleEvent(ev evt.Event)
}
