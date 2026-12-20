package ui

import (
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
)

type scrollbar struct {
	orientation geo.Orientation

	area       geo.Area
	handleArea geo.Area
	hovered    bool

	dataSize    int
	visibleSize int
	offset      int

	// die relative Position innerhalb des Handles, an
	// welcher das Handle beim einem Drag gegriffen wurde.
	// Das Kann ein Wert von 0 bis < HandleSize() sein.
	grabOffset int
}

// --------------------------------------------------------------------------------
// Scrolling
// --------------------------------------------------------------------------------
// Liefert die Höhe des sichtbaren Bereichs.
//
// Bei einer horizontalen scrollbar wird die Breite des sichtbaren Bereichs geliefert.
func (sb *scrollbar) VisibleSize() int {
	return sb.visibleSize
}

func (sb *scrollbar) SetOffset(offset int) *scrollbar {
	sb.offset = geo.Limit(offset, 0, sb.MaxOffset())
	return sb
}

func (sb *scrollbar) MaxOffset() int {
	if offset := sb.dataSize - sb.visibleSize; offset > 0 {
		return offset
	}
	return 0
}

func (sb *scrollbar) AddToOffset(amount int) *scrollbar {
	return sb.SetOffset(sb.offset + amount)
}

func (sb *scrollbar) AddWheelOffset(amount int) *scrollbar {
	return sb.AddToOffset(-amount)
}

func (sb *scrollbar) PositionFactor() float64 {
	maxOffset := sb.MaxOffset()
	if maxOffset == 0 {
		return 0.0
	}
	return float64(sb.offset) / float64(maxOffset)
}

func (sb *scrollbar) SetCursorFactor(factor float64) *scrollbar {
	factor = geo.Limit(factor, 0.0, 1.0)
	return sb.SetOffset(geo.Round(float64(sb.MaxOffset()) * factor))
}

//--------------------------------------------------------------------------------
// Handle
//--------------------------------------------------------------------------------

// Die Höhe des Schiebers in Pixel.
//
// Bei einer horizontalen Leiste wird die Breite des Schiebers geliefert.
func (sb *scrollbar) HandleSize() int {
	size := geo.Round((float64(sb.visibleSize) / float64(sb.dataSize)) * float64(sb.visibleSize))
	return max(theme.ScrollbarHandleMinSize, size)
}

// Die minimale Y-Position der oberen Kante des Schiebers.
//
// Bei einer horizontalen Liste wird die minimale X-Position der linken Kante geliefert.
func (sb *scrollbar) HandleMinPosition() int {
	return sb.orientation.MainAxis(sb.area.XY())
}

// Die maximale Y-Position der oberen Kante des Schiebers.
//
// Bei einer horizontalen Liste wird die maximale X-Position der linken Kante geliefert.
func (sb *scrollbar) HandleMaxPosition() int {
	return sb.HandleMinPosition() + sb.HandleMoveableDistance()
}

// Wieviele Pixel kann der Schieber verschoben werden?
func (sb *scrollbar) HandleMoveableDistance() int {
	return sb.visibleSize - sb.HandleSize()
}

// Liefert die absolute Y-Position der oberen Kante des Schiebers.
//
// Bei einer horizontalen Leiste wird die X-Position der linken Kante geliefert.
func (sb *scrollbar) HandlePosition() int {
	return sb.HandleMinPosition() + geo.Round(sb.PositionFactor()*float64(sb.HandleMoveableDistance()))
}

// Setzt die absolute Y-Position der oberen Kante des Schiebers.
//
// Bei einer horizontalen Leiste wird die X-Position der linken Kante gesetzt.
func (sb *scrollbar) SetHandlePosition(pos int) *scrollbar {
	offset := pos - sb.HandleMinPosition()
	return sb.SetCursorFactor(float64(offset) / float64(sb.HandleMoveableDistance()))
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (sb *scrollbar) PreferredSize() (w, h int) {
	return sb.orientation.MainAndCrossToWidthAndHeight(-1, theme.ScrollbarWidth)
}

func (sb *scrollbar) HandleEvent(event evt.Event) {
	switch ev := event.(type) {
	case *evt.MouseMovedEvent:
		sb.hovered = ev.IsOver(sb.area)
		if ev.Dragging.IsSource(sb) {
			sb.SetHandlePosition(sb.orientation.MainAxis(ev.XY()) - sb.grabOffset)
			sb.hovered = true
			ev.Consume()
		}
	case *evt.ButtonEvent:
		if ev.IsLeftClickedOn(sb.handleArea) {
			ev.StartDragging(sb)
			sb.grabOffset = sb.orientation.MainAxis(ev.XY()) - sb.HandlePosition()
			sb.hovered = true
		} else if ev.IsLeftClickedOn(sb.area) {
			ev.StartDragging(sb)
			sb.grabOffset = sb.HandleSize() / 2.0
			sb.SetHandlePosition(sb.orientation.MainAxis(ev.XY()) - sb.grabOffset)
			sb.hovered = true
		} else if ev.IsDroppedOver(sb, sb.handleArea) {
			sb.hovered = ev.Point.IsOver(sb.handleArea)
		}
	}
}

func (sb *scrollbar) Draw(c *Canvas, area geo.Area) {
	sb.area = area

	if sb.hovered {
		c.SetFillColor(theme.DarkGray.ScaleBrightness(1.2))
	} else {
		c.SetFillColor(theme.DarkGray)
	}

	c.FillRoundArea(area, theme.CornerRadius)

	if sb.orientation.IsVertical() {
		sb.handleArea = area.WithY(sb.HandlePosition()).WithHeight(sb.HandleSize())
	} else {
		sb.handleArea = area.WithX(sb.HandlePosition()).WithWidth(sb.HandleSize())
	}

	if sb.hovered {
		c.SetFillColor(theme.SecondaryBlue.ScaleBrightness(1.2))
	} else {
		c.SetFillColor(theme.SecondaryBlue)
	}

	c.FillRoundArea(sb.handleArea, theme.CornerRadius)
}
