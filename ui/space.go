package ui

import (
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
)

// Ein Widget, welches einen vertikalen bzw. horizontalen Abstand einfügt:
//
//	ui.VBar().Add(
//	  button1,
//	  ui.Space(10.0), // 10 Pixel Abstand
//	  button2,
//	  ui.Space(-1.0), // den restlichen Platz aufbrauchen
//	  quitButton,
//	)
type Space float64


// Liefert immer 0.0, 0.0. [Bar] liest immer [Space.PreferredMainAxisSize] aus.
func (s Space) PreferredSize() (prefW, prefH float64) {
	return 0.0, 0.0
}

// Liefert den Ausdehnung des Spaces in der Haupt-Achse. [Bar] interpretiert diesen
// Wert je nach Ausrichtung des [Bar]. Also als vertikaler oder horizontaler Abstand.
//
// So kann der gleiche Space-Wert für horizontale als auch vertikale Bars verwendet werden.
func (s Space) PreferredMainAxisSize() float64 {
	return float64(s)
}

func (s Space) Draw(c *Canvas, a geo.Area) {
}

func (s Space) HandleEvent(event evt.Event) {
}
