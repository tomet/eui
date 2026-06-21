package ui

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/keys"
	"github.com/tomet/buttons/clr"
)

type game struct {
	fadeIn           int
	frameIdx         int // 0 bis 59 (60 Frames/Sekunde)
	lastDevicesState inputDevicesState

	dragSource any
	dragStartX float64
	dragStartY float64

	modifieres     keys.Modifiers
	pressedKeys    []ebiten.Key
	repeatTimeouts map[ebiten.Key]time.Time
}

type inputDevicesState struct {
	mouseX, mouseY   int
	leftButtonState  evt.ButtonState
	rightButtonState evt.ButtonState
}

func newGame() *game {
	return &game{
		fadeIn:         0xff,
		repeatTimeouts: make(map[ebiten.Key]time.Time),
	}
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
				App.fireEvent(&evt.ShortcutEvent{Key: k})
			}
		}
	}

	// --- Input ---

	for _, char := range ebiten.AppendInputChars(nil) {
		App.fireEvent(&evt.InputEvent{Char: char})
	}

	// --- Maus-Position ---

	devicesState.mouseX, devicesState.mouseY = ebiten.CursorPosition()
	mouseX := float64(devicesState.mouseX)
	mouseY := float64(devicesState.mouseY)

	// falls sich die Maus bewegt hat oder alle 10 Frames eine MausMovedEvent oder
	// DragEvent auslösen
	//
	// Ist für Tooltips und Hover-Effekte wichtig!
	if g.frameIdx%10 == 0 || lastDevicesState.mouseX != devicesState.mouseX || lastDevicesState.mouseY != devicesState.mouseY {
		if g.dragSource != nil {
			App.fireEvent(&evt.DragEvent{
				StartX: g.dragStartX,
				StartY: g.dragStartY,
				X:      mouseX,
				Y:      mouseY,
				Source: g.dragSource,
			})
		} else {
			ev := &evt.MouseMovedEvent{
				X: mouseX,
				Y: mouseY,
			}
			App.fireEvent(ev)
			Win.tipBar.tip = ev.Tip
			Win.tipBar.shortcut = ev.Shortcut
		}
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
		if g.dragSource != nil && devicesState.leftButtonState.IsReleased() {
			App.fireEvent(&evt.DropEvent{
				StartX: g.dragStartX,
				StartY: g.dragStartY,
				X:      mouseX,
				Y:      mouseY,
				Source: g.dragSource,
			})
			g.dragSource = nil
		} else {
			btnEv := &evt.ButtonEvent{
				X:         mouseX,
				Y:         mouseY,
				Modifiers: modifiers,
				Button:    evt.LeftButton,
				State:     devicesState.leftButtonState,
			}
			App.fireButtonEvent(btnEv)
			if btnEv.State.IsPressed() && btnEv.IsDraggingStarted() {
				g.dragSource = btnEv.DragSource()
				g.dragStartX = btnEv.X
				g.dragStartY = btnEv.Y
			}
		}
	}

	// rechter Maus-Button
	if lastDevicesState.rightButtonState != devicesState.rightButtonState {
		btnEv := &evt.ButtonEvent{
			X:      mouseX,
			Y:      mouseY,
			Button: evt.RightButton,
			State:  devicesState.rightButtonState,
		}
		App.fireButtonEvent(btnEv)
	}

	// --- Maus-Wheel ---

	xOffset, yOffset := ebiten.Wheel()
	if xOffset != 0.0 || yOffset != 0.0 {
		App.fireEvent(&evt.MouseWheelEvent{
			X:       mouseX,
			Y:       mouseY,
			XOffset: xOffset,
			YOffset: yOffset,
		})
	}

	g.lastDevicesState = devicesState

	if Win.closeable {
		if ebiten.IsWindowBeingClosed() || Win.titleBar != nil && Win.titleBar.closeClicked {
			handled := App.fireEvent(&evt.WindowCloseEvent{})
			if !handled {
				App.quit = true
			}
		}
	}

	App.checkTimers()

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
		titleArea = contentArea.TopArea(titleH)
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
