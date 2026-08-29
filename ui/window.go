package ui

import (
	"os"
	"path/filepath"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
)

var (
	// Die Window-Instanz (Singleton-Objekt).
	// Für die gesamte Anwendung gibt es nur EIN Window-Objekt!
	Win = &Window{}
)

// Es gibt nur EINE [Window]-Instanz in der gesamten Anwendung. Siehe [Win].
type Window struct {
	id   string
	area geo.Area

	wmClass string

	title        string
	defaultTitle string

	closeable        bool
	defaultCloseable bool

	titleBar *titleBar
	tipBar   tipBar

	layers []Widget

	nextFocusRequestEvent *evt.FocusRequestEvent

	configChanged bool
}

func (win *Window) initWithDefaults() {
	win.SetSize(800, 600)
	win.SetMinSize(100, 100)
	win.closeable = true
	win.defaultCloseable = true

	win.wmClass = "ButtonsApp"
	if exe, err := os.Executable(); err == nil {
		wmClass := filepath.Base(exe)
		if len(wmClass) > 0 {
			runes := []rune(wmClass)
			runes[0] = unicode.ToUpper(runes[0])
			win.wmClass = string(runes)
		}
		win.title = wmClass
		win.defaultTitle = wmClass
	}
}

// Liefert die gobar-Window-Id des Fensters.
func (win *Window) Id() string {
	return win.id
}

// Liefert die Window-Klasse des Fensters.
//
// Falls [Window.SetWmClass] nicht aufgerufen wurde, wird die
// Window-Klasse aus dem Namen des Executables generiert.
func (win *Window) WmClass() string {
	return win.wmClass
}

// Setzt die Window-Klasse des Fensters.
//
// Per Default wird der Namen des Executables mit grossem Anfangsbuchstaben
// verwendet.
func (win *Window) SetWmClass(wmclass string) *Window {
	win.wmClass = wmclass
	return win
}

// Setzt den Titel des Fensters und auch den Titel in einer eventuell
// aktivierten Titleleiste ([Window.SetTitlebarEnabled]).
//
// Dieser Standard-Titel kann z.B. von [EventArea.SetWindowTitle] überschrieben werden.
func (win *Window) SetDefaultTitle(title string) *Window {
	ebiten.SetWindowTitle(title)
	win.defaultTitle = title
	return win
}

// Aktiviert/deaktiviert die Titelleiste mit Titel und Close-Button.
func (win *Window) SetTitlebarEnabled(enabled bool) *Window {
	if enabled {
		win.titleBar = &titleBar{}
	} else {
		win.titleBar = nil
	}
	return win
}

func (win *Window) Closeable() bool {
	return win.closeable
}

// Kann das Fenster vom WindowManger oder über den Close-Button
// der internen Titelleiste ([Window.SetTitlebarEnabled]) geschlossen werden?
//
// Falls `closeable` false ist, wird der Close-Button in der Titelleiste
// ausgegraut.
//
// Dies ist die Standard-Einstellung für das Fenster. Die Einstellung kann
// z.B. von [EventArea.SetWindowCloseable] überschrieben werden.
func (win *Window) SetDefaultCloseable(closeable bool) *Window {
	win.defaultCloseable = closeable
	return win
}

func (win *Window) SetSize(w, h int) *Window {
	ebiten.SetWindowSize(w, h)
	return win
}

func (win *Window) SetMinSize(minW, minH int) *Window {
	ebiten.SetWindowSizeLimits(minW, minH, -1, -1)
	return win
}

func (win *Window) SetPos(x, y int) *Window {
	ebiten.SetWindowPosition(x, y)
	return win
}

// Liefert den aktuellen TopLayer oder `nil`.
func (win *Window) TopLayer() Widget {
	if len(win.layers) == 0 {
		return nil
	}
	return win.layers[len(win.layers)-1]
}

// Pusht einen neuen Layer auf den Layer-Stack.
//
// Normalerweise gibt es einen Grund-Layer und ein oder mehrere
// Layer darüber, z.B. für Dialog-Boxen.
//
// Nur der [Window.TopLayer] erhält Eingabe-Events.
func (win *Window) PushLayer(layer Widget) *Window {
	win.layers = append(win.layers, layer)
	return win
}

// Entfernt den [Window.TopLayer] vom Layer-Stack.
func (win *Window) PopLayer() Widget {
	if len(win.layers) == 0 {
		return nil
	}
	l := win.TopLayer()
	win.layers = win.layers[:len(win.layers)-1]
	return l
}

//--------------------------------------------------------------------------------
// Gobar-Aktionen
//--------------------------------------------------------------------------------

// Versteckt das Fenster mit "gobar win hide WIN"
func (win *Window) Hide() *Window {
	gobar("win", "hide", win.Id())
	return win
}

// Verwendet 'gobar win resize' um die Fenstergröße zu ändern.
//
// [Window.SetSize] verwendet hingegen ebiten.
func (win *Window) Resize(w, h int) *Window {
	gobar("win", "resize", win.Id(), w, h)
	return win
}

// Verwendet 'gobar win move to' um das Fenster zu verschieben.
//
// [Window.SetPos] verwendet hingegen ebiten.
func (win *Window) MoveTo(x, y int) *Window {
	gobar("win", "move", "to", win.Id(), x, y)
	return win
}

// Verschiebt das Fenster auf die angegebene GoBarPage (gobar win move topage WIN PAGE).
func (win *Window) MoveToPage(page GoBarPage) *Window {
	gobar("win", "move", "topage", win.Id(), page.String())
	return win
}

// Aktiviert das Fenster (gobar win activate WIN).
func (win *Window) Activate() *Window {
	gobar("win", "activate", win.Id())
	return win
}

// Verschiebt das Fenster so, daß es vollständig sichtbar ist.
func (win *Window) Adjust() *Window {
	gobar("win", "adjust", win.Id())
	return win
}

//--------------------------------------------------------------------------------
// Focus
//--------------------------------------------------------------------------------

// Das `widget` möchte gerne den Focus haben.
//
// [EventArea] ist für die Focus-Reihenfolge zuständig
// und entscheidet, ob das Widget den Focus bekommt oder nicht.
//
// Es leitet das Event an alle in der Focus-Order aufgelistete
// Widgets weiter. So kann das Widget feststellen, ob es fokusiert ist oder
// nicht.
func (win *Window) RequestFocus(target evt.FocusTarget) *Window {
	win.nextFocusRequestEvent = &evt.FocusRequestEvent{
		Target: target,
	}
	return win
}

// Versucht das nächste Widget in der Focus-Order zu fokusieren.
//
// Siehe [EventArea.SetFocusOrder].
func (win *Window) FocusNext() {
	win.nextFocusRequestEvent = &evt.FocusRequestEvent{
		Target: evt.FocusNext,
	}
}

// Versucht das vorige Widget in der Focus-Order zu fokusieren.
//
// Siehe [EventArea.SetFocusOrder].
func (win *Window) FocusPrev() {
	win.nextFocusRequestEvent = &evt.FocusRequestEvent{
		Target: evt.FocusNext,
	}
}

// Liefert das aktuell fokusierte Widget.
func (win *Window) FocusedWidget() Widget {
	if tl := win.TopLayer(); tl != nil {
		ev := &evt.GetFocusedWidgetEvent{}
		tl.HandleEvent(ev)
		if ev.IsConsumed() && ev.FocusedWidget != nil {
			return ev.FocusedWidget.(Widget)
		}
	}
	return nil
}

func (win *Window) IsFocused(widget Widget) bool {
	return win.FocusedWidget() == widget
}
