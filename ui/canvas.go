package ui

import (
	"math"

	"github.com/gogpu/gg"

	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/fnt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/utl"
)

type clip struct {
	ctx  *gg.Context
	area geo.Area
}

type Canvas struct {
	ctx        *gg.Context
	font       *fnt.Font
	printColor clr.Color
	align      geo.Align
}

// Erzeugt ein neues, leeres [Canvas] mit der angegeben Größe.
//
// Alle Farben sind auf [theme.Fg] gesetzt, der Font ist [theme.Font],
// die Linienbreite ist 1.0 und die Ausrichtung ist [geo.CenterLeft].
func NewCanvas(ctx *gg.Context) *Canvas {
	ctx.SetAntiAlias(true)
	ctx.ClearWithColor(gg.RGBA{A: 1.0})

	// TODO: gg.Context.ClipRect() funktioniert im normalen Text-Render
	// Modus nicht -> Text wird NICHT geclippt!
	// Desshalb verwende ich hier TextModeVector. Dieser Modus
	// ist aber etwas langsamer und kann vielleicht in späteren Versionen von
	// gg wieder entfernt werden.
	//ctx.SetTextMode(gg.TextModeVector)

	return &Canvas{
		ctx: ctx,
	}
	// return (&Canvas{ctx: ctx}).
	// SetFont(theme.Font).
	// SetPrintColor(theme.White).
	// SetFillColor(theme.White).
	// SetStrokeColor(theme.White).
	// SetStrokeWidth(1.0).
	// SetAlign(geo.TopLeft)
}

func solidBrush(c clr.Color) gg.Brush {
	return gg.Solid(gg.FromColor(c))
}

func textAlign(align geo.Align) gg.Align {
	if align.IsRight() {
		return gg.AlignRight
	}
	if align.IsHCenter() {
		return gg.AlignCenter
	}
	return gg.AlignLeft
}

//--------------------------------------------------------------------------------
// Fill
//--------------------------------------------------------------------------------

func (c *Canvas) FillArea(area geo.Area) *Canvas {
	c.ctx.FillPath(gg.BuildPath().Rect(area.X, area.Y, area.W, area.H).Path())
	return c
}

func (c *Canvas) FillRoundArea(area geo.Area, r float64) *Canvas {
	c.ctx.DrawRoundedRectangle(area.X, area.Y, area.W, area.H, r)
	c.ctx.Fill()
	return c
}

func (c *Canvas) FillPath(path *Path) *Canvas {
	c.ctx.FillPath(path.ggPath)
	return c
}

func (c *Canvas) FillCircle(x, y, r float64) *Canvas {
	c.ctx.FillPath(gg.BuildPath().Circle(x, y, r).Path())
	return c
}

// Zeichnet einen Kreis in der Mitte der `area`.
//
// Der Durchmesser entspricht der Länge der kürzeren Seite.
func (c *Canvas) FillCircleArea(area geo.Area) *Canvas {
	r := geo.Min(area.W, area.H) / 2.0
	return c.FillCircle(area.CenterX(), area.CenterY(), r)
}

//--------------------------------------------------------------------------------
// Stroke
//--------------------------------------------------------------------------------

func (c *Canvas) SetStrokeWidth(width float64) *Canvas {
	c.ctx.SetLineWidth(width)
	return c
}

func (c *Canvas) StrokeWidth() float64 {
	return c.ctx.GetStroke().Width
}

func (c *Canvas) StrokeRoundArea(area geo.Area, r float64) *Canvas {
	c.ctx.DrawRoundedRectangle(area.X, area.Y, area.W, area.H, r)
	c.ctx.Stroke()
	return c
}

func (c *Canvas) StrokePath(path *Path) *Canvas {
	c.ctx.StrokePath(path.ggPath)
	return c
}

func (c *Canvas) StrokeBorders(area geo.Area, borders geo.Sides) *Canvas {
	savedStrokeWidth := c.StrokeWidth()

	c.SetStrokeWidth(borders.Top)
	c.StrokeTop(area)
	c.SetStrokeWidth(borders.Bottom)
	c.StrokeBottom(area)
	c.SetStrokeWidth(borders.Left)
	c.StrokeLeft(area)
	c.SetStrokeWidth(borders.Right)
	c.StrokeRight(area)

	c.SetStrokeWidth(savedStrokeWidth)
	return c
}

func (c *Canvas) StrokeArea(area geo.Area) *Canvas {
	c.ctx.DrawRectangle(area.XYWH())
	c.ctx.Stroke()
	return c
}

func (c *Canvas) StrokeTop(area geo.Area) *Canvas {
	return c.StrokeLine(area.X, area.Y, area.RightX(), area.Y)
}

func (c *Canvas) StrokeBottom(area geo.Area) *Canvas {
	return c.StrokeLine(area.X, area.BottomY(), area.RightX(), area.BottomY())
}

func (c *Canvas) StrokeLeft(area geo.Area) *Canvas {
	return c.StrokeLine(area.X, area.Y, area.Y, area.BottomY())
}

func (c *Canvas) StrokeRight(area geo.Area) *Canvas {
	return c.StrokeLine(area.RightX(), area.Y, area.RightX(), area.BottomY())
}

func (c *Canvas) StrokeLine(x1, y1, x2, y2 float64) *Canvas {
	c.ctx.DrawLine(x1, y1, x2, y2)
	c.ctx.Stroke()
	return c
}

func (c *Canvas) StrokeRoundLine(x1, y1, x2, y2 float64) *Canvas {
	c.ctx.SetLineCap(gg.LineCapRound)
	c.StrokeLine(x1, y1, x2, y2)
	c.ctx.SetLineCap(gg.LineCapButt)
	return c
}

// --------------------------------------------------------------------------------
// Farben
// --------------------------------------------------------------------------------

func (c *Canvas) SetFillColor(color clr.Color) *Canvas {
	c.ctx.SetFillBrush(solidBrush(color))
	return c
}

func (c *Canvas) SetPrintColor(color clr.Color) *Canvas {
	c.printColor = color
	return c
}
func (c *Canvas) SetStrokeColor(color clr.Color) *Canvas {
	c.ctx.SetStrokeBrush(solidBrush(color))
	return c
}

//--------------------------------------------------------------------------------
// Text-Ausgabe
//--------------------------------------------------------------------------------

func (c *Canvas) SetFont(font *fnt.Font) *Canvas {
	c.font = font
	c.ctx.SetFont(font.Face())
	return c
}

// Setzt die Text-Ausrichtung für [Canvas.PrintInsideOf].
func (c *Canvas) SetAlign(align geo.Align) *Canvas {
	c.align = align
	return c
}

func (c *Canvas) PrintAt(x, y float64, fmtOrArg ...any) *Canvas {
	savedBrush := c.ctx.FillBrush()
	c.ctx.SetFillBrush(solidBrush(c.printColor))
	// Top-Left == 0.0, 0.0
	c.drawStringAt(x, y, utl.FmtOrToStr(fmtOrArg))
	c.ctx.SetFillBrush(savedBrush)
	return c
}

func (c *Canvas) PrintLinesInsideOf(area geo.Area, lines []string) *Canvas {
	savedBrush := c.ctx.FillBrush()
	c.ctx.SetFillBrush(solidBrush(c.printColor))

	c.ctx.SetFont(c.font.Face())

	txtW, txtH := c.font.MeasureLines(lines)

	x := area.X + math.Round(c.align.HAnchor().CalcOffset(area.W, txtW))
	y := area.Y + math.Round(c.align.VAnchor().CalcOffset(area.H, txtH))

	for _, line := range lines {
		lineW := c.font.MeasureLineWidth(line)
		lineX := x + math.Round(c.align.HAnchor().CalcOffset(txtW, lineW))
		c.drawStringAt(lineX, y, line)
		y += c.font.Ascent() + c.font.Descent() + c.font.LineGap()
	}

	c.ctx.SetFillBrush(savedBrush)

	return c
}

func (c *Canvas) PrintInsideOf(area geo.Area, fmtOrArg ...any) *Canvas {
	savedBrush := c.ctx.FillBrush()
	c.ctx.SetFillBrush(solidBrush(c.printColor))

	txt := utl.FmtOrToStr(fmtOrArg)

	c.ctx.SetFont(c.font.Face())

	txtW := c.font.MeasureLineWidth(txt)
	txtH := c.font.Ascent() + c.font.Descent()

	x := area.X + math.Round(c.align.HAnchor().CalcOffset(area.W, txtW))
	y := area.Y + math.Ceil(c.align.VAnchor().CalcOffset(area.H, txtH))

	c.drawStringAt(x, y, txt)

	c.ctx.SetFillBrush(savedBrush)

	return c
}

func (c *Canvas) drawStringAt(x, y float64, s string) {
	y += c.font.Ascent()
	c.ctx.DrawString(s, x, y)
}

func calcAnchorPosAndAlignValue(pos, size float64, anchor geo.Anchor) (anchorPos, alignValue float64) {
	switch anchor {
	case geo.Start:
		return pos, 0.0
	case geo.Middle:
		return pos + size/2.0, 0.5
	default: // geo.End
		return pos + size, 1.0
	}
}

//--------------------------------------------------------------------------------
// Image
//--------------------------------------------------------------------------------

func (c *Canvas) DrawImageAt(x, y float64, img *Image) *Canvas {
	c.ctx.DrawImage(img.imageBuf, x, y)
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
	c.ctx.Push()
	c.ctx.ClipRect(clipArea.XYWH())
	return c
}

func (c *Canvas) PopClip() *Canvas {
	c.ctx.Pop()
	return c
}
