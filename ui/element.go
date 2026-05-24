package ui

import "github.com/tomet/buttons/dim"

type Element interface {
	Dim() dim.Dim
	// Draw(*draw.Canvas)
	// HandleEvent(event.Event)
}
