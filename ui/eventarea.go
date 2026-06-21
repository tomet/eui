package ui

import (
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/keys"
	"github.com/tomet/buttons/utl"
)

// Ist ein unsichtbarer Bereich, der nur dazu dient,
// Events zu behandeln (z.B. [EventArea.OnWindowClose]) oder
// aktuelle Einstellungs-Events zu beantworten ([EventArea.SetWindowCloseable]).
type EventArea struct {
	// ist per Default nil.
	Keymap keys.Keymap
	
	child Widget
	area  geo.Area

	windowCloseable bool
	windowTitle     string

	onWindowClose func()
}

// Erzeugt ein EventArea, welches den gesamten, verfügbaren Bereich ausfüllt.
func NewEventArea() *EventArea {
	return &EventArea{}
}

//--------------------------------------------------------------------------------
// Einstellungen
//--------------------------------------------------------------------------------

func (ea *EventArea) Area() geo.Area {
	return ea.area
}

func (ea *EventArea) SetKeymap(km keys.Keymap) *EventArea {
	ea.Keymap = km
	return ea
}

// Setzt das Child-Widget. Der [EventArea] ist immer genauso groß, wie das
// Child-Widget.
func (ea *EventArea) SetChild(child Widget) *EventArea {
	ea.child = child
	return ea
}

// Ist das Window schließbar und der Close-Button in der Titelleiste aktiviert?
func (ea *EventArea) SetWindowCloseable(closeable bool) *EventArea {
	ea.windowCloseable = closeable
	return ea
}

// Der Titel des Fensters.
func (ea *EventArea) SetWindowTitle(fmtOrArg ...any) *EventArea {
	ea.windowTitle = utl.FmtOrToStr(fmtOrArg)
	return ea
}

//--------------------------------------------------------------------------------
// Event-Handler
//--------------------------------------------------------------------------------

// Wird aufgerufen, wenn versucht wird das Fenster zu schließen.
//
// Dies kann entweder durch den Close-Button in einer aktivierten Titleleiste
// oder durch eine Close-Kommando des Window-Managers ausgelöst werden.
//
// Um die Anwendung tatsächlich zu beenden, muss `cb` z.B. [App.Quit] aufrufen.
func (ea *EventArea) OnWindowClose(cb func()) *EventArea {
	ea.onWindowClose = cb
	return ea
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (ea *EventArea) PreferredSize() (w, h float64) {
	if ea.child != nil {
		return ea.child.PreferredSize()
	}
	return -1, -1
}

func (ea *EventArea) Draw(c *Canvas, area geo.Area) {
	ea.area = area
	if ea.child != nil {
		ea.child.Draw(c, area)
	}
}

func (ea *EventArea) HandleEvent(event evt.Event) {
	// Der Child-EventHandler hat Vorrang
	if ea.child != nil {
		ea.child.HandleEvent(event)
		if event.IsConsumed() {
			return
		}
	}

	switch ev := event.(type) {
	case *evt.WindowConfigEvent:
		ev.Title = ea.windowTitle
		ev.Closeable = ea.windowCloseable
		ev.Consume()
		return
	case *evt.WindowCloseEvent:
		if ea.onWindowClose != nil {
			ea.onWindowClose()
			ev.Consume()
		}
	case *evt.ShortcutEvent:
		if ea.Keymap.Invoke(ev.Key) {
			ev.Consume()
		}
	}
}
