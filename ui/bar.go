package ui

import (
	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
)

// [Bar] ist das Layout-Widget, mit dem mehrere
// mehrere [Widget]e in vertikal oder horzontal angeordnet werden.
type Bar struct {
	orientation geo.Orientation
	align       geo.Align
	padding     geo.Sides
	margin      geo.Sides
	spacing     float64

	w float64
	h float64

	bg           clr.Color
	cornerRadius float64

	fg      clr.Color
	borders geo.Sides

	children []*barChild

	debug bool

	draw func(bar *Bar, c *Canvas, area geo.Area)
}

//--------------------------------------------------------------------------------
// HBar
//--------------------------------------------------------------------------------

// Liefert eine horzontale Bar.
func HBar() *Bar {
	return &Bar{
		orientation: geo.Horizontal,
		align:       geo.CenterLeft,
		spacing:     theme.Space,
		w:           -1,
		h:           -1,
		draw:        hbarDraw,
		fg:          theme.White,
	}
}

// Liefert eine horizontale [Bar] mit einer Höhe von [theme.RowHeight].
func Row() *Bar {
	return HBar().SetHeight(theme.RowHeight)
}

func hbarDraw(vbar *Bar, c *Canvas, area geo.Area) {
	vbar.calculateChildSizes(area)
	vbar.calculateChildPositions(area.X, area.Y, area.W, area.H, vbar.align.HAnchor(), vbar.align.VAnchor())

	for _, child := range vbar.children {
		child.widget.Draw(c, geo.Area{
			X: child.mainPos,
			Y: child.crossPos,
			W: child.mainSize,
			H: child.crossSize,
		})
	}
}

//--------------------------------------------------------------------------------
// VBar
//--------------------------------------------------------------------------------

// Liefert eine vertikale Bar.
func VBar() *Bar {
	vbar := HBar()
	vbar.orientation = geo.Vertical
	vbar.align = geo.TopCenter
	vbar.draw = vbarDraw
	return vbar
}

func vbarDraw(hbar *Bar, c *Canvas, area geo.Area) {
	hbar.calculateChildSizes(area)
	hbar.calculateChildPositions(area.Y, area.X, area.H, area.W, hbar.align.VAnchor(), hbar.align.HAnchor())

	for _, child := range hbar.children {
		child.widget.Draw(c, geo.Area{
			X: child.crossPos,
			Y: child.mainPos,
			W: child.crossSize,
			H: child.mainSize,
		})
	}
}

// Der Padding-Bereich wird rot und der Inhalt grün hinterlegt.
// Ausserdem wird ein weisser Rand um Padding und Inhalt gezeichnet.
func (bar *Bar) Debug() *Bar {
	bar.debug = true
	return bar
}

//--------------------------------------------------------------------------------
// Widgets
//--------------------------------------------------------------------------------

// Entfernt alle Child-Widgets.
func (bar *Bar) Clear() *Bar {
	bar.children = bar.children[:0]
	return bar
}

//--------------------------------------------------------------------------------
// Größe
//--------------------------------------------------------------------------------

// Gibt die Höhe der [Bar] an.
//
// Kann eine Pixel-Höhe, eine Gewichtung (-1.0) oder
// auch [Fit] sein, die Höhe der Bar dem Inhalt anzupassen.
func (bar *Bar) SetHeight(sizeOrWeight float64) *Bar {
	bar.h = sizeOrWeight
	return bar
}

// Gibt die Breite der [Bar] an.
//
// Kann eine Pixel-Breite, eine Gewichtung (-1.0) oder
// auch [Fit] sein, die Breite der Bar dem Inhalt anzupassen.
func (bar *Bar) SetWidth(sizeOrWeight float64) *Bar {
	bar.w = sizeOrWeight
	return bar
}

//--------------------------------------------------------------------------------
// Spacing
//--------------------------------------------------------------------------------

// Setzt den Default-Abstand zwischen den Elementen.
// Default-Wert ist [theme.Space]
func (bar *Bar) SetSpacing(spacing float64) *Bar {
	bar.spacing = spacing
	return bar
}

//--------------------------------------------------------------------------------
// Alignment
//--------------------------------------------------------------------------------

func (bar *Bar) SetAlign(align geo.Align) *Bar {
	bar.align = align
	return bar
}

//--------------------------------------------------------------------------------
// Borders
//--------------------------------------------------------------------------------

// Mit [Bar.SetBorders] kann ein Rand um die [Bar] gezeichnet werden.
//
// Siehe auch [Bar.SetCornerRadius].
func (bar *Bar) SetBorders(sides geo.Sides) *Bar {
	bar.borders = sides
	return bar
}

//--------------------------------------------------------------------------------
// Padding
//--------------------------------------------------------------------------------

// Padding bestimmt den Abstand vom Rand ([Bar.SetBorders]) bis zum Inhalt.
//
// Default ist [github.com/tomet/button/geo.NoPadding].
func (bar *Bar) SetPadding(padding geo.Sides) *Bar {
	bar.padding = padding
	return bar
}

//--------------------------------------------------------------------------------
// Margin
//--------------------------------------------------------------------------------

// Setzt den Abstand bis zum Border ([Bar.SetBorders]) bzw. dem Hintergrund ([Bar.SetBg]).
func (bar *Bar) SetMargin(margin geo.Sides) *Bar {
	bar.margin = margin
	return bar
}

//--------------------------------------------------------------------------------
// Hintergrund
//--------------------------------------------------------------------------------

// Die Hintergrundfarbe der [Bar].
//
// Default ist [github.com/tomet/button/clr.NoColor].
func (bar *Bar) SetBg(bg clr.Color) *Bar {
	bar.bg = bg
	return bar
}

//--------------------------------------------------------------------------------
// CornerRadius
//--------------------------------------------------------------------------------

// Falls eine Hintergrundfarbe gesetzt ist und/oder Borders gesetzt sind, können
// hier die Ecken abgerundet werden.
//
// Bei Borders funktioniert das nur, wenn alle Seiten gesetzt sind und die gleiche
// Breite haben!
func (bar *Bar) SetCornerRadius(r float64) *Bar {
	bar.cornerRadius = r
	return bar
}

//--------------------------------------------------------------------------------
// Vordergrund (für Borders)
//--------------------------------------------------------------------------------

func (bar *Bar) SetFg(fg clr.Color) *Bar {
	bar.fg = fg
	return bar
}

//--------------------------------------------------------------------------------
// Add...
//--------------------------------------------------------------------------------

func (bar *Bar) Add(widgets ...Widget) *Bar {
	for _, widget := range widgets {
		bar.addNewChild(&barChild{widget: widget})
	}
	return bar
}

func (bar *Bar) addNewChild(child *barChild) {
	var lastChild *barChild
	if len(bar.children) > 0 {
		lastChild = bar.children[len(bar.children)-1]
	}
	
	// fügt als Spacing ggf. ein neues Space-Objekt ein
	if lastChild != nil && !lastChild.isSpace() && !child.isSpace() && bar.spacing > 0.0 {
		bar.children = append(bar.children, &barChild{widget: Space(bar.spacing)})
	}
	
	bar.children = append(bar.children, child)
}

// Liefert alle Children, OHNE die eventuell vorhandene [Space]-Widgets.
func (bar *Bar) ChildrenWithoutSpaces() []Widget {
	result := make([]Widget, 0, len(bar.children))
	for _, child := range bar.children {
		if !child.isSpace() {
			result = append(result, child.widget)
		}
	}
	return result
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (bar *Bar) HandleEvent(event evt.Event) {
	for _, child := range bar.children {
		child.widget.HandleEvent(event)
		if event.IsConsumed() {
			break
		}
	}
}

func (bar *Bar) PreferredSize() (w, h float64) {
	w = -1.0
	h = -1.0

	fitW := 0.0
	fitH := 0.0

	if bar.w == Fit || bar.h == Fit {
		fitW, fitH = bar.orientation.MainAndCrossToWidthAndHeight(bar.calculateFixedChildSizes())
	}

	if bar.w == Fit {
		w = fitW + bar.padding.HSize()
	} else if bar.w >= 0.0 {
		w = bar.w
	}

	if bar.h == Fit {
		h = fitH + bar.padding.VSize()
	} else if bar.h >= 0.0 {
		h = bar.h
	}

	return w, h
}

// Berechnet nur die mindestens benötigte Breite/Höhe anhand der Preferred-Sizes
// der Children. Flexible Widgets (Weight > 0.0) werden NICHT berücksichtigt!
//
// Wird benötigt, wenn die Breite/Höhe mit [Fit] angegeben ist.
func (bar *Bar) calculateFixedChildSizes() (totalMainSize, maxCrossSize float64) {
	for _, child := range bar.children {
		child.mainSize, child.crossSize = child.preferredSize(bar.orientation)

		if child.mainSize < 0.0 {
			child.mainSize = 0.0
		}

		if child.crossSize < 0.0 {
			child.crossSize = 0.0
		}

		totalMainSize += child.mainSize
		maxCrossSize = geo.Max(maxCrossSize, child.crossSize)
	}

	return totalMainSize, maxCrossSize
}

// Berechnet und setzt die Felder child.mainSize und child.crossSize.
func (bar *Bar) calculateChildSizes(area geo.Area) {
	totalMainSize, maxCrossSize := bar.orientation.MainAndCrossAxis(area.WidthAndHeight())

	for _, child := range bar.children {
		mainSize, crossSize := child.preferredSize(bar.orientation)

		child.mainSize = mainSize

		if crossSize < 0.0 {
			child.crossSize = (-crossSize) * maxCrossSize
		} else {
			child.crossSize = crossSize
		}
	}

	totalWeight := 0.0
	restMainSize := totalMainSize

	for _, child := range bar.children {
		if child.mainSize < 0.0 {
			totalWeight += (-child.mainSize)
		} else {
			restMainSize -= child.mainSize
		}
	}

	for _, child := range bar.children {
		if child.mainSize < 0.0 {
			child.mainSize = (restMainSize / totalWeight) * (-child.mainSize)
		}
	}
}

// Berechnet und setzt die Felder child.mainPos und child.crossPos.
func (bar *Bar) calculateChildPositions(offset, crossOffset, size, crossSize float64, anchor, crossAnchor geo.Anchor) {
	childrenSize := 0.0

	for _, child := range bar.children {
		childrenSize += child.mainSize
	}

	pos := anchor.CalcOffset(size, childrenSize) + offset

	for _, child := range bar.children {
		child.mainPos = pos
		child.crossPos = crossOffset + crossAnchor.CalcOffset(crossSize, child.crossSize)
		pos += child.mainSize
	}
}

func (bar *Bar) Draw(c *Canvas, area geo.Area) {
	area = area.Shrink(bar.margin)

	if bar.debug {
		pad := bar.padding
		middleArea := area.ShrinkTop(pad.Top).ShrinkBottom(pad.Bottom)
		c.SetFillColor(clr.Red(0xff).WithAlpha(0x40)).
			FillArea(area.TopInsideBar(pad.Top)).
			FillArea(middleArea.LeftInsideBar(pad.Left)).
			FillArea(middleArea.RightInsideBar(pad.Right)).
			FillArea(area.BottomInsideBar(pad.Bottom))
	} else {
		if bar.bg.IsVisible() {
			c.SetFillColor(bar.bg)
			if bar.cornerRadius > 0.0 {
				c.FillRoundArea(area, bar.cornerRadius)
			} else {
				c.FillArea(area)
			}
		}

		if bar.borders.IsVisible() && bar.fg.IsVisible() {
			c.SetStrokeColor(bar.fg)
			if bar.cornerRadius > 0.0 {
				c.SetStrokeWidth(bar.borders.Top).
					StrokeRoundArea(area, bar.cornerRadius)
			} else {
				c.StrokeBorders(area, bar.borders)
			}
		}
	}

	area = area.Shrink(bar.padding)

	if bar.debug {
		c.SetFillColor(clr.Green(0xff).WithAlpha(0x40)).
			FillArea(area)

		c.SetStrokeColor(theme.White).
			SetStrokeWidth(1.0).
			StrokeArea(area)
	}

	bar.draw(bar, c, area)
}

//--------------------------------------------------------------------------------
// barChild
//--------------------------------------------------------------------------------

type barChild struct {
	widget Widget

	mainSize  float64
	crossSize float64

	mainPos  float64
	crossPos float64
}

func (c *barChild) isSpace() bool {
	_, ok := c.widget.(Space)
	return ok
}

func (c *barChild) preferredSize(orient geo.Orientation) (mainSize, crossSize float64) {
	if space, ok := c.widget.(Space); ok {
		return space.PreferredMainAxisSize(), 0.0
	}
	return orient.MainAndCrossAxis(c.widget.PreferredSize())
}
