package geo

type Orientation int

const (
	Horizontal = Orientation(iota)
	Vertical
)

func (o Orientation) IsVertical() bool {
	return o == Vertical
}

func (o Orientation) IsHorizontal() bool {
	return o == Horizontal
}

func (o Orientation) MainAndCrossAxis(w, h int) (mainSize, crossSize int) {
	if o == Horizontal {
		return w, h
	}
	return h, w
}

func (o Orientation) MainAndCrossToWidthAndHeight(mainSize, crossSize int) (w, h int) {
	if o == Horizontal {
		return mainSize, crossSize
	}
	return crossSize, mainSize
}

func (o Orientation) MainAxis(w, h int) int {
	if o == Horizontal {
		return w
	}
	return h
}

func (o Orientation) CrossAxis(w, h int) int {
	if o == Horizontal {
		return h
	}
	return w
}

func (o Orientation) String() string {
	if o == Horizontal {
		return "Horizontal"
	}
	return "Vertical"
}
