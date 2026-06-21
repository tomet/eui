package ui

import (
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/theme"
)

// Definiert eine Spalte innerhalb einer [Table].
type TableColumn[T comparable] struct {
	title   string
	w       float64
	align   geo.Align
	padding geo.Inset

	getter func(entry T) string

	onDrawDataCell func(entry T, c *Canvas, a geo.Area)
}

func newTableColumn[T comparable]() *TableColumn[T] {
	return &TableColumn[T]{
		w:       -1.0,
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
func (tc *TableColumn[T]) SetWidth(widthOrWeight float64) *TableColumn[T] {
	tc.w = widthOrWeight
	return tc
}

// Setzt die Textausrichtung der Spalte.
//
// Diese gilt für die Header- und die Daten-Zellen.
//
// Default ist [github.com/tomet/buttons/geo.CenterLeft].
//
// Falls die Daten-Zellen mit einem [TableColumn.OnDrawDataCell]-Handler
// selbst gezeichnet werden, wird zumindest die Ausrichtung des übergebenen
// [Canvas] auf diesen Wert gesetzt.
func (tc *TableColumn[T]) SetAlign(align geo.Align) *TableColumn[T] {
	tc.align = align
	return tc
}

// Liefert die Ausrichtung. Per Default [github.com/tomet/buttons/geo.CenterLeft].
func (tc *TableColumn[T]) Align() geo.Align {
	return tc.align
}

// Setzt das Padding der Daten-Zellen.
//
// Ist per Default [github.com/tomet/buttons/theme.CellPadding].
func (tc *TableColumn[T]) SetPadding(padding geo.Inset) *TableColumn[T] {
	tc.padding = padding
	return tc
}

// Liefert das Padding der Daten-Zellen.
//
// Ist per Default [github.com/tomet/buttons/theme.CellPadding].
func (tc *TableColumn[T]) Padding() geo.Inset {
	return tc.padding
}

// Setzt den Getter, der den Wert für eine Daten-Zelle dieser Spalte liefert.
//
// Das vereinfacht die Ausgabe von einfachen Text-Spalten, da nicht extra eine
// [TableColumn.OnDrawDataCell]-Funktion erzeugt werden muß.
//
// Das Format der Ausgabe kann über [TableColumn.SetAlign] und [TableColumn.SetPadding]
// beeinflußt werden.
func (tc *TableColumn[T]) SetGetter(getter func(entry T) string) *TableColumn[T] {
	tc.getter = getter
	return tc
}

// Liefert eine eventuell gesetzte Getter-Funktion ([TableColumn.SetGetter]).
func (tc *TableColumn[T]) Getter() func(entry T) string {
	return tc.getter
}

// Setzt die Draw-Funktion für die Daten-Zellen der Spalte.
//
// Diese Funktion hat Vorrang gegenüber einem eventuell gesetzten [TableColumn.Getter].
//
// Die übergeben Area wird zuvor mit [TableColumn.Padding] verkleinert.
//
// Die Ausrichtung des [ui.Canvas] wird auf die mit [TableColumn.Align] gesetzt.
//
// Der Font wird auf [github.com/tomet/buttons/theme.Font] und alle Farben auf
// [github.com/tomet/buttons/theme.Fg](0) gesetzt.
func (tc *TableColumn[T]) OnDrawDataCell(drawFn func(entry T, c *Canvas, a geo.Area)) *TableColumn[T] {
	tc.onDrawDataCell = drawFn
	return tc
}

func (tc *TableColumn[T]) drawDataCell(entry T, c *Canvas, a geo.Area) {
	if tc.onDrawDataCell == nil && tc.getter == nil {
		return
	}

	a = a.Shrink(tc.padding)

	defer c.PushClip(a).PopClip()

	c.SetAlign(tc.align).
		SetFont(theme.Font).
		SetPrintColor(theme.White).
		SetStrokeColor(theme.White).
		SetFillColor(theme.White)

	if tc.onDrawDataCell != nil {
		tc.onDrawDataCell(entry, c, a)
	} else {
		c.PrintInsideOf(a, tc.getter(entry))
	}
}

func (tc *TableColumn[T]) drawHeaderCell(c *Canvas, a geo.Area) {
	c.SetStrokeWidth(1.0).
		SetStrokeColor(theme.Gray).
		StrokeBottom(a)

	c.SetFont(theme.SmallFont).
		SetPrintColor(theme.Gray).
		SetAlign(tc.align).
		PrintInsideOf(a.Shrink(tc.padding), tc.title)
}
