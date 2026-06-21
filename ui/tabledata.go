package ui

// Interface für Tabel-Daten. Eine konkrete Implementierung
// für Slices ist [SliceTableData].
type TableData[T comparable] interface {
	Count() int
	Get(index int) T
	Index(entry T) int
}

//--------------------------------------------------------------------------------
// SliceTableData
//--------------------------------------------------------------------------------

type SliceTableData[T comparable] []T

func NewSliceTableData[T comparable](slice []T) SliceTableData[T] {
	return SliceTableData[T](slice)
}

func (sd SliceTableData[T]) Get(index int) T {
	return sd[index]
}

func (sd SliceTableData[T]) Count() int {
	return len(sd)
}

func (sd SliceTableData[T]) Index(e T) int {
	for i, e2 := range sd {
		if e2 == e {
			return i
		}
	}
	return -1
}
