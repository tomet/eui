package geo

var (
	ZeroSides = Sides{0.0, 0.0, 0.0, 0.0}
)

// Ein [Sides] kann z.B. die Borders eines Rahmens, Margins oder Padding speichern.
type Sides struct {
	Top, Right, Bottom, Left float64
}

func SidesAll(size float64) Sides {
	return Sides{
		Top:    size,
		Right:  size,
		Bottom: size,
		Left:   size,
	}
}

func SidesTopBottom(size float64) Sides {
	return Sides{
		Top:    size,
		Bottom: size,
	}
}

func SidesLeftRight(size float64) Sides {
	return Sides{
		Left:  size,
		Right: size,
	}
}

func SidesLeft(size float64) Sides {
	return Sides{Left: size}
}

func SidesRight(size float64) Sides {
	return Sides{Right: size}
}

func SidesBottom(size float64) Sides {
	return Sides{Bottom: size}
}

func SidesTop(size float64) Sides {
	return Sides{Top: size}
}

func (s Sides) WithLeft(left float64) Sides {
	s.Left = left
	return s
}

func (s Sides) WithRight(right float64) Sides {
	s.Right = right
	return s
}

func (s Sides) WithTop(top float64) Sides {
	s.Top = top
	return s
}

func (s Sides) WithBottom(bottom float64) Sides {
	s.Bottom = bottom
	return s
}

func (s Sides) WithLeftRight(size float64) Sides {
	s.Left = size
	s.Right = size
	return s
}

func (s Sides) WithTopBottom(size float64) Sides {
	s.Top = size
	s.Bottom = size
	return s
}

func (s Sides) VSize() float64 {
	return s.Top + s.Bottom
}

func (s Sides) HSize() float64 {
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
