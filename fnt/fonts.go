package fnt

import (
	_ "embed"
)

//go:embed DejaVuSans.ttf
var dejaVuSans []byte

//go:embed DejaVuSans-Bold.ttf
var dejaVuSansBold []byte

//go:embed DejaVuSans-Oblique.ttf
var dejaVuSansItalic []byte

//go:embed DejaVuSans-BoldOblique.ttf
var dejaVuSansBoldItalic []byte

//go:embed DejaVuSansMono.ttf
var dejaVuSansMono []byte

//go:embed DejaVuSansMono-Bold.ttf
var dejaVuSansMonoBold []byte

//go:embed DejaVuSansMono-Oblique.ttf
var dejaVuSansMonoItalic []byte

//go:embed DejaVuSansMono-BoldOblique.ttf
var dejaVuSansMonoBoldItalic []byte

var (
	DejaVuSans = &Family{
		name: "DejaVuSans",
		styles: map[Style][]byte{
			Normal:        dejaVuSans,
			Bold:          dejaVuSansBold,
			Italic:        dejaVuSansItalic,
			Bold | Italic: dejaVuSansBoldItalic,
		},
	}

	DejaVuSansMono = &Family{
		name: "DejaVuSansMono",
		styles: map[Style][]byte{
			Normal:        dejaVuSansMono,
			Bold:          dejaVuSansMonoBold,
			Italic:        dejaVuSansMonoItalic,
			Bold | Italic: dejaVuSansMonoBoldItalic,
		},
	}
)
