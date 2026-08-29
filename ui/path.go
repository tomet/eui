package ui

import "github.com/hajimehoshi/ebiten/v2/vector"

type Path struct {
	x, y float64
	path *vector.Path
}

func NewPath(x, y float64) *Path {
	p := &vector.Path{}
	p.MoveTo(float32(x), float32(y))

	return &Path{
		path: p,
		x:    x,
		y:    y,
	}
}

func (p *Path) X() float64 {
	return p.x
}

func (p *Path) Y() float64 {
	return p.y
}

func (p *Path) Pos() (x, y float64) {
	return p.x, p.y
}

func (p *Path) LineTo(x, y float64) *Path {
	p.path.LineTo(float32(x), float32(y))
	p.x = x
	p.y = y
	return p
}

func (p *Path) RelLineTo(relX, relY float64) *Path {
	p.x += relX
	p.y += relY
	p.path.LineTo(float32(p.x), float32(p.y))
	return p
}

func (p *Path) Close() *Path {
	p.path.Close()
	return p
}
