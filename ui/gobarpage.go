package ui

// Repräsentiert eine gobar-GoBarPage.
type GoBarPage int

const (
	// Die Gobar-Pages
	ActivePage = GoBarPage(iota)
	Page1
	Page2
	Page3
)

func (p GoBarPage) String() string {
	switch p {
	case ActivePage:
		return "active"
	case Page2:
		return "2"
	case Page3:
		return "3"
	default:
		return "1"
	}
}