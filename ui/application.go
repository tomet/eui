package ui

import (
	"log"
	"os"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/tomet/buttons/dbg"
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
)

const (
	doubleClickDuration = time.Millisecond * 200
)

type Application struct {
	timers []*timer

	loops        []*loop
	ackFirstLoop chan struct{}

	clickTime   time.Time
	clickButton evt.MouseButton
	pressedX    float64
	pressedY    float64

	quit bool
}

var (
	// Es gibt nur EINE Application-Instanz in der gesamten Anwendung.
	App = newApplication()
)

func newApplication() *Application {
	return &Application{
		ackFirstLoop: make(chan struct{}),
	}
}

// Startet die Anwendung.
//
// `appFn` wird dabei in einem eigenen Application-Thread ausgeführt.
//
// Dieser Thread wird mit dem Main-Thread, in welchem Ebiten läuft
// synchronisiert: Wann immer Code im Application-Thread ausgeführt wird,
// ist der Main-Thread angehalten.
//
// Das ist notwendig, um die gesamte Anwendung sequentiell ablaufen zu lassen.
// So ist es möglich, einfach auf die Fertigstellung eines modalen Dialogs zu warten:
//
//	ok := dlg.Confirm("Wirklich löschen?")
//
// Ansonsten wären überall Callback-Funktionen notwendig:
//
//	dlg.Confirm("Wirklich löschen?", onResultCallback)
//
// Es ist unbedingt notwendig, daß innerhalb er `appFn` [Application.RunNewLoop] aufgerufen
// wird, denn die Application wartet mit dem Erzeugen des Fenster auf den Aufruf dieser Methode!
func (app *Application) Run(appFn func()) {
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)

	Win.initWithDefaults()

	go detectWindowId()

	go func() {
		appFn()
		os.Exit(0)
	}()

	// warten bis die mainFn() zum ersten Mal ui.RunNewLoop() aufruft.
	// Erst dann das Fenster öffnen.
	<-app.ackFirstLoop

	gameOpts := &ebiten.RunGameOptions{
		X11ClassName: Win.WmClass(),
	}

	if err := ebiten.RunGameWithOptions(newGame(), gameOpts); err != nil {
		log.Fatal(err)
	}
}

//--------------------------------------------------------------------------------
// Timer
//--------------------------------------------------------------------------------

// Führt `cb` nach ablauf des Delay's genau einmal aus.
func (app *Application) AddTimer(delay time.Duration, cb func()) *Application {
	app.timers = append(app.timers, &timer{
		timeout:  time.Now().Add(delay),
		callback: cb,
	})
	return app
}

func (app *Application) checkTimers() {
	if len(app.timers) > 0 {
		for _, t := range app.timers {
			if t.expired() {
				t.fire()
			}
		}

		// abgelaufene Timer entfernen
		app.timers = slices.DeleteFunc(app.timers, (*timer).done)
	}
}

//--------------------------------------------------------------------------------
// Loops
//--------------------------------------------------------------------------------

func (app *Application) topLoop() *loop {
	if len(app.loops) == 0 {
		return nil
	}
	return app.loops[len(app.loops)-1]
}

// Startet eine neue Event-Loop. So können
// z.B. modale Dialoge realisiert werden.
//
// Die neue Loop wird auf den Loop-Stack geschoben und
// kann mit [Application.QuitTopLoop] beendet werden.
func (app *Application) RunNewLoop() {
	tl := app.topLoop()

	l := newLoop(len(App.loops))
	App.loops = append(App.loops, l)

	if tl == nil && app.ackFirstLoop != nil {
		app.ackFirstLoop <- struct{}{}
		app.ackFirstLoop = nil
	} else if tl != nil && tl.eventDone == false {
		// RunNewLoop wurde innerhalb eines
		// EventHandlers aufgerufen. Deshalb zuerst
		// diesen EventHandler beenden (game wartet noch auf ack!)
		tl.eventDone = true
		tl.ackCh <- struct{}{}
	}

	l.run()
}

// Beendet nur die aktuelle Loop ([Application.RunNewLoop]).
func (app *Application) QuitTopLoop() {
	app.loops[len(app.loops)-1].quit()
}

// Beendet die gesamte Anwendung.
func (app *Application) Quit() {
	app.quit = true
}

//--------------------------------------------------------------------------------
// Events
//--------------------------------------------------------------------------------

func (app *Application) fireEvent(event evt.Event) (handled bool) {
	// die TitleBar bekommt alle Events zuerst
	if Win.titleBar != nil && Win.titleBar.HandleEvent(event) {
		return true
	}

	switch ev := event.(type) {
	case *evt.ClickEvent:
		dbg.Info(DebugClicks, ev)
	case *evt.ShortcutEvent:
		dbg.Info(DebugShortcuts, ev)
	case *evt.ButtonEvent:
		dbg.Info(DebugButtons, ev)
	case *evt.InputEvent:
		dbg.Info(DebugInput, ev)
	case *evt.WindowCloseEvent:
		dbg.Info(DebugWindowClose, ev)
	}

	if tl := app.topLoop(); tl != nil {
		tl.eventCh <- event
		<-tl.ackCh
	}

	return handled
}

func (app *Application) fireButtonEvent(btnEv *evt.ButtonEvent) {
	app.fireEvent(btnEv)

	if btnEv.State.IsPressed() {
		app.clickButton = btnEv.Button
		app.pressedX = btnEv.X
		app.pressedY = btnEv.Y
	} else if btnEv.Button == app.clickButton {
		clicks := 1

		if app.clickTime.After(time.Now().Add(-doubleClickDuration)) {
			clicks = 2
		}

		minX, maxX := geo.MinMax(app.pressedX, btnEv.X)
		minY, maxY := geo.MinMax(app.pressedY, btnEv.Y)

		app.fireEvent(&evt.ClickEvent{
			Area: geo.Area{
				X: minX,
				Y: minY,
				W: maxX - minX,
				H: maxY - minY,
			},
			Modifiers: btnEv.Modifiers,
			Clicks:    clicks,
			Button:    btnEv.Button,
		})

		app.clickTime = time.Now()
	}
}
