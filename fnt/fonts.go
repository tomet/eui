package fnt

import (
	"log"

	_ "embed"

	"github.com/gogpu/gg/text"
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
	DejaVuSans     = newFamily("DejaVuSans", dejaVuSans, dejaVuSansBold, dejaVuSansItalic, dejaVuSansBoldItalic)
	DejaVuSansMono = newFamily("DejaVuSansMono", dejaVuSansMono, dejaVuSansMonoBold, dejaVuSansMonoItalic, dejaVuSansMonoBoldItalic)
)

func newFamily(name string, normal, bold, italic, boldItalic []byte) *Family {
	return &Family{
		name:       name,
		normal:     loadFontSource(normal),
		bold:       loadFontSource(bold),
		italic:     loadFontSource(italic),
		boldItalic: loadFontSource(boldItalic),
	}
}

func loadFontSource(data []byte) *text.FontSource {
	src, err := text.NewFontSource(data)
	if err != nil {
		log.Fatal(err)
	}
	return src
}
