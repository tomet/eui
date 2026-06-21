package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/tomet/buttons/clr"
	"github.com/tomet/buttons/fnt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/utl"
	"github.com/tomet/buttons/theme"
)

type Canvas struct {
	imagesStack []*ebiten.Image
	fillColor   clr.Color

	strokeColor clr.Color
	strokeWidth float64

	font       *fnt.Font
	printColor clr.Color
	align      geo.Align
}

func newCanvasWithDefaults() *Canvas {
	return &Canvas{
		fillColor:   theme.White,
		printColor:  theme.White,
		strokeColor: theme.White,
		strokeWidth: 1.0,
		font:        theme.Font,
		align:       geo.CenterLeft,
	}
}

// Erzeugt ein neues, leeres [Canvas] mit der angegeben Größe.
//
// Alle Farben sind auf [theme.Fg] gesetzt, der Font ist [theme.Font],
// die Linienbreite ist 1.0 und die Ausrichtung ist [geo.CenterLeft].
func NewCanvas(w, h float64) *Canvas {
	c := newCanvasWithDefaults()
	c.imagesStack = []*ebiten.Image{ebiten.NewImage(int(w), int(h))}
	return c
}

// Liefert das [Image] des Canvas.
func (c *Canvas) Image() *Image {
	return &Image{image: c.topImage()}
}

//--------------------------------------------------------------------------------
// Fill
//--------------------------------------------------------------------------------

func (c *Canvas) FillArea(area geo.Area) *Canvas {
	vector.FillRect(
		c.topImage(),
		float32(area.X),
		float32(area.Y),
		float32(area.W),
		float32(area.H),
		c.fillColor,
		false, // Anti-Alias
	)
	return c
}

func (c *Canvas) FillRoundArea(area geo.Area, r float64) *Canvas {
	drawOpts := newDrawOpts().
		setAntiAlias(true).
		setColor(c.fillColor)
	vector.FillPath(c.topImage(), roundRect(area, r), nil, &drawOpts.pathOpts)
	return c
}

//--------------------------------------------------------------------------------
// Stroke
//--------------------------------------------------------------------------------

func (c *Canvas) SetStrokeWidth(width float64) *Canvas {
	c.strokeWidth = width
	return c
}

func (c *Canvas) StrokeRoundArea(area geo.Area, r float64) *Canvas {
	drawOpts := newDrawOpts().
		setStrokeWidth(c.strokeWidth).
		setColor(c.strokeColor).
		setAntiAlias(true)
	area.W -= c.strokeWidth
	area.H -= c.strokeWidth
	vector.StrokePath(c.topImage(), roundRect(area, r), &drawOpts.strokeOpts, &drawOpts.pathOpts)
	return c
}

func (c *Canvas) StrokeArea(area geo.Area) *Canvas {
	area.W -= c.strokeWidth
	area.H -= c.strokeWidth
	vector.StrokeRect(
		c.topImage(),
		float32(area.X),
		float32(area.Y),
		float32(area.W),
		float32(area.H),
		float32(c.strokeWidth),
		c.strokeColor,
		false, // AntiAlias
	)
	return c
}

func (c *Canvas) StrokeTop(area geo.Area) *Canvas {
	return c.StrokeLine(area.X, area.Y, area.X2(), area.Y)
}

func (c *Canvas) StrokeBottom(area geo.Area) *Canvas {
	y2 := area.Y2() - c.strokeWidth
	return c.StrokeLine(area.X, y2, area.X2(), y2)
}

func (c *Canvas) StrokeLeft(area geo.Area) *Canvas {
	return c.StrokeLine(area.X, area.Y, area.Y, area.Y2())
}

func (c *Canvas) StrokeRight(area geo.Area) *Canvas {
	x2 := area.X2() - c.strokeWidth
	return c.StrokeLine(x2, area.Y, x2, area.Y2())
}

func (c *Canvas) StrokeLine(x1, y1, x2, y2 float64) *Canvas {
	antiAlias := true
	if x1 == x2 || y1 == y2 {
		// bei horizontalen oder vertikalen Linen ist kein
		// Anti-Alias notwendig
		antiAlias = false
	}
	vector.StrokeLine(
		c.topImage(),
		float32(x1),
		float32(y1),
		float32(x2),
		float32(y2),
		float32(c.strokeWidth),
		c.strokeColor,
		antiAlias,
	)
	return c
}

func (c *Canvas) StrokeRoundLine(x1, y1, x2, y2 float64) *Canvas {
	var path vector.Path

	path.MoveTo(float32(x1), float32(y1))
	path.LineTo(float32(x2), float32(y2))

	drawOpts := newDrawOpts().
		setStrokeWidth(c.strokeWidth).
		setColor(c.strokeColor).
		setAntiAlias(true).
		setRoundLineEnds(true)

	vector.StrokePath(c.topImage(), &path, &drawOpts.strokeOpts, &drawOpts.pathOpts)
	return c
}

// --------------------------------------------------------------------------------
// Farben
// --------------------------------------------------------------------------------

func (c *Canvas) SetFillColor(color clr.Color) *Canvas {
	c.fillColor = color
	return c
}

func (c *Canvas) SetPrintColor(color clr.Color) *Canvas {
	c.printColor = color
	return c
}
func (c *Canvas) SetStrokeColor(color clr.Color) *Canvas {
	c.strokeColor = color
	return c
}

//--------------------------------------------------------------------------------
// Text-Ausgabe
//--------------------------------------------------------------------------------

func (c *Canvas) SetFont(font *fnt.Font) *Canvas {
	c.font = font
	return c
}

// Setzt die Text-Ausrichtung für [Canvas.PrintInsideOf].
func (c *Canvas) SetAlign(align geo.Align) *Canvas {
	c.align = align
	return c
}

func (c *Canvas) PrintAt(x, y float64, fmtOrArg ...any) *Canvas {
	drawOpts := newDrawOpts().
		setColor(c.printColor).
		setLineSpacing(c.font.LineSpacing()).
		at(x, y)
	text.Draw(c.topImage(), utl.FmtOrToStr(fmtOrArg), c.font.GoTextFace(), &drawOpts.textOpts)
	return c
}

func (c *Canvas) PrintInsideOf(area geo.Area, fmtOrArg ...any) *Canvas {
	drawOpts := newDrawOpts().
		setColor(c.printColor).
		setLineSpacing(c.font.LineSpacing()).
		alignInside(c.align, area)
	text.Draw(c.topImage(), utl.FmtOrToStr(fmtOrArg), c.font.GoTextFace(), &drawOpts.textOpts)
	return c
}

//--------------------------------------------------------------------------------
// Image
//--------------------------------------------------------------------------------

func (c *Canvas) DrawImageAt(x, y float64, img *Image) *Canvas {
	drawOpts := newDrawOpts().at(x, y)
	c.topImage().DrawImage(img.image, drawOpts.imageOpts())
	return c
}

//--------------------------------------------------------------------------------
// Image-Stack (Clipping)
//--------------------------------------------------------------------------------

// Clippt alle künftigen Zeichenoperation auf diesen Bereich.
//
// Alles außerhalb dieses Bereichs wird NICHT gezeichnet!
//
// Mit [Canvas.PopClip] kann das Clipping wieder aufgehoben werden.
//
// Mehrere Clips können verschachtelt werden.
func (c *Canvas) PushClip(clipArea geo.Area) *Canvas {
	clipImg := c.topImage().SubImage(clipArea.ToRectangle()).(*ebiten.Image)
	c.imagesStack = append(c.imagesStack, clipImg)
	return c
}

func (c *Canvas) PopClip() *Canvas {
	if len(c.imagesStack) > 1 {
		c.imagesStack = c.imagesStack[:len(c.imagesStack)-1]
	}
	return c
}

func (c *Canvas) topImage() *ebiten.Image {
	return c.imagesStack[len(c.imagesStack)-1]
}
