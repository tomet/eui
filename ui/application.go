package ui

import (
	"fmt"
	"log"
	"os"
	"slices"
	"sync"
	"time"

	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gg"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gpucontext"
	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/dbg"
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
	"github.com/tomet/eui/theme"
)

const (
	// Zeitspanne zwischen zwei Klick, damit
	// ein Double-Click bzw. Tripple-Click (2 * doubleClickDuration) erkannt wird.
	doubleClickDuration = time.Millisecond * 200

	// nach 500ms ohne Aktivität schaltet die App in den Idle-Modus (keine
	// kontinulierlichen Updates/Redraws mehr).
	idleDelay = time.Millisecond * 500
)

type Application struct {
	winId string

	area geo.Area

	defaultTitle    string
	defaultClosable bool

	ggApp        *gogpu.App 
	ggAppRunning bool
	ggWin        *gogpu.Window
	ggCanvas     *ggcanvas.Canvas
	canvas       *Canvas

	titleBar *titleBar
	tipBar   tipBar

	layers    []*layer
	layerAnim *Animation

	ackFirstLoop chan struct{}

	// Zeitpunkt des letzen Left-Button-Press Events
	lastClickTime time.Time
	// die letzten Left-Button-Press Positionen, mit einem
	// Abstand von weniger als `doubleClickDuration` Sekunden.
	// Es werden maximal Tripple-Clicks unterstützt.
	clicks []geo.Point

	dragStart  geo.Point
	dragSource any

	idleMutex       sync.Mutex
	refreshToken    *gogpu.AnimationToken
	idleTimeout     time.Time
	idleRequested   bool
	updateRequested bool
	redrawRequested bool

	callbacks      []func()
	callbacksMutex sync.Mutex

	// nach Shortcut das evtuell darauf folgende
	// InputEvent-Char ignorieren
	skipNextChar bool

	// z.B. für Alt-M Key-Chains
	subKeyMap keys.KeyMap

	quit bool
}

var (
	// Es gibt nur EINE Application-Instanz in der gesamten Anwendung.
	application *Application
)

// Liefert das [Application]-Singleton-Objekt.
//
// Wurde die Application noch nicht mit [ApplicationConfig.Run] gestartet, wird
// eine Panic mit einer entsprechenden Meldung ausgegeben.
func App() *Application {
	if application == nil {
		log.Fatal("Application wurde noch nicht mit RunAndSetApp() gestartet!")
	}
	return application
}

//--------------------------------------------------------------------------------
// Fenstergröße/Position
//--------------------------------------------------------------------------------

// Liefert die aktuelle Fenstergröße.
func (app *Application) Size() (w, h int) {
	return app.ggWin.Size()
}

// Setzt die Position des Fensters.
func (app *Application) SetPosition(x, y int) *Application {
	app.ggWin.SetPosition(x, y)
	return app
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

// Führt `cb` nach ablauf des Delay's genau einmal aus.
func (app *Application) AddTimer(delay time.Duration, cb func()) *Application {
	go func() {
		time.Sleep(delay)
		app.AddCallback(cb)
		app.RequestUpdate()
	}()
	return app
}

//--------------------------------------------------------------------------------
// Title-Bar
//--------------------------------------------------------------------------------

// Aktiviert/deaktiviert die Titelleiste mit Titel und Close-Button.
func (app *Application) SetTitlebarEnabled(enabled bool) *Application {
	if enabled {
		app.titleBar = &titleBar{}
	} else {
		app.titleBar = nil
	}
	return app
}

func (app *Application) SetDefaultTitle(title string) *Application {
	app.defaultTitle = title
	return app
}

func (app *Application) SetDefaultClosable(closable bool) *Application {
	app.defaultClosable = closable
	return app
}

func (app *Application) onWindowClose() bool {
	page := app.CurrentPage()
	if page.closableIsSet {
		if page.closable {
			if page.onWindowClose != nil {
				app.AddCallback(page.onWindowClose).
					RequestUpdate()
			} else {
				app.Quit()
			}
		}
	} else if app.defaultClosable {
		app.Quit()
	}
	return false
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
// RequestRedraw/Update
//--------------------------------------------------------------------------------

// Fordert einen Render-Durchlauf an. So bald wie möglich werden
// die [Widget.Draw]-Methoden im Render-Thread aufgerufen.
func (app *Application) RequestRedraw() *Application {
	app.idleMutex.Lock()
	defer app.idleMutex.Unlock()

	if app.refreshToken == nil && app.ggApp != nil && app.ggAppRunning {
		// print("Start redraw animation\n")
		app.refreshToken = app.ggApp.StartAnimation()
	}

	app.redrawRequested = true
	app.idleRequested = false

	app.ggApp.RequestRedraw()

	return app
}

// Weckt die [Application] auf so daß z.B.
// die mit [Application.AddCallback] hinzugefügten Callbacks innerhalb
// des Application-Threads aufgerufen werden.
func (app *Application) RequestUpdate() *Application {
	app.idleMutex.Lock()
	defer app.idleMutex.Unlock()

	if app.refreshToken == nil {
		app.refreshToken = app.ggApp.StartAnimation()
	}
	app.updateRequested = true
	app.idleRequested = false

	return app
}

// Fügt eine neue Callback-Funktion hinzu, die beim nächsten Update innerhalb
// des Application-Threads aufgerufen wird.
//
// Mit [Application.RequestUpdate] kann ein Update angefordert werden.
func (app *Application) AddCallback(cb func()) *Application {
	app.callbacksMutex.Lock()
	defer app.callbacksMutex.Unlock()
	app.callbacks = append(app.callbacks, cb)
	return app
}

//--------------------------------------------------------------------------------
// IsActive
//--------------------------------------------------------------------------------

// Ist das Application-Fenster aktiv (hat den Focus)?
func (app *Application) IsActive() bool {
	return app.ggApp.HasFocus()
}

//--------------------------------------------------------------------------------
// Quit
//--------------------------------------------------------------------------------

// Beendet die gesamte Anwendung.
func (app *Application) Quit() {
	app.AddCallback(func() {
		for _, layer := range app.layers {
			for _, page := range layer.pages {
				page.quit()
			}
		}
	}).RequestUpdate()
}

//--------------------------------------------------------------------------------
// gogpu.App().OnUpdate
//--------------------------------------------------------------------------------

// Wird immer dann aufgerufen, wenn ein oder mehrere Events ausgelöst wurden.
//
// Wenn eine Animation läuft (siehe [AnimationConfig.Start]), wird onUpdate() etwa alle
// 1/60 Sekunden aufgerufen.
//
// onUpdate() und onDraw() laufen zwar in verschiedenen Threads (Main und Render-Thread), sind
// aber synchronisiert! onDraw() wird immer erst nach dem Ende von onUpdate() aufgerufen, falls
// RequestRedraw() aufgerufen wurde!
func (app *Application) onUpdate(delta float64) {
	// App().updateRequested() führte dazu, daß onUpdate() aufgerufen wurde.
	// app.updateRequested zurücksetzten und am Ende von onUpdate() ggf. die WakeupAnimation stoppen.
	app.idleMutex.Lock()
	app.updateRequested = false
	if app.redrawRequested {
		app.ggApp.RequestRedraw()
	}
	app.idleMutex.Unlock()

	if app.layerAnim.IsDone() {
		for {
			inputEvent, ok := app.ggApp.PollInputEvent()
			if !ok {
				break
			}

			switch ev := inputEvent.(type) {
			case gpucontext.KeyEvent:
				if !ev.Pressed {
					continue
				}

				key, found := keysmap[ev.Key]
				if !found {
					continue
				}

				firesCharEvent := key.IsInputKey()

				if (ev.Mods & gpucontext.ModShift) != 0 {
					key = key.WithShift()
				}
				if (ev.Mods & gpucontext.ModControl) != 0 {
					key = key.WithCtrl()
					app.skipNextChar = firesCharEvent
				}
				if (ev.Mods & gpucontext.ModAlt) != 0 {
					key = key.WithAlt()
					app.skipNextChar = firesCharEvent
				}

				if app.subKeyMap != nil {
					cmd := app.subKeyMap[key]
					app.subKeyMap = nil
					if cmd != nil {
						cmd()
					}
					app.skipNextChar = true
				} else {
					shortcutEv := &evt.ShortcutEvent{Key: key}

					if widget := App().CurrentPage().FocusedWidget(); widget != nil {
						widget.HandleEvent(shortcutEv)
					}

					if !shortcutEv.IsConsumed() {
						App().fireEvent(shortcutEv)
					}

					if shortcutEv.IsConsumed() {
						app.skipNextChar = firesCharEvent
					}
				}
			case gpucontext.CharEvent:
				if app.skipNextChar {
					app.skipNextChar = false
				} else if widget := App().CurrentPage().FocusedWidget(); widget != nil {
					widget.HandleEvent(&evt.InputEvent{
						Char: ev.Char,
					})
				}
			case gpucontext.ScrollEvent:
				wheelEv := &evt.MouseWheelEvent{
					Point:  geo.PointAt(ev.X, ev.Y),
					Offset: geo.Point{X: -ev.DeltaX, Y: -ev.DeltaY},
				}
				app.fireEvent(wheelEv)
				if wheelEv.IsConsumed() {
					app.RequestRedraw()
				}
			case gpucontext.PointerEvent:
				mousePoint := geo.PointAt(ev.X, ev.Y)
				switch ev.Type {
				case gpucontext.PointerMove:
					e := &evt.MouseMovedEvent{
						Point:      mousePoint,
						DragSource: app.dragSource,
						DragStart:  app.dragStart,
					}
					app.fireEvent(e)
					app.tipBar.Update(e.Tip, e.Shortcut)
					app.RequestRedraw()
				case gpucontext.PointerDown:
					if ev.Button == gpucontext.ButtonLeft {
						mods := keys.NoModifiers

						if ev.Modifiers.HasAlt() {
							mods = mods.WithAlt()
						}
						if ev.Modifiers.HasControl() {
							mods = mods.WithCtrl()
						}
						if ev.Modifiers.HasShift() {
							mods = mods.WithShift()
						}
						elapsed := time.Since(app.lastClickTime)
						app.lastClickTime = time.Now()
						clicks := app.clicks
						if elapsed < doubleClickDuration {
							clicks = append(clicks, mousePoint)
							if len(clicks) >= 3 {
								app.clicks = nil
							}
						} else {
							clicks = []geo.Point{mousePoint}
							app.clicks = clicks
						}
						btnEv := &evt.ButtonEvent{
							Point:     mousePoint,
							Button:    evt.LeftButton,
							State:     evt.Pressed,
							Modifiers: mods,
							Clicks:    clicks,
						}
						app.fireEvent(btnEv)
						app.dragStart = btnEv.DragStart
						app.dragSource = btnEv.DragSource
					} else if ev.Button == gpucontext.ButtonRight {
						app.fireEvent(&evt.ButtonEvent{
							Point:  mousePoint,
							Button: evt.RightButton,
							State:  evt.Pressed,
							Clicks: []geo.Point{mousePoint},
						})
						app.dragSource = nil
					}
				case gpucontext.PointerUp:
					if ev.Button == gpucontext.ButtonLeft {
						app.fireEvent(&evt.ButtonEvent{
							Point:      mousePoint,
							Button:     evt.LeftButton,
							State:      evt.Released,
							DragStart:  app.dragStart,
							DragSource: app.dragSource,
						})
					} else if ev.Button == gpucontext.ButtonRight {
						app.fireEvent(&evt.ButtonEvent{
							Point:  mousePoint,
							Button: evt.RightButton,
							State:  evt.Released,
						})
					}
					app.dragSource = nil
				}
			}
		}
	}

	app.callbacksMutex.Lock()
	if len(app.callbacks) > 0 {
		callbacksClone := slices.Clone(app.callbacks)
		app.callbacks = nil
		app.callbacksMutex.Unlock()
		if page := app.CurrentPage(); page != nil {
			for _, cb := range callbacksClone {
				page.callbackCh <- cb
				<-page.ackCh
			}
		}
	} else {
		app.callbacksMutex.Unlock()
	}

	// In den Callbacks könnte eventuell App().RequestUpdate() oder App().RequestRedraw()
	// aufgerufen worden sein.
	app.idleMutex.Lock()
	if !app.updateRequested && !app.redrawRequested {
		// falls das refreshToken noch aktiv ist, ist die App noch nicht Idle!
		if app.refreshToken != nil {
			if app.idleRequested {
				if time.Until(app.idleTimeout) < 0 {
					app.refreshToken.Stop()
					app.refreshToken = nil
					app.idleRequested = false
				}
			} else {
				app.idleRequested = true
				app.idleTimeout = time.Now().Add(idleDelay)
			}
		}
	}
	app.idleMutex.Unlock()
}

//--------------------------------------------------------------------------------
// gogpu.App().OnResize
//--------------------------------------------------------------------------------

func (app *Application) onResize(w, h int) {
	if app.ggCanvas == nil {
		app.ggCanvas = ggcanvas.MustNew(app.ggApp.GPUContextProvider(), w, h)
	} else if w != app.ggCanvas.Width() || h != app.ggCanvas.Height() {
		err := app.ggCanvas.Resize(w, h)
		if err != nil {
			log.Fatal(err)
		}
		app.canvas = nil
	}
}

//--------------------------------------------------------------------------------
// gogpu.App().OnDraw
//--------------------------------------------------------------------------------

func (app *Application) onDraw(ctx *gogpu.Context) {
	app.idleMutex.Lock()
	app.redrawRequested = false
	app.idleMutex.Unlock()

	if app.ggCanvas == nil {
		app.onResize(ctx.Width(), ctx.Height())
	}

	app.area.W = float64(ctx.Width())
	app.area.H = float64(ctx.Height())

	contentArea := app.area
	var titleArea geo.Area

	if app.titleBar != nil {
		_, titleH := app.titleBar.PreferredSize()
		titleArea = contentArea.TopInsideBar(titleH)
		contentArea = contentArea.ShrinkTop(titleH)
	}

	app.ggCanvas.Draw(func(ggCtx *gg.Context) {
		canvas := NewCanvas(ggCtx)
		
		switch len(app.layers) {
		case 0:
			// kein Layer vorhanden -> kommt nur beim Beenden der App vor
		case 1:
			app.topLayer().draw(canvas, contentArea)
		default:
			// die unteren Layer zeichnen
			for _, layer := range app.layers[:len(app.layers)-1] {
				layer.draw(canvas, contentArea)
			}
			progress := app.layerAnim.Progress()
			canvas.SetFillColor(clr.Black.WithAlpha(uint8(100.0 * progress)))
			canvas.FillArea(contentArea)
			contentH := contentArea.H
			contentArea = contentArea.MoveDown(contentH - (contentH * progress))
			canvas.SetFillColor(theme.White)
			app.topLayer().draw(canvas, contentArea)
		}
		// Tooltips zeichnen
		if app.tipBar.IsVisible() {
			app.tipBar.Draw(canvas, contentArea)
		}
		// TitleBar zeichnen
		if app.titleBar != nil {
			app.titleBar.Draw(canvas, titleArea)
		}

	})
	
	if err := app.ggCanvas.Render(ctx.RenderTarget()); err != nil {
		panic(err)
	}
}

//--------------------------------------------------------------------------------
// Events
//--------------------------------------------------------------------------------

func (app *Application) fireEvent(event evt.Event) {
	// Doppelten Aufruf eines Events verhindern!
	if event.IsConsumed() {
		return
	}

	switch ev := event.(type) {
	case *evt.ShortcutEvent:
		dbg.Info(DebugShortcuts, ev)
	case *evt.ButtonEvent:
		dbg.Info(DebugButtons, ev)
	case *evt.InputEvent:
		dbg.Info(DebugInput, ev)
	case *evt.WindowCloseEvent:
		dbg.Info(DebugWindowClose, ev)
	}

	// die TitleBar bekommt alle Events zuerst
	if app.titleBar != nil {
		app.titleBar.HandleEvent(event)
		if event.IsConsumed() {
			return
		}
	}

	if page := app.CurrentPage(); page != nil {
		page.eventCh <- event
		<-page.ackCh
	}
}

//--------------------------------------------------------------------------------
// Layer/Pages
//--------------------------------------------------------------------------------

// Liefert die aktuelle Page.
func (app *Application) CurrentPage() *Page {
	return app.topLayer().topPage()
}

// Zeigt eine neue Seite an. Die Funktion kehrt erst zurück, sobald
// die Page wieder mit [Application.PopPage] geschlossen wird.
func (app *Application) PushPage(page *Page) *Application {
	app.pushPageToLayer(page, app.topLayer())
	return app
}

// Erzeugt einen neuen Layer und setzt `firstPage` als erste Page diese
// neuen Layers.
//
// Um den Layer wieder zu schließen, müssen mit [Application.PopPage] alle Pages
// des Layers wieder entfernt werden.
//
// Ein Beispiel für einen Layer ist [github.com/tomet/eui/dlg/Dialog].
func (app *Application) PushPageOnNewLayer(firstPage *Page) *Application {
	app.pushPageToLayer(firstPage, newLayer())
	return app
}

func (app *Application) pushPageToLayer(page *Page, layer *layer) {
	if app.ackFirstLoop != nil {
		app.ackFirstLoop <- struct{}{}
		app.ackFirstLoop = nil
	}

	oldLayer := app.topLayer()

	if oldLayer != layer {
		app.layerAnim = AnimConfig().
			OnDone(oldLayer.topPage().sendReleaseEvents).
			Start()
		app.layers = append(app.layers, layer)
	}

	if oldPage := oldLayer.topPage(); oldPage != nil && !oldPage.eventDone {
		oldPage.eventDone = true
		oldPage.ackCh <- struct{}{}
	}

	layer.pushPage(page)
	app.updateTitleBar()
	page.run()
}

func (app *Application) updateTitleBar() {
	if tb := app.titleBar; tb != nil {
		page := app.CurrentPage()
		if page.titleIsSet {
			tb.title = page.title
		} else {
			tb.title = app.defaultTitle
		}
		if page.closableIsSet {
			tb.closable = page.closable
		} else {
			tb.closable = app.defaultClosable
		}
		app.RequestRedraw()
	}
}

// Schließt die aktuelle Page wieder. Sobald die letzte Page des ersten Layers
// geschlossen wird, wird die Anwendung beendet.
func (app *Application) PopPage() {
	if len(app.topLayer().pages) > 1 {
		app.topLayer().popPage()
	} else if len(app.layers) <= 1 {
		app.CurrentPage().quit()
	} else {
		page := app.CurrentPage()
		app.layerAnim = AnimConfig().
			SetReverse(true).
			OnDone(func() {
				app.layers = app.layers[:len(app.layers)-1]
				app.RequestRedraw()
				page.quit()
				app.updateTitleBar()
			}).
			Start()
	}
}

// Liefert den aktuellen obersten Layer
func (app *Application) topLayer() *layer {
	return app.layers[len(app.layers)-1]
}

//--------------------------------------------------------------------------------
// Fullscreen
//--------------------------------------------------------------------------------

func (app *Application) SetFullscreen(enabled bool) *Application {
	if app.ggApp != nil {
		app.ggApp.SetFullscreen(enabled)
		app.RequestRedraw()
	}
	return app
}

func (app *Application) IsFullscreen() bool {
	if app.ggApp != nil {
		return app.ggApp.IsFullscreen()
	}
	return false
}
