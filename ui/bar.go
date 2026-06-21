package ui

import (
	"github.com/tomet/buttons/clr"
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/theme"
)

// [Bar] ist das Layout-Widget, mit dem mehrere
// mehrere [Widget]e in vertikal oder horzontal angeordnet werden.
type Bar struct {
	orientation geo.Orientation
	align       geo.Align
	padding     geo.Inset
	spacing     float64

	w    float64
	h    float64

	bg           clr.Color
	cornerRadius float64

	// children enthält auch Spaces
	children []*barChild
	// widgets enthält NUR die Widgets OHNE Spaces
	widgets []Widget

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
		if child.isWidget() {
			child.widget.Draw(c, geo.Area{
				X: child.mainPos,
				Y: child.crossPos,
				W: child.mainSize,
				H: child.crossSize,
			})
		}
	}
}

//--------------------------------------------------------------------------------
// VBar
//--------------------------------------------------------------------------------

// Liefert eine vertikale Bar.
func VBar() *Bar {
	return &Bar{
		orientation: geo.Vertical,
		align:       geo.TopCenter,
		spacing:     theme.Space,
		w:           -1.0,
		h:           -1.0,
		draw:        vbarDraw,
	}
}

func vbarDraw(hbar *Bar, c *Canvas, area geo.Area) {
	hbar.calculateChildSizes(area)
	hbar.calculateChildPositions(area.Y, area.X, area.H, area.W, hbar.align.VAnchor(), hbar.align.HAnchor())

	for _, child := range hbar.children {
		if child.isWidget() {
			child.widget.Draw(c, geo.Area{
				X: child.crossPos,
				Y: child.mainPos,
				W: child.crossSize,
				H: child.mainSize,
			})
		}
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
	bar.widgets = nil
	bar.children = nil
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
// Padding
//--------------------------------------------------------------------------------

// Setzt das Padding.
//
// Default ist [github.com/tomet/button/geo.NoPadding].
func (bar *Bar) SetPadding(padding geo.Inset) *Bar {
	bar.padding = padding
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

// Falls eine Hintergrundfarbe gesetzt ist, können hier
// abgerundete Ecken eingestellt werden.
func (bar *Bar) SetCornerRadius(r float64) *Bar {
	bar.cornerRadius = r
	return bar
}

//--------------------------------------------------------------------------------
// Add...
//--------------------------------------------------------------------------------

func (bar *Bar) Add(els ...Widget) *Bar {
	for _, el := range els {
		bar.addElement(el)
	}
	return bar
}

// Fügt einen exakten Pixel-Abstand oder einen gewichteten Abstand ein.
//
// Der Default-Abstand ([Bar.SetSpacing]) wird dadurch aufgehoben.
//
// Mit AddSpace(0.0) kann z.B. der Abstand zwischen zwei Elementen
// aufgehoben werden.
func (bar *Bar) AddSpace(sizeOrWeight float64) *Bar {
	bar.children = append(bar.children, &barChild{
		mainSize: sizeOrWeight,
	})
	return bar
}

func (bar *Bar) addElement(el Widget) {
	count := len(bar.children)

	if count > 0 && bar.children[count-1].isWidget() {
		bar.AddSpace(bar.spacing)
	}

	bar.children = append(bar.children, &barChild{
		widget: el,
	})

	bar.widgets = append(bar.widgets, el)
}

func (bar *Bar) Elements() []Widget {
	return bar.widgets
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (bar *Bar) HandleEvent(event evt.Event) {
	for _, el := range bar.widgets {
		el.HandleEvent(event)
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
		if child.isWidget() {
			child.mainSize, child.crossSize = bar.orientation.MainAndCrossAxis(child.widget.PreferredSize())

			if child.mainSize < 0.0 {
				child.mainSize = 0.0
			}

			if child.crossSize < 0.0 {
				child.crossSize = 0.0
			}
		}

		totalMainSize += child.mainSize
		maxCrossSize = geo.Max(maxCrossSize, child.crossSize)
	}

	return totalMainSize, maxCrossSize
}

// Berechnet und setzt die Felder child.mainSize und child.crossSize.
func (bar *Bar) calculateChildSizes(area geo.Area) {
	totalMainSize, maxCrossSize := bar.orientation.MainAndCrossAxis(area.Size())

	for _, child := range bar.children {
		if child.isWidget() {
			mainSize, crossSize := bar.orientation.MainAndCrossAxis(child.widget.PreferredSize())

			child.mainSize = mainSize
			
			if crossSize < 0.0 {
				child.crossSize = (-crossSize) * maxCrossSize
			} else {
				child.crossSize = crossSize
			}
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
	if bar.debug {
		pad := bar.padding
		middleArea := area.ShrinkTop(pad.Top).ShrinkBottom(pad.Bottom)
		c.SetFillColor(clr.Red(0xff).WithAlpha(0x40)).
			FillArea(area.TopArea(pad.Top)).
			FillArea(middleArea.LeftArea(pad.Left)).
			FillArea(middleArea.RightArea(pad.Right)).
			FillArea(area.BottomArea(pad.Bottom))
	} else if bar.bg.IsVisible() {
		c.SetFillColor(bar.bg)
		if bar.cornerRadius > 0.0 {
			c.FillRoundArea(area, bar.cornerRadius)
		} else {
			c.FillArea(area)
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

func (c *barChild) isWidget() bool {
	return c.widget != nil
}
