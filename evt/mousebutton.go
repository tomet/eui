package evt

// Linke oder rechte Maustaste ([LeftButton], [RightButton]).
type MouseButton int

const (
	LeftButton = MouseButton(iota)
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
