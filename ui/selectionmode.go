package ui

type SelectionMode int

const (
	NoSelectionMode = SelectionMode(iota)
	SingleSelectionMode
	MultiSelectionMode
)

func (m SelectionMode) IsSingle() bool {
	return m == SingleSelectionMode
}

func (m SelectionMode) IsMulti() bool {
	return m == MultiSelectionMode
}

func (m SelectionMode) IsNone() bool {
	return m == NoSelectionMode
}

func (m SelectionMode) IsSome() bool {
	return m != NoSelectionMode
}
