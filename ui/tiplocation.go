package ui

import "github.com/tomet/must"

// Bestimmt, wo ein Tooltip angezeigt werden soll. Default
// ist [TipBottomLeft].
type TipLocation int

const (
	// Der Tip wird links unten im Fenster angezeigt (Default)
	TipBottomLeft = iota
	// Der Tip wird rechts unten im Fenster angezeigt
	TipBottomRight
	// Der Tip wird unter dem Widget angezeigt. Falls dort
	// kein Platz ist, wird der Tip über dem Widget angezeigt.
	TipBelow
	// Der Tip wird über dem Widget angezeigt. Falls dort kein
	// Platz ist, wird der Tip über dem Widget angezeigt.
	TipAbove
)

func (tl TipLocation) Opposite() TipLocation {
	switch tl {
	case TipBottomLeft:
		return TipBottomRight
	case TipBottomRight:
		return TipBottomLeft
	case TipBelow:
		return TipAbove
	case TipAbove:
		return TipBelow
	}

	must.NotReach()

	return tl
}
