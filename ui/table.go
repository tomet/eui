package ui

import (
	"math"
	"slices"

	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/keys"
	"github.com/tomet/buttons/theme"
)

type Table[T comparable] struct {
	w float64
	h float64

	headerArea geo.Area

	// der sichtbare Bereich der Daten.
	// rowsArea wird auf diesen Bereich geclippt.
	rowsClipArea geo.Area

	// Die aktuell sichtbaren Zeilen.
	// Dabei kann die obere und/oder unter Zeile dur rowsClipArea abgeschnitten werden.
	// Die Höhe des Bereichs ist immer eine vielfaches von [Table.RowHeight].
	// Darum ist dieser Bereich meist höher, aber niemals niedriger als
	// rowsClipArea!
	rowsArea geo.Area

	data    TableData[T]
	columns []*TableColumn[T]

	rowHeight float64

	vScrollbar *Scrollbar

	headerEnabled bool

	keyCmds *TableKeyCmds[T]
	keyMap  keys.Keymap

	currentRow int
	hoveredRow int

	selectedRows  map[int]bool
	selectionMode SelectionMode

	onSelectionChanged func()
}

// Erzeugt eine neue Tabelle.
func NewTable[T comparable]() *Table[T] {
	t := &Table[T]{
		w:             -1.0,
		h:             -1.0,
		selectionMode: MultiSelectionMode,
		headerEnabled: true,
		selectedRows:  make(map[int]bool),
		hoveredRow:    -1,
		rowHeight:     theme.RowHeight,
		vScrollbar:    VScrollbar(),
	}

	t.keyCmds = &TableKeyCmds[T]{t: t}
	cmds := t.keyCmds
	t.keyMap = keys.Keymap{
		keys.Up:       cmds.Up,
		keys.Down:     cmds.Down,
		keys.PageUp:   cmds.PageUp,
		keys.PageDown: cmds.PageDown,
		keys.Home:     cmds.Home,
		keys.End:      cmds.End,
	}

	return t
}

//--------------------------------------------------------------------------------
// Größe Konfigurieren
//--------------------------------------------------------------------------------

// Setzt die pixelgenaue oder die gewichtete Breite der Tabelle.
//
// Default ist -1.0.
//
// Mit [Fit] wird die Tabelle genau so breit wie die Summe aller
// Spaltenbreiten. Für gewichtete Spaltenbreiten wird eine Breite
// von 50.0 angenommen.
func (t *Table[T]) SetWidth(sizeOrWeight float64) *Table[T] {
	t.w = sizeOrWeight
	return t
}

// Setzt die pixelgenaue oder die gewichtete Höhe der Tabelle.
//
// Default-Wert ist -1.0.
//
// [Fit] funktioniert hier nicht, da die Tabelle sonst je nach
// Einträgen unterschiedlich hoch wäre.
func (t *Table[T]) SetHeight(sizeOrWeight float64) *Table[T] {
	t.h = sizeOrWeight
	return t
}

//--------------------------------------------------------------------------------
// Header konfigurieren
//--------------------------------------------------------------------------------

func (t *Table[T]) SetHeaderEnabled(enabled bool) *Table[T] {
	t.headerEnabled = enabled
	return t
}

//--------------------------------------------------------------------------------
// Spalten hinzufügen
//--------------------------------------------------------------------------------

func (t *Table[T]) AddNewColumn() *TableColumn[T] {
	c := newTableColumn[T]()
	t.columns = append(t.columns, c)
	return c
}

func (t *Table[T]) SetData(data TableData[T]) *Table[T] {
	t.data = data
	if data == nil {
		t.currentRow = -1
		if t.SelectionCount() > 0 {
			t.UnselectAll()
		}
	} else {
		count := t.data.Count()
		if count == 0 {
			t.currentRow = -1
			if t.SelectionCount() > 0 {
				t.UnselectAll()
			}
		} else {
			if t.currentRow >= count {
				t.currentRow = count - 1
			}
			modified := false
			for row, _ := range t.selectedRows {
				if row >= count {
					// ist in go während des Iterierens erlaubt!
					delete(t.selectedRows, row)
					modified = true
				}
			}
			if modified {
				t.selectionChanged()
			}
		}

	}
	return t
}

// Setzt den [SelectionMode]. Default ist [MultiSelectionMode].
func (t *Table[T]) SetSelectionMode(mode SelectionMode) *Table[T] {
	t.selectionMode = mode
	return t
}

//--------------------------------------------------------------------------------
// Rows
//--------------------------------------------------------------------------------

func (t *Table[T]) rowArea(row int) geo.Area {
	return t.rowsClipArea.TopArea(theme.RowHeight).
		MoveUp(t.vScrollbar.Offset()).
		MoveDown(float64(row) * theme.RowHeight)
}

// Ist die Row sichtbar? Liefert auch für nur teilweise
// sichtbare Row's `true`!
func (t *Table[T]) IsRowVisible(row int) bool {
	if !t.IsValidRow(row) {
		return false
	}
	return t.rowsClipArea.ContainsArea(t.rowArea(row))
}

// Liefert die Row an der angegeben Position oder -1,
// falls sich keine Zeile an dieser Stelle befindet oder die
// Tabelle leer ist.
func (t *Table[T]) RowAt(x, y float64) int {
	if t.RowCount() == 0 || !t.rowsClipArea.ContainsPoint(x, y) {
		return -1
	}
	yOffset := y - t.rowsArea.Y
	row := int(yOffset/theme.RowHeight) + t.topRow()
	if row >= t.RowCount() {
		return -1
	}
	return row
}

// Liefert die Anzahl der Zeilen anhand von [TableData.Count].
//
// Falls keine Daten für die Tabelle gesetzt sind, wird
// 0 geliefert.
func (t *Table[T]) RowCount() int {
	if t.data == nil {
		return 0
	}
	return t.data.Count()
}

// Liefert den Index der letzten Zeile oder -1, falls die
// Tabelle leer ist.
func (t *Table[T]) LastRow() int {
	return t.RowCount() - 1
}

// Limitiert den Wert der `row` auf einen
// gültigen Wert. Das ist ein Wert von 0 bis [Table.MaxRow] oder
// -1, wenn die Tabelle leer ist ([Table.RowCount] == 0).
func (t *Table[T]) LimitRow(row int) int {
	nRows := t.RowCount()
	if nRows == 0 {
		return -1
	}
	return geo.Limit(row, 0, nRows-1)
}

// Ist `row` eine gültiger Zeilen-Index?
func (t *Table[T]) IsValidRow(row int) bool {
	return row >= 0 && row < t.RowCount()
}

func (t *Table[T]) topRow() int {
	return int(t.vScrollbar.Offset() / t.rowHeight)
}

func (t *Table[T]) bottomRow() int {
	return t.LimitRow((t.topRow() + t.nVisibleRows()) - 1)
}

func (t *Table[T]) RowsPerPage() int {
	return int(t.rowsClipArea.H / t.rowHeight)
}

func (t *Table[T]) nVisibleRows() int {
	return int(math.Ceil(t.rowsClipArea.H / t.rowHeight))
}

// Setzt die Höhe einer Zeile. Alle Zeilen der Tabelle sind gleich hoch!
//
// Default ist [github.com/tomet/buttons/theme.RowHeight].
func (t *Table[T]) SetRowHeight(h float64) *Table[T] {
	t.rowHeight = h
	return t
}

// Liefert die Höhe einer Zeile.
func (t *Table[T]) RowHeight() float64 {
	return t.rowHeight
}

//--------------------------------------------------------------------------------
// Scrolling
//--------------------------------------------------------------------------------

func (t *Table[T]) ScrollToRow(row int) *Table[T] {
	if t.RowCount() > 0 {
		row = t.LimitRow(row)
		if !t.IsRowVisible(row) {
			if row >= t.bottomRow() {
				row -= (int(t.rowsClipArea.H/theme.RowHeight) - 1)
			}
			t.vScrollbar.SetOffset(float64(row) * theme.RowHeight)
		}
	}
	return t
}

//--------------------------------------------------------------------------------
// Selection
//--------------------------------------------------------------------------------

func (t *Table[T]) IsRowSelected(row int) bool {
	return t.selectedRows[row]
}

func (t *Table[T]) SelectedRows() []int {
	rows := make([]int, len(t.selectedRows))
	i := 0
	for row, _ := range t.selectedRows {
		rows[i] = row
		i++
	}
	slices.Sort(rows)
	return rows
}

func (t *Table[T]) SetRowSelected(row int, selected bool) *Table[T] {
	if t.selectionMode.IsSome() && t.IsValidRow(row) {
		if t.selectedRows[row] != selected {
			if selected {
				if t.selectionMode.IsSingle() {
					clear(t.selectedRows)
				}
				t.selectedRows[row] = true
			} else {
				delete(t.selectedRows, row)
			}
			t.selectionChanged()
		}
	}
	return t
}

func (t *Table[T]) SelectSingleRow(row int) *Table[T] {
	if t.selectionMode.IsSome() && t.IsValidRow(row) {
		clear(t.selectedRows)
		t.selectedRows[row] = true
		t.selectionChanged()
	}
	return t
}

func (t *Table[T]) UnselectAll() *Table[T] {
	if t.selectionMode.IsSome() {
		clear(t.selectedRows)
		t.selectionChanged()
	}
	return t
}

func (t *Table[T]) UnselectRow(row int) *Table[T] {
	if t.selectionMode.IsSome() && t.IsValidRow(row) && t.selectedRows[row] == true {
		delete(t.selectedRows, row)
		t.selectionChanged()
	}
	return t
}

func (t *Table[T]) SelectAll() *Table[T] {
	if t.selectionMode.IsSome() {
		clear(t.selectedRows)
		count := t.RowCount()
		for i := 0; i < count; i++ {
			t.selectedRows[i] = true
		}
		t.selectionChanged()
	}
	return t
}

func (t *Table[T]) SelectRange(fromRow, toRow int) *Table[T] {
	if t.selectionMode.IsSome() && t.IsValidRow(fromRow) && t.IsValidRow(toRow) {
		minRow, maxRow := geo.MinMax(fromRow, toRow)
		clear(t.selectedRows)
		for row := minRow; row <= maxRow; row++ {
			t.selectedRows[row] = true
		}
		t.selectionChanged()
	}
	return t
}

func (t *Table[T]) SelectRows(rows []int) *Table[T] {
	if t.selectionMode.IsSome() {
		clear(t.selectedRows)
		if len(rows) > 0 {
			if t.selectionMode.IsSingle() {
				if t.IsValidRow(rows[0]) {
					t.selectedRows[rows[0]] = true
				}
			} else {
				for _, row := range rows {
					if t.IsValidRow(row) {
						t.selectedRows[row] = true
					}
				}
			}
		}
		t.selectionChanged()
	}
	return t
}

func (t *Table[T]) SelectionCount() int {
	return len(t.selectedRows)
}

func (t *Table[T]) OnSelectionChanged(cb func()) *Table[T] {
	t.onSelectionChanged = cb
	return t
}

func (t *Table[T]) selectionChanged() {
	if t.onSelectionChanged != nil {
		t.onSelectionChanged()
	}
}

//--------------------------------------------------------------------------------
// Entries
//--------------------------------------------------------------------------------

func (t *Table[T]) SelectedEntries() []T {
	if t.SelectionCount() == 0 {
		return nil
	}
	entries := make([]T, len(t.selectedRows))
	i := 0
	for row, _ := range t.selectedRows {
		entries[i] = t.data.Get(row)
		i++
	}
	return entries
}

//--------------------------------------------------------------------------------
// Current Row
//--------------------------------------------------------------------------------

// Liefert die aktuelle Zeile.
//
// Diese wird durch einen Rand um die Zeile hervorgehoben.
func (t *Table[T]) CurrentRow() int {
	return t.currentRow
}

// Setzt [Table.CurrentRow] auf `row`. Es wird jedoch NICHT zu `row` gescrollt.
//
// Dafür ist [Table.JumpToRow] geeignet.
func (t *Table[T]) SetCurrentRow(row int) *Table[T] {
	t.currentRow = t.LimitRow(row)
	return t
}

// Bewegt die [Table.CurrentRow] `nRows` nach unten (z.B +1) oder
// nach oben (z.B. -2).
//
// Danach wird zur [Table.CurrentRow] gescrollt.
//
// Die Ziel-Row (currentRow + nRows) wird mit [Table.LimitRow] getrimmt.
func (t *Table[T]) JumpNRows(nRows int) *Table[T] {
	row := t.LimitRow(t.currentRow + nRows)
	t.ScrollToRow(row)
	return t.SetCurrentRow(row)
}

// Ruft [Table.SetCurrentRow] und danach [Table.ScrollToRow]([Table.CurrentRow]()) auf.
func (t *Table[T]) JumpToRow(row int) *Table[T] {
	t.ScrollToRow(row)
	return t.SetCurrentRow(row)
}

//--------------------------------------------------------------------------------
// Focus
//--------------------------------------------------------------------------------

func (t *Table[T]) IsFocused() bool {
	return Win.IsFocused(t)
}

func (t *Table[T]) Focus() *Table[T] {
	Win.Focus(t)
	return t
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (t *Table[T]) PreferredSize() (w, h float64) {
	if t.w == Fit {
		for _, col := range t.columns {
			if col.w > 0.0 {
				w += col.w
			} else {
				w += 50.0
			}
		}
		return w, t.h
	}

	return t.w, t.h
}

func (t *Table[T]) Draw(c *Canvas, area geo.Area) {
	if t.headerEnabled {
		t.headerArea = area.TopArea(theme.RowHeight)
		t.rowsClipArea = area.ShrinkTop(theme.RowHeight)
	} else {
		t.headerArea = area.TopArea(0.0)
		t.rowsClipArea = area
	}

	topRowOffset := t.vScrollbar.Offset() - (float64(t.topRow()) * t.rowHeight)
	t.rowsArea = t.rowsClipArea.MoveUp(topRowOffset).WithHeight(float64(t.nVisibleRows()) * t.rowHeight)

	colWidths := t.calcColWidths(area.W)

	// --- Header-Zellen zeichnen ---

	var cellArea geo.Area

	if t.headerEnabled {
		cellArea = t.headerArea

		for i, col := range t.columns {
			cellArea.W = colWidths[i]
			col.drawHeaderCell(c, cellArea)
			cellArea.X += cellArea.W
		}
	}

	// --- Daten-Zellen zeichnen ---

	nRows := t.data.Count()

	if nRows > 0 {
		firstRow := int(t.vScrollbar.Offset() / theme.RowHeight)
		visibleRows := int(t.vScrollbar.VisibleSize()/theme.RowHeight) + 1
		lastRow := firstRow + visibleRows

		firstRow = geo.Limit(firstRow, 0, nRows-1)
		lastRow = geo.Limit(lastRow, 0, nRows-1)

		c.PushClip(t.rowsClipArea)

		rowArea := t.rowsArea.TopArea(theme.RowHeight)

		for row := firstRow; row <= lastRow; row++ {

			if row == t.hoveredRow {
				c.SetFillColor(theme.DarkGray).
					FillArea(rowArea)
			}

			cellArea = rowArea
			entry := t.data.Get(row)

			for colIdx, col := range t.columns {
				cellArea.W = colWidths[colIdx]
				col.drawDataCell(entry, c, cellArea)
				cellArea.X += cellArea.W
			}

			if t.IsRowSelected(row) {
				c.SetFillColor(theme.Blue.WithAlpha(0x90)).
					FillArea(rowArea)
			}

			if row == t.currentRow {
				if t.IsFocused() {
					c.SetStrokeColor(theme.Blue)
				} else {
					c.SetStrokeColor(theme.Gray)

				}
				c.SetStrokeWidth(1.0).
					StrokeArea(rowArea.ShrinkAll(1.0))
			}

			rowArea.Y += theme.RowHeight
		}

		c.PopClip()
	}

	// --- Scrollbar zeichnen ---

	scrollBarSize, _ := t.vScrollbar.PreferredSize()
	vScrollArea := t.rowsClipArea.RightArea(scrollBarSize)
	t.vScrollbar.SetTotalSize(float64(nRows) * t.rowHeight)
	t.vScrollbar.Draw(c, vScrollArea)
}

// Liefert die konkreten Spaltenbreiten. Es werden also
// für die gewichteten Breiten konkrete Werte berechnet.
func (t *Table[T]) calcColWidths(totalW float64) []float64 {
	widths := make([]float64, len(t.columns))

	fixedW := 0.0
	totalWeight := 0.0

	for _, c := range t.columns {
		if c.w > 0.0 {
			fixedW += c.w
		} else {
			totalWeight += (-c.w)
		}
	}

	restW := totalW - fixedW

	for i, c := range t.columns {
		if c.w > 0.0 {
			widths[i] = c.w
		} else {
			widths[i] = (-c.w) * (restW / totalWeight)
		}
	}

	return widths
}

func (t *Table[T]) HandleEvent(event evt.Event) {
	switch ev := event.(type) {
	case *evt.ClickEvent:
		if ev.LeftClickedWithin(t.rowsClipArea) {
			if row := t.RowAt(ev.Pos()); row >= 0 {
				if ev.Modifiers.Shift() {
					t.SelectRange(t.currentRow, row)
				} else if ev.Modifiers.Ctrl() {
					t.SetRowSelected(row, !t.IsRowSelected(row))
					t.JumpToRow(row)
				} else {
					t.SelectSingleRow(row)
					t.JumpToRow(row)
				}
				ev.Consume()
			}
		}
	case *evt.MouseWheelEvent:
		if ev.YOffset != 0.0 && ev.IsOver(t.rowsClipArea) {
			t.vScrollbar.AddWheelOffset(ev.YOffset)
			ev.Consume()
			return
		}
	case *evt.MouseMovedEvent:
		t.hoveredRow = t.RowAt(ev.Pos())
	case *evt.ShortcutEvent:
		if Win.IsFocused(t) {
			if t.keyMap.Invoke(ev.Key) {
				ev.Consume()
				return
			}
		}
	}

	if !event.IsConsumed() {
		t.vScrollbar.HandleEvent(event)
	}
}
