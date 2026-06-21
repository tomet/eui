package keys

import "strings"

// Definiert keine, einen oder mehrere Modifier ([Shift], [Ctrl], [Alt]).
type Modifiers uint32

const (
	// Die Alt-Taste (Bit 9 als Flag)
	Alt = Modifiers(1 << 9)
	// Die Shift-Taste (Bit 10 als Flag)
	Shift = Modifiers(1 << 10)
	// Die Ctrl-Taste (Bit 11 als Flag)
	Ctrl = Modifiers(1 << 11)

	modifiersMask = Alt | Ctrl | Shift

	NoModifiers Modifiers = 0
)

// Kein Modifier gesetzt?
func (mod Modifiers) IsNone() bool {
	return (mod & modifiersMask) == 0
}

// Ist irgendein Modifier gesetzt?
func (mod Modifiers) IsSome() bool {
	return !mod.IsNone()
}

// Fügt dem Modifier [Ctrl] hinzu.
func (mod Modifiers) WithCtrl() Modifiers {
	return mod | Ctrl
}

// Fügt dem Modifier [Alt] hinzu.
func (mod Modifiers) WithAlt() Modifiers {
	return mod | Alt
}

// Fügt dem Modifier [Shift] hinzu.
func (mod Modifiers) WithShift() Modifiers {
	return mod | Shift
}

// Erzeugt einen [Key] mit `mod` als Modifier.
func (mod Modifiers) WithKey(k Key) Key {
	return k.WithModifiers(mod)
}

// Setzt/löscht den Modifier [Alt].
func (mod *Modifiers) SetAlt(enabled bool) {
	if enabled {
		*mod |= Alt
	} else {
		*mod &^= Alt
	}
}

// Setzt/löscht den Modifier [Shift].
func (mod *Modifiers) SetShift(enabled bool) {
	if enabled {
		*mod |= Shift
	} else {
		*mod &^= Shift
	}
}

// Setzt/löscht den Modifier [Ctrl].
func (mod *Modifiers) SetCtrl(enabled bool) {
	if enabled {
		*mod |= Ctrl
	} else {
		*mod &^= Ctrl
	}
}

func (mod Modifiers) Alt() bool {
	return (mod & Alt) == Alt
}

func (mod Modifiers) Shift() bool {
	return (mod & Shift) == Shift
}

func (mod Modifiers) Ctrl() bool {
	return (mod & Ctrl) == Ctrl
}

func (mod Modifiers) String() string {
	var sb strings.Builder
	if mod.Shift() {
		sb.WriteString("Shift-")
	}
	if mod.Ctrl() {
		sb.WriteString("Ctrl-")
	}
	if mod.Alt() {
		sb.WriteString("Alt-")
	}
	return sb.String()
}
