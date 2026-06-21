package fnt

import "github.com/hajimehoshi/ebiten/v2/text/v2"

type Family struct {
	normal     *text.GoTextFaceSource
	italic     *text.GoTextFaceSource
	bold       *text.GoTextFaceSource
	boldItalic *text.GoTextFaceSource
}

