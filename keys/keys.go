package keys

const (
	// KEINE Taste. Siehe [Key.IsSome] und [Key.IsNone]
	NoKey = Key(0)
	
	// Die normalen Buchstaben-Tasten
	A = Key(iota + 1)
	B
	C
	D
	E
	F
	G
	H
	I
	J
	K
	L
	M
	N
	O
	P
	Q
	R
	S
	T
	U
	V
	W
	X
	Y
	Z
	
	// Die Tasten 0 bis 9
	Zero
	One
	Two
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	
	// Die Funktionstasten
	F1
	F2
	F3
	F4
	F5
	F6
	F7
	F8
	F9
	F10
	F11
	F12

	Delete
	Backspace
	Return
	Escape

	Home
	End
	PageUp
	PageDown
	Insert

	Tab
	Space
	Comma
	Minus
	Period
	
	// Die Pfeiltasten
	Left
	Right
	Up
	Down
)
