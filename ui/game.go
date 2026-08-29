package ui

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
)

const (
	doubleClickDuration = time.Millisecond * 200
)

type game struct {
	fadeIn           int
	frameIdx         int // 0 bis 59 (60 Frames/Sekunde)
	lastDevicesState inputDevicesState

	clickTime   time.Time
	clickButton evt.MouseButton
	clicks      []geo.Point

	dragSource any
	dragStart geo.Point

	modifieres     keys.Modifiers
	pressedKeys    []ebiten.Key
	repeatTimeouts map[ebiten.Key]time.Time

	subKeyMap keys.KeyMap
}

type inputDevicesState struct {
	mouseX, mouseY   int
	leftButtonState  evt.ButtonState
	rightButtonState evt.ButtonState
}

func newGame() *game {
	g := &game{
		fadeIn:         0xff,
		repeatTimeouts: make(map[ebiten.Key]time.Time),
	}

	keys.ChainFunc = func(km keys.KeyMap) {
		g.subKeyMap = km
	}

	return g
}

//--------------------------------------------------------------------------------
// Layout
//--------------------------------------------------------------------------------

func (g *game) Layout(winW, winH int) (w, h int) {
	Win.area = geo.AreaOfSize(float64(winW), float64(winH))
	return winW, winH
}

//--------------------------------------------------------------------------------
// Update
//--------------------------------------------------------------------------------

func (g *game) Update() error {
	lastDevicesState := g.lastDevicesState
	devicesState := inputDevicesState{}

	// --- Close-Button gedrückt ---

	if Win.closeable {
		if ebiten.IsWindowBeingClosed() || (Win.titleBar != nil && Win.titleBar.closeClicked) {
			if Win.titleBar != nil {
				Win.titleBar.closeClicked = false
			}
			ev := &evt.WindowCloseEvent{}
			App.fireEvent(ev)
			if !ev.IsConsumed() {
				App.quit = true
			}
		}
	}

	// --- Shortcuts ---

	justReleasedKeys := inpututil.AppendJustReleasedKeys(nil)
	for _, ek := range justReleasedKeys {
		delete(g.repeatTimeouts, ek)
	}

	pressedKeys := inpututil.AppendPressedKeys(nil)
	modifiers := keys.NoModifiers

	now := time.Now()

	for _, ek := range pressedKeys {
		switch ek {
		case ebiten.KeyControlLeft, ebiten.KeyControlRight:
			modifiers.SetCtrl(true)
		case ebiten.KeyShiftLeft, ebiten.KeyShiftRight:
			modifiers.SetShift(true)
		case ebiten.KeyAltLeft, ebiten.KeyAltRight:
			modifiers.SetAlt(true)
		}
	}

	shortcutConsumed := false

	for _, ek := range pressedKeys {
		firePressEvent := false

		if timeout, found := g.repeatTimeouts[ek]; found {
			if now.After(timeout) {
				g.repeatTimeouts[ek] = now.Add(time.Millisecond * 40)
				firePressEvent = true
			}
		} else {
			g.repeatTimeouts[ek] = now.Add(time.Millisecond * 500)
			firePressEvent = true
		}

		if firePressEvent {
			if k, found := keysmap[ek]; found {
				k = k.WithModifiers(modifiers)

				if g.subKeyMap != nil {
					cmd := g.subKeyMap[k]
					g.subKeyMap = nil
					if cmd != nil {
						cmd()
					}
					shortcutConsumed = true
				} else {
					shortcutEv := &evt.ShortcutEvent{Key: k}

					if widget := Win.FocusedWidget(); widget != nil {
						widget.HandleEvent(shortcutEv)
						if !shortcutEv.IsConsumed() {
							App.fireEvent(shortcutEv)
						}
					} else {
						App.fireEvent(shortcutEv)
					}
					shortcutConsumed = shortcutEv.IsConsumed()
				}
			}
		}
	}

	// --- Input ---

	inputChars := ebiten.AppendInputChars(nil)

	if !shortcutConsumed && !modifiers.Ctrl() && !modifiers.Alt() {
		for _, char := range inputChars {
			inputEv := &evt.InputEvent{Char: char}
			if widget := Win.FocusedWidget(); widget != nil {
				widget.HandleEvent(inputEv)
				if !inputEv.IsConsumed() {
					App.fireEvent(inputEv)
				}
			} else {
				App.fireEvent(inputEv)
			}
		}
	}

	// --- Maus-Position ---

	devicesState.mouseX, devicesState.mouseY = ebiten.CursorPosition()
	mousePoint := geo.Point{float64(devicesState.mouseX), float64(devicesState.mouseY)}

	// falls sich die Maus bewegt hat oder alle 10 Frames eine MausMovedEvent oder
	// DragEvent auslösen
	//
	// Ist für Tooltips und Hover-Effekte wichtig!
	if g.frameIdx%10 == 0 || lastDevicesState.mouseX != devicesState.mouseX || lastDevicesState.mouseY != devicesState.mouseY {
		movedEv := &evt.MouseMovedEvent{
			Point:      mousePoint,
			DragStart:  g.dragStart,
			DragSource: g.dragSource,
		}
		App.fireEvent(movedEv)

		Win.tipBar.tip = movedEv.Tip
		Win.tipBar.shortcut = movedEv.Shortcut
	}

	// --- Maus-Buttons ---

	devicesState.leftButtonState = evt.Released
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		devicesState.leftButtonState = evt.Pressed
	}

	devicesState.rightButtonState = evt.Released
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		devicesState.rightButtonState = evt.Pressed
	}

	// Linker Maus-Button
	if lastDevicesState.leftButtonState != devicesState.leftButtonState {
		btnEv := &evt.ButtonEvent{
			Point:      mousePoint,
			Modifiers:  modifiers,
			Button:     evt.LeftButton,
			State:      devicesState.leftButtonState,
		}

		if btnEv.IsPressed() {
			if g.clickTime.After(time.Now().Add(-doubleClickDuration)) {
				if len(g.clicks) < 3 {
					g.clicks = append(g.clicks, mousePoint)
				}
			} else {
				g.dragSource = nil
				g.clicks = []geo.Point{mousePoint}
			}
			
			btnEv.Clicks = g.clicks
			
			g.clickTime = time.Now()
			
			App.fireEvent(btnEv)
			
			g.dragSource = btnEv.DragSource
			g.dragStart = btnEv.Point
		} else {
			btnEv.DragSource = g.dragSource
			btnEv.DragStart = g.dragStart
			
			App.fireEvent(btnEv)
			
			g.dragSource = nil
			g.dragStart = geo.NoPoint
		}
	}

	// rechter Maus-Button
	if lastDevicesState.rightButtonState != devicesState.rightButtonState {
		btnEv := &evt.ButtonEvent{
			Point:  mousePoint,
			Button: evt.RightButton,
			State:  devicesState.rightButtonState,
		}

		if btnEv.IsPressed() {
			btnEv.Clicks = []geo.Point{mousePoint}
		}

		App.fireEvent(btnEv)

		g.dragSource = nil
	}

	// --- Maus-Wheel ---

	offset := geo.PointAt(ebiten.Wheel())
	if !offset.IsZero() {
		App.fireEvent(&evt.MouseWheelEvent{
			Point: mousePoint,
			Offset: offset,
		})
	}

	g.lastDevicesState = devicesState

	// --- Timer-Events ---

	App.checkTimers()

	// --- Update-Event ---

	App.fireEvent(&evt.UpdateEvent{})

	// --- FocusRequestEvent ---

	if Win.nextFocusRequestEvent != nil {
		ev := Win.nextFocusRequestEvent
		Win.nextFocusRequestEvent = nil
		App.fireEvent(ev)
	}

	// --- Quit ---

	if App.quit {
		// ebitengine soll immer so beendet werden...
		return ebiten.Termination
	}

	return nil
}

//--------------------------------------------------------------------------------
// Draw
//--------------------------------------------------------------------------------

func (g *game) Draw(screen *ebiten.Image) {
	g.frameIdx++
	if g.frameIdx >= 60 {
		g.frameIdx = 0
	}

	contentArea := Win.area
	var titleArea geo.Area

	if Win.titleBar != nil {
		_, titleH := Win.titleBar.PreferredSize()
		titleArea = contentArea.TopInsideBar(titleH)
		contentArea = contentArea.ShrinkTop(titleH)
	}

	canvas := newCanvasWithDefaults()
	canvas.imagesStack = []*ebiten.Image{screen}

	// topLoop zeichnet alle Layer
	if tl := App.topLoop(); tl != nil {
		tl.drawCh <- &drawArgs{canvas: canvas, area: contentArea}
		<-tl.ackCh
	}

	// Tooltips zeichnen
	if Win.tipBar.IsVisible() {
		Win.tipBar.Draw(canvas, contentArea)
	}

	// TitleBar zeichnen
	if Win.titleBar != nil {
		Win.titleBar.Draw(canvas, titleArea)
	}

	// den Inhalt beim Start der Anwendung langsam einblenden
	// Dadurch wirkt die kurze Verzögerung beim Start von ebitengine
	// nicht so hart.
	if g.fadeIn > 0 {
		canvas.SetFillColor(clr.Black.WithAlpha(uint8(g.fadeIn))).
			FillArea(Win.area)
		g.fadeIn -= 30
	}
}
