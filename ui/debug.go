package ui

import "github.com/tomet/buttons/dbg"

var (
	// Debug-Subjekte welche mit [dbg.Enable] aktiviert werden können
	//
	// das [evt.ShortcutEvent] anzeigen
	DebugShortcuts   = dbg.NewSubject("ui.Shortcuts")
	// das [evt.ButtonEvent] anzeigen
	DebugButtons     = dbg.NewSubject("ui.Buttons")
	// das [evt.ClickEvent] anzeigen
	DebugClicks      = dbg.NewSubject("ui.Clicks")
	// das [evt.InputEvent] anzeigen
	DebugInput       = dbg.NewSubject("ui.Input")
	// das [evt.WindowCloseEvent] anzeigen
	DebugWindowClose = dbg.NewSubject("ui.WindowClose")
	// alle mit [Application.RunNewLoop] erzeugte Loops anzeigen
	DebugLoops       = dbg.NewSubject("ui.Loops")
)
