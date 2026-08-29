package ui

import (
	"slices"

	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
)

// Ist ein unsichtbarer Bereich, der nur dazu dient,
// Events zu behandeln (z.B. [EventArea.OnWindowClose]) oder
// aktuelle Einstellungs-Events zu beantworten ([EventArea.SetWindowCloseable]).
//
// Ausserdem verwaltet [EventArea] die aktuelle Fokus-Reihenfolge und liefert an
// [Window.FocusedWidget] das aktuell fokussierte Widget.
type EventArea struct {
	// ist per Default nil.
	KeyMap keys.KeyMap

	child Widget
	area  geo.Area

	title      string
	titleIsSet bool

	closeable      bool
	closeableIsSet bool

	mapped  bool
	added   bool
	started bool

	focusOrder []Widget
	focusIndex int

	onAdded       func()
	onRemoved     func()
	onWindowClose func()
	onUpdate      func()
	onStartup     func()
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

func (ea *EventArea) SetKeyMap(km keys.KeyMap) *EventArea {
	ea.KeyMap = km
	return ea
}

// Setzt das Child-Widget. Der [EventArea] ist immer genauso groß, wie das
// Child-Widget.
func (ea *EventArea) SetChild(child Widget) *EventArea {
	ea.child = child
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

// Wird für jeden Update-Cycle einmal aufgerufen (entspricht ungefähr einem Frame, also 1/60 Sekunde).
func (ea *EventArea) OnUpdate(cb func()) *EventArea {
	ea.onUpdate = cb
	return ea
}

// Wird genau einmal nach dem Programmstart aufgerufen.
//
// Der Aufruf erfolgt, NACHDEM das EventArea gemappt ist (also einmal gezeichnet wurde).
// So können Funktionen, welche auf die Größe eines Widgets angewiesen sind, verwendet werden.
func (ea *EventArea) OnStartup(cb func()) *EventArea {
	ea.onStartup = cb
	return ea
}

func (ea *EventArea) OnAdded(cb func()) *EventArea {
	ea.onAdded = cb
	return ea
}

func (ea *EventArea) OnRemoved(cb func()) *EventArea {
	ea.onRemoved = cb
	return ea
}

//--------------------------------------------------------------------------------
// Window-Config
//--------------------------------------------------------------------------------

func (ea *EventArea) SetWindowTitle(title string) *EventArea {
	ea.title = title
	ea.titleIsSet = true
	return ea
}

func (ea *EventArea) SetWindowCloseable(closeable bool) *EventArea {
	ea.closeable = closeable
	ea.closeableIsSet = true
	return ea
}

//--------------------------------------------------------------------------------
// Focus
//--------------------------------------------------------------------------------

// Setzt die Focus-Reihefolge.
func (ea *EventArea) SetFocusOrder(widgets ...Widget) *EventArea {
	ea.focusOrder = widgets
	return ea
}

func (ea *EventArea) focusedWidget() Widget {
	if len(ea.focusOrder) == 0 {
		return nil
	}

	if ea.focusIndex >= 0 && ea.focusIndex < len(ea.focusOrder) {
		return ea.focusOrder[ea.focusIndex]
	}

	return nil
}

func (ea *EventArea) changeFocus(newIndex int) {
	if len(ea.focusOrder) == 0 {
		return
	}

	if newIndex < 0 {
		newIndex = len(ea.focusOrder) - 1
	} else if newIndex >= len(ea.focusOrder) {
		newIndex = 0
	}

	ea.focusIndex = newIndex

	if ea.child != nil {
		ea.child.HandleEvent(&evt.FocusChangedEvent{
			Target: ea.focusOrder[newIndex],
		})
	}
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
	ea.mapped = true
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
	case *evt.GetFocusedWidgetEvent:
		ev.FocusedWidget = ea.focusedWidget()
		ev.Consume()
		return
	case *evt.FocusRequestEvent:
		if len(ea.focusOrder) == 0 {
			ev.Consume()
			return
		}

		switch ev.Target {
		case evt.FocusNext:
			ea.changeFocus(ea.focusIndex + 1)
		case evt.FocusPrev:
			ea.changeFocus(ea.focusIndex - 1)
		case evt.FocusFirst:
			ea.changeFocus(0)
		case evt.FocusLast:
			ea.changeFocus(len(ea.focusOrder) - 1)
		default:
			ea.changeFocus(slices.Index(ea.focusOrder, ev.Target.(Widget)))
		}
	case *evt.UpdateEvent:
		if ea.titleIsSet {
			Win.title = ea.title
		}
		if ea.closeableIsSet {
			Win.closeable = ea.closeable
		}
		if ea.mapped {
			if !ea.started && ea.onStartup != nil {
				ea.onStartup()
				ea.started = true
			}
			if ea.onUpdate != nil {
				ea.onUpdate()
				ev.Consume()
			}
		}
	case *evt.WindowCloseEvent:
		if ea.onWindowClose != nil {
			ev.Consume()
			ea.onWindowClose()
		}
	case *evt.ShortcutEvent:
		if len(ea.focusOrder) > 0 {
			if ev.Key == keys.Tab {
				ea.changeFocus(ea.focusIndex + 1)
				ev.Consume()
				return
			} else if ev.Key == keys.Tab.WithShift() {
				ea.changeFocus(ea.focusIndex - 1)
				ev.Consume()
				return
			}
		}
		if ea.KeyMap.Invoke(ev.Key) {
			ev.Consume()
		}
	}
}
