package ui

import (
	"github.com/tomet/buttons/clr"
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/fnt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/theme"
	"github.com/tomet/buttons/utl"
)

// Ein Label kann ein ein- oder mehrzeiliger Text sein.
//
// Der Text wird NICHT automatisch umgebrochen! Um mehrere
// Zeilen zu erzeugen muß der Text NewLine-Zeichen enthalten.
type Label struct {
	area geo.Area

	w float64
	h float64

	text  string
	font  *fnt.Font
	align geo.Align
	fg    clr.Color
	bg    clr.Color
}

func NewLabel(text string) *Label {
	return &Label{
		text:  text,
		align: geo.CenterLeft,
		w:     Fit,
		h:     theme.RowHeight,
		fg:    theme.White,
		bg:    clr.NoColor,
		font:  theme.Font,
	}
}

//--------------------------------------------------------------------------------
// Einstellungen
//--------------------------------------------------------------------------------

// Die Ausrichtung des Textes.
//
// Default ist [github.com/tomet/buttons/geo.CenterLeft].
func (l *Label) SetAlign(align geo.Align) *Label {
	l.align = align
	return l
}

func (l *Label) SetText(fmtOrArg ...any) *Label {
	l.text = utl.FmtOrToStr(fmtOrArg)
	return l
}

// Die Textfarbe des Labels.
//
// Default ist [github.com/tomet/buttons/theme.White].
func (l *Label) SetFg(fgColor clr.Color) *Label {
	l.fg = fgColor
	return l
}

// Die Hintergrundfarbe des Labels.
//
// Default ist [github.com/tomet/buttons/clr.NoColor].
func (l *Label) SetBg(bgColor clr.Color) *Label {
	l.bg = bgColor
	return l
}

// Die Schrift des Labels.
//
// Default ist [github.com/tomet/buttons/theme.Font].
func (l *Label) SetFont(font *fnt.Font) *Label {
	l.font = font
	return l
}

// Setzt die exakte Breite oder eine Gewichtung.
//
// Default ist [Fit].
func (l *Label) SetWidth(sizeOrWeight float64) *Label {
	l.w = sizeOrWeight
	return l
}

// Setzt die exakte Höhe oder eine Gewichtung.
//
// Default ist [github.com/tomet/theme.RowHeight].
//
// Es ist auch [Fit] möglich, um das Label genau so
// hoch wie den (ggf. mehrzeiligen) Text zu machen.
func (l *Label) SetHeight(sizeOrWeight float64) *Label {
	l.h = sizeOrWeight
	return l
}

//--------------------------------------------------------------------------------
// Widget interface
//--------------------------------------------------------------------------------

func (l *Label) HandleEvent(event evt.Event) {
}

func (l *Label) PreferredSize() (w, h float64) {
	w = l.w
	h = l.h

	if l.w == Fit || l.h == Fit {
		textW, textH := l.font.MeasureText(l.text)

		if l.w == Fit {
			w = textW
		}

		if l.h == Fit {
			h = textH
		}
	}

	return w, h
}

func (l *Label) Draw(c *Canvas, area geo.Area) {
	l.area = area

	if l.bg.IsVisible() {
		c.SetFillColor(l.bg).
			FillArea(area)
	}

	c.SetPrintColor(l.fg).
		SetFont(l.font).
		SetAlign(l.align).
		PrintInsideOf(area, l.text)
}
