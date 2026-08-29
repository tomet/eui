package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tomet/eui/keys"
)

var (
	keysmap = map[ebiten.Key]keys.Key{
		ebiten.KeyA: keys.A,
		ebiten.KeyB: keys.B,
		ebiten.KeyC: keys.C,
		ebiten.KeyD: keys.D,
		ebiten.KeyE: keys.E,
		ebiten.KeyF: keys.F,
		ebiten.KeyG: keys.G,
		ebiten.KeyH: keys.H,
		ebiten.KeyI: keys.I,
		ebiten.KeyJ: keys.J,
		ebiten.KeyK: keys.K,
		ebiten.KeyL: keys.L,
		ebiten.KeyM: keys.M,
		ebiten.KeyN: keys.N,
		ebiten.KeyO: keys.O,
		ebiten.KeyP: keys.P,
		ebiten.KeyQ: keys.Q,
		ebiten.KeyR: keys.R,
		ebiten.KeyS: keys.S,
		ebiten.KeyT: keys.T,
		ebiten.KeyU: keys.U,
		ebiten.KeyV: keys.V,
		ebiten.KeyW: keys.W,
		ebiten.KeyX: keys.X,
		// deutsche Tastatur:
		ebiten.KeyY: keys.Z,
		ebiten.KeyZ: keys.Y,

		ebiten.Key0: keys.Zero,
		ebiten.Key1: keys.One,
		ebiten.Key2: keys.Two,
		ebiten.Key3: keys.Three,
		ebiten.Key4: keys.Four,
		ebiten.Key5: keys.Five,
		ebiten.Key6: keys.Six,
		ebiten.Key7: keys.Seven,
		ebiten.Key8: keys.Eight,
		ebiten.Key9: keys.Nine,

		ebiten.KeyF1:  keys.F1,
		ebiten.KeyF2:  keys.F2,
		ebiten.KeyF3:  keys.F3,
		ebiten.KeyF4:  keys.F4,
		ebiten.KeyF5:  keys.F5,
		ebiten.KeyF6:  keys.F6,
		ebiten.KeyF7:  keys.F7,
		ebiten.KeyF8:  keys.F8,
		ebiten.KeyF9:  keys.F9,
		ebiten.KeyF10: keys.F10,
		ebiten.KeyF11: keys.F11,
		ebiten.KeyF12: keys.F12,

		ebiten.KeyEnter:     keys.Return,
		ebiten.KeyEscape:    keys.Escape,
		ebiten.KeyBackspace: keys.Backspace,
		ebiten.KeySpace:     keys.Space,
		ebiten.KeyTab:       keys.Tab,

		ebiten.KeyArrowUp:    keys.Up,
		ebiten.KeyArrowDown:  keys.Down,
		ebiten.KeyArrowLeft:  keys.Left,
		ebiten.KeyArrowRight: keys.Right,

		ebiten.KeyPageUp:   keys.PageUp,
		ebiten.KeyPageDown: keys.PageDown,
		ebiten.KeyHome:     keys.Home,
		ebiten.KeyEnd:      keys.End,

		ebiten.KeyPeriod: keys.Period,
		ebiten.KeyMinus:  keys.Minus,
		ebiten.KeyComma:  keys.Comma,
	}
)
