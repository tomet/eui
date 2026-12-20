package fnt

import (
	"fmt"
)

var (
	fontcache = map[string]*Font{}
)

func generateFontName(family *Family, style Style, ptSize float64) string {
	if style.IsNormal() {
		return fmt.Sprintf("%s-%.f", family.Name(), ptSize)
	}
	return fmt.Sprintf("%s-%s-%.f", family.Name(), style.Name(), ptSize)
}

func getOrCreateFont(family *Family, style Style, ptSize float64) *Font {
	fontName := generateFontName(family, style, ptSize)

	if font, found := fontcache[fontName]; found {
		return font
	}

	font := &Font{
		name:   fontName,
		family: family,
		style:  style,
		ptSize: ptSize,
	}

	fontcache[fontName] = font

	return font
}
