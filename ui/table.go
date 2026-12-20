package ui

import (
	"slices"

	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
	"github.com/tomet/eui/theme"
	"github.com/tomet/inline"
	"github.com/tomet/quickmatch"
)

type Table[T comparable] struct {
	w int
	h int

	entries []T
	columns []*TableColumn[T]

	filteredEntries []T
	filterColumns   []*TableColumn[T]
	filterPattern   *quickmatch.Pattern
	matchingRanges  [][]quickmatch.Ranges

	sortColumn *TableColumn[T]

	scroller *Scroller

	keyCmds *TableKeyCmds[T]
	keyMap  keys.KeyMap

	currentRow int
	hoveredRow int

	focused bool

	selection TableSelection[T]

	onDrawRow func(row int, c *Canvas, area geo.Area)
}

// Erzeugt eine neue Tabelle.
func NewTable[T comparable]() *Table[T] {
	t := &Table[T]{
		w:          -1.0,
		h:          -1.0,
		selection:  NoTableSelection[T](),
		hoveredRow: -1,
		scroller:   RowScroller(theme.RowHeight).SetHeaderHeight(theme.RowHeight),
	}

	t.keyCmds = &TableKeyCmds[T]{t: t}
	cmds := t.keyCmds
	t.keyMap = keys.KeyMap{
		keys.Up:                      cmds.Up,
		keys.Down:                    cmds.Down,
		keys.PageUp:                  cmds.PageUp,
		keys.PageDown:                cmds.PageDown,
		keys.Home:                    cmds.Home,
		keys.End:                     cmds.End,
		keys.I.WithAlt():             cmds.Up,
		keys.K.WithAlt():             cmds.Down,
		keys.I.WithAlt().WithShift(): cmds.PageUp,
		keys.K.WithAlt().WithShift(): cmds.PageDown,
		keys.Space:                   cmds.SelectCurrentEntry,
		keys.A.WithCtrl():            cmds.SelectAll,
		keys.M.WithAlt(): keys.Chain(keys.KeyMap{
			keys.A: cmds.Home,
			keys.E: cmds.End,
			keys.B: keys.Chain(keys.KeyMap{
				keys.A: cmds.Home,
				keys.E: cmds.End,
			}),
		}),
	}

	return t
}

//--------------------------------------------------------------------------------
// KeyMap
//--------------------------------------------------------------------------------

// Liefert die [key.KeyMap] der Tabelle.
//
// Per Default sind die Navigationstasten (Pfeile, PageUp/Down, Home/End) mit
// entsprechenden Funktionen der [Table.KeyCmds] belegt.
func (t *Table[T]) KeyMap() keys.KeyMap {
	return t.keyMap
}

// Liefert die Standard-Tastenfunktionen ([TableKeyCmds]) dieser Tabelle.
//
// Per Default sind diese Funktionen den entsprechenden Tasten der [Table.KeyMap]
// zugeordnet.
func (t *Table[T]) KeyCmds() *TableKeyCmds[T] {
	return t.keyCmds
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
func (t *Table[T]) SetWidth(sizeOrWeight int) *Table[T] {
	t.w = sizeOrWeight
	return t
}

// Setzt die pixelgenaue oder die gewichtete Höhe der Tabelle.
//
// Default-Wert ist -1.0.
//
// [Fit] funktioniert hier nicht, da die Tabelle sonst je nach
// Einträgen unterschiedlich hoch wäre.
func (t *Table[T]) SetHeight(sizeOrWeight int) *Table[T] {
	t.h = sizeOrWeight
	return t
}

//--------------------------------------------------------------------------------
// Header konfigurieren
//--------------------------------------------------------------------------------

func (t *Table[T]) SetHeaderEnabled(enabled bool) *Table[T] {
	if enabled {
		t.scroller.SetHeaderHeight(theme.RowHeight)
	} else {
		t.scroller.SetHeaderHeight(0.0)
	}
	return t
}

func (t *Table[T]) IsHeaderEnabled() bool {
	return t.scroller.IsHeaderEnabled()
}

//--------------------------------------------------------------------------------
// Columns
//--------------------------------------------------------------------------------

func (t *Table[T]) AddNewColumn() *TableColumn[T] {
	c := newTableColumn[T]()
	t.columns = append(t.columns, c)
	return c
}

// Prüft, ob sie die Position (`x` und `y`) innerhalb eines Table-Headers
// befindet und liefert ggf. die entsprechende [TableColumn].
func (t *Table[T]) ColumnHeaderAt(x, y int) *TableColumn[T] {
	if t.IsHeaderEnabled() && t.scroller.HeaderClipArea().ContainsPosition(x, y) {
		for _, column := range t.columns {
			if column.headerArea.ContainsPosition(x, y) {
				return column
			}
		}
	}
	return nil
}

//--------------------------------------------------------------------------------
// Entries
//--------------------------------------------------------------------------------

// Setzt die Tabllen-Einträge.
//
// `entries` wird dabei NICHT kopiert, sondern direkt verwendet und kann jederzeit
// mit [Table.Entries] abgefragt werden.
//
// Falls mindestens eine der [TableColumn]'s sortierbar ([TableColumn.SetSortable]) ist,
// wird das `entries`-Slice auch gleich sortiert.
//
// Zudem wird [Table.Filter] aufgerufen.
//
// [Table.CurrentEntry] und [Table.SelectedEntries] wird VOR dem setzen der Einträge
// gesichert. Danch werden die Entries gesetzt und sortiert. Dann wird [Table.SetCurrentEntry]
// und [Table.SetSelectedEntries] mit den zuvor gesicherten Werten wiederhergestellt und
// mit [Table.JumpToEntry] zum aktuellen Entry gescrollt.
func (t *Table[T]) SetEntries(entries []T) *Table[T] {
	t.entries = entries
	t.Sort()
	t.Filter()
	return t
}

// Liefert ALLE Entries der Tabelle.
//
// Das ist KEINE Kopie der Tabellen-Einträge, sondern das Slice, mit dem
// Table arbeitet!
func (t *Table[T]) Entries() []T {
	return t.entries
}

// Liefert den aktuellen Eintrag oder den Null-Wert von T, falls
// kein aktueller Eintrag gewählt ist.
func (t *Table[T]) CurrentEntry() T {
	if t.IsValidRow(t.currentRow) {
		return t.filteredEntries[t.currentRow]
	}
	var none T
	return none
}

// Ist ein aktuelle Eintrag ausgewählt?
func (t *Table[T]) HasCurrentEntry() bool {
	return t.IsValidRow(t.currentRow)
}

func (t *Table[T]) SetCurrentEntry(entry T) *Table[T] {
	return t.SetCurrentRow(t.FindEntryRow(entry))
}

func (t *Table[T]) FindEntryRow(entry T) int {
	for row, tableEntry := range t.filteredEntries {
		if entry == tableEntry {
			return row
		}
	}
	return -1
}

func (t *Table[T]) FirstEntry() T {
	if len(t.filteredEntries) == 0 {
		var none T
		return none
	}
	return t.filteredEntries[0]
}

func (t *Table[T]) LastEntry() T {
	if len(t.filteredEntries) == 0 {
		var none T
		return none
	}
	return t.filteredEntries[len(t.filteredEntries)-1]
}

//--------------------------------------------------------------------------------
// Selection
//--------------------------------------------------------------------------------

// Setzt das Auswahl-Modell für die Tabelle.
//
// Default ist [NoTableSelection].
func (t *Table[T]) SetSelection(selection TableSelection[T]) *Table[T] {
	t.selection = selection
	if ms, ok := selection.(*multiTableSelection[T]); ok {
		ms.table = t
	}
	return t
}

// Liefert das Auswahl-Modell für die Tabelle.
func (t *Table[T]) Selection() TableSelection[T] {
	return t.selection
}

//--------------------------------------------------------------------------------
// Sortierung
//--------------------------------------------------------------------------------

func (t *Table[T]) SetSortColumn(column *TableColumn[T]) *Table[T] {
	t.sortColumn = column
	return t
}

func (t *Table[T]) SortColumn() *TableColumn[T] {
	return t.sortColumn
}

// Sortiert die Entries neu. Muß nach [Table.SetSortColumn] und [TableColumn.SetSortDirection]
// explizit aufgerufen werden,
// um die Sortierung durchzuführen.
func (t *Table[T]) Sort() *Table[T] {
	selectedEntries := t.selection.Entries()
	currentEntry := t.CurrentEntry()

	if column := t.sortColumn; column != nil {
		if column.binding != nil {
			if column.sortDirection == SmallestFirst {
				slices.SortFunc(t.entries, column.binding.Compare)
			} else {
				slices.SortFunc(t.entries, func(a, b T) int {
					return -(column.binding.Compare(a, b))
				})
			}
		}
	}

	t.selection.Set(selectedEntries...)
	t.SetCurrentEntry(currentEntry)
	t.JumpToEntry(currentEntry)

	return t
}

//--------------------------------------------------------------------------------
// Filter
//--------------------------------------------------------------------------------

func (t *Table[T]) SetFilterPattern(p *quickmatch.Pattern) *Table[T] {
	t.filterPattern = p
	return t
}

func (t *Table[T]) FilterPattern() *quickmatch.Pattern {
	return t.filterPattern
}

func (t *Table[T]) SetFilterColumns(cols ...*TableColumn[T]) *Table[T] {
	t.filterColumns = cols
	return t
}

func (t *Table[T]) FilterColumns() []*TableColumn[T] {
	return t.filterColumns
}

func (t *Table[T]) FilteredEntries() []T {
	return t.filteredEntries
}

func (t *Table[T]) Filter() *Table[T] {
	if t.filterPattern == nil || t.filterPattern.MatchesAll() {
		t.filteredEntries = t.entries
		t.matchingRanges = nil
		t.scroller.SetDataRows(len(t.filteredEntries))
	} else {
		var reselectEntries []T
		savedCurrentEntry := t.CurrentEntry()
		keepCurrentEntry := false
		filterCells := make([]string, len(t.filterColumns))

		t.filteredEntries = nil
		t.matchingRanges = nil

		for _, entry := range t.entries {
			for colIdx, col := range t.filterColumns {
				if col.binding != nil {
					filterCells[colIdx] = col.binding.Text(entry)
				} else {
					filterCells[colIdx] = ""
				}
			}

			if ok, ranges := t.filterPattern.MatchCells(filterCells); ok {
				if t.selection.Contains(entry) {
					reselectEntries = append(reselectEntries, entry)
				}
				if entry == savedCurrentEntry {
					keepCurrentEntry = true
				}
				t.filteredEntries = append(t.filteredEntries, entry)
				t.matchingRanges = append(t.matchingRanges, ranges)
			}
		}

		t.scroller.SetDataRows(len(t.filteredEntries))

		t.selection.Set(reselectEntries...)
		if keepCurrentEntry {
			t.SetCurrentEntry(savedCurrentEntry)
		} else {
			t.SetCurrentEntry(t.FirstEntry())
		}
	}

	return t
}

func (t *Table[T]) GetMatchingRanges(row int, filterCol *TableColumn[T]) quickmatch.Ranges {
	if row >= 0 && row < len(t.matchingRanges) {
		for filterColIdx, col := range t.filterColumns {
			if filterCol == col {
				return t.matchingRanges[row][filterColIdx]
			}
		}
	}
	return nil
}

//--------------------------------------------------------------------------------
// Rows
//--------------------------------------------------------------------------------

// Ist die Row sichtbar? Liefert auch für nur teilweise
// sichtbare Row's `true`!
func (t *Table[T]) IsRowVisible(row int) bool {
	return t.scroller.IsRowVisible(row)
}

// Liefert die Row an der angegeben Position oder -1,
// falls sich keine Zeile an dieser Stelle befindet oder die
// Tabelle leer ist.
func (t *Table[T]) RowAt(x, y int) int {
	return t.scroller.RowAt(x, y)
}

func (t *Table[T]) RowCount() int {
	return len(t.filteredEntries)
}

func (t *Table[T]) LastRow() int {
	return len(t.filteredEntries) - 1
}

// Limitiert den Wert der `row` auf einen
// gültigen Wert. Das ist ein Wert von 0 bis [Table.MaxRow] oder
// -1, wenn die Tabelle leer ist ([Table.RowCount] == 0).
func (t *Table[T]) LimitRow(row int) int {
	return t.scroller.LimitRow(row)
}

// Ist `row` eine gültiger Zeilen-Index?
func (t *Table[T]) IsValidRow(row int) bool {
	return row >= 0 && row < len(t.filteredEntries)
}

//--------------------------------------------------------------------------------
// Zeilenhöhe
//--------------------------------------------------------------------------------

// Setzt die Höhe einer Zeile. Alle Zeilen der Tabelle sind gleich hoch!
//
// Default ist [github.com/tomet/eui/theme.RowHeight].
func (t *Table[T]) SetRowHeight(h int) *Table[T] {
	t.scroller.SetRowHeight(h)
	return t
}

// Liefert die Höhe einer Zeile.
func (t *Table[T]) RowHeight() int {
	return t.scroller.RowHeight()
}

//--------------------------------------------------------------------------------
// Scrolling
//--------------------------------------------------------------------------------

func (t *Table[T]) ScrollToRow(row int) *Table[T] {
	t.scroller.ScrollToRow(row)
	return t
}

func (t *Table[T]) RowsPerPage() int {
	return t.scroller.VisibleRows()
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
	row = t.LimitRow(row)
	t.ScrollToRow(row)
	return t.SetCurrentRow(row)
}

func (t *Table[T]) JumpToEntry(entry T) *Table[T] {
	if row := t.FindEntryRow(entry); row >= 0 {
		t.JumpToRow(row)
	}
	return t
}

//--------------------------------------------------------------------------------
// Hovered Row
//--------------------------------------------------------------------------------

func (t *Table[T]) HoveredRow() int {
	return t.hoveredRow
}

//--------------------------------------------------------------------------------
// OnDrawRow
//--------------------------------------------------------------------------------

// Setzt die Funktion, welche zum Zeichnen der Daten-Zeilen verwendet wird.
//
// Wenn diese Callback-Funktion nicht gesetzt ist, wird [Table.DrawRowBackground],
// [Table.DrawRowCells] und [Table.DrawRowOverlay] für jede Datenzeile aufgerufen.
//
// Das bedeutet, daß diese Zeile den kompletten Zeilen-Inhalt zeichnen muß. Es können
// aber die oben genannten Funktionen aus dem Callback heraus verwendet werden.
func (t *Table[T]) OnDrawRow(cb func(row int, c *Canvas, a geo.Area)) *Table[T] {
	t.onDrawRow = cb
	return t
}

//--------------------------------------------------------------------------------
// DrawRowCells
//--------------------------------------------------------------------------------

// Zeichnet die Zellen einer Row.
//
// Der Hover-Bereich, die Selection und den CurrentRow-Rahmen wird hier NICHT gezeichnet!
// Das übernehmen die Methoden [Table.DrawRowBackground] und [Table.DrawRowOverlay].
//
// Fall mit [Table.OnDrawRow] ein Handler für das Zeichnen einer Row gesetzt wurde,
// kann diese [Table.DrawRowCells] aufrufen um die Zellen der Row zu zeichnen.
//
// So kann der [Table.OnDrawRow]-Handler z.B. die Selection oder den Hover-Bereich
// selbst Zeichnen.
func (t *Table[T]) DrawRowCells(row int, c *Canvas, a geo.Area) {
	colWidths := t.calcColWidths(a.W)

	cellArea := a
	entry := t.filteredEntries[row]

	for colIdx, col := range t.columns {
		cellArea.W = colWidths[colIdx]
		col.drawDataCell(entry, t.GetMatchingRanges(row, col), c, cellArea)
		cellArea.X += cellArea.W
	}
}

// Zeichnet den Hover-Hintergrund einer Zeile.
func (t *Table[T]) DrawRowBackground(row int, c *Canvas, a geo.Area) {
	if row == t.hoveredRow {
		c.SetFillColor(theme.DarkGray).
			FillArea(a)
	}
}

// Zeichnet den Selection-Hintergrund und/oder die Rahmen für die aktuelle
// Zeile ([Table.CurrentRow]).
func (t *Table[T]) DrawRowOverlay(row int, c *Canvas, a geo.Area) {
	color := theme.Gray
	if t.focused {
		color = theme.PrimaryBlue
	}

	if t.selection.Contains(t.filteredEntries[row]) {
		c.SetFillColor(color.WithAlpha(0x60)).
			FillArea(a)
	}

	if row == t.currentRow {
		c.SetStrokeColor(color).
			SetStrokeWidth(2.0).
			StrokeArea(a)
	}
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (t *Table[T]) PreferredSize() (w, h int) {
	if t.w == Fit {
		for _, col := range t.columns {
			if col.w > 0 {
				w += col.w
			} else {
				w += 50
			}
		}
		return w, t.h
	}

	return t.w, t.h
}

func (t *Table[T]) Draw(c *Canvas, area geo.Area) {
	c.SetStrokeColor(inline.If(t.focused, theme.PrimaryBlue, theme.SecondaryBlue)).
		SetStrokeWidth(2).
		StrokeArea(area)

	area = area.Shrink(theme.SmallPadding)

	minDataWidth, maxDataWidth := t.calcMinMaxColumnsWidth()

	t.scroller.CalculateAreas(minDataWidth, maxDataWidth, area)
	t.scroller.Draw(c, area)

	colWidths := t.calcColWidths(t.scroller.ViewArea().W)

	// --- Header-Zellen zeichnen ---

	var cellArea geo.Area

	if t.scroller.IsHeaderEnabled() {
		c.Clipped(t.scroller.HeaderClipArea(), func() {
			cellArea = t.scroller.HeaderArea()

			for i, col := range t.columns {
				cellArea.W = colWidths[i]
				sorted := t.sortColumn != nil && col == t.sortColumn
				padding := geo.SidesLeftRight(1.0)
				if i == 0 {
					padding.Left = 0.0
				}
				if i == len(t.columns)-1 {
					padding.Right = 0.0
				}
				col.drawHeaderCell(c, cellArea.Shrink(padding), sorted)
				cellArea.X += cellArea.W
			}
		})
	}

	// --- Daten-Zellen zeichnen ---

	nRows := t.RowCount()

	if nRows > 0 {
		c.Clipped(t.scroller.ViewClipArea(), func() {
			for row, rowArea := range t.scroller.RowsAndAreasSeq() {
				if t.onDrawRow != nil {
					t.onDrawRow(row, c, rowArea)
				} else {
					t.DrawRowBackground(row, c, rowArea)
					t.DrawRowCells(row, c, rowArea)
					t.DrawRowOverlay(row, c, rowArea)
				}
			}
		})
	}

}

// Liefert die konkreten Spaltenbreiten. Es werden also
// für die gewichteten Breiten konkrete Werte berechnet.
func (t *Table[T]) calcColWidths(totalW int) []int {
	widths := make([]int, len(t.columns))

	fixedW := 0
	totalWeight := 0

	for _, c := range t.columns {
		if c.w > 0 {
			fixedW += c.w
		} else {
			totalWeight += (-c.w)
		}
	}

	restW := totalW - fixedW

	for i, c := range t.columns {
		if c.w > 0 {
			widths[i] = c.w
		} else {
			widths[i] = (-c.w) * (restW / totalWeight)
		}
	}

	return widths
}

// Berechnet die Minimum- und Maximum-Gesamtbreite aller Spalten.
func (t *Table[T]) calcMinMaxColumnsWidth() (minW, maxW int) {
	for _, c := range t.columns {
		if c.w > 0 {
			minW += c.w
			if maxW >= 0 {
				maxW = max(maxW, c.w)
			}
		} else {
			minW += c.minW
			maxW = -1
		}
	}
	return minW, maxW
}

func (t *Table[T]) HandleEvent(event evt.Event) {
	switch ev := event.(type) {
	case *evt.FocusEvent:
		t.focused = ev.Focused
		return
	case *evt.ButtonEvent:
		if ev.IsLeft() && ev.IsPressed() {
			if row := t.RowAt(ev.XY()); row >= 0 {
				// ein Links-Klick auf eine Zeile
				if ev.Modifiers.Shift() {
					if t.currentRow >= 0 {
						minRow, maxRow := geo.MinMax(t.LimitRow(t.currentRow), t.LimitRow(row))
						entries := t.filteredEntries[minRow : maxRow+1]
						t.selection.Set(entries...)
					}
					t.JumpToRow(row)
				} else if ev.Modifiers.Ctrl() {
					entry := t.filteredEntries[row]
					if t.selection.Contains(entry) {
						t.selection.Remove(entry)
					} else {
						t.selection.Add(entry)
					}
					t.JumpToRow(row)
				} else {
					entry := t.filteredEntries[row]
					t.selection.Set(entry)
					t.JumpToRow(row)
				}
				ev.Consume()
				App.CurrentPage().FocusWidget(t)
			} else if column := t.ColumnHeaderAt(ev.XY()); column != nil {
				// ein Links-Click auf einen Spalten-Header
				if column.IsSortable() {
					if t.sortColumn == column {
						column.SetSortDirection(column.SortDirection().Invert())
					} else {
						t.sortColumn = column
					}
					ev.Consume()
					t.Sort()
					t.Filter()
					return
				}
			}
		}
	case *evt.MouseMovedEvent:
		if ev.Dragging == nil {
			t.hoveredRow = t.RowAt(ev.XY())
			for _, column := range t.columns {
				column.hovered = column.headerArea.ContainsPoint(ev.Point)
			}
		}
	case *evt.ShortcutEvent:
		if t.keyMap.Invoke(ev.Key) {
			ev.Consume()
			return
		}
	}

	if !event.IsConsumed() {
		t.scroller.HandleEvent(event)
	}
}
