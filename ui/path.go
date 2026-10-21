package ui

import (
	"github.com/tomet/eui/geo"
	"github.com/gogpu/gg"
)

type Path struct {
	ggPath *gg.Path
}

func NewPath(x, y float64) *Path {
	p := gg.NewPath()
	p.MoveTo(x, y)

	return &Path{
		ggPath: p,
	}
}

func NewRoundRectPath(x, y, w, h, r float64) *Path {
	return &Path{}
}

func (p *Path) X() float64 {
	return p.CurrentPoint().X
}

func (p *Path) Y() float64 {
	return p.CurrentPoint().Y
}

func (p *Path) CurrentPoint() geo.Point {
	cp := p.ggPath.CurrentPoint()
	return geo.Point{X: cp.X, Y: cp.Y}
}

func (p *Path) Pos() (x, y float64) {
	cp := p.ggPath.CurrentPoint()
	return cp.X, cp.Y
}

func (p *Path) LineTo(x, y float64) *Path {
	p.ggPath.LineTo(x, y)
	return p
}

func (p *Path) RelLineTo(relX, relY float64) *Path {
	x, y := p.CurrentPoint().XY()
	p.ggPath.LineTo(relX+x, relY+y)
	return p
}

func (p *Path) Close() *Path {
	p.ggPath.Close()
	return p
}
