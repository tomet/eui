package evt

// Linke oder rechte Maustaste ([LeftButton], [RightButton]).
type MouseButton int

const (
	NoButton = MouseButton(iota)
	LeftButton
	RightButton
)

func (mb MouseButton) String() string {
	if mb.IsLeft() {
		return "LeftButton"
	}
	return "RightButton"
}

func (mb MouseButton) IsLeft() bool {
	return mb == LeftButton
}

func (mb MouseButton) IsRight() bool {
	return mb == RightButton
}

func (mb MouseButton) IsSome() bool {
	return mb != NoButton
}

func (mb MouseButton) IsNone() bool {
	return mb == NoButton
}

