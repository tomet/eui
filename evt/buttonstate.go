package evt

// Definiert den Status eines Mausbuttons ([Release], [Pressed]).
type ButtonState int

const (
	Pressed = ButtonState(iota)
	Released
)

func (bs ButtonState) String() string {
	if bs == Pressed {
		return "Pressed"
	}
	return "Released"
}

func (bs ButtonState) IsPressed() bool {
	return bs == Pressed
}

func (bs ButtonState) IsReleased() bool {
	return bs == Released
}