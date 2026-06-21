package geo

var (
	ZeroInset = Inset{0.0, 0.0, 0.0, 0.0}
)

// Ein [Inset] kann z.B. die Borders eines Rahmens, Margins oder Padding speichern.
type Inset struct {
	Top, Right, Bottom, Left float64
}

func InsetAll(size float64) Inset {
	return Inset{
		Top:    size,
		Right:  size,
		Bottom: size,
		Left:   size,
	}
}

func InsetTopBottom(size float64) Inset {
	return Inset{
		Top:    size,
		Bottom: size,
	}
}

func InsetLeftRight(size float64) Inset {
	return Inset{
		Left:  size,
		Right: size,
	}
}

func (ins Inset) WithLeft(left float64) Inset {
	ins.Left = left
	return ins
}

func (ins Inset) WithRight(right float64) Inset {
	ins.Right = right
	return ins
}

func (ins Inset) WithTop(top float64) Inset {
	ins.Top = top
	return ins
}

func (ins Inset) WithBottom(bottom float64) Inset {
	ins.Bottom = bottom
	return ins
}

func (ins Inset) WithLeftRight(size float64) Inset {
	ins.Left = size
	ins.Right = size
	return ins
}

func (ins Inset) WithTopBottom(size float64) Inset {
	ins.Top = size
	ins.Bottom = size
	return ins
}

func (ins Inset) VSize() float64 {
	return ins.Top + ins.Bottom
}

func (ins Inset) HSize() float64 {
	return ins.Left + ins.Right
}

func (ins Inset) IsZero() bool {
	return ins == ZeroInset
}

// Negiert alle Werte. Aus Top=10 wird dann Top=-10.
func (ins Inset) NegateAll() Inset {
	return Inset{
		Top:    -ins.Top,
		Bottom: -ins.Bottom,
		Left:   -ins.Left,
		Right:  -ins.Right,
	}
}
