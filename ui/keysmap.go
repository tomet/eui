package ui

import (
	"github.com/gogpu/gpucontext"
	"github.com/tomet/eui/keys"
)

var (
	keysmap = map[gpucontext.Key]keys.Key{
		gpucontext.KeyA: keys.A,
		gpucontext.KeyB: keys.B,
		gpucontext.KeyC: keys.C,
		gpucontext.KeyD: keys.D,
		gpucontext.KeyE: keys.E,
		gpucontext.KeyF: keys.F,
		gpucontext.KeyG: keys.G,
		gpucontext.KeyH: keys.H,
		gpucontext.KeyI: keys.I,
		gpucontext.KeyJ: keys.J,
		gpucontext.KeyK: keys.K,
		gpucontext.KeyL: keys.L,
		gpucontext.KeyM: keys.M,
		gpucontext.KeyN: keys.N,
		gpucontext.KeyO: keys.O,
		gpucontext.KeyP: keys.P,
		gpucontext.KeyQ: keys.Q,
		gpucontext.KeyR: keys.R,
		gpucontext.KeyS: keys.S,
		gpucontext.KeyT: keys.T,
		gpucontext.KeyU: keys.U,
		gpucontext.KeyV: keys.V,
		gpucontext.KeyW: keys.W,
		gpucontext.KeyX: keys.X,
		// deutsche Tastatur:
		gpucontext.KeyY: keys.Z,
		gpucontext.KeyZ: keys.Y,

		gpucontext.Key0: keys.Zero,
		gpucontext.Key1: keys.One,
		gpucontext.Key2: keys.Two,
		gpucontext.Key3: keys.Three,
		gpucontext.Key4: keys.Four,
		gpucontext.Key5: keys.Five,
		gpucontext.Key6: keys.Six,
		gpucontext.Key7: keys.Seven,
		gpucontext.Key8: keys.Eight,
		gpucontext.Key9: keys.Nine,

		gpucontext.KeyF1:  keys.F1,
		gpucontext.KeyF2:  keys.F2,
		gpucontext.KeyF3:  keys.F3,
		gpucontext.KeyF4:  keys.F4,
		gpucontext.KeyF5:  keys.F5,
		gpucontext.KeyF6:  keys.F6,
		gpucontext.KeyF7:  keys.F7,
		gpucontext.KeyF8:  keys.F8,
		gpucontext.KeyF9:  keys.F9,
		gpucontext.KeyF10: keys.F10,
		gpucontext.KeyF11: keys.F11,
		gpucontext.KeyF12: keys.F12,

		gpucontext.KeyEnter:     keys.Return,
		gpucontext.KeyEscape:    keys.Escape,
		gpucontext.KeyBackspace: keys.Backspace,
		gpucontext.KeySpace:     keys.Space,
		gpucontext.KeyTab:       keys.Tab,

		gpucontext.KeyUp:    keys.Up,
		gpucontext.KeyDown:  keys.Down,
		gpucontext.KeyLeft:  keys.Left,
		gpucontext.KeyRight: keys.Right,

		gpucontext.KeyPageUp:   keys.PageUp,
		gpucontext.KeyPageDown: keys.PageDown,
		gpucontext.KeyHome:     keys.Home,
		gpucontext.KeyEnd:      keys.End,

		gpucontext.KeyPeriod: keys.Period,
		gpucontext.KeyMinus:  keys.Minus,
		gpucontext.KeyComma:  keys.Comma,
	}
)
