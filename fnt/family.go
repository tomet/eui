package fnt

import "github.com/gogpu/gg/text"

type Family struct {
	name       string
	normal     *text.FontSource
	italic     *text.FontSource
	bold       *text.FontSource
	boldItalic *text.FontSource
}

func (f *Family) Name() string {
	return f.name
}

func (f *Family) OfSize(ptSize float64) *Font {
	return &Font{
		family: f,
		size:   ptSize,
	}
}
