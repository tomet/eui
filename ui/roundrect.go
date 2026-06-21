package ui

import "github.com/hajimehoshi/ebiten/v2/vector"

import "github.com/tomet/buttons/geo"

func roundRect(area geo.Area, r float64) *vector.Path {
	var p vector.Path

	var (
		r1 = float32(r)

		x1 = float32(area.X)
		x2 = x1 + r1
		x4 = x1 + float32(area.W)
		x3 = x4 - r1

		y1 = float32(area.Y)
		y2 = y1 + r1
		y4 = y1 + float32(area.H)
		y3 = y4 - r1
	)

	p.MoveTo(x1, y2)
	p.ArcTo(x1, y1, x2, y1, r1)
	p.LineTo(x3, y1)
	p.ArcTo(x4, y1, x4, y2, r1)
	p.LineTo(x4, y3)
	p.ArcTo(x4, y4, x3, y4, r1)
	p.LineTo(x2, y4)
	p.ArcTo(x1, y4, x1, y3, r1)
	p.Close()

	return &p
}
