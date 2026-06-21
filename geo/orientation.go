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

func (o Orientation) MainAndCrossAxis(w, h float64) (mainSize, crossSize float64) {
	if o == Horizontal {
		return w, h
	}
	return h, w
}

func (o Orientation) MainAndCrossToWidthAndHeight(mainSize, crossSize float64) (w, h float64) {
	if o == Horizontal {
		return mainSize, crossSize
	}
	return crossSize, mainSize
}

func (o Orientation) MainAxis(w, h float64) float64 {
	if o == Horizontal {
		return w
	}
	return h
}

func (o Orientation) CrossAxis(w, h float64) float64 {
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
