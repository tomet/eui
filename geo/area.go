package geo

import (
	"fmt"
	"image"
)

type Area struct {
	X, Y, W, H int
}

var (
	ZeroArea = Area{0.0, 0.0, 0.0, 0.0}
)

func AreaOfSize[T Int32](w, h T) Area {
	return Area{W: int(w), H: int(h)}
}

func SquareOfSize[T Int32](size T) Area {
	return Area{W: int(size), H: int(size)}
}

func (a Area) String() string {
	return fmt.Sprintf("Area{X=%v Y=%v W=%v H=%v}", a.X, a.Y, a.W, a.H)
}

func (a Area) ContainsPoint(p Point) bool {
	return a.ContainsPosition(p.X, p.Y)
}

func (a Area) ContainsAnyPoint(points ...Point) bool {
	for _, p := range points {
		if a.ContainsPoint(p) {
			return true
		}
	}
	return false
}

func (a Area) CornerPoints() []Point {
	return []Point{
		a.TopLeft(),
		a.TopRight(),
		a.BottomRight(),
		a.BottomLeft(),
	}
}

func (a Area) ContainsPosition(x, y int) bool {
	if x < a.X || y < a.Y {
		return false
	}

	if x >= a.X+a.W || y >= a.Y+a.H {
		return false
	}

	return true
}

func (a Area) ContainsArea(b Area) bool {
	return a.ContainsPoint(b.TopLeft()) && a.ContainsPoint(b.BottomRight())
}

func (a Area) Overlaps(b Area) bool {
	if a.ContainsAnyPoint(b.CornerPoints()...) {
		return true
	}

	if b.ContainsAnyPoint(a.CornerPoints()...) {
		return true
	}

	return false
}

//--------------------------------------------------------------------------------
// Position
//--------------------------------------------------------------------------------

func (a *Area) XYWH() (x, y, w, h int) {
	return a.X, a.Y, a.W, a.H
}

func (a *Area) SetXY(x, y int) *Area {
	a.X = x
	a.Y = y
	return a
}

func (a Area) XY() (x, y int) {
	return a.X, a.Y
}

func (a Area) WithXY(x, y int) Area {
	return Area{x, y, a.W, a.H}
}

func (a Area) X2Y2() (x2, y2 int) {
	return a.X + a.W, a.Y + a.H
}

func (a Area) WithX(x int) Area {
	a.X = x
	return a
}

func (a Area) WithY(y int) Area {
	a.Y = y
	return a
}

func (a Area) CenterX() int {
	return a.X + (a.W / 2.0)
}

func (a Area) CenterY() int {
	return a.Y + (a.H / 2.0)
}

func (a Area) X2() int {
	return a.X + a.W
}

func (a Area) Y2() int {
	return a.Y + a.H
}

func (a Area) TopY() int {
	return min(a.Y, a.Y2())
}

func (a *Area) SetTopY(topY int) *Area {
	a.Y = topY
	if a.H < 0 {
		a.H = -a.H
	}
	return a
}

func (a Area) WithTopY(topY int) Area {
	return *(a.SetTopY(topY))
}

func (a Area) LeftX() int {
	return min(a.X, a.X2())
}

func (a *Area) SetLeftX(leftX int) *Area {
	a.X = leftX
	if a.W < 0 {
		a.W = -a.W
	}
	return a
}

func (a Area) WithLeftX(leftX int) Area {
	return *(a.SetLeftX(leftX))
}

func (a Area) RightX() int {
	return max(a.X, a.X2())
}

func (a *Area) SetRightX(rightX int) *Area {
	if a.W < 0 {
		a.W = -a.W
	}
	a.X = rightX - a.W
	return a
}

func (a Area) WithRightX(rightX int) Area {
	return *(a.SetRightX(rightX))
}

func (a Area) BottomY() int {
	return max(a.Y, a.Y2())
}

func (a *Area) SetBottomY(bottomY int) *Area {
	if a.H < 0 {
		a.H = -a.H
	}
	a.Y = bottomY - a.H
	return a
}

func (a Area) WithBottomY(bottomY int) Area {
	return *(a.SetBottomY(bottomY))
}

func (a Area) TopLeft() Point {
	return Point{a.LeftX(), a.TopY()}
}

func (a Area) BottomRight() Point {
	return Point{a.RightX(), a.BottomY()}
}

func (a Area) TopRight() Point {
	return Point{a.RightX(), a.TopY()}
}

func (a Area) BottomLeft() Point {
	return Point{a.LeftX(), a.BottomY()}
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
	a.X = p.X - a.W
	a.Y = p.Y
	return a
}

func (a Area) WithBottomLeft(p Point) Area {
	a.X = p.X
	a.Y = p.Y - a.H
	return a
}

func (a Area) WithBottomRight(p Point) Area {
	a.X = p.X - a.W
	a.Y = p.Y - a.H
	return a
}

func (a Area) WithCenter(p Point) Area {
	a.X = p.X - a.W/2
	a.Y = p.Y - a.H/2
	return a
}

func (a *Area) SetSize(w, h int) *Area {
	a.W = w
	a.H = h
	return a
}

//--------------------------------------------------------------------------------
// Überscheidungen
//--------------------------------------------------------------------------------

func (a Area) Intersect(b Area) Area {
	tlA := a.TopLeft()
	tlB := b.TopLeft()

	brA := a.BottomRight()
	brB := b.BottomRight()

	tl := PointAt(max(tlA.X, tlB.X), max(tlA.Y, tlB.Y))
	br := PointAt(min(brA.X, brB.X), min(brA.Y, brB.Y))

	w := br.X - tl.X
	h := br.Y - tl.Y

	if w <= 0 || h <= 0 {
		return ZeroArea
	}

	return Area{
		X: tl.X, Y: tl.Y,
		W: w, H: h,
	}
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
// Größe
//--------------------------------------------------------------------------------

func (a Area) WithHeight(h int) Area {
	a.H = h
	return a
}

func (a Area) WithWidth(w int) Area {
	a.W = w
	return a
}

func (a Area) WithWidthAndHeight(w, h int) Area {
	return Area{a.X, a.Y, w, h}
}

func (a *Area) WidthAndHeight() (w, h int) {
	return a.W, a.H
}

//--------------------------------------------------------------------------------
// Areas
//--------------------------------------------------------------------------------

// Ein Streifen am oberen des Areas.
func (a Area) TopInsideBar(h int) Area {
	return Area{a.X, a.Y, a.W, h}
}

// Ein Streifen am linken Rand des Areas.
func (a Area) LeftInsideBar(w int) Area {
	return Area{a.X, a.Y, w, a.H}
}

// Ein Streifen am unteren Rand des Areas.
func (a Area) BottomInsideBar(h int) Area {
	return Area{a.X, a.BottomY() - h, a.W, h}
}

// Ein Streifen am rechten Rand des Areas.
func (a Area) RightInsideBar(w int) Area {
	return Area{a.RightX() - w, a.Y, w, a.H}
}

//--------------------------------------------------------------------------------
// Split
//--------------------------------------------------------------------------------

func (a Area) SplitLeft(leftWidth int) (leftArea, rightArea Area) {
	return a.LeftInsideBar(leftWidth), a.ShrinkLeft(leftWidth)
}

func (a Area) SplitRight(rightWidth int) (leftArea, rightArea Area) {
	return a.ShrinkRight(rightWidth), a.RightInsideBar(rightWidth)
}

func (a Area) SplitTop(topHeight int) (topArea, bottomArea Area) {
	return a.TopInsideBar(topHeight), a.ShrinkTop(topHeight)
}

func (a Area) SplitBottom(bottomHeight int) (topArea, bottomArea Area) {
	return a.ShrinkBottom(bottomHeight), a.BottomInsideBar(bottomHeight)
}

//--------------------------------------------------------------------------------
// Border
//--------------------------------------------------------------------------------

// Ein Streifen überhalb des oberen Randes.
func (a Area) TopOutsideBar(h int) Area {
	return Area{a.X, a.Y - h, a.W, h}
}

// Ein Streifen unterhalb des unteren Randes.
func (a Area) BottomOutsideBar(h int) Area {
	return Area{a.X, a.BottomY(), a.W, h}
}

// Ein Streifen links neben dem linken Rand.
func (a Area) LeftOutsideBar(w int) Area {
	return Area{a.X - w, a.Y, w, a.H}
}

// Ein Streifen rechts neben dem rechten Rand.
func (a Area) RightOutsideBar(w int) Area {
	return Area{a.RightX(), a.Y, w, a.H}
}

//--------------------------------------------------------------------------------
// Shrink
//--------------------------------------------------------------------------------

func (a Area) ShrinkTop(h int) Area {
	return a.BottomInsideBar(a.H - h)
}

func (a Area) ShrinkBottom(h int) Area {
	return a.TopInsideBar(a.H - h)
}

func (a Area) ShrinkLeft(w int) Area {
	return a.RightInsideBar(a.W - w)
}

func (a Area) ShrinkRight(w int) Area {
	return a.LeftInsideBar(a.W - w)
}

func (a Area) ShrinkLeftRight(size int) Area {
	return a.ShrinkLeft(size).ShrinkRight(size)
}

func (a Area) ShrinkTopBottom(size int) Area {
	return a.ShrinkTop(size).ShrinkBottom(size)
}

func (a Area) Shrink(sides Sides) Area {
	a.X += sides.Left
	a.Y += sides.Top
	a.W -= (sides.Left + sides.Right)
	a.H -= (sides.Top + sides.Bottom)
	return a
}

func (a Area) ShrinkAll(size int) Area {
	return a.Shrink(SidesAll(size))
}

//--------------------------------------------------------------------------------
// Grow
//--------------------------------------------------------------------------------

func (a Area) GrowTop(h int) Area {
	return a.ShrinkTop(-h)
}

func (a Area) GrowRight(w int) Area {
	return a.ShrinkRight(-w)
}

func (a Area) GrowLeft(w int) Area {
	return a.ShrinkLeft(-w)
}

func (a Area) GrowBottom(h int) Area {
	return a.ShrinkBottom(-h)
}

func (a Area) GrowTopBottom(size int) Area {
	return a.GrowTop(size).GrowBottom(size)
}

func (a Area) GrowLeftRight(size int) Area {
	return a.GrowLeft(size).GrowRight(size)
}

func (a Area) Grow(sides Sides) Area {
	return a.Shrink(sides.NegateAll())
}

func (a Area) GrowAll(size int) Area {
	return a.Grow(SidesAll(size))
}

//--------------------------------------------------------------------------------
// Move
//--------------------------------------------------------------------------------

func (a Area) WithXOffset(size int) Area {
	a.X += size
	return a
}

func (a Area) WithYOffset(size int) Area {
	a.Y += size
	return a
}

func (a Area) MoveUp(dist int) Area {
	a.Y -= dist
	return a
}

func (a Area) MoveDown(dist int) Area {
	a.Y += dist
	return a
}

func (a Area) MoveLeft(dist int) Area {
	a.X -= dist
	return a
}

func (a Area) MoveRight(dist int) Area {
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

//--------------------------------------------------------------------------------
// ResizeAndKeepAspectRatio
//--------------------------------------------------------------------------------

func (a *Area) ResizeAndKeepAspectRatio(newW, newH int) {
	scale := float64(newW) / float64(a.W)
	
	w := MultiplyAndRound(a.W, scale)
	h := MultiplyAndRound(a.H, scale)
	
	if w > newW || h > newH {
		scale = float64(newH) / float64(a.H)
		
		w = MultiplyAndRound(a.W, scale)
		h = MultiplyAndRound(a.H, scale)
	}
	
	if w > newW {
		w = newW
	}
	
	if h > newH {
		h = newH
	}
	
	a.W = w
	a.H = h
}
