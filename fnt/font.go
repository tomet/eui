package fnt

import (
	"fmt"
	"os"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/tomet/must"

	"github.com/gogpu/gg/text"
)

type Face = text.Face

// Definiert eine Schrift-Familie + Schriftgröße + Flags ([Bold], [Italic], [Underline]).
type Font struct {
	name    string
	sdlFont *ttf.Font
	family  *Family
	ptSize  float64
	style   Style
}

func (f *Font) Name() string {
	return f.name
}

func (f *Font) Style() Style {
	return f.style
}

func (f *Font) PtSize() float64 {
	return f.ptSize
}

func (f *Font) Family() *Family {
	return f.family
}

func (f *Font) Height() int {
	return int(f.SDLFont().Height())
}

// Distanz von Baseline bis zum oberen Ende eines Großbuchstaben.
func (f *Font) Ascent() int {
	return int(f.SDLFont().Ascent())
}

// Distanz von Basline bis zum unteren Ende z.B. des Buchstaben "g".
//
// Das ist immer ein positiver Wert (im Gegensatz zu SDL3, welches immer negative Werte liefert!).
func (f *Font) Descent() int {
	// SDLFont().Descent() liefert immer einen negativen Wert!
	return int(-f.SDLFont().Descent())
}

// Der Abstand von einer Baseline zur Baseline in der nächsten Zeile.
func (f *Font) LineSkip() int {
	return int(f.SDLFont().LineSkip())
}

func (f *Font) MeasureLineWidth(line string) int {
	w, _ := f.MeasureLine(line)
	return w
}

func (f *Font) MeasureLine(line string) (w, h int) {
	if line == "" {
		return 0, 0
	}
	intW, intH, err := f.SDLFont().StringSize(line)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Vermessen des Textes fehlgeschlagen: %s\n", err)
	}
	return int(intW), int(intH)
}

func (f *Font) MeasureLines(lines []string) (w, h int) {
	switch len(lines) {
	case 0:
		return 0.0, 0.0
	case 1:
		return f.MeasureLine(lines[0])
	default:
		h = f.Ascent() + ((len(lines) - 1) * f.LineSkip()) + f.Descent()
		w = 0.0
		for _, line := range lines {
			w = max(w, f.MeasureLineWidth(line))
		}
		return w, h
	}
}

func (f *Font) SDLFont() *ttf.Font {
	if f.sdlFont == nil {
		stream := must.Succeed2(sdl.IOFromBytes(f.family.styles[f.style]))
		f.sdlFont = must.Succeed2(ttf.OpenFontIO(stream, true, float32(f.ptSize)))
	}
	return f.sdlFont
}
