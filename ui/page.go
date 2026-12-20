package ui

import (
	"slices"

	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
)

// Eine Anwendung besteht aus ein oder mehreren Layer mit wiederum ein oder mehreren Pages.
//
// Pages werden von links nach rechts angeordnet und mit ein Slide-Animation
// angezeigt.
//
// Pages werden mit den Funktionen [Application.PushPage], [Application.PushPageOnNewLayer] und
// [Application.PopPage] verwaltet.
//
// Jede Page enthält auch eine eigene Event-Loop: Durch Push wird die Loop gestartet, mit Pop wieder
// beendet. So kann eine Seite auf den Ende einer anderen Seite warten.
//
// Ein Layer besteht wiederum aus einer oder mehreren Pages. [Application.PushPage] zeigt eine Seite
// immer am obersten Layer an. [Application.PopPage] entfernt die aktuelle Page vom obersten Layer.
// Sobald der Layer leer ist, wird er entfernt.
//
// Eine Page hat auch eine eigene [Page.KeyMap], welche Shortcuts behandelt, die von keinem
// anderen Widget der Page behandelt werden.
//
// Eine Page verwaltet den Focus der Child-Widgets. Mit [Page.SetFocusOrder] müssen focusierbare Widgets
// der Focus-Reihenfolge hinzugefügt werden.
//
// Ebenso kann eine Page den Titel in der Titlebar ([Application.SetTitlebarEnabled]) setzen und
// auch bestimmen, was passiert, wenn der Window-Manager die Applikation schließen möchte ([Page.Setclosable]).
type Page struct {
	// ist per Default nil.
	keyMap keys.KeyMap

	child Widget
	area  geo.Area

	title      string
	titleIsSet bool

	closable      bool
	closableIsSet bool

	focusOrder []Widget
	focusIndex int

	onWindowClose func()
	onPushing     func()
	onPushed      func()
	onPopping     func()
	onPopped      func()
}

func NewPage() *Page {
	return &Page{}
}

//--------------------------------------------------------------------------------
// Einstellungen
//--------------------------------------------------------------------------------

func (page *Page) Area() geo.Area {
	return page.area
}

func (page *Page) SetKeyMap(km keys.KeyMap) *Page {
	page.keyMap = km
	return page
}

// Liefert die KeyMap der Page.
func (page *Page) KeyMap() keys.KeyMap {
	return page.keyMap
}

// Setzt das Child-Widget.
func (page *Page) SetChild(child Widget) *Page {
	page.child = child
	return page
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
func (page *Page) OnWindowClose(cb func()) *Page {
	page.onWindowClose = cb
	return page
}

func (page *Page) OnPushing(cb func()) *Page {
	page.onPushing = cb
	return page
}

// Wird aufgerufen, sobald die Page fertig gepusht ist.
func (page *Page) OnPushed(cb func()) *Page {
	page.onPushed = cb
	return page
}

func (page *Page) OnPopping(cb func()) *Page {
	page.onPopping = cb
	return page
}

func (page *Page) OnPopped(cb func()) *Page {
	page.onPopped = cb
	return page
}

func (page *Page) pushing() {
	if page.onPushing != nil {
		page.onPushing()
	}
}

func (page *Page) pushed() {
	page.FocusFirst()
	if page.onPushed != nil {
		page.onPushed()
	}
}

func (page *Page) popping() {
	if page.onPopping != nil {
		page.onPushing()
	}
}

func (page *Page) popped() {
	if page.onPopped != nil {
		page.onPopped()
	}
}

//--------------------------------------------------------------------------------
// Window-Config
//--------------------------------------------------------------------------------

func (page *Page) SetWindowTitle(title string) *Page {
	page.title = title
	page.titleIsSet = true
	return page
}

func (page *Page) SetWindowClosable(closable bool) *Page {
	page.closable = closable
	page.closableIsSet = true
	return page
}

//--------------------------------------------------------------------------------
// Focus
//--------------------------------------------------------------------------------

// Setzt die Focus-Reihefolge.
func (page *Page) SetFocusOrder(widgets ...Widget) *Page {
	page.focusOrder = widgets
	page.focusIndex = 0
	return page
}

// Das `widget` möchte gerne den Focus haben.
//
// [Page] ist für die Focus-Reihenfolge zuständig
// und entscheidet, ob das Widget den Focus bekommt oder nicht.
//
// Es leitet das Event an alle in der Focus-Order aufgelistete
// Widgets weiter. So kann das Widget feststellen, ob es fokusiert ist oder
// nicht.
func (page *Page) FocusWidget(widget Widget) *Page {
	idx := slices.Index(page.focusOrder, widget)
	if idx >= 0 {
		page.changeFocusIndex(idx)
	}
	return page
}

// Versucht das nächste Widget in der Focus-Order zu fokusieren.
//
// Siehe [Page.SetFocusOrder].
func (page *Page) FocusNext() {
	page.changeFocusIndex(page.focusIndex + 1)
}

func (page *Page) changeFocusIndex(idx int) {
	if len(page.focusOrder) == 0 {
		return
	}

	if idx >= len(page.focusOrder) {
		idx = 0
	} else if idx < 0 {
		idx = len(page.focusOrder) - 1
	}

	unfocusedWidget := page.focusOrder[page.focusIndex]
	focusedWidget := page.focusOrder[idx]

	page.focusIndex = idx

	App.AddCallback(func() {
		if unfocusedWidget != focusedWidget {
			unfocusedWidget.HandleEvent(&evt.FocusEvent{
				Focused: false,
			})
		}
		focusedWidget.HandleEvent(&evt.FocusEvent{
			Focused: true,
		})
	})

}

// Versucht das vorige Widget in der Focus-Order zu fokusieren.
//
// Siehe [Page.SetFocusOrder].
func (page *Page) FocusPrev() {
	page.changeFocusIndex(page.focusIndex - 1)
}

// Versucht das erste Widget zu focusieren.
//
// Siehe [Page.SetFocusOrder].
func (page *Page) FocusFirst() {
	page.changeFocusIndex(0)
}

// Versucht das letzt Widget zu focusieren.
//
// Siehe [Page.SetFocusOrder].
func (page *Page) FocusLast() {
	page.changeFocusIndex(len(page.focusOrder) - 1)
}

// Liefert das aktuell fokusierte Widget.
func (page *Page) FocusedWidget() Widget {
	if len(page.focusOrder) == 0 {
		return nil
	}
	return page.focusOrder[page.focusIndex]
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (page *Page) draw(c *Canvas, area geo.Area) {
	page.area = area
	if page.child != nil {
		page.child.Draw(c, area)
	}
}

func (page *Page) sendReleaseEvents() {
	page.handleEvent(&evt.ButtonEvent{
		Button: evt.LeftButton,
		State:  evt.Released,
	})
	page.handleEvent(&evt.ButtonEvent{
		Button: evt.RightButton,
		State:  evt.Released,
	})
	page.handleEvent(&evt.MouseMovedEvent{
		Point: geo.PointAt(100000, 100000),
	})
}

func (page *Page) handleEvent(event evt.Event) {
	// Input-Events NUR an focusierte Widgets weitergeben!
	if _, ok := event.(*evt.InputEvent); ok {
		if w := page.FocusedWidget(); w != nil {
			w.HandleEvent(event)
		}
		return
	}

	// Shortcuts als erstes an das focusierte Widget senden.
	if _, ok := event.(*evt.ShortcutEvent); ok {
		if w := page.FocusedWidget(); w != nil {
			w.HandleEvent(event)
			if event.IsConsumed() {
				return
			}
		}
	}

	// Der Child-EventHandler hat Vorrang
	if page.child != nil {
		page.child.HandleEvent(event)
		if event.IsConsumed() {
			return
		}
	}

	// einige Events behandelt wie Page selbst
	switch ev := event.(type) {
	case *evt.ShortcutEvent:
		if len(page.focusOrder) > 0 {
			if ev.Key == keys.Tab {
				page.FocusNext()
				ev.Consume()
				return
			} else if ev.Key == keys.Tab.WithShift() {
				page.FocusPrev()
				ev.Consume()
				return
			}
		}
		if page.KeyMap().Invoke(ev.Key) {
			ev.Consume()
		}
	}

}
