package fnt

import (
	"fmt"

	"github.com/tomet/eui/utl"

	"github.com/gogpu/gg/text"
)

type Face = text.Face

// Definiert eine Schrift-Familie + Schriftgröße + Flags ([Bold], [Italic], [Underline]).
type Font struct {
	family    *Family
	size      float64
	bold      bool
	italic    bool
	underline bool
}

func (f *Font) clone() *Font {
	f2 := *f
	return &f2
}

func (f *Font) WithBold(bold bool) *Font {
	f2 := f.clone()
	f2.bold = bold
	return f2
}

func (f *Font) WithItalic(italic bool) *Font {
	f2 := f.clone()
	f2.italic = italic
	return f2
}

func (f *Font) WithUnderline(underline bool) *Font {
	f2 := f.clone()
	f2.underline = underline
	return f2
}

func (f *Font) WithSize(pixels float64) *Font {
	f2 := f.clone()
	f2.size = pixels
	return f2
}

func (f *Font) WithFamily(family *Family) *Font {
	f.family = family
	return f
}

func (f *Font) IsBold() bool {
	return f.bold
}

func (f *Font) IsItalic() bool {
	return f.italic
}

func (f *Font) IsUnderline() bool {
	return f.underline
}

func (f *Font) Size() float64 {
	return f.size
}

func (f *Font) Family() *Family {
	return f.family
}

// Distanz von Baseline bis zum oberen Ende eines Großbuchstaben.
func (f *Font) Ascent() float64 {
	return f.metrics().Ascent
}

// Distanz von Basline bis zum unteren Ende z.B. des Buchstaben "g".
func (f *Font) Descent() float64 {
	return f.metrics().Descent
}

// Der Abstand zwischen den Zeilen.
func (f *Font) LineGap() float64 {
	return f.metrics().LineGap
}

func (f *Font) MeasureLineWidth(line string) float64 {
	return f.Face().Advance(line)
}

func (f *Font) MeasureLine(line string) (w, h float64) {
	if line == "" {
		return 0.0, 0.0
	}
	return f.MeasureLineWidth(line), f.Ascent() + f.Descent()
}

func (f *Font) MeasureLines(lines []string) (w, h float64) {
	switch len(lines) {
	case 0:
		return 0.0, 0.0
	case 1:
		return f.MeasureLine(lines[0])
	default:
		h = float64(len(lines))*(f.Ascent()+f.Descent()) + float64(len(lines)-1)*f.LineGap()
		w = 0.0
		for _, line := range lines {
			w = utl.Max(w, f.MeasureLineWidth(line))
		}
		return w, h
	}
}

//--------------------------------------------------------------------------------
// Private
//--------------------------------------------------------------------------------

func (f *Font) faceName() string {
	style := ""
	if f.italic {
		if f.bold {
			style = "-BI"
		} else {
			style = "-I"
		}
	} else if f.bold {
		style = "-B"
	}
	return fmt.Sprintf("%s%s-%.2f", f.family.name, style, f.size)
}

func (f *Font) metrics() text.Metrics {
	return f.Face().Metrics()
}

func (f *Font) Face() Face {
	faceName := f.faceName()

	if face, found := faceCache[faceName]; found {
		return face
	}

	source := f.family.normal

	if f.bold {
		if f.italic {
			source = f.family.boldItalic
		} else {
			source = f.family.bold
		}
	} else if f.italic {
		source = f.family.italic
	}
	
	// Pixel in Points umwandeln
	face := source.Face(f.size * (96.0 / 72.0))

	faceCache[faceName] = face

	return face
}
