package geo

// Definiert die Ausrichtung, z.B. von Text.
//
// Es muß immer die horizontale und die vertikale Ausrichtung in zwei
// separaten Werten gespeichert werden
// ([github.com/tomet/buttons/ui.Bar.SetVAlign] und [github.com/tomet/buttons/ui.Bar.SetHAlign]).
//
// Zur bessern Lesbarkeit werden allerding Alias-Konstanten definiert:
// [Left] == [Start], [Bottom] == [End], usw.
type Align uint32

const (
	hMask = Left | HCenter | Right
	vMask = Top | VCenter | Bottom
)

const (
	Left    = Align(0)
	HCenter = Align(1 << 1)
	Right   = Align(1 << 2)

	Top     = Align(0)
	VCenter = Align(1 << 3)
	Bottom  = Align(1 << 4)

	TopLeft      = Top | Left
	TopCenter    = Top | HCenter
	TopRight     = Top | Right
	CenterLeft   = VCenter | Left
	Center       = VCenter | HCenter
	CenterRight  = VCenter | Right
	BottomLeft   = Bottom | Left
	BottomCenter = Bottom | HCenter
	BottomRight  = Bottom | Right
)

func (a Align) VAlign() Align {
	return a & vMask
}

func (a *Align) SetVAlign(vAlign Align) {
	*a = (*a & hMask) | (vAlign & vMask)
}

func (a *Align) SetHAlign(hAlign Align) {
	*a = (*a & vMask) | (hAlign & hMask)
}

func (a Align) HAlign() Align {
	return a & hMask
}

func (a Align) HAnchor() Anchor {
	switch a.HAlign() {
	case Left:
		return Start
	case HCenter:
		return Middle
	default:
		return End
	}
}

func (a Align) VAnchor() Anchor {
	switch a.VAlign() {
	case Top:
		return Start
	case VCenter:
		return Middle
	default:
		return End
	}
}

func (a Align) IsLeft() bool {
	return a.HAlign() == Left
}

func (a Align) IsHCenter() bool {
	return a.HAlign() == HCenter
}

func (a Align) IsRight() bool {
	return a.HAlign() == Right
}

func (a Align) IsTop() bool {
	return a.VAlign() == Top
}

func (a Align) IsVCenter() bool {
	return a.VAlign() == VCenter
}

func (a Align) IsBottom() bool {
	return a.VAlign() == Bottom
}
