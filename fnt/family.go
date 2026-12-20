package fnt

type Family struct {
	name   string
	styles map[Style][]byte
}

func (f *Family) Name() string {
	return f.name
}

func (f *Family) GetFont(ptSize float64, styles ...Style) *Font {
	var style Style
	
	for _, addStyle := range styles {
		style = style.Add(addStyle)
	}
	
	return getOrCreateFont(f, style, ptSize)
}

