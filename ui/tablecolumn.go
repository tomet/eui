package ui

import (
	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
	"github.com/tomet/quickmatch"
)

// Definiert eine Spalte innerhalb einer [Table].
type TableColumn[T comparable] struct {
	title   string
	w       int
	minW    int
	align   geo.Align
	padding geo.Sides

	headerArea geo.Area

	sortable      bool
	sortDirection SortDirection

	hovered bool

	fgGetter func(entry T) clr.Color

	binding Binding[T]

	onDrawDataCell func(entry T, c *Canvas, a geo.Area)
}

func newTableColumn[T comparable]() *TableColumn[T] {
	return &TableColumn[T]{
		w:       -1.0,
		minW:    50.0,
		align:   geo.CenterLeft,
		padding: theme.CellPadding,
	}
}

// Setzt den Titel des Spalten-Headers.
func (tc *TableColumn[T]) SetTitle(title string) *TableColumn[T] {
	tc.title = title
	return tc
}

// Setzt die Breite oder die Gewichtung der Spalte.
//
// Default ist ein Wert von -1.0.
func (tc *TableColumn[T]) SetWidth(widthOrWeight int) *TableColumn[T] {
	tc.w = widthOrWeight
	return tc
}

// Bei einer flexiblen Spalte ([TableColumn.SetWidth] wurde mit einer Gewichtung, also
// einer Zahl kleiner 0, aufgerufen), bestimmt dieser Wert, wie schmal die Spalte werden darf.
//
// Dadurch wird auch bestimmt, ab wann eine horizontale Scrollbar eingeblendet wird.
func (tc *TableColumn[T]) SetMinWidth(minWidth int) *TableColumn[T] {
	tc.minW = minWidth
	return tc
}

// Soll im Spalten-Header ein Pfeil für die Sortierung angezeigt werden?
func (tc *TableColumn[T]) SetSortable(sortable bool) *TableColumn[T] {
	tc.sortable = sortable
	return tc
}

// Kann die Spalte sortiert werden?
func (tc *TableColumn[T]) IsSortable() bool {
	return tc.sortable
}

// Setzt die aktuelle Sortierreihenfolge ([SmallestFirst] oder [BiggestFirst]).
//
// Default ist [SmallestFirst].
func (tc *TableColumn[T]) SetSortDirection(direction SortDirection) *TableColumn[T] {
	tc.sortDirection = direction
	return tc
}

// Liefert die aktuell Sortierreihenfolge ([SmallestFirst] oder [BiggestFirst]).
func (tc *TableColumn[T]) SortDirection() SortDirection {
	return tc.sortDirection
}

// Setzt die Textausrichtung der Spalte.
//
// Diese gilt für die Header- und die Daten-Zellen.
//
// Default ist [github.com/tomet/eui/geo.CenterLeft].
//
// Falls die Daten-Zellen mit einem [TableColumn.OnDrawDataCell]-Handler
// selbst gezeichnet werden, wird zumindest die Ausrichtung des übergebenen
// [Canvas] auf diesen Wert gesetzt.
func (tc *TableColumn[T]) SetAlign(align geo.Align) *TableColumn[T] {
	tc.align = align
	return tc
}

// Liefert die Ausrichtung. Per Default [github.com/tomet/eui/geo.CenterLeft].
func (tc *TableColumn[T]) Align() geo.Align {
	return tc.align
}

// Setzt das Padding der Daten-Zellen.
//
// Ist per Default [github.com/tomet/eui/theme.CellPadding].
func (tc *TableColumn[T]) SetPadding(padding geo.Sides) *TableColumn[T] {
	tc.padding = padding
	return tc
}

// Liefert das Padding der Daten-Zellen.
//
// Ist per Default [github.com/tomet/eui/theme.CellPadding].
func (tc *TableColumn[T]) Padding() geo.Sides {
	return tc.padding
}

// Setzt eine Bindung zu einem
// Wert ([NewValueBinding]) oder einer Objekt-Eigenschaft ([NewPropertyBinding]).
func (tc *TableColumn[T]) SetBinding(b Binding[T]) *TableColumn[T] {
	tc.binding = b
	return tc
}

// Liefert die Bindung zu einem [ValueBinding] oder [PropertyBinding].
//
// Kann auch `nil` sein.
func (tc *TableColumn[T]) Binding() Binding[T] {
	return tc.binding
}

// Setzt den Getter, der die Text-Farbe einer Tabellenzelle dieser Spalte bestimmt.
//
// Per Default werden Texte mit [github.com/tomet/eui/clr.White] gezeichnet.
func (tc *TableColumn[T]) SetFgGetter(getter func(entry T) clr.Color) *TableColumn[T] {
	tc.fgGetter = getter
	return tc
}

// Liefert den eventuell gesetzt Textfarben-Getter ([TableColumn.SetFgGetter]).
func (tc *TableColumn[T]) FgGetter() func(entry T) clr.Color {
	return tc.fgGetter
}

// Setzt die Draw-Funktion für die Daten-Zellen der Spalte.
//
// Diese Funktion hat Vorrang gegenüber einem eventuell gesetzten [TableColumn.Getter].
//
// Die übergeben Area wird zuvor mit [TableColumn.Padding] verkleinert.
//
// Die Ausrichtung des [ui.Canvas] wird auf die mit [TableColumn.Align] gesetzt.
//
// Der Font wird auf [github.com/tomet/eui/theme.Font] und alle Farben auf
// [github.com/tomet/eui/theme.Fg](0) gesetzt.
func (tc *TableColumn[T]) OnDrawDataCell(drawFn func(entry T, c *Canvas, a geo.Area)) *TableColumn[T] {
	tc.onDrawDataCell = drawFn
	return tc
}

func (tc *TableColumn[T]) drawDataCell(entry T, matchRanges quickmatch.Ranges, c *Canvas, a geo.Area) {
	if tc.onDrawDataCell == nil && tc.binding == nil {
		return
	}

	a = a.Shrink(tc.padding)

	c.Clipped(a, func() {
		fg := theme.White
		if tc.fgGetter != nil {
			fg = tc.fgGetter(entry)
		}

		c.SetAlign(tc.align).
			SetFont(theme.Font).
			SetPrintColor(fg).
			SetStrokeColor(theme.White).
			SetFillColor(theme.White)

		if tc.onDrawDataCell != nil {
			tc.onDrawDataCell(entry, c, a)
		} else {
			text := tc.binding.Text(entry)

			if len(matchRanges) > 0 {
				textArea := geo.AreaOfSize(theme.Font.MeasureLine(text)).
					AlignInsideOf(a, tc.align)

				runeArea := textArea

				c.SetFillColor(theme.HighlightColor)

				for r, hilight := range matchRanges.HighlightRunesSeq2(text) {
					runeArea.W = theme.Font.MeasureLineWidth(string(r))
					if hilight {
						c.FillArea(runeArea)
					}
					runeArea = runeArea.MoveRight(runeArea.W)
				}
			}

			//tc.binding.Text(entry)

			c.PrintInsideOf(a, tc.binding.Text(entry))
		}
	})
}

func (tc *TableColumn[T]) drawHeaderCell(c *Canvas, a geo.Area, sorted bool) {
	tc.headerArea = a

	// print("drawHeaderCell\n")

	var (
		arrowArea geo.Area
		// arrowPath *Path
	)

	// linePath := NewPath(a.X, a.BottomY()-2).RelLineTo(a.W, 0)
	paddedArea := a.Shrink(tc.padding)
	textArea := paddedArea

	if sorted {
		arrowSize := theme.ArrowSize

		if tc.align.IsLeft() {
			textArea, arrowArea = paddedArea.SplitRight(arrowSize)
			textArea.ShrinkRight(theme.SmallSpace)
		} else {
			arrowArea, textArea = paddedArea.SplitLeft(arrowSize)
			textArea.ShrinkLeft(theme.SmallSpace)
		}

		arrowArea = geo.SquareOfSize(arrowSize).CenterInsideOf(arrowArea).MoveUp(1.0)

		if tc.sortDirection == SmallestFirst {
			// arrowPath = NewPath(arrowArea.XY()).
			// RelLineTo(arrowSize, 0).
			// RelLineTo(-(arrowSize / 2.0), arrowSize).
			// Close()

		} else {
			// arrowPath = NewPath(arrowArea.X, arrowArea.BottomY()).
			// RelLineTo(arrowSize, 0).
			// RelLineTo(-(arrowSize / 2.0), -arrowSize).
			// Close()
		}
	}

	// --- Zeichnen ---

	if tc.sortable {
		color := theme.DarkGray
		if !sorted {
			color = color.ScaleBrightness(0.7)
		}
		if tc.hovered {
			color = color.ScaleBrightness(1.2)
		}
		c.SetFillColor(color).
			FillArea(a)
	}

	// c.SetStrokeWidth(1.0).
	// SetStrokeColor(theme.DarkWhite).
	// StrokePath(linePath)

	c.SetFont(theme.SmallFont).
		SetPrintColor(theme.DarkWhite).
		SetAlign(tc.align).
		PrintInsideOf(textArea, tc.title)

	if sorted {
		c.SetFillColor(theme.DarkWhite)
		if tc.sortDirection == SmallestFirst {
			c.FillTriangle(arrowArea.CenterX(), arrowArea.Y, arrowArea.X2(), arrowArea.Y2(), arrowArea.X, arrowArea.Y2())
		} else {
			c.FillTriangle(arrowArea.X, arrowArea.Y, arrowArea.X2(), arrowArea.Y, arrowArea.CenterX(), arrowArea.Y2())
		}
	}
	// if arrowPath != nil {
	// c.FillArea(arrowArea.GrowLeft(theme.SmallSpace).GrowRight(theme.SmallSpace))

	// c.SetFillColor(theme.DarkWhite).
	// FillPath(arrowPath)
	// }
}
