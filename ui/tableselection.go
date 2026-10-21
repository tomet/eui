package ui

// Interface für die verschiedenen Tabellen-Auswahl-Modelle.
//
// Es sind 3 Table-Selection-Modelle definiert: [NoTableSelection], [SingleTableSelection] und
// [MultiTableSelection].
type TableSelection[T comparable] interface {

	// Ist die Auswahl leer (nichts ausgewählt)?
	IsEmpty() bool

	// Entfernt alle Entries aus der Auswahl.
	Clear()

	// Fügt alle Entries zur Auswahl hinzu.
	Add(entries ...T)

	// Entfernt die Entries aus der Auswahl.
	Remove(entries ...T)

	// Funktioniert wie Clear() und anschließend Add()
	Set(entries ...T)

	// Enthält die Auswahl ALLE angeführten Entries?
	Contains(entries ...T) bool

	// Liefert alle ausgewählten Entries
	Entries() []T

	// Liefert das ausgewählte Entry. Falls mehrere Entries ausgewählt sind,
	// wird das oberste Entry (mit der niedrigsten Row-Nummer) geliefert.
	Entry() T

	// `cb` wird aufgerufen sobald sich die Auswahl ändert.
	OnChanged(cb func()) TableSelection[T]
}

//--------------------------------------------------------------------------------
// Multi-Table-Selection
//--------------------------------------------------------------------------------

type multiTableSelection[T comparable] struct {
	table     *Table[T]
	set       map[T]bool
	onChanged func()
}

// Erlaubt es, mehrere Zeilen in der Tabelle auszuwählen.
func MultiTableSelection[T comparable]() TableSelection[T] {
	return &multiTableSelection[T]{
		set: make(map[T]bool),
	}
}

func (ms *multiTableSelection[T]) IsEmpty() bool {
	return len(ms.set) == 0
}

func (ms *multiTableSelection[T]) Clear() {
	clear(ms.set)
	ms.changed()
}

func (ms *multiTableSelection[T]) Add(entries ...T) {
	for _, entry := range entries {
		ms.set[entry] = true
	}
	ms.changed()
}

func (ms *multiTableSelection[T]) Remove(entries ...T) {
	for _, entry := range entries {
		delete(ms.set, entry)
	}
	ms.changed()
}

func (ms *multiTableSelection[T]) Set(entries ...T) {
	clear(ms.set)
	ms.Add(entries...)
}

func (ms *multiTableSelection[T]) Contains(entries ...T) bool {
	for _, entry := range entries {
		if !ms.set[entry] {
			return false
		}
	}
	return true
}

func (ms *multiTableSelection[T]) Entries() []T {
	entries := make([]T, 0, len(ms.set))
	for _, tableEntry := range ms.table.filteredEntries {
		if ms.set[tableEntry] {
			entries = append(entries, tableEntry)
		}
	}
	return entries
}

func (ms *multiTableSelection[T]) Entry() T {
	if ms.IsEmpty() {
		var none T
		return none
	}
	return ms.Entries()[0]
}

func (ms *multiTableSelection[T]) OnChanged(cb func()) TableSelection[T] {
	ms.onChanged = cb
	return ms
}

func (ms *multiTableSelection[T]) changed() {
	App().RequestRedraw()
	if ms.onChanged != nil {
		ms.onChanged()
	}
}

//--------------------------------------------------------------------------------
// Single-Table-Selection
//--------------------------------------------------------------------------------

type singleTableSelection[T comparable] struct {
	none      T
	entry     T
	onChanged func()
}

// Erlaubt es nur eine einzelne Zeile in der Tabelle auszuwählen.
func SingleTableSelection[T comparable]() TableSelection[T] {
	return &singleTableSelection[T]{}
}

func (ss *singleTableSelection[T]) IsEmpty() bool {
	return ss.entry == ss.none
}

func (ss *singleTableSelection[T]) Clear() {
	ss.entry = ss.none
}

func (ss *singleTableSelection[T]) Add(entries ...T) {
	if len(entries) > 0 {
		ss.entry = entries[0]
		ss.changed()
	}
}

func (ss *singleTableSelection[T]) Remove(entries ...T) {
	for _, entry := range entries {
		if ss.entry == entry {
			ss.entry = ss.none
			ss.changed()
			return
		}
	}
}

func (ss *singleTableSelection[T]) Set(entries ...T) {
	if len(entries) > 0 {
		ss.entry = entries[0]
	} else {
		ss.entry = ss.none
	}
	ss.changed()
	return
}

func (ss *singleTableSelection[T]) Contains(entries ...T) bool {
	if len(entries) == 1 {
		return ss.entry == entries[0]
	}
	if len(entries) == 0 {
		return true
	}
	return false
}

func (ss *singleTableSelection[T]) Entries() []T {
	if ss.IsEmpty() {
		return nil
	}
	return []T{ss.entry}
}

func (ss *singleTableSelection[T]) Entry() T {
	return ss.entry
}

func (ss *singleTableSelection[T]) OnChanged(cb func()) TableSelection[T] {
	ss.onChanged = cb
	return ss
}

func (ss *singleTableSelection[T]) changed() {
	App().RequestRedraw()
	if ss.onChanged != nil {
		ss.onChanged()
	}
}

//--------------------------------------------------------------------------------
// No-Table-Selection
//--------------------------------------------------------------------------------

// Erlaubt KEINE Auswahl in der Tabelle. Das ist der Default-Wert für neue Tabellen.
func NoTableSelection[T comparable]() TableSelection[T] {
	return noTableSelection[T]{}
}

type noTableSelection[T comparable] struct{}

func (ns noTableSelection[T]) IsEmpty() bool {
	return true
}

func (ns noTableSelection[T]) Clear() {
}

func (ns noTableSelection[T]) Add(entries ...T) {
}

func (ns noTableSelection[T]) Remove(entries ...T) {
}

func (ns noTableSelection[T]) Set(entries ...T) {
}

func (ns noTableSelection[T]) Contains(entries ...T) bool {
	return len(entries) == 0
}

func (ns noTableSelection[T]) Entries() []T {
	return nil
}

func (ns noTableSelection[T]) Entry() T {
	var none T
	return none
}

func (ns noTableSelection[T]) OnChanged(cb func()) TableSelection[T] {
	return ns
}
