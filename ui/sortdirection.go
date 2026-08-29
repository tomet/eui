package ui

type SortDirection int

const (
	SmallestFirst = SortDirection(iota)
	BiggestFirst
)

func (sd SortDirection) Invert() SortDirection {
	if sd == SmallestFirst {
		return BiggestFirst
	}
	return SmallestFirst
}
