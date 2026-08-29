package geo

import (
	"fmt"
	"math"
)

var (
	// Für None-Rückgabewerte. Achtung: Ist NICHT Point{0.0, 0.0}!!!
	NoPoint = Point{math.MaxFloat64, math.MaxFloat64}
	
	// Der Null-Punkt an Position @0,0
	ZeroPoint = Point{0.0, 0.0}
)

type Point struct {
	X, Y float64
}

func PointAt(x, y float64) Point {
	return Point{x, y}
}

func (p Point) XY() (x, y float64) {
	return p.X, p.Y
}

func (p Point) IsOver(a Area) bool {
	return a.ContainsPosition(p.X, p.Y)
}

func (p Point) IsNone() bool {
	return p == NoPoint
}

func (p Point) IsSome() bool {
	return p != NoPoint
}

func (p Point) IsZero() bool {
	return p == ZeroPoint
}

func (p Point) String() string {
	if p == NoPoint {
		return "@NoPoint"
	}
	return fmt.Sprintf("@%.f,%.f", p.X, p.Y)
}
