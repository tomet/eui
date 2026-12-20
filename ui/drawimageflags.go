package ui

// Flags für [Canvas.DrawImageInsideOfWithFlags].
type DrawImageFlags int

const (
	// ein zu großes Image verkleinern
	ShrinkToFit DrawImageFlags = 1 << iota
	// in zu kleines Image vergrößern
	GrowToFit
	// Seitenverhältnisse beibehalten
	KeepAspectRatio
)

func (f DrawImageFlags) IsSet(flags DrawImageFlags) bool {
	return (f & flags) == flags
}

func (f *DrawImageFlags) Set(flag DrawImageFlags) {
	*f |= flag
}

func (f *DrawImageFlags) Unset(flag DrawImageFlags) {
	*f &^= flag
}

func (f *DrawImageFlags) SetEnabled(flag DrawImageFlags, enabled bool) {
	if enabled {
		f.Set(flag)
	} else {
		f.Unset(flag)
	}
}

func (f DrawImageFlags) IsShrinkToFit() bool {
	return f.IsSet(ShrinkToFit)
}

func (f DrawImageFlags) IsGrowToFit() bool {
	return f.IsSet(GrowToFit)
}

func (f DrawImageFlags) IsKeepAspectRatio() bool {
	return f.IsSet(KeepAspectRatio)
}
