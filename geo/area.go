package geo

import (
	"fmt"
	"image"
)

type Area struct {
	X, Y, W, H float64
}

var (
	ZeroArea = Area{0.0, 0.0, 0.0, 0.0}
)

func AreaOfSize(w, h float64) Area {
	return Area{W: w, H: h}
}

func SquareOfSize(size float64) Area {
	return Area{W: size, H: size}
}

func (a Area) String() string {
	return fmt.Sprintf("Area{X=%v Y=%v W=%v H=%v}", a.X, a.Y, a.W, a.H)
}

func (a Area) ContainsPoint(x, y float64) bool {
	if x < a.X || y < a.Y {
		return false
	}

	if x > a.X+a.W || y > a.Y+a.H {
		return false
	}

	return true
}

func (a Area) ContainsArea(b Area) bool {
	return a.ContainsPoint(b.Pos()) && a.ContainsPoint(b.Pos2())
}

//--------------------------------------------------------------------------------
// Position
//--------------------------------------------------------------------------------

func (a *Area) SetPos(x, y float64) *Area {
	a.X = x
	a.Y = y
	return a
}

func (a *Area) Pos() (x, y float64) {
	return a.X, a.Y
}

func (a *Area) WithPos(x, y float64) Area {
	return Area{x, y, a.W, a.H}
}

func (a *Area) Pos2() (x2, y2 float64) {
	return a.X2(), a.Y2()
}

// Ist [Area.X] + [Area.W].
func (a Area) X2() float64 {
	return a.X + a.W
}

// Ist [Area.Y] + [Area.H]
func (a Area) Y2() float64 {
	return a.Y + a.H
}

func (a Area) CenterX() float64 {
	return a.X + (a.W / 2.0)
}

func (a Area) CenterY() float64 {
	return a.Y + (a.H / 2.0)
}

//--------------------------------------------------------------------------------
// Sichtbar
//--------------------------------------------------------------------------------

func (a Area) IsInvisible() bool {
	return a.W == 0.0 || a.H == 0.0
}

func (a Area) IsVisible() bool {
	return a.W != 0.0 && a.H != 0.0
}

func (a Area) IsZero() bool {
	return a == ZeroArea
}

//--------------------------------------------------------------------------------
// Splitten
//--------------------------------------------------------------------------------

func (a Area) XYWH() (x, y, w, h float64) {
	return a.X, a.Y, a.W, a.H
}

//--------------------------------------------------------------------------------
// Größe
//--------------------------------------------------------------------------------

func (a Area) WithHeight(h float64) Area {
	return Area{a.X, a.Y, a.W, h}
}

func (a Area) WithWidth(w float64) Area {
	return Area{a.X, a.Y, w, a.H}
}

func (a Area) WithSize(w, h float64) Area {
	return Area{a.X, a.Y, w, h}
}

func (a *Area) SetSize(w, h float64) *Area {
	a.W = w
	a.H = h
	return a
}

func (a *Area) Size() (w, h float64) {
	return a.W, a.H
}

//--------------------------------------------------------------------------------
// Areas
//--------------------------------------------------------------------------------

func (a Area) TopArea(h float64) Area {
	return Area{a.X, a.Y, a.W, h}
}

func (a Area) LeftArea(w float64) Area {
	return Area{a.X, a.Y, w, a.H}
}

func (a Area) BottomArea(h float64) Area {
	return Area{a.X, a.Y2() - h, a.W, h}
}

func (a Area) RightArea(w float64) Area {
	return Area{a.X2() - w, a.Y, w, a.H}
}

//--------------------------------------------------------------------------------
// Shrink
//--------------------------------------------------------------------------------

func (a Area) ShrinkTop(h float64) Area {
	return a.BottomArea(a.H - h)
}

func (a Area) ShrinkBottom(h float64) Area {
	return a.TopArea(a.H - h)
}

func (a Area) ShrinkLeft(w float64) Area {
	return a.RightArea(a.W - w)
}

func (a Area) ShrinkRight(w float64) Area {
	return a.LeftArea(a.W - w)
}

func (a Area) ShrinkLeftRight(size float64) Area {
	return a.ShrinkLeft(size).ShrinkRight(size)
}

func (a Area) ShrinkTopBottom(size float64) Area {
	return a.ShrinkTop(size).ShrinkBottom(size)
}

func (a Area) Shrink(inset Inset) Area {
	a.X += inset.Left
	a.Y += inset.Top
	a.W -= (inset.Left + inset.Right)
	a.H -= (inset.Top + inset.Bottom)
	return a
}

func (a Area) ShrinkAll(size float64) Area {
	return a.Shrink(InsetAll(size))
}

//--------------------------------------------------------------------------------
// Grow
//--------------------------------------------------------------------------------

func (a Area) GrowTop(h float64) Area {
	return a.ShrinkTop(-h)
}

func (a Area) GrowRight(w float64) Area {
	return a.ShrinkRight(-w)
}

func (a Area) GrowLeft(w float64) Area {
	return a.ShrinkLeft(-w)
}

func (a Area) GrowBottom(h float64) Area {
	return a.ShrinkBottom(-h)
}

func (a Area) GrowTopBottom(size float64) Area {
	return a.GrowTop(size).GrowBottom(size)
}

func (a Area) GrowLeftRight(size float64) Area {
	return a.GrowLeft(size).GrowRight(size)
}

func (a Area) Grow(inset Inset) Area {
	return a.Shrink(inset.NegateAll())
}

func (a Area) GrowAll(size float64) Area {
	return a.Grow(InsetAll(size))
}

//--------------------------------------------------------------------------------
// Move
//--------------------------------------------------------------------------------

func (a Area) WithXOffset(size float64) Area {
	a.X += size
	return a
}

func (a Area) WithYOffset(size float64) Area {
	a.Y += size
	return a
}

func (a Area) MoveUp(dist float64) Area {
	a.Y -= dist
	return a
}

func (a Area) MoveDown(dist float64) Area {
	a.Y += dist
	return a
}

func (a Area) MoveLeft(dist float64) Area {
	a.X -= dist
	return a
}

func (a Area) MoveRight(dist float64) Area {
	a.X += dist
	return a
}

//--------------------------------------------------------------------------------
// Align
//--------------------------------------------------------------------------------

func (a Area) AlignInsideOf(bigArea Area, align Align) Area {
	xOffset := align.HAnchor().CalcOffset(a.W, bigArea.W)
	yOffset := align.VAnchor().CalcOffset(a.H, bigArea.H)

	a.X = bigArea.X + xOffset
	a.Y = bigArea.Y + yOffset

	return a
}

func (a Area) VAlignRelativeTo(other Area, align Align) Area {
	yOffset := align.VAnchor().CalcOffset(a.H, other.H)
	a.Y = other.Y + yOffset
	return a
}

func (a Area) HAlignRelativeTo(other Area, align Align) Area {
	hOffset := align.HAnchor().CalcOffset(a.H, other.H)
	a.X = other.X + hOffset
	return a
}

func (a Area) CenterInsideOf(bigArea Area) Area {
	return a.AlignInsideOf(bigArea, Center)
}

//--------------------------------------------------------------------------------
// MoveBelow/Above/Left/RightOf
//--------------------------------------------------------------------------------

func (a Area) MoveAboveOf(other Area) Area {
	a.Y = other.Y - a.H
	return a
}

func (a Area) MoveBelowOf(other Area) Area {
	a.Y = other.Y2()
	return a
}

func (a Area) MoveLeftOf(other Area) Area {
	a.X = other.X - a.W
	return a
}

func (a Area) MoveRightOf(other Area) Area {
	a.X = other.X2()
	return a
}

//--------------------------------------------------------------------------------
// image.Rectangle
//--------------------------------------------------------------------------------

// Liefert ein [image.Rectangle].
func (a Area) ToRectangle() image.Rectangle {
	return image.Rectangle{
		Min: image.Point{
			X: int(a.X),
			Y: int(a.Y),
		},
		Max: image.Point{
			X: int(a.X2()),
			Y: int(a.Y2()),
		},
	}
}
