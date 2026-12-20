package fnt

type Style int

const (
	Normal Style = 0
	Bold   Style = 1 << iota
	Italic
)

func (s Style) Name() string {
	if s.IsBold() {
		if s.IsItalic() {
			return "BoldItalic"
		}
		return "Bold"
	} else if s.IsItalic() {
		return "Italic"
	}
	return ""
}

func (s Style) Add(addStyle Style) Style {
	return s | addStyle
}

func (s Style) Remove(removeStyle Style) Style {
	return s &^ removeStyle
}

func (s Style) IsBold() bool {
	return (s & Bold) == Bold
}

func (s Style) IsItalic() bool {
	return (s & Italic) == Italic
}

func (s Style) IsNormal() bool {
	return s == 0
}
