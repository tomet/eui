package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
	"unsafe"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
	"github.com/tomet/eui/theme"
	"github.com/tomet/inline"
	"github.com/tomet/must"
)

/*
#cgo pkg-config: wayland-client
#include <wayland-client.h>
#include "wlr-layer-shell-client-protocol.h"

int layer_init(
    void *display,
    void *surface,
    int position,
    int thickness
);

int layer_take_configure(int *width, int *height);
int layer_is_closed(void);
int layer_is_configured(void);
void layer_destroy(void);
*/
import "C"

const (
	// Zeitspanne zwischen zwei Klick, damit
	// ein Double-Click bzw. Tripple-Click (2 * doubleClickDuration) erkannt wird.
	doubleClickDuration = time.Millisecond * 200

	// nach 500ms ohne Aktivität schaltet die App in den Idle-Modus (keine
	// kontinulierlichen Updates/Redraws mehr).
	idleDelay = time.Millisecond * 500

	// mit maximial 60 FPS rendern
	redrawMilliseconds = 16
	redrawDelay        = time.Millisecond * redrawMilliseconds
)

var (
	// ID für das sdl.UserEvent, welches durch Application.WakeUp() in
	// die sdl-Event-Queue geschoben wird.
	wakeUpEventId uint32
)

type Application struct {
	config ApplicationConfig

	winId string

	window   *sdl.Window
	renderer *sdl.Renderer

	firstFrameDrawn bool

	canvas *Canvas

	titleBar *titleBar
	tipBar   tipBar

	layers    []*layer
	layerAnim *Animation
	pageAnim  *Animation

	animations []*Animation

	dragging *evt.Dragging

	callbacks      []func()
	callbacksMutex sync.Mutex

	// nach Shortcut das evtuell darauf folgende
	// InputEvent-Char ignorieren
	skipNextChar bool

	// z.B. für Alt-M Key-Chains
	subKeyMap keys.KeyMap

	lastActivity time.Time
	lastRedraw   time.Time

	quitTopLoop bool
	quit        bool
}

var (
	// Es gibt nur EINE Application-Instanz in der gesamten Anwendung.
	// App wird durch [ApplicationConfig.StartApp] initialisiert.
	App *Application
)

//--------------------------------------------------------------------------------
// Start
//--------------------------------------------------------------------------------

func startApplication(cfg *ApplicationConfig) *Application {
	app := &Application{
		config: *cfg,
		layers: []*layer{&layer{}},
	}

	sdlPath := filepath.Join("/usr/lib", sdl.Path())
	ttfPath := filepath.Join("/usr/lib", ttf.Path())

	// SDL3 und SDL3_ttf dynamisch laden.
	must.Succeed(sdl.LoadLibrary(sdlPath))
	sdl.SetAppMetadata("", "", cfg.class)
	must.Succeed(ttf.LoadLibrary(ttfPath))

	must.Succeed(sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS))
	must.Succeed(ttf.Init())

	props := must.Succeed2(sdl.NewProperties(map[string]any{
		"SDL.window.create.title":       cfg.title,
		"SDL.window.create.width":       int64(cfg.width),
		"SDL.window.create.height":      int64(cfg.height),
		"SDL.window.create.resizable":   cfg.resizable,
		"SDL.window.create.transparent": cfg.transparent,
	}))
	defer props.Destroy()

	// Soll die App als LayerShell laufen?
	if cfg.panelSize > 0 {
		must.Succeed(props.SetBooleanProperty("SDL.window.create.wayland.surface_role_custom", true))
	}

	// Das Application-Fenster erzeugen
	app.window = must.Succeed2(sdl.CreateWindowWithProperties(props))

	if cfg.panelSize > 0 {
		// Wayland-Objekte aus den SDL-Fenstereigenschaften auslesen.
		winProps := must.Succeed2(app.window.Properties())

		display := must.NotBeZeroValue(winProps.PointerProperty(
			sdl.PROP_WINDOW_WAYLAND_DISPLAY_POINTER,
		))

		surface := must.NotBeZeroValue(winProps.PointerProperty(
			sdl.PROP_WINDOW_WAYLAND_SURFACE_POINTER,
		))

		// Layer-Shell-Rolle zuweisen.
		must.BeZeroValue(C.layer_init(
			unsafe.Pointer(display),
			unsafe.Pointer(surface),
			C.int(cfg.panelSide),
			C.int(cfg.panelSize),
		))
		
		app.createRenderer()
		
		// Auf das erste Configure-Event warten.
		for C.layer_is_configured() == 0 {
			time.Sleep(time.Millisecond * 16)
		}
		
		// Neue Fenstergröße übernehmen.
		var width, height C.int
		if C.layer_take_configure(&width, &height) != 0 {
			app.window.SetSize(int32(width), int32(height))
		}
	} else {
		app.createRenderer()
	}

	// Blend-Mode ändern. Das ist wichtig für das Anti-Aliasing!
	must.Succeed(app.renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND))

	// Texteingabe muß gestartet werden. Ansonsten werden keine
	// EVENT_TEXT_INPUT-Events nicht ausgeliefert.
	// TODO: eventuell den TextInput nur starten, wenn ein Textfeld
	// den Focus hat...
	must.Succeed(app.window.StartTextInput())

	// SDL daran hindern, daß die App durch einen Window-Close-Request des
	// Windowmanagers geschlossen wird.
	sdl.SetEventFilter(sdl.NewEventFilter(func(ev *sdl.Event) bool {
		if ev.Type == sdl.EVENT_QUIT {
			return false
		}
		return true
	}))

	// die Titlebar auf jeden Fall erzeugen, da sie den aktuellen
	// Title speichert
	app.titleBar = newTitleBar()

	// Eine Canvas-Instanz für die gesamte Anwendung
	app.canvas = &Canvas{}

	// Für Key-Chains (z.B. "Alt-m e")
	keys.ChainFunc = func(km keys.KeyMap) {
		app.subKeyMap = km
	}

	// die globale Singleton-Variable setzen
	App = app

	return app
}

func (app *Application) createRenderer() {
	var err error
	app.renderer, err = app.window.CreateRenderer(string(app.config.renderer))
	if err != nil {
		printWarning("Erzeugen des Renderers fehlgeschlagen (verwende Fallback)", err)
		// "" als Renderer wählt den ersten, verfügbaren Renderer
		app.renderer = must.Succeed2(app.window.CreateRenderer(""))
	}
	app.renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
}

func (app *Application) shutdown() {
	if app.config.panelSize > 0 {
		if C.layer_is_closed() == 0 {
			C.layer_destroy()
		}
	}
	texturesCache.clear()
	if app.renderer != nil {
		app.renderer.Destroy()
		app.renderer = nil
	}
	if app.window != nil {
		app.window.Destroy()
		app.window = nil
	}
	ttf.Quit()
	sdl.Quit()
}

func (app *Application) loop() {
	
	for !(app.quit || app.quitTopLoop) {
		app.checkAnimations()
		app.checkCallbacks()

		var event sdl.Event
		eventReceived := false

		if len(app.animations) > 0 {
			eventReceived = sdl.WaitEventTimeout(&event, 16)
			app.lastActivity = time.Now()
		} else if time.Since(app.lastActivity) > idleDelay {
			// WaitEvent blockiert, bis ein Event eintrifft.
			// Mit App.WakeUp() wird ein Event in die Queue geschoben, was
			// wiederum WaitEvent() aufweckt.
			// Während WaitEvent() blockiert, ist die CPU-Belastung gleich 0% !!!
			sdl.WaitEvent(&event)
			eventReceived = true
		} else {
			eventReceived = sdl.WaitEventTimeout(&event, 16)
		}

		if eventReceived {
			switch event.Type {
			case sdl.EVENT_USER:
				// Da wakeUpEventId der einzige registrierte UserEvent-Typ ist,
				// ist eine Prüfung unnötig. Der einzige Sinn des Wake-Up-Events ist
				// es, sdl.WaitEvent() auf zu wecken.
			case sdl.EVENT_WINDOW_CLOSE_REQUESTED:
				app.windowCloseRequested()
			case sdl.EVENT_TEXT_INPUT:
				if app.skipNextChar {
					app.skipNextChar = false
				} else {
					textInputEvent := event.TextInputEvent()
					for _, char := range textInputEvent.Text {
						app.fireEvent(&evt.InputEvent{
							Char: char,
						})
					}
				}
			case sdl.EVENT_KEY_DOWN:
				keyboardEvent := event.KeyboardEvent()
				if key, found := keysmap[keyboardEvent.Key]; found {
					mods := sdlKeymodToModifiers(keyboardEvent.Mod)
					key = key.WithModifiers(mods)

					if app.subKeyMap != nil {
						if app.subKeyMap.Invoke(key) && key.IsInputKey() {
							app.skipNextChar = true
						}
						app.subKeyMap = nil
					} else {
						shortcutEv := &evt.ShortcutEvent{Key: key}
						app.fireEvent(shortcutEv)
						if shortcutEv.IsConsumed() && key.IsInputKey() {
							app.skipNextChar = true
						}
					}
				}
			case sdl.EVENT_MOUSE_BUTTON_DOWN, sdl.EVENT_MOUSE_BUTTON_UP:
				sdlEvent := event.MouseButtonEvent()
				if inline.IsOneOf(sdlEvent.Button, 1, 3) {
					point := geo.PointAt(int(sdlEvent.X), int(sdlEvent.Y))
					ev := &evt.ButtonEvent{
						Point:     point,
						State:     inline.If(sdlEvent.Down, evt.Pressed, evt.Released),
						Button:    inline.If(sdlEvent.Button == 1, evt.LeftButton, evt.RightButton),
						Modifiers: sdlKeymodToModifiers(sdl.GetModState()),
						Clicks:    int(sdlEvent.Clicks),
					}
					app.fireEvent(ev)
					app.dragging = ev.Dragging()
				}
			case sdl.EVENT_WINDOW_FOCUS_LOST, sdl.EVENT_WINDOW_FOCUS_GAINED:
				app.updateTitleBar()
			case sdl.EVENT_MOUSE_MOTION:
				sdlEvent := event.MouseMotionEvent()
				moveEv := &evt.MouseMovedEvent{
					Point:    geo.PointAt(int(sdlEvent.X), int(sdlEvent.Y)),
					Dragging: app.dragging,
				}
				app.fireEvent(moveEv)
				if moveEv.Tip() == nil {
					app.tipBar.Update(nil)
				} else {
					app.tipBar.Update(moveEv.Tip().(*Tip))
				}
			case sdl.EVENT_MOUSE_WHEEL:
				sdlEvent := event.MouseWheelEvent()
				wheelEv := &evt.MouseWheelEvent{
					Point:  geo.PointAt(int(sdlEvent.MouseX), int(sdlEvent.MouseY)),
					Offset: geo.PointAt(int(sdlEvent.IntegerX)*20, int(sdlEvent.IntegerY)*20),
				}
				app.fireEvent(wheelEv)
			}

			// jedes Event gilt als Activity!
			app.lastActivity = time.Now()
		}

		if time.Since(app.lastRedraw) >= redrawDelay {
			// Events können mehrmals pro Millisekunde auftreten (z.B. MouseMotionEvent).
			// Trotzdem soll nicht öfter als alle 16 ms neu gezeichnet werden!
			app.draw()

			if !app.firstFrameDrawn {
				app.firstFrameDrawn = true
				// die Minimum-Größe des Fensters kann erst NACH dem erscheinen des Fensters
				// gesetzt werden!
				if app.config.minWidth > 0 && app.config.minHeight > 0 {
					app.window.SetMinimumSize(int32(app.config.minWidth), int32(app.config.minHeight))
				}
			}
			
			app.lastRedraw = time.Now()
		} 
	}

	app.quitTopLoop = false
}

func sdlKeymodToModifiers(sdlMod sdl.Keymod) keys.Modifiers {
	var mods keys.Modifiers
	mods.SetCtrl(sdlMod&sdl.KMOD_CTRL != 0)
	mods.SetAlt(sdlMod&sdl.KMOD_ALT != 0)
	mods.SetShift(sdlMod&sdl.KMOD_SHIFT != 0)
	return mods
}

func (app *Application) quitLoop() {
	app.quitTopLoop = true
}

//--------------------------------------------------------------------------------
// Fenster-Content-Bereich
//--------------------------------------------------------------------------------

// Liefert den Content-Bereich des Fensters, also der Bereich,
// der innerhalb der Server-Side-Fensterdekoration liegt.
//
// `area.X` und `area.Y` sind dabei immer 0.
func (app *Application) WindowContentArea() geo.Area {
	iW, iH := must.Succeed3(app.window.SizeInPixels())
	return geo.AreaOfSize(int(iW), int(iH))
}

//--------------------------------------------------------------------------------
// Gobar-ID's
//--------------------------------------------------------------------------------

// Liefert die gobar-Window-Id des Fensters.
func (app *Application) WindowId() string {
	if app.winId != "" {
		return app.winId
	}
	return fmt.Sprintf("pid=%d", os.Getpid())
}

//--------------------------------------------------------------------------------
// Timer
//--------------------------------------------------------------------------------

// Führt `cb` nach Ablauf des Delay's genau einmal aus.
//
// `cb` wird im Main-Thread ausgeführt.
//
// [Application.AddTimer] ist thread-save.
func (app *Application) AddTimer(delay time.Duration, cb func()) *Application {
	go func() {
		time.Sleep(delay)
		app.AddCallback(cb)
	}()
	return app
}

//--------------------------------------------------------------------------------
// Title-Bar
//--------------------------------------------------------------------------------

func (app *Application) SetDefaultTitle(title string) *Application {
	app.config.title = title
	return app
}

func (app *Application) SetDefaultClosable(closable bool) *Application {
	app.config.closable = closable
	return app
}

func (app *Application) windowCloseRequested() {
	closable := app.config.closable

	page := app.CurrentPage()
	if page.closableIsSet {
		closable = page.closable
	}

	if closable {
		if page.onWindowClose != nil {
			page.onWindowClose()
		} else if app.config.onWindowClose != nil {
			app.config.onWindowClose()
		} else {
			app.Quit()
		}
	}
}

//--------------------------------------------------------------------------------
// Gobar-Aktionen
//--------------------------------------------------------------------------------

// Versteckt das Fenster mit "gobar win hide WIN"
func (app *Application) Hide() *Application {
	gobar("win", "hide", app.WindowId())
	return app
}

// Verwendet 'gobar win resize' um die Fenstergröße zu ändern.
func (app *Application) Resize(w, h int) *Application {
	gobar("win", "resize", app.WindowId(), w, h)
	return app
}

// Verschiebt das Fenster auf die angegebene GoBarPage (gobar win move topage WIN PAGE).
func (app *Application) MoveToGoBarPage(page GoBarPage) *Application {
	gobar("win", "move", "topage", app.WindowId(), page.String())
	return app
}

// Aktiviert das Fenster (gobar win activate WIN).
func (app *Application) Activate() *Application {
	gobar("win", "activate", app.WindowId())
	return app
}

// Verschiebt das Fenster so, daß es vollständig sichtbar ist (gobar win adjust).
func (app *Application) Adjust() *Application {
	gobar("win", "adjust", app.WindowId())
	return app
}

//--------------------------------------------------------------------------------
// Animations
//--------------------------------------------------------------------------------

func (app *Application) startAnimation(anim *Animation) {
	app.animations = append(app.animations, anim)
}

func (app *Application) checkAnimations() {
	for _, anim := range app.animations {
		anim.checkIfDone()
	}

	app.animations = slices.DeleteFunc(app.animations, (*Animation).IsDone)
}

//--------------------------------------------------------------------------------
// Update
//--------------------------------------------------------------------------------

// Weckt die [Application] auf so daß z.B.
// die mit [Application.AddCallback] hinzugefügten Callbacks innerhalb
// des Application-Threads aufgerufen werden oder die UI neu gezeichnet wird.
func (app *Application) WakeUp() *Application {
	var event sdl.Event
	event.Type = sdl.EVENT_USER
	sdl.PushEvent(&event)
	return app
}

//--------------------------------------------------------------------------------
// Callbacks
//--------------------------------------------------------------------------------

// Fügt eine neue Callback-Funktion hinzu, die beim nächsten Update innerhalb
// des Application-Threads aufgerufen wird.
//
// Ruft [Application.WakeUp] auf, so daß das Callback auch aufgerufen wird.
//
// Ist Thread-sicher.
func (app *Application) AddCallback(cb func()) *Application {
	app.callbacksMutex.Lock()
	defer app.callbacksMutex.Unlock()
	app.callbacks = append(app.callbacks, cb)
	app.WakeUp()
	return app
}

func (app *Application) checkCallbacks() {
	app.callbacksMutex.Lock()
	callbacks := slices.Clone(app.callbacks)
	app.callbacks = app.callbacks[:0]
	defer app.callbacksMutex.Unlock()

	for _, cb := range callbacks {
		cb()
	}
}

//--------------------------------------------------------------------------------
// IsActive
//--------------------------------------------------------------------------------

// Ist das Application-Fenster aktiv (hat den Focus)?
func (app *Application) IsActive() bool {
	return (app.window.Flags() & sdl.WINDOW_INPUT_FOCUS) != 0
}

//--------------------------------------------------------------------------------
// Quit
//--------------------------------------------------------------------------------

// Beendet die gesamte Anwendung.
func (app *Application) Quit() {
	app.quit = true
}

//--------------------------------------------------------------------------------
// draw
//--------------------------------------------------------------------------------

func (app *Application) draw() {
	contentArea := app.WindowContentArea()
	
	canvas := app.canvas
	canvas.clips = canvas.clips[:0]

	if app.config.transparent {
		canvas.Clear(clr.Color{A: 0})
	} else {
		canvas.Clear(clr.Black)
	}

	if app.config.titleBarEnabled {
		titleBarArea := contentArea.TopInsideBar(theme.RowHeight)
		contentArea = contentArea.ShrinkTop(theme.RowHeight)
		app.titleBar.Draw(canvas, titleBarArea)
	}

	const maxAlpha = 0x70

	if app.layerAnim.IsRunning() {
		for _, bgLayer := range app.backgroundLayers() {
			bgLayer.draw(canvas, contentArea)
		}
		progress := app.layerAnim.Progress()

		canvas.SetFillColor(clr.Black.WithAlpha(uint8(geo.Round(maxAlpha * progress)))).
			FillArea(contentArea)

		topLayerArea := contentArea.MoveDown(contentArea.H - geo.Round(float64(contentArea.H)*progress))

		app.topLayer().draw(canvas, topLayerArea)
	} else if len(app.layers) == 1 {
		app.topLayer().draw(canvas, contentArea)
	} else {
		for _, bgLayer := range app.backgroundLayers() {
			bgLayer.draw(canvas, contentArea)
		}

		canvas.SetFillColor(clr.Black.WithAlpha(maxAlpha)).
			FillArea(contentArea)

		app.topLayer().draw(canvas, contentArea)
	}

	app.tipBar.Draw(canvas, contentArea)

	app.renderer.Present()
}

//--------------------------------------------------------------------------------
// Events
//--------------------------------------------------------------------------------

func (app *Application) fireEvent(event evt.Event) {
	// Doppelten Aufruf eines Events verhindern!
	if event.IsConsumed() {
		return
	}

	// Solange ein Layer/Pages eingeblendet/ausgeblendet werden, keine Events
	// ausliefern!
	if app.layerAnim.IsRunning() || app.pageAnim.IsRunning() {
		return
	}

	// die TitleBar bekommt alle Events zuerst
	if app.titleBar != nil {
		app.titleBar.HandleEvent(event)
		if event.IsConsumed() {
			return
		}
	}

	if topLayer := app.topLayer(); topLayer != nil {
		topLayer.handleEvent(event)
	}
}

//--------------------------------------------------------------------------------
// Layer/Pages
//--------------------------------------------------------------------------------

// Liefert die aktuelle Page. Also die Top-Page des Top-Layers.
func (app *Application) CurrentPage() *Page {
	return app.topLayer().topPage()
}

// Zeigt eine neue Seite an. Die Funktion kehrt erst zurück, sobald
// die Page wieder mit [Application.PopPage] geschlossen wird.
func (app *Application) PushPage(page *Page) *Application {
	topLayer := app.topLayer()
	isRootPage := len(app.layers) == 1 && len(topLayer.pages) == 0

	topLayer.pages = append(topLayer.pages, page)

	page.pushing()

	if isRootPage {
		// die Root-Page wird nur beim App-Start gepusht!
		app.updateTitleBar()
		app.draw()
		page.pushed()
	} else {
		app.pageAnim = AnimConfig().
			OnDone(func() {
				app.updateTitleBar()
				page.pushed()
			}).
			Start()
	}

	app.loop()

	return app
}

// Erzeugt einen neuen Layer und setzt `firstPage` als erste Page dieses
// neuen Layers.
//
// Um den Layer wieder zu schließen, müssen mit [Application.PopPage] alle Pages
// des Layers wieder entfernt werden.
//
// Ein Beispiel für einen Layer ist [github.com/tomet/eui/dlg/Dialog].
func (app *Application) PushPageOnNewLayer(firstPage *Page) *Application {
	newTopLayer := &layer{
		pages: []*Page{firstPage},
	}
	oldTopLayer := app.topLayer()

	firstPage.pushing()

	app.layers = append(app.layers, newTopLayer)

	app.layerAnim = AnimConfig().
		OnDone(func() {
			oldTopLayer.topPage().sendReleaseEvents()
			app.updateTitleBar()
			firstPage.pushed()
		}).
		Start()

	app.loop()

	return app
}

func (app *Application) updateTitleBar() {
	tb := app.titleBar

	tb.windowIsFocused = app.IsWindowFocused()
	tb.closeHovered = false
	tb.closePressed = false

	page := app.CurrentPage()

	title := inline.If(page.titleIsSet, page.title, app.config.title)
	if tb.title != title {
		tb.title = title
		app.window.SetTitle(title)
	}

	if page.closableIsSet {
		tb.closable = page.closable
	} else {
		tb.closable = app.config.closable
	}
}

// Schließt die aktuelle Page wieder. Sobald die letzte Page des ersten Layers
// geschlossen wird, wird die Anwendung beendet.
func (app *Application) PopPage() {
	topLayer := app.topLayer()

	page := topLayer.topPage()
	page.popping()

	if len(topLayer.pages) == 1 {
		if len(app.layers) == 1 {
			// Layer ist der Root-Layer: das beenden der letzten
			// Page beendet die App
			page.popped()
			app.quitLoop()
		} else {
			app.layerAnim = AnimConfig().
				SetReverse(true).
				OnDone(func() {
					app.layers = app.layers[:len(app.layers)-1]
					app.updateTitleBar()
					app.quitLoop()
					page.popped()
				}).
				Start()
		}
	} else {
		app.pageAnim = AnimConfig().
			SetReverse(true).
			OnDone(func() {
				topLayer.pages = topLayer.pages[:len(topLayer.pages)-1]
				topLayer.topPage().sendReleaseEvents()
				app.updateTitleBar()
				app.quitLoop()
				page.popped()
			}).
			Start()
	}
}

// Liefert den aktuellen obersten Layer.
// Es gibt IMMER mindestens einen Layer.
func (app *Application) topLayer() *layer {
	return app.layers[len(app.layers)-1]
}

// Liefert alle Layer, die unterhalb des Top-Layers liegen.
func (app *Application) backgroundLayers() []*layer {
	return app.layers[:len(app.layers)-1]
}

// Hat das Application-Window den Focus bzw. ist aktiviert?
func (app *Application) IsWindowFocused() bool {
	return (app.window.Flags() & sdl.WINDOW_INPUT_FOCUS) != 0
}

//--------------------------------------------------------------------------------
// Fullscreen
//--------------------------------------------------------------------------------

func (app *Application) SetFullscreen(enabled bool) *Application {
	app.window.SetFullscreen(enabled)
	return app
}

func (app *Application) IsFullscreen() bool {
	return (app.window.Flags() & sdl.WINDOW_FULLSCREEN) != 0
}
