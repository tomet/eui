package fnt

import "github.com/hajimehoshi/ebiten/v2/text/v2"

// Definiert eine Schrift-Familie + Schriftgröße + Flags ([Bold], [Italic], [Underline]).
//
// Ein Font ist immutable (er enthält gecachte Informationen). Um z.B. die größe zu Ändern, muß eine neuer Font erzeugt werden.
// Dazu gibt es Helper-Funktionen: [Font.WithSize], [Font.WithBold], ...
type Font struct {
	family      *Family
	size        float64
	flags       FontFlag
	lineSpacing float64

	face    *text.GoTextFace // Cache
	metrics *text.Metrics    // Cache
}

func NewFont(family *Family, size float64, flags ...FontFlag) *Font {
	return &Font{
		family:      family,
		size:        size,
		flags:       joinFontFlags(flags),
		lineSpacing: size * 1.2,
	}
}

func (f *Font) cloneWithoutCache() *Font {
	f2 := *f
	// die gecachten Felder nicht mitkopieren!
	f2.face = nil
	f2.metrics = nil
	return &f2
}

func (f *Font) cloneWithCache() *Font {
	return &(*f)
}

func (f *Font) IsBold() bool {
	return f.flags.IsBold()
}

func (f *Font) IsItalic() bool {
	return f.flags.IsItalic()
}

func (f *Font) IsUnderline() bool {
	return f.flags.IsUnderline()
}

func (f *Font) Size() float64 {
	return f.size
}

func (f *Font) LineSpacing() float64 {
	return f.lineSpacing
}


// Distanz von Baseline bis zum oberen Ende eines Großbuchstaben.
func (f *Font) Ascent() float64 {
	return float64(f.getMetrics().HAscent)
}

// Distanz von Basline bis zum unteren Ende z.B. des Buchstaben "g".
func (f *Font) Descent() float64 {
	return float64(f.getMetrics().HDescent)
}

// Ist Ascent+Descent.
//
// Das ist die maximale sichtbare Höhe eines einzeiligen Textes.
//
// Die Zeilenhöhe wäre dann Height() + LineGap() (siehe [Bar.LineHeight]).
func (f *Font) Height() float64 {
	m := f.getMetrics()
	return float64(m.HAscent + m.HDescent)
}

func (f *Font) LineGap() float64 {
	return float64(f.getMetrics().HLineGap)
}

// Ist Height() + LineGap()
func (f *Font) LineHeight() float64 {
	return f.Height() + f.LineGap()
}

func (f *Font) WithBold(bold bool) *Font {
	f2 := f.cloneWithoutCache()
	f2.flags.Enable(Bold, bold)
	return f2
}

func (f *Font) WithItalic(italic bool) *Font {
	f2 := f.cloneWithoutCache()
	f2.flags.Enable(Italic, italic)
	return f2
}

func (f *Font) WithUnderline(underline bool) *Font {
	f2 := f.cloneWithCache()
	f2.flags.Enable(Underline, underline)
	return f2
}

func (f *Font) WithFlags(flags FontFlag) *Font {
	f2 := f.cloneWithoutCache()
	f2.flags = flags
	return f2
}

func (f *Font) WithSize(size float64) *Font {
	f2 := f.cloneWithoutCache()
	f2.size = size
	return f2
}

func (f *Font) WithLineSpacing(size float64) *Font {
	// hier können die gecachten Werte mit kopiert werden,
	// da das LineSpaceing keine Eigenschaft der Schriftart
	// ist, sondern nur beim Rendern berücksichtigt wird!
	f2 := f.cloneWithCache()
	f2.lineSpacing = size
	return f2
}

func (f *Font) MeasureLineWidth(oneLine string) float64 {
	return text.Advance(oneLine, f.GoTextFace())
}

func (f *Font) MeasureText(s string) (w, h float64) {
	return text.Measure(s, f.GoTextFace(), f.lineSpacing)
}

func (f *Font) getMetrics() *text.Metrics {
	if f.metrics == nil {
		m := f.GoTextFace().Metrics()
		f.metrics = &m
	}
	return f.metrics
}

func (f *Font) GoTextFace() *text.GoTextFace {
	if f.face == nil {
		var source *text.GoTextFaceSource

		switch {
		case f.IsBold() && f.IsItalic():
			source = f.family.boldItalic
		case f.IsBold():
			source = f.family.bold
		case f.IsItalic():
			source = f.family.italic
		default:
			source = f.family.normal
		}

		f.face = &text.GoTextFace{
			Source: source,
			Size:   float64(f.size),
		}
	}

	return f.face
}
