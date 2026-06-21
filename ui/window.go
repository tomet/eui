package ui

import (
	"os"
	"path/filepath"
	"slices"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/tomet/buttons/geo"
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

	wmClass   string
	title     string
	closeable bool

	titleBar *titleBar
	tipBar   tipBar

	layers []Widget

	focusOrder     []Widget
	focusedElement Widget
}

func (win *Window) initWithDefaults() {
	win.SetSize(800, 600)
	win.SetMinSize(100, 100)
	win.closeable = true

	go func() {
		win.id = detectWindowId()
	}()

	win.wmClass = "ButtonsApp"
	if exe, err := os.Executable(); err == nil {
		wmClass := filepath.Base(exe)
		if len(wmClass) > 0 {
			runes := []rune(wmClass)
			runes[0] = unicode.ToUpper(runes[0])
			win.wmClass = string(runes)
		}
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
func (win *Window) SetTitle(title string) *Window {
	ebiten.SetWindowTitle(title)
	win.title = title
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
func (win *Window) SetCloseable(closeable bool) *Window {
	win.closeable = closeable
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
// Focus
//--------------------------------------------------------------------------------

func (win *Window) SetFocusOrder(elements []Widget) *Window {
	win.focusOrder = elements
	if len(elements) == 0 {
		win.focusedElement = nil
		return win
	}

	if win.focusedElement != nil && !slices.Contains(elements, win.focusedElement) {
		win.focusedElement = nil
	}

	if win.focusedElement == nil {
		win.focusedElement = elements[0]
	}

	return win
}

func (win *Window) FocusOrder() []Widget {
	return win.focusOrder
}

func (win *Window) FocusedElement() Widget {
	return win.focusedElement
}

func (win *Window) Focus(el Widget) *Window {
	win.focusedElement = el
	return win
}

func (win *Window) FocusFirst() *Window {
	if len(win.focusOrder) > 0 {
		win.focusedElement = win.focusOrder[0]
	} else {
		win.focusedElement = nil
	}
	return win
}

func (win *Window) FocusNext() *Window {
	if len(win.focusOrder) == 0 {
		return win
	}
	idx := slices.Index(win.focusOrder, win.focusedElement)
	idx++
	if idx >= len(win.focusOrder) {
		idx = 0
	}
	win.focusedElement = win.focusOrder[idx]
	return win
}

func (win *Window) FocusPrev() *Window {
	if len(win.focusOrder) == 0 {
		return win
	}
	idx := slices.Index(win.focusOrder, win.focusedElement)
	idx--
	if idx < 0 {
		idx = len(win.focusOrder) - 1
	}
	win.focusedElement = win.focusOrder[idx]
	return win
}

func (win *Window) IsFocused(el Widget) bool {
	return win.focusedElement == el
}
