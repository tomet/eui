package ui

import (
	"strings"

	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/fnt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/theme"
	"github.com/tomet/eui/utl"
)

// Ein Label kann ein ein- oder mehrzeiliger Text sein.
//
// Der Text wird NICHT automatisch umgebrochen! Um mehrere
// Zeilen zu erzeugen muß der Text NewLine-Zeichen enthalten.
type Label struct {
	area geo.Area

	w int
	h int

	lines []string
	font  *fnt.Font
	align geo.Align
	fg    clr.Color
	bg    clr.Color
}

func NewLabel(text string) *Label {
	return &Label{
		lines: strings.Split(text, "\n"),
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
// Default ist [github.com/tomet/eui/geo.CenterLeft].
func (l *Label) SetAlign(align geo.Align) *Label {
	l.align = align
	return l
}

func (l *Label) SetText(fmtOrArg ...any) *Label {
	l.lines = strings.Split(utl.FmtOrToStr(fmtOrArg), "\n")
	return l
}

// Die Textfarbe des Labels.
//
// Default ist [github.com/tomet/eui/theme.White].
func (l *Label) SetFg(fgColor clr.Color) *Label {
	l.fg = fgColor
	return l
}

// Die Hintergrundfarbe des Labels.
//
// Default ist [github.com/tomet/eui/clr.NoColor].
func (l *Label) SetBg(bgColor clr.Color) *Label {
	l.bg = bgColor
	return l
}

// Die Schrift des Labels.
//
// Default ist [github.com/tomet/eui/theme.Font].
func (l *Label) SetFont(font *fnt.Font) *Label {
	l.font = font
	return l
}

// Setzt die exakte Breite oder eine Gewichtung.
//
// Default ist [Fit].
func (l *Label) SetWidth(sizeOrWeight int) *Label {
	l.w = sizeOrWeight
	return l
}

// Setzt die exakte Höhe oder eine Gewichtung.
//
// Default ist [github.com/tomet/theme.RowHeight].
//
// Es ist auch [Fit] möglich, um das Label genau so
// hoch wie den (ggf. mehrzeiligen) Text zu machen.
func (l *Label) SetHeight(sizeOrWeight int) *Label {
	l.h = sizeOrWeight
	return l
}

//--------------------------------------------------------------------------------
// Widget interface
//--------------------------------------------------------------------------------

func (l *Label) HandleEvent(event evt.Event) {
}

func (l *Label) PreferredSize() (w, h int) {
	w = l.w
	h = l.h

	if l.w == Fit || l.h == Fit {
		textW, textH := l.font.MeasureLines(l.lines)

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
		PrintLinesInsideOf(area, l.lines)
}
