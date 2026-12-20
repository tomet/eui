package geo

var (
	ZeroSides = Sides{}
)

// Ein [Sides] kann z.B. die Borders eines Rahmens, Margins oder Padding speichern.
type Sides struct {
	Top, Right, Bottom, Left int
}

func SidesAll(size int) Sides {
	return Sides{
		Top:    size,
		Right:  size,
		Bottom: size,
		Left:   size,
	}
}

func SidesTopBottom(size int) Sides {
	return Sides{
		Top:    size,
		Bottom: size,
	}
}

func SidesLeftRight(size int) Sides {
	return Sides{
		Left:  size,
		Right: size,
	}
}

func SidesLeft(size int) Sides {
	return Sides{Left: size}
}

func SidesRight(size int) Sides {
	return Sides{Right: size}
}

func SidesBottom(size int) Sides {
	return Sides{Bottom: size}
}

func SidesTop(size int) Sides {
	return Sides{Top: size}
}

func (s Sides) WithLeft(left int) Sides {
	s.Left = left
	return s
}

func (s Sides) WithRight(right int) Sides {
	s.Right = right
	return s
}

func (s Sides) WithTop(top int) Sides {
	s.Top = top
	return s
}

func (s Sides) WithBottom(bottom int) Sides {
	s.Bottom = bottom
	return s
}

func (s Sides) WithLeftRight(size int) Sides {
	s.Left = size
	s.Right = size
	return s
}

func (s Sides) WithTopBottom(size int) Sides {
	s.Top = size
	s.Bottom = size
	return s
}

func (s Sides) VSize() int {
	return s.Top + s.Bottom
}

func (s Sides) HSize() int {
	return s.Left + s.Right
}

// Haben alle Seiten eine Breite von 0.0 ?
func (s Sides) IsZero() bool {
	return s == ZeroSides
}

// Hat mindestens eine Seite eine Breite != 0.0 ?
func (s Sides) IsVisible() bool {
	return !s.IsZero()
}

// Haben alle Seiten die gleiche Breite?
func (s Sides) AllEqual() bool {
	return s.Top == s.Right && s.Top == s.Bottom && s.Top == s.Left
}

// Negiert alle Werte. Aus Top=10 wird dann Top=-10.
func (s Sides) NegateAll() Sides {
	return Sides{
		Top:    -s.Top,
		Bottom: -s.Bottom,
		Left:   -s.Left,
		Right:  -s.Right,
	}
}
