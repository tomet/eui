// [Key] definiert einen Shortcut. Also eine einzelne Taste oder ein Taste mit Modifiern.
//
// Ein [Key] dient NICHT zur Texteingabe! Für die Eingabe sichtbarer Zeichen gibt es ein
// eigenes evt.Event ([github.com/tomet/eui/ui.CharEntered]).
//
// [Modifiers] ([Alt], [Ctrl], [Shift]) können jeder Taste hinzugefügt werden ([Key.WithCtrl], [Key.WithAlt], [Key.WithShift]).
//
// [Key]'s können einfach mit == verglichen werden, da sie nur uint32-Zahlen sind.
//
// [Modifiers] sind einfach nur einzelne Bits (9 bis 11) dieser uint32-Zahl, die gesetzt sein können.
//
//	tab := keys.Tab
//	shiftTab := keys.Tab.WithShift()
//	ctrlAltC := keys.C.WithCtrl().WithAlt()
//
//	fmt.Println(tab)       // Tab
//	fmt.Println(shiftTab)  // Shift-Tab
//	fmt.Println(ctrlAltC)  // Ctrl-Alt-C
//
// Mit den Methoden [Key.Alt], [Key.Ctrl] und [Key.Shift] kann geprüft werden, ob ein
// der entsprechende Modifier gesetzt ist.
//
// [Key.HasModifiers] prüft, ob überhaupt Modifier gesetzt sind.
//
// Mit [Key.Modifiers], [Key.WithoutModifiers] und [Key.Split] können die Modifier und
// die einzelen Taste wieder getrennt werden:
//
//	altCtrlC := keys.C.WithCtrl().WithAlt()
//	mods, key := altCtrl.C.Split()
//	fmt.Println(mods)     // Ctrl-Alt-
//	fmt.Println(key)      // C
//
// Key-Chain's können mit der Funktion [Chain] realisiert werden. So sind z.B. Shortcuts wie "Alt-M E" möglich.
package keys

// Ein Key kann eine einzelne Taste ([F10], [A]) oder eine Kombination aus
// ein oder mehreren [Modifiers] ([Alt], [Shift], [Ctrl]) und einer einzelnen Taste sein.
type Key uint32

// Ist der Modifier [Alt] gesetzt?
func (k Key) Alt() bool {
	return k.Modifiers().Alt()
}

// Ist der Modifier [Shift] gesetzt?
func (k Key) Shift() bool {
	return k.Modifiers().Shift()
}

// Ist der Modifier [Ctrl] gesetzt?
func (k Key) Ctrl() bool {
	return k.Modifiers().Ctrl()
}

//--------------------------------------------------------------------------------
// Modifiers/Key extrahieren
//--------------------------------------------------------------------------------

// Ist überhaupt ein Modifier gesetzt?
func (k Key) HasModifiers() bool {
	return k.Modifiers().IsSome()
}

// Liefert nur die eventuell gesetzt Modifier.
func (k Key) Modifiers() Modifiers {
	return Modifiers(uint32(k) & uint32(modifiersMask))
}

// Trennt die [Modifiers] und die einzelne Taste ([Key]).
func (k Key) Split() (Modifiers, Key) {
	return k.Modifiers(), k.WithoutModifiers()
}

// Liefert den Key OHNE die eventuell gesetzten Modifier.
func (k Key) WithoutModifiers() Key {
	return Key(uint32(k) & ^uint32(modifiersMask))
}

// Liefert einen neuen Key mit dem gesetzten Modifier [Ctrl].
func (k Key) WithCtrl() Key {
	return k.WithModifiers(k.Modifiers().WithCtrl())
}

// Liefert einen neuen Key mit dem gesetzten Modifier [ModShirt].
func (k Key) WithShift() Key {
	return k.WithModifiers(k.Modifiers().WithShift())
}

// Liefert einen neuen Key mit dem gesetzten Modifier [Alt].
func (k Key) WithAlt() Key {
	return k.WithModifiers(k.Modifiers().WithAlt())
}

// Liefert einen neuen Key mit den angegenben Modifiern.
func (k Key) WithModifiers(mods Modifiers) Key {
	return Key(k.WithoutModifiers() | Key(mods))
}

// Liefert einen neuen Key, bei dem Ctrl NICHT gesetzt ist.
func (k Key) WithoutCtrl() Key {
	mods := k.Modifiers()
	mods.SetCtrl(false)
	return k.WithModifiers(mods)

}

// Liefert einen neuen Key, bei dem Alt NICHT gesetzt ist.
func (k Key) WithoutAlt() Key {
	mods := k.Modifiers()
	mods.SetAlt(false)
	return k.WithModifiers(mods)
}

// LIefert einen neuen Key, bei dem Shift NICHT gesetzt ist.
func (k Key) WithoutShift() Key {
	mods := k.Modifiers()
	mods.SetShift(false)
	return k.WithModifiers(mods)
}

// Ist k eine Taste, also NICHT gleich [NoKey].
func (k Key) IsSome() bool {
	return k != NoKey
}

func (k Key) IsInputKey() bool {
	return inputKeys[k]
}

// Ist k keine Taste, also gleich [NoKey].
func (k Key) IsNone() bool {
	return k == NoKey
}

// Liefert einen String mit der Tastenkombination ("Ctrl-C", "Shift-Alt-F10", ...).
func (k Key) String() string {
	name := namesmap[k.WithoutModifiers()]
	if name == "" {
		name = "?"
	}
	return k.Modifiers().String() + name
}

func (k Key) Shortcut() string {
	return k.String()
}
