package ui

type TableKeyCmds[T comparable] struct {
	t *Table[T]
}

func (a *TableKeyCmds[T]) Up() {
	a.t.JumpNRows(-1)
}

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

