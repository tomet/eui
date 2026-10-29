package ui

import (
	"math"

	"github.com/gogpu/gg"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gpucontext"

	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/fnt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/utl"
)

type Canvas struct {
	ggCanvas  *ggcanvas.Canvas
	ggContext *gg.Context

	clips []geo.Area

	font       *fnt.Font
	printColor clr.Color
	align      geo.Align
}

func newCanvas(deviceProvider gpucontext.DeviceProvider, w, h int) *Canvas {
	return &Canvas{
		ggCanvas: ggcanvas.MustNew(deviceProvider, w, h),
		clips: []geo.Area{
			geo.AreaOfSize(float64(w), float64(h)),
		},
	}
}

func (c *Canvas) resize(w, h int) {
	if c.ggCanvas != nil {
		if err := c.ggCanvas.Resize(w, h); err != nil {
			panic(err)
		}
	}
}

func (c *Canvas) drawAndRender(renderTarget ggcanvas.RenderTarget, drawFunc func()) {
	c.ggCanvas.Draw(func(ggCtx *gg.Context) {
		c.ggContext = ggCtx
		ggCtx.Clear()
		ggCtx.SetAntiAlias(true)
		ggCtx.SetTextMode(gg.TextModeGlyphMask)
		drawFunc()
	})
	if err := c.ggCanvas.Render(renderTarget); err != nil {
		panic(err)
	}
}

//--------------------------------------------------------------------------------
// Fill
//--------------------------------------------------------------------------------

func (c *Canvas) FillArea(area geo.Area) *Canvas {
	c.ggContext.FillPath(gg.BuildPath().Rect(area.X, area.Y, area.W, area.H).Path())
	return c
}

func (c *Canvas) FillRoundArea(area geo.Area, r float64) *Canvas {
	c.ggContext.DrawRoundedRectangle(area.X, area.Y, area.W, area.H, r)
	c.ggContext.Fill()
	return c
}

func (c *Canvas) FillPath(path *Path) *Canvas {
	c.ggContext.FillPath(path.ggPath)
	return c
}

func (c *Canvas) FillCircle(x, y, r float64) *Canvas {
	c.ggContext.FillPath(gg.BuildPath().Circle(x, y, r).Path())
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
	c.ggContext.SetLineWidth(width)
	return c
}

func (c *Canvas) StrokeWidth() float64 {
	return c.ggContext.GetStroke().Width
}

func (c *Canvas) StrokeRoundArea(area geo.Area, r float64) *Canvas {
	c.ggContext.DrawRoundedRectangle(area.X, area.Y, area.W, area.H, r)
	c.ggContext.Stroke()
	return c
}

func (c *Canvas) StrokePath(path *Path) *Canvas {
	c.ggContext.StrokePath(path.ggPath)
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
	c.ggContext.DrawRectangle(area.XYWH())
	c.ggContext.Stroke()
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
	c.ggContext.DrawLine(x1, y1, x2, y2)
	c.ggContext.Stroke()
	return c
}

func (c *Canvas) StrokeRoundLine(x1, y1, x2, y2 float64) *Canvas {
	c.ggContext.SetLineCap(gg.LineCapRound)
	c.StrokeLine(x1, y1, x2, y2)
	c.ggContext.SetLineCap(gg.LineCapButt)
	return c
}

// --------------------------------------------------------------------------------
// Farben
// --------------------------------------------------------------------------------

func (c *Canvas) SetFillColor(color clr.Color) *Canvas {
	c.ggContext.SetFillBrush(solidBrush(color))
	return c
}

func (c *Canvas) SetPrintColor(color clr.Color) *Canvas {
	c.printColor = color
	return c
}
func (c *Canvas) SetStrokeColor(color clr.Color) *Canvas {
	c.ggContext.SetStrokeBrush(solidBrush(color))
	return c
}

//--------------------------------------------------------------------------------
// Text-Ausgabe
//--------------------------------------------------------------------------------

func (c *Canvas) SetFont(font *fnt.Font) *Canvas {
	c.font = font
	c.ggContext.SetFont(font.Face())
	return c
}

// Setzt die Text-Ausrichtung für [Canvas.PrintInsideOf].
func (c *Canvas) SetAlign(align geo.Align) *Canvas {
	c.align = align
	return c
}

func (c *Canvas) PrintAt(x, y float64, fmtOrArg ...any) *Canvas {
	savedBrush := c.ggContext.FillBrush()
	c.ggContext.SetFillBrush(solidBrush(c.printColor))
	y += c.font.Ascent()
	c.ggContext.DrawString(utl.FmtOrToStr(fmtOrArg), x, y)
	c.ggContext.SetFillBrush(savedBrush)
	return c
}

func (c *Canvas) PrintLinesInsideOf(area geo.Area, lines []string) *Canvas {
	savedBrush := c.ggContext.FillBrush()
	c.ggContext.SetFillBrush(solidBrush(c.printColor))

	c.ggContext.SetFont(c.font.Face())

	txtW, txtH := c.font.MeasureLines(lines)

	x := area.X + math.Round(c.align.HAnchor().CalcOffset(area.W, txtW))
	y := area.Y + math.Round(c.align.VAnchor().CalcOffset(area.H, txtH))

	y += c.font.Ascent()
	lineH := c.font.Ascent() + c.font.Descent() + c.font.LineGap()

	for _, line := range lines {
		lineW := c.font.MeasureLineWidth(line)
		lineX := x + math.Round(c.align.HAnchor().CalcOffset(txtW, lineW))
		c.ggContext.DrawString(line, lineX, y)
		y += lineH
	}

	c.ggContext.SetFillBrush(savedBrush)

	return c
}

func (c *Canvas) PrintInsideOf(area geo.Area, fmtOrArg ...any) *Canvas {
	savedBrush := c.ggContext.FillBrush()
	c.ggContext.SetFillBrush(solidBrush(c.printColor))

	txt := utl.FmtOrToStr(fmtOrArg)

	c.ggContext.SetFont(c.font.Face())

	txtW := c.font.MeasureLineWidth(txt)
	txtH := c.font.Ascent() + c.font.Descent()

	x := area.X + math.Round(c.align.HAnchor().CalcOffset(area.W, txtW))
	y := area.Y + math.Ceil(c.align.VAnchor().CalcOffset(area.H, txtH))
	y += c.font.Ascent()

	c.ggContext.DrawString(txt, x, y)

	c.ggContext.SetFillBrush(savedBrush)

	return c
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
	c.ggContext.DrawImage(img.imageBuf, x, y)
	return c
}

//--------------------------------------------------------------------------------
// Clipping
//--------------------------------------------------------------------------------

// Führt `clippedFn` innerhalb eines auf `clipArea` zurechtgeschnittenen
// Bereichs aus.
//
// Alles außerhalb dieses Bereichs wird NICHT gezeichnet!
//
// Mehrere Clips können verschachtelt werden.
//
// ACHTUNG: Falls `clipArea` komplett ausserhalb des aktuellen Clip-Bereichs liegt (sich
// also auch nirgends mit dem aktuellen Clip-Bereich überschneidet), wird `clippedFn`
// NICHT aufgerufen!
func (c *Canvas) Clipped(clipArea geo.Area, cb func()) *Canvas {
	topClipIdx := len(c.clips) - 1
	topClip := c.clips[topClipIdx]
	if topClip.Overlaps(clipArea) {
		c.ggContext.Push()
		c.ggContext.ClipRect(clipArea.XYWH())
		c.clips = append(c.clips, clipArea)
		cb()
		c.ggContext.Pop()
		c.clips = c.clips[:topClipIdx+1]
	}
	return c
}

//--------------------------------------------------------------------------------
// Helper
//--------------------------------------------------------------------------------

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
