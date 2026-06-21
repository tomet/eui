package ui

import (
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/theme"
)

type Scrollbar struct {
	orientation geo.Orientation

	area          geo.Area
	handleArea    geo.Area
	handleHovered bool

	totalSize       float64
	visibleSize     float64
	offset          float64
	dragStartOffset float64
}

//--------------------------------------------------------------------------------
// Konstruktoren
//--------------------------------------------------------------------------------

func HScrollbar() *Scrollbar {
	return &Scrollbar{orientation: geo.Horizontal}
}

func VScrollbar() *Scrollbar {
	return &Scrollbar{orientation: geo.Vertical}
}

//--------------------------------------------------------------------------------
// Scrolling
//--------------------------------------------------------------------------------

// Setzt die gesamte Höhe des scrollbaren Bereichs.
//
// Das wäre bei einer Tabelle z.B. NRows * RowHeight.
//
// Gezeichnet wird jedoch immer nur das sichtbare Fenster (siehe [Scrollbar.VisibleSize]).
func (sb *Scrollbar) SetTotalSize(size float64) *Scrollbar {
	sb.totalSize = size
	if !sb.IsVisible() {
		sb.offset = 0.0
	}
	return sb
}

// Liefert die Höhe des sichtbaren Bereichs.
//
// Bei einer horizontalen Scrollbar wird die Breite des sichtbaren Bereichs geliefert.
func (sb *Scrollbar) VisibleSize() float64 {
	return sb.visibleSize
}

func (sb *Scrollbar) TotalSize() float64 {
	return sb.totalSize
}

func (sb *Scrollbar) SetOffset(offset float64) *Scrollbar {
	if sb.IsVisible() {
		sb.offset = geo.Limit(offset, 0.0, sb.MaxOffset())
	} else {
		sb.offset = 0.0
	}
	return sb
}
func (sb *Scrollbar) MaxOffset() float64 {
	if sb.IsVisible() {
		return sb.totalSize - sb.visibleSize
	}
	return 0.0
}

func (sb *Scrollbar) IsVisible() bool {
	return sb.totalSize > sb.visibleSize
}

func (sb *Scrollbar) AddToOffset(amount float64) *Scrollbar {
	return sb.SetOffset(sb.offset + amount)
}

func (sb *Scrollbar) AddWheelOffset(amount float64) *Scrollbar {
	return sb.AddToOffset(-amount * 20.0)
}

func (sb *Scrollbar) PositionFactor() float64 {
	return sb.offset / sb.MaxOffset()
}

func (sb *Scrollbar) SetPositionFactor(factor float64) *Scrollbar {
	return sb.SetOffset(sb.MaxOffset() * factor)
}

func (sb *Scrollbar) Offset() float64 {
	return sb.offset
}

//--------------------------------------------------------------------------------
// Handle
//--------------------------------------------------------------------------------

// Die Höhe des Schiebers in Pixel.
//
// Bei einer horizontalen Leiste wird die Breite des Schiebers geliefert.
func (sb *Scrollbar) HandleSize() float64 {
	return (sb.visibleSize / sb.totalSize) * sb.visibleSize
}

// Die minimale Y-Position der oberen Kante des Schiebers.
//
// Bei einer horizontalen Liste wird die minimale X-Position der linken Kante geliefert.
func (sb *Scrollbar) HandleMinPosition() float64 {
	return sb.orientation.MainAxis(sb.area.Pos())
}

// Die maximale Y-Position der oberen Kante des Schiebers.
//
// Bei einer horizontalen Liste wird die maximale X-Position der linken Kante geliefert.
func (sb *Scrollbar) HandleMaxPosition() float64 {
	return sb.HandleMinPosition() + sb.HandleMoveableDistance()
}

// Wieviele Pixel kann der Schieber verschoben werden?
func (sb *Scrollbar) HandleMoveableDistance() float64 {
	return sb.visibleSize - sb.HandleSize()
}

// Liefert die absolute Y-Position der oberen Kante des Schiebers.
//
// Bei einer horizontalen Leiste wird die X-Position der linken Kante geliefert.
func (sb *Scrollbar) HandlePosition() float64 {
	return sb.HandleMinPosition() + (sb.PositionFactor() * sb.HandleMoveableDistance())
}

// Setzt die absolute Y-Position der oberen Kante des Schiebers.
//
// Bei einer horizontalen Leiste wird die X-Position der linken Kante gesetzt.
func (sb *Scrollbar) SetHandlePosition(pos float64) *Scrollbar {
	offset := pos - sb.HandleMinPosition()
	return sb.SetPositionFactor(offset / sb.HandleMoveableDistance())
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (sb *Scrollbar) PreferredSize() (w, h float64) {
	return sb.orientation.MainAndCrossToWidthAndHeight(-1, theme.Space*2)
}

func (sb *Scrollbar) HandleEvent(event evt.Event) {
	switch ev := event.(type) {
	case *evt.MouseMovedEvent:
		if sb.IsVisible() {
			sb.handleHovered = ev.IsOver(sb.handleArea)
		}
	case *evt.ButtonEvent:
		if ev.LeftPressedWithin(sb.handleArea) {
			ev.StartDragging(sb)
			sb.dragStartOffset = sb.orientation.MainAxis(ev.Pos()) - sb.HandlePosition()
			sb.handleHovered = true
		}
	case *evt.DragEvent:
		if ev.IsSource(sb) {
			sb.SetHandlePosition(sb.orientation.MainAxis(ev.Pos()) - sb.dragStartOffset)
			sb.handleHovered = true
			ev.Consume()
		}
	case *evt.DropEvent:
		if ev.IsSource(sb) {
			ev.Consume()
			sb.handleHovered = ev.IsOver(sb.handleArea)
		}
	}
}

func (sb *Scrollbar) Draw(c *Canvas, area geo.Area) {
	sb.area = area
	sb.visibleSize = sb.orientation.MainAxis(area.Size())

	if sb.visibleSize >= sb.totalSize {
		return
	}

	sb.handleArea = area

	if sb.orientation.IsVertical() {
		sb.handleArea.H = sb.HandleSize()
		sb.handleArea.Y = sb.HandlePosition()
	} else {
		sb.handleArea.W = sb.HandleSize()
		sb.handleArea.X += sb.HandlePosition()
	}

	if sb.handleHovered {
		c.SetFillColor(theme.Blue.WithAlpha(0xa0))
	} else {
		c.SetFillColor(theme.Gray.WithAlpha(0x90))
	}

	c.FillRoundArea(sb.handleArea, theme.CornerRadius)
}
