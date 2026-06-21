package fnt

type FontFlag uint32

const (
	Normal = FontFlag(0)
	Bold   = FontFlag(1 << iota)
	Italic
	Underline
)

func (f FontFlag) IsItalic() bool {
	return (f & Italic) == Italic
}

func (f FontFlag) IsBold() bool {
	return (f & Bold) == Bold
}

func (f FontFlag) IsUnderline() bool {
	return (f & Underline) == Underline
}

func (f FontFlag) IsSet(flag FontFlag) bool {
	return (f & flag) == flag
}

func (f *FontFlag) Enable(flag FontFlag, enable bool) {
	if enable {
		*f |= flag
	} else {
		*f &^= flag
	}
}

func joinFontFlags(flags []FontFlag) FontFlag {
	var joined FontFlag
	for _, flag := range flags {
		joined |= flag
	}
	return joined
}
