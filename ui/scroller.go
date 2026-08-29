package ui

import (
	"iter"
	"math"

	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
)

type Scroller struct {
	headerHeight   float64
	headerClipArea geo.Area
	headerArea     geo.Area

	viewClipArea geo.Area
	viewArea     geo.Area

	dataHeight float64
	rowHeight  float64

	hScrollbar        *scrollbar
	hScrollbarVisible bool
	hScrollbarEnabled bool

	vScrollbar        *scrollbar
	vScrollbarVisible bool
	vScrollbarEnabled bool
}

// Liefert einen Scroller, welcher den gesamten Datenbereich zeichnet.
//
// [Scroller.ViewArea] ist also immer [Scroller.DataWidth] breit und [Scroller.DataHeight] hoch.
//
// [Scroller.ViewClipArea] clippt diesen Bereich dann auf den sichtbaren Bereich.
func PixelScroller() *Scroller {
	return &Scroller{
		vScrollbar: &scrollbar{
			orientation: geo.Vertical,
		},
		vScrollbarEnabled: true,

		hScrollbar: &scrollbar{
			orientation: geo.Horizontal,
		},
		hScrollbarEnabled: true,
	}
}

// Liefert einen Scroller, welcher nur die sichtbaren Zeilen zeichnet.
//
// [Scroller.ViewArea] ist also nur ein Ausschnitt der gesamten Daten. Dieser
// Bereich ist immer [Scroller.VisibleRows] * [Scroller.RowHeight] Pixel hoch.
//
// [Scroller.ViewClipArea] clippt diesen Bereich dann nochmals, damit angeschnittene
// Zeilen und das horizontale Scrolling realisiert werden kann.
func RowScroller(rowHeight float64) *Scroller {
	return PixelScroller().SetRowHeight(rowHeight)
}

//--------------------------------------------------------------------------------
// Header
//--------------------------------------------------------------------------------

func (s *Scroller) SetHeaderHeight(size float64) *Scroller {
	s.headerHeight = size
	return s
}

func (s *Scroller) IsHeaderEnabled() bool {
	return s.headerHeight != 0.0
}

func (s *Scroller) HeaderHeight() float64 {
	return s.headerHeight
}

func (s *Scroller) SetDataWidth(size float64) *Scroller {
	s.hScrollbar.dataSize = size
	return s
}

func (s *Scroller) DataWidth() float64 {
	return s.hScrollbar.dataSize
}

func (s *Scroller) SetDataHeight(size float64) *Scroller {
	s.dataHeight = size
	s.vScrollbar.dataSize = size
	return s
}

func (s *Scroller) DataHeight() float64 {
	return s.dataHeight
}

//--------------------------------------------------------------------------------
// Rows
//--------------------------------------------------------------------------------

func (s *Scroller) IsRowModeEnabled() bool {
	return s.rowHeight > 0.0
}

func (s *Scroller) SetRowHeight(size float64) *Scroller {
	s.rowHeight = size
	return s
}

func (s *Scroller) RowHeight() float64 {
	return s.rowHeight
}

func (s *Scroller) SetDataRows(count int) *Scroller {
	if s.rowHeight <= 0.0 {
		panic("Bevor Scroller.SetDataRows() aufgerufen wird, muss die RowHeight gesetzt werden!")
	}
	s.SetDataHeight(s.rowHeight * float64(count))
	return s
}

func (s *Scroller) TopRow() int {
	if !s.IsRowModeEnabled() {
		return 0
	}
	return int(s.vScrollbar.offset / s.rowHeight)
}

func (s *Scroller) BottomRow() int {
	if !s.IsRowModeEnabled() {
		return 0
	}
	return s.TopRow() + s.VisibleRows() - 1
}

func (s *Scroller) VisibleRows() int {
	if !s.IsRowModeEnabled() {
		return 0
	}
	return int(s.viewArea.H / s.rowHeight)
}

func (s *Scroller) RowAt(x, y float64) int {
	if s.IsRowModeEnabled() && s.viewClipArea.ContainsPosition(x, y) {
		yOffset := y - s.viewArea.Y
		row := s.TopRow() + int(yOffset/s.rowHeight)
		if row < s.TopRow() || row > s.BottomRow() {
			return -1
		}
		return row
	}
	return -1
}

func (s *Scroller) RowsAndAreasSeq() iter.Seq2[int, geo.Area] {
	return func(yield func(row int, area geo.Area) bool) {
		if s.IsRowModeEnabled() {
			topRow := s.TopRow()
			bottomRow := s.BottomRow()
			row := topRow
			rowArea := s.RowDrawArea(row)
			for row := topRow; row <= bottomRow; row++ {
				if !yield(row, rowArea) {
					return
				}
				rowArea.Y += s.rowHeight
			}
		}
	}
}

func (s *Scroller) RowDrawArea(row int) geo.Area {
	if !s.IsRowModeEnabled() {
		return geo.ZeroArea
	}
	return s.viewArea.WithHeight(s.rowHeight).MoveDown(float64(s.TopRow()-row) * s.rowHeight)
}

func (s *Scroller) TotalRows() int {
	if !s.IsRowModeEnabled() {
		return 0
	}
	return int(s.dataHeight / s.rowHeight)
}

func (s *Scroller) IsEmpty() bool {
	return s.dataHeight <= 0.0
}

func (s *Scroller) IsRowVisible(row int) bool {
	return row >= s.TopRow() && row <= s.BottomRow()
}

func (s *Scroller) IsValidRow(row int) bool {
	return row >= 0 && row < s.TotalRows()
}

func (s *Scroller) LimitRow(row int) int {
	return geo.Limit(row, 0, s.TotalRows()-1)
}

func (s *Scroller) ScrollToRow(row int) *Scroller {
	if !s.IsRowModeEnabled() {
		return s
	}

	if s.dataHeight <= 0.0 {
		s.vScrollbar.offset = 0.0
		s.hScrollbar.offset = 0.0
		return s
	}

	row = s.LimitRow(row)

	if !s.IsRowVisible(row) {
		if row >= s.BottomRow() {
			row -= (int(s.viewClipArea.H/s.rowHeight) - 1)
		}
		s.vScrollbar.SetOffset(float64(row) * s.rowHeight)
	}

	return s
}

//--------------------------------------------------------------------------------
// Scrollbars ein-/ausschalten
//--------------------------------------------------------------------------------

func (s *Scroller) SetVerticalScrollbarEnabled(enabled bool) *Scroller {
	s.vScrollbarEnabled = enabled
	return s
}

func (s *Scroller) SetHorizontalScrollbarEnabled(enabled bool) *Scroller {
	s.hScrollbarEnabled = enabled
	return s
}

//--------------------------------------------------------------------------------
// Errechnete Werte abfragen
//--------------------------------------------------------------------------------

func (s *Scroller) HeaderClipArea() geo.Area {
	return s.headerClipArea
}

func (s *Scroller) HeaderArea() geo.Area {
	return s.headerArea
}

func (s *Scroller) ViewArea() geo.Area {
	return s.viewArea
}

func (s *Scroller) ViewClipArea() geo.Area {
	return s.viewClipArea
}

func (s *Scroller) ScrollToRelativeArea(relArea geo.Area) *Scroller {
	leftX := s.hScrollbar.offset
	rightX := leftX + s.hScrollbar.visibleSize
	topY := s.vScrollbar.offset
	bottomY := topY + s.vScrollbar.visibleSize

	if relArea.X < leftX {
		s.hScrollbar.SetOffset(relArea.X)
	} else if relArea.RightX() > rightX {
		s.hScrollbar.SetOffset(relArea.RightX() - s.hScrollbar.visibleSize)
	}

	if relArea.Y < topY {
		s.vScrollbar.SetOffset(relArea.Y)
	} else if relArea.BottomY() > bottomY {
		s.vScrollbar.SetOffset(relArea.BottomY() - s.vScrollbar.visibleSize)
	}

	return s
}

//--------------------------------------------------------------------------------
// Events
//--------------------------------------------------------------------------------

func (s *Scroller) HandleEvent(event evt.Event) {
	if s.vScrollbarVisible {
		s.vScrollbar.HandleEvent(event)
		if event.IsConsumed() {
			return
		}
	}

	if s.hScrollbarVisible {
		s.hScrollbar.HandleEvent(event)
		if event.IsConsumed() {
			return
		}
	}

	if ev, ok := event.(*evt.MouseWheelEvent); ok {
		if ev.IsOver(s.viewClipArea) && ev.Offset.Y != 0.0 {
			s.vScrollbar.AddWheelOffset(ev.Offset.Y)
			ev.Consume()
		}
	}
}

//--------------------------------------------------------------------------------
// Berechnen und Zeichnen
//--------------------------------------------------------------------------------

func (s *Scroller) CalculateAreas(minDataWidth, maxDataWidth float64, area geo.Area) {
	s.headerClipArea, s.viewClipArea = area.SplitTop(s.headerHeight)

	s.hScrollbarVisible = false
	s.vScrollbarVisible = false

	scrollbarSize := theme.ScrollbarWidth + theme.SmallSpace

	// ist eine vertikale Scrollbar notwendig?
	if s.vScrollbarEnabled {
		if s.dataHeight > s.viewClipArea.H {
			if s.viewClipArea.W > scrollbarSize+20.0 {
				// Ja -> viewClipArea verkleinern
				s.vScrollbarVisible = true
				s.viewClipArea.W -= scrollbarSize
			}
		}
	}

	// ist eine horizontale Scrollbar notwendig?
	if s.hScrollbarEnabled {
		if minDataWidth > s.viewClipArea.W {
			if s.viewClipArea.H > s.rowHeight+scrollbarSize {
				// Ja -> viewClipArea verkleinern
				s.hScrollbarVisible = true
				s.viewClipArea.H -= scrollbarSize
			}
		}
	}

	// falls die ClipArea durch eine Scrollbar in der Höhe
	// verkleinert wurde ist nun eventuell DOCH eine V-Scrollbar
	// notwendig?
	if s.vScrollbarEnabled && !s.vScrollbarVisible {
		if s.vScrollbar.dataSize > s.viewClipArea.H {
			if s.viewClipArea.W > scrollbarSize+20.0 {
				s.vScrollbarVisible = true
				s.viewClipArea.W -= scrollbarSize
			}
		}
	}

	// falls die ClipArea durch eine Scrollbar in der Breite
	// verkleinert wurde, ist nun eventuelle DOCH eine H-Scrollbar
	// notwendig?
	if s.hScrollbarEnabled && !s.hScrollbarVisible {
		if s.hScrollbar.dataSize > s.viewClipArea.W {
			if s.viewClipArea.H > s.rowHeight+scrollbarSize {
				s.hScrollbarVisible = true
				s.viewClipArea.H -= scrollbarSize
			}
		}
	}

	if s.IsRowModeEnabled() {
		// um wieviele Pixel ist die Top-Row nach oben verschoben,
		// also nicht vollständig sichtbar?
		topRow := s.TopRow()
		topRowOffset := s.rowHeight * float64(topRow)
		topRowDisplacement := s.vScrollbar.offset - topRowOffset
		visibleRows := int(math.Ceil((s.viewClipArea.H + topRowDisplacement) / s.rowHeight))
		visibleRows = geo.Limit(visibleRows, 0, s.TotalRows()-topRow)

		// den gezeichneten Daten-Bereich bestimmen
		s.viewArea = s.viewClipArea.
			MoveLeft(s.hScrollbar.offset).
			MoveUp(topRowDisplacement).
			WithHeight(s.rowHeight * float64(visibleRows))

		if maxDataWidth > 0.0 {
			s.viewArea.W = maxDataWidth
		} else if minDataWidth > 0.0 {
			s.viewArea.W = geo.Max(s.viewClipArea.W, minDataWidth)
		}
	} else {
		s.viewArea = s.viewClipArea.
			MoveLeft(s.hScrollbar.offset).
			MoveUp(s.vScrollbar.offset).
			WithWidth(geo.Max(minDataWidth, maxDataWidth)).
			WithHeight(s.dataHeight)
	}

	s.hScrollbar.dataSize = s.viewArea.W
	s.hScrollbar.visibleSize = s.viewClipArea.W
	s.hScrollbar.SetOffset(s.hScrollbar.offset)

	s.vScrollbar.visibleSize = s.viewClipArea.H
	s.vScrollbar.SetOffset(s.vScrollbar.offset)

	s.headerClipArea.W = s.viewClipArea.W
	s.headerArea = s.headerClipArea.
		MoveLeft(s.hScrollbar.offset).
		WithWidth(s.viewArea.W)
}

func (s *Scroller) Draw(c *Canvas, a geo.Area) {
	if s.vScrollbarVisible {
		s.vScrollbar.
			Draw(c, s.viewClipArea.RightOutsideBar(theme.ScrollbarWidth).MoveRight(theme.SmallSpace))
	}

	if s.hScrollbarVisible {
		s.hScrollbar.
			Draw(c, s.viewClipArea.BottomOutsideBar(theme.ScrollbarWidth).MoveDown(theme.SmallSpace))
	}
}
