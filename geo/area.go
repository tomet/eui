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

func (a Area) ContainsPoint(p Point) bool {
	return a.ContainsPosition(p.X, p.Y)
}

func (a Area) ContainsPosition(x, y float64) bool {
	if x < a.X || y < a.Y {
		return false
	}

	if x > a.X+a.W || y > a.Y+a.H {
		return false
	}

	return true
}

func (a Area) ContainsArea(b Area) bool {
	return a.ContainsPoint(b.TopLeft()) && a.ContainsPoint(b.BottomRight())
}

//--------------------------------------------------------------------------------
// Position
//--------------------------------------------------------------------------------

func (a *Area) SetXY(x, y float64) *Area {
	a.X = x
	a.Y = y
	return a
}

func (a Area) XY() (x, y float64) {
	return a.X, a.Y
}

func (a Area) WithXY(x, y float64) Area {
	return Area{x, y, a.W, a.H}
}

func (a Area) X2Y2() (x2, y2 float64) {
	return a.X + a.W, a.Y + a.H
}

func (a Area) WithX(x float64) Area {
	a.X = x
	return a
}

func (a Area) WithY(y float64) Area {
	a.Y = y
	return a
}

func (a Area) CenterX() float64 {
	return a.X + (a.W / 2.0)
}

func (a Area) CenterY() float64 {
	return a.Y + (a.H / 2.0)
}

func (a Area) TopY() float64 {
	return a.Y
}

func (a Area) LeftX() float64 {
	return a.Y
}

func (a Area) RightX() float64 {
	return a.X + a.W
}

func (a Area) BottomY() float64 {
	return a.Y + a.H
}

func (a Area) TopLeft() Point {
	return Point{a.X, a.Y}
}

func (a Area) BottomRight() Point {
	return Point{a.X + a.W, a.Y + a.H}
}

func (a Area) TopRight() Point {
	return Point{a.X+a.W, a.Y}
}

func (a Area) BottomLeft() Point {
	return Point{a.X, a.Y+a.H}
}

func (a Area) Center() Point {
	return Point{a.CenterX(), a.CenterY()}
}

func (a Area) WithTopLeft(p Point) Area {
	a.X = p.X
	a.Y = p.Y
	return a
}

func (a Area) WithTopRight(p Point) Area {
	a.X = p.X-a.W
	a.Y = p.Y
	return a
}

func (a Area) WithBottomLeft(p Point) Area {
	a.X = p.X
	a.Y = p.Y-a.H
	return a
}

func (a Area) WithBottomRight(p Point) Area {
	a.X = p.X-a.W
	a.Y = p.Y-a.H
	return a
}

func (a Area) WithCenter(p Point) Area {
	a.X = p.X - a.W/2
	a.Y = p.Y - a.H/2
	return a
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
	a.H = h
	return a
}

func (a Area) WithWidth(w float64) Area {
	a.W = w
	return a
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

// Ein Streifen am oberen des Areas.
func (a Area) TopInsideBar(h float64) Area {
	return Area{a.X, a.Y, a.W, h}
}

// Ein Streifen am linken Rand des Areas.
func (a Area) LeftInsideBar(w float64) Area {
	return Area{a.X, a.Y, w, a.H}
}

// Ein Streifen am unteren Rand des Areas.
func (a Area) BottomInsideBar(h float64) Area {
	return Area{a.X, a.BottomY() - h, a.W, h}
}

// Ein Streifen am rechten Rand des Areas.
func (a Area) RightInsideBar(w float64) Area {
	return Area{a.RightX() - w, a.Y, w, a.H}
}

//--------------------------------------------------------------------------------
// Split
//--------------------------------------------------------------------------------

func (a Area) SplitLeft(leftWidth float64) (leftArea, rightArea Area) {
	return a.LeftInsideBar(leftWidth), a.ShrinkLeft(leftWidth)
}

func (a Area) SplitRight(rightWidth float64) (leftArea, rightArea Area) {
	return a.ShrinkRight(rightWidth), a.RightInsideBar(rightWidth)
}

func (a Area) SplitTop(topHeight float64) (topArea, bottomArea Area) {
	return a.TopInsideBar(topHeight), a.ShrinkTop(topHeight)
}

func (a Area) SplitBottom(bottomHeight float64) (topArea, bottomArea Area) {
	return a.ShrinkBottom(bottomHeight), a.BottomInsideBar(bottomHeight)
}

//--------------------------------------------------------------------------------
// Border
//--------------------------------------------------------------------------------

// Ein Streifen überhalb des oberen Randes.
func (a Area) TopOutsideBar(h float64) Area {
	return Area{a.X, a.Y - h, a.W, h}
}

// Ein Streifen unterhalb des unteren Randes.
func (a Area) BottomOutsideBar(h float64) Area {
	return Area{a.X, a.BottomY(), a.W, h}
}

// Ein Streifen links neben dem linken Rand.
func (a Area) LeftOutsideBar(w float64) Area {
	return Area{a.X - w, a.Y, w, a.H}
}

// Ein Streifen rechts neben dem rechten Rand.
func (a Area) RightOutsideBar(w float64) Area {
	return Area{a.RightX(), a.Y, w, a.H}
}

//--------------------------------------------------------------------------------
// Shrink
//--------------------------------------------------------------------------------

func (a Area) ShrinkTop(h float64) Area {
	return a.BottomInsideBar(a.H - h)
}

func (a Area) ShrinkBottom(h float64) Area {
	return a.TopInsideBar(a.H - h)
}

func (a Area) ShrinkLeft(w float64) Area {
	return a.RightInsideBar(a.W - w)
}

func (a Area) ShrinkRight(w float64) Area {
	return a.LeftInsideBar(a.W - w)
}

func (a Area) ShrinkLeftRight(size float64) Area {
	return a.ShrinkLeft(size).ShrinkRight(size)
}

func (a Area) ShrinkTopBottom(size float64) Area {
	return a.ShrinkTop(size).ShrinkBottom(size)
}

func (a Area) Shrink(sides Sides) Area {
	a.X += sides.Left
	a.Y += sides.Top
	a.W -= (sides.Left + sides.Right)
	a.H -= (sides.Top + sides.Bottom)
	return a
}

func (a Area) ShrinkAll(size float64) Area {
	return a.Shrink(SidesAll(size))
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

func (a Area) Grow(sides Sides) Area {
	return a.Shrink(sides.NegateAll())
}

func (a Area) GrowAll(size float64) Area {
	return a.Grow(SidesAll(size))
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
	a.Y = other.BottomY()
	return a
}

func (a Area) MoveLeftOf(other Area) Area {
	a.X = other.X - a.W
	return a
}

func (a Area) MoveRightOf(other Area) Area {
	a.X = other.RightX()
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
			X: int(a.RightX()),
			Y: int(a.BottomY()),
		},
	}
}
