package ui

// Standard Tasten-Funktionen, welche einer bestimmten 
// [Table] zugeordnet sind.
type TableKeyCmds[T comparable] struct {
	t *Table[T]
}

// Pfeil nach oben.
func (a *TableKeyCmds[T]) Up() {
	a.t.JumpNRows(-1)
}

// Pfeil nach unten.
func (a *TableKeyCmds[T]) Down() {
	a.t.JumpNRows(1)
}

func (a *TableKeyCmds[T]) PageUp() {
	a.t.JumpNRows(-a.t.RowsPerPage())
}

func (a *TableKeyCmds[T]) PageDown() {
	a.t.JumpNRows(a.t.RowsPerPage())
}

func (a *TableKeyCmds[T]) Home() {
	a.t.JumpToRow(0)
}
	
func (a *TableKeyCmds[T]) End() {
	a.t.JumpToRow(a.t.LastRow())
}

func (a *TableKeyCmds[T]) SelectAll() {
	a.t.Selection().Set(a.t.Entries()...)
}

func (a *TableKeyCmds[T]) SelectCurrentEntry() {
	if a.t.HasCurrentEntry() {
		a.t.Selection().Set(a.t.CurrentEntry())
	}
}