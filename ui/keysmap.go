package ui

import (
	"github.com/tomet/eui/keys"
	"github.com/Zyko0/go-sdl3/sdl"
)

var (
	keysmap = map[sdl.Keycode]keys.Key{
		sdl.K_A: keys.A,
		sdl.K_B: keys.B,
		sdl.K_C: keys.C,
		sdl.K_D: keys.D,
		sdl.K_E: keys.E,
		sdl.K_F: keys.F,
		sdl.K_G: keys.G,
		sdl.K_H: keys.H,
		sdl.K_I: keys.I,
		sdl.K_J: keys.J,
		sdl.K_K: keys.K,
		sdl.K_L: keys.L,
		sdl.K_M: keys.M,
		sdl.K_N: keys.N,
		sdl.K_O: keys.O,
		sdl.K_P: keys.P,
		sdl.K_Q: keys.Q,
		sdl.K_R: keys.R,
		sdl.K_S: keys.S,
		sdl.K_T: keys.T,
		sdl.K_U: keys.U,
		sdl.K_V: keys.V,
		sdl.K_W: keys.W,
		sdl.K_X: keys.X,
		sdl.K_Y: keys.Y,
		sdl.K_Z: keys.Z,

		sdl.K_0: keys.Zero,
		sdl.K_1: keys.One,
		sdl.K_2: keys.Two,
		sdl.K_3: keys.Three,
		sdl.K_4: keys.Four,
		sdl.K_5: keys.Five,
		sdl.K_6: keys.Six,
		sdl.K_7: keys.Seven,
		sdl.K_8: keys.Eight,
		sdl.K_9: keys.Nine,

		sdl.K_F1:  keys.F1,
		sdl.K_F2:  keys.F2,
		sdl.K_F3:  keys.F3,
		sdl.K_F4:  keys.F4,
		sdl.K_F5:  keys.F5,
		sdl.K_F6:  keys.F6,
		sdl.K_F7:  keys.F7,
		sdl.K_F8:  keys.F8,
		sdl.K_F9:  keys.F9,
		sdl.K_F10: keys.F10,
		sdl.K_F11: keys.F11,
		sdl.K_F12: keys.F12,

		sdl.K_RETURN:    keys.Return,
		sdl.K_ESCAPE:    keys.Escape,
		sdl.K_BACKSPACE: keys.Backspace,
		sdl.K_SPACE:     keys.Space,
		sdl.K_TAB:       keys.Tab,

		sdl.K_UP:    keys.Up,
		sdl.K_DOWN:  keys.Down,
		sdl.K_LEFT:  keys.Left,
		sdl.K_RIGHT: keys.Right,

		sdl.K_PAGEUP:   keys.PageUp,
		sdl.K_PAGEDOWN: keys.PageDown,
		sdl.K_HOME:     keys.Home,
		sdl.K_END:      keys.End,

		sdl.K_PERIOD: keys.Period,
		sdl.K_MINUS:  keys.Minus,
		sdl.K_COMMA:  keys.Comma,
	}
)
