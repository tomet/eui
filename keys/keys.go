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

var (
	inputKeys = map[Key]bool{
		Zero:  true,
		One:   true,
		Two:   true,
		Three: true,
		Four:  true,
		Five:  true,
		Six:   true,
		Seven: true,
		Eight: true,
		Nine:  true,

		Zero.WithShift():  true,
		One.WithShift():   true,
		Two.WithShift():   true,
		Three.WithShift(): true,
		Four.WithShift():  true,
		Five.WithShift():  true,
		Six.WithShift():   true,
		Seven.WithShift(): true,
		Eight.WithShift(): true,
		Nine.WithShift():  true,

		A: true,
		B: true,
		C: true,
		D: true,
		E: true,
		F: true,
		G: true,
		H: true,
		I: true,
		J: true,
		K: true,
		L: true,
		M: true,
		N: true,
		O: true,
		P: true,
		Q: true,
		R: true,
		S: true,
		T: true,
		U: true,
		V: true,
		W: true,
		X: true,
		Y: true,
		Z: true,

		A.WithShift(): true,
		B.WithShift(): true,
		C.WithShift(): true,
		D.WithShift(): true,
		E.WithShift(): true,
		F.WithShift(): true,
		G.WithShift(): true,
		H.WithShift(): true,
		I.WithShift(): true,
		J.WithShift(): true,
		K.WithShift(): true,
		L.WithShift(): true,
		M.WithShift(): true,
		N.WithShift(): true,
		O.WithShift(): true,
		P.WithShift(): true,
		Q.WithShift(): true,
		R.WithShift(): true,
		S.WithShift(): true,
		T.WithShift(): true,
		U.WithShift(): true,
		V.WithShift(): true,
		W.WithShift(): true,
		X.WithShift(): true,
		Y.WithShift(): true,
		Z.WithShift(): true,

		Space:              true,
		Comma:              true,
		Comma.WithShift():  true,
		Period:             true,
		Period.WithShift(): true,
		Minus:              true,
		Minus.WithShift():  true,
	}
)
