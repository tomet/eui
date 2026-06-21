package fnt

import (
	"bytes"
	"log"

	_ "embed"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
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
	DejaVuSans     = newFamily(dejaVuSans, dejaVuSansBold, dejaVuSansItalic, dejaVuSansBoldItalic)
	DejaVuSansMono = newFamily(dejaVuSansMono, dejaVuSansMonoBold, dejaVuSansMonoItalic, dejaVuSansMonoBoldItalic)
)

func newFamily(normal, bold, italic, boldItalic []byte) *Family {
	return &Family{
		normal:      loadFace(normal),
		bold:        loadFace(bold),
		italic:      loadFace(italic),
		boldItalic:  loadFace(boldItalic),
	}

}

func loadFace(data []byte) *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(dejaVuSans))
	if err != nil {
		log.Fatal(err)
	}
	return src
}
