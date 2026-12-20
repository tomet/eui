package ui

import (
	"math"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/fnt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/utl"
	"github.com/tomet/must"
)

type Canvas struct {
	clips []geo.Area

	strokeWidth int
	align       geo.Align

	font        *fnt.Font
	printColor  clr.Color
	fillColor   clr.Color
	strokeColor clr.Color
}

//--------------------------------------------------------------------------------
// Clear
//--------------------------------------------------------------------------------

func (c *Canvas) Clear(color clr.Color) *Canvas {
	setDrawColor(color)
	App.renderer.Clear()
	return c
}

// --------------------------------------------------------------------------------
// Fill
// --------------------------------------------------------------------------------

// Füllt den Bereich `area` mit der [Canvas.FillColor].
func (c *Canvas) FillArea(area geo.Area) *Canvas {
	setDrawColor(c.fillColor)
	App.renderer.RenderFillRect(areaToFRect(area))
	return c
}

func (c *Canvas) FillRect(x, y, w, h int) *Canvas {
	c.FillArea(geo.Area{x, y, w, h})
	return c
}

func (c *Canvas) FillRoundArea(area geo.Area, radius int) {
	// Innere Kontur: vollständig deckend.
	inner := roundAreaContour(area, radius, 0.5)

	// Äußere Kontur: vollständig transparent.
	outer := roundAreaContour(area, radius, -0.5)

	n := len(inner)

	vertices := make([]sdl.Vertex, 1+2*n)
	fcolor := colorToFColor(c.fillColor)

	// Mittelpunkt.
	vertices[0] = sdl.Vertex{
		Position: sdl.FPoint{
			X: float32(area.X) + float32(area.W)/2,
			Y: float32(area.Y) + float32(area.H)/2,
		},
		Color: fcolor,
	}

	// Innere und äußere Kontur.
	for i := 0; i < n; i++ {
		vertices[1+i] = sdl.Vertex{
			Position: inner[i],
			Color:    fcolor,
		}

		vertices[1+n+i] = sdl.Vertex{
			Position: outer[i],
			Color: sdl.FColor{
				R: fcolor.R,
				G: fcolor.G,
				B: fcolor.B,
				A: 0,
			},
		}
	}

	indices := make([]int32, 0, n*9)

	for i := 0; i < n; i++ {
		next := (i + 1) % n

		// Gefülltes Inneres.
		indices = append(indices,
			0, int32(1+i), int32(1+next),
		)

		// Antialiasing-Rand.
		a := int32(1 + i)
		b := int32(1 + next)
		c := int32(1 + n + i)
		d := int32(1 + n + next)

		indices = append(indices,
			a, c, d,
			a, d, b,
		)
	}

	must.Succeed(App.renderer.RenderGeometry(nil, vertices, indices))
}

func (c *Canvas) FillCircle(x, y, r int) *Canvas {
	fX, fY := float32(x), float32(y)
	fRadius := float32(r)

	const segments = 64

	// Antialiasing-Breite in Pixeln.
	const aaWidth = 1.0

	vertices := make([]sdl.Vertex, 0, (segments+1)*3)
	indices := make([]int32, 0, segments*6)

	fcolor := colorToFColor(c.fillColor)

	// Mittelpunkt
	center := sdl.Vertex{
		Position: sdl.FPoint{X: fX, Y: fY},
		Color:    fcolor,
	}

	// Innen- und Außenring
	inner := make([]sdl.Vertex, segments)
	outer := make([]sdl.Vertex, segments)

	for i := range segments {
		angle := 2 * math.Pi * float64(i) / segments

		dx := float32(math.Cos(angle))
		fH := float32(math.Sin(angle))

		inner[i] = sdl.Vertex{
			Position: sdl.FPoint{
				X: fX + dx*fRadius,
				Y: fY + fH*fRadius,
			},
			Color: fcolor,
		}

		outer[i] = sdl.Vertex{
			Position: sdl.FPoint{
				X: fX + dx*(fRadius+aaWidth),
				Y: fY + fH*(fRadius+aaWidth),
			},
			Color: sdl.FColor{
				R: fcolor.R,
				G: fcolor.G,
				B: fcolor.B,
				A: 0,
			},
		}
	}

	// Mittelpunkt und Innenring
	vertices = append(vertices, center)
	vertices = append(vertices, inner...)

	// Gefüllte Fläche
	for i := range segments {
		next := (i + 1) % segments

		indices = append(indices,
			0,
			int32(i+1),
			int32(next+1),
		)
	}

	// Außenring
	outerStart := int32(len(vertices))
	vertices = append(vertices, outer...)

	for i := range segments {
		next := (i + 1) % segments

		a := int32(i + 1)
		b := int32(next + 1)
		c := outerStart + int32(i)
		d := outerStart + int32(next)

		indices = append(indices,
			a, c, b,
			b, c, d,
		)
	}

	must.Succeed(App.renderer.RenderGeometry(nil, vertices, indices))

	return c
}

// func (c *Canvas) FillPath(path *Path) *Canvas {
// c.ggContext.FillPath(path.ggPath)
// return c
// }

func (c *Canvas) FillTriangle(x1, y1, x2, y2, x3, y3 int) *Canvas {
	fcolor := colorToFColor(c.fillColor)
	vertices := []sdl.Vertex{
		{
			Position: sdl.FPoint{X: float32(x1), Y: float32(y1)},
			Color:    fcolor,
		},
		{
			Position: sdl.FPoint{X: float32(x2), Y: float32(y2)},
			Color:    fcolor,
		},
		{
			Position: sdl.FPoint{X: float32(x3), Y: float32(y3)},
			Color:    fcolor,
		},
	}

	must.Succeed(App.renderer.RenderGeometry(nil, vertices, nil))

	return c
}

// Zeichnet einen Kreis in der Mitte der `area`.
//
// Der Durchmesser entspricht der Länge der kürzeren Seite.
func (c *Canvas) FillCircleArea(area geo.Area) *Canvas {
	r := min(area.W, area.H) / 2.0
	return c.FillCircle(area.CenterX(), area.CenterY(), r)
}

//--------------------------------------------------------------------------------
// Stroke
//--------------------------------------------------------------------------------

func (c *Canvas) SetStrokeWidth(fStrokeWidth int) *Canvas {
	c.strokeWidth = fStrokeWidth
	return c
}

func (c *Canvas) StrokeWidth() int {
	return c.strokeWidth
}

// func (c *Canvas) StrokeRoundArea(area geo.Area, r int) *Canvas {
// c.ggContext.DrawRoundedRectangle(area.X, area.Y, area.W, area.H, r)
// c.ggContext.Stroke()
// return c
// }

// func (c *Canvas) StrokePath(path *Path) *Canvas {
// c.ggContext.StrokePath(path.ggPath)
// return c
// }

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
	setDrawColor(c.strokeColor)
	for range c.strokeWidth {
		App.renderer.RenderRect(areaToFRect(area))
		area = area.ShrinkAll(1)
	}
	return c
}

func (c *Canvas) stroke1PxLine(x, y, x2, y2 int) {
	setDrawColor(c.strokeColor)
	App.renderer.RenderLine(float32(x), float32(y), float32(x2), float32(y2))
}

func (c *Canvas) StrokeTop(a geo.Area) *Canvas {
	y := a.Y
	for range c.strokeWidth {
		c.stroke1PxLine(a.X, y, a.X2(), y)
		y++
	}
	return c
}

func (c *Canvas) StrokeBottom(a geo.Area) *Canvas {
	y := a.Y2()
	for range c.strokeWidth {
		c.stroke1PxLine(a.X, y, a.X2(), y)
		y--
	}
	return c
}

func (c *Canvas) StrokeLeft(a geo.Area) *Canvas {
	x := a.X
	for range c.strokeWidth {
		c.stroke1PxLine(x, a.Y, x, a.Y2())
		x++
	}
	return c
}

func (c *Canvas) StrokeRight(a geo.Area) *Canvas {
	x := a.X2()
	for range c.strokeWidth {
		c.stroke1PxLine(x, a.Y, x, a.Y2())
		x--
	}
	return c
}

func (c *Canvas) StrokeLine(x, y, x2, y2 int) *Canvas {
	c.strokeLineF(float32(x), float32(y), float32(x2), float32(y2), float32(c.strokeWidth), colorToFColor(c.strokeColor))
	return c
}

func (c *Canvas) strokeLineF(x1, y1, x2, y2, width float32, color sdl.FColor) {
	dx := x2 - x1
	dy := y2 - y1

	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length == 0 || width <= 0 {
		return
	}

	nx := -dy / length
	ny := dx / length

	half := width / 2

	vertices := []sdl.Vertex{
		{Position: sdl.FPoint{X: x1 + nx*half, Y: y1 + ny*half}, Color: color},
		{Position: sdl.FPoint{X: x2 + nx*half, Y: y2 + ny*half}, Color: color},
		{Position: sdl.FPoint{X: x2 - nx*half, Y: y2 - ny*half}, Color: color},
		{Position: sdl.FPoint{X: x1 - nx*half, Y: y1 - ny*half}, Color: color},
	}

	indices := []int32{
		0, 1, 2,
		0, 2, 3,
	}

	must.Succeed(App.renderer.RenderGeometry(nil, vertices, indices))
}

// --------------------------------------------------------------------------------
// Farben
// --------------------------------------------------------------------------------

func (c *Canvas) SetFillColor(color clr.Color) *Canvas {
	c.fillColor = color
	return c
}

func (c *Canvas) FillColor() clr.Color {
	return c.fillColor
}

func (c *Canvas) SetPrintColor(color clr.Color) *Canvas {
	c.printColor = color
	return c
}

func (c *Canvas) PrintColor() clr.Color {
	return c.printColor
}

func (c *Canvas) SetStrokeColor(color clr.Color) *Canvas {
	c.strokeColor = color
	return c
}

func (c *Canvas) StrokeColor() clr.Color {
	return c.strokeColor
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

func (c *Canvas) PrintAt(x, y int, fmtOrArg ...any) *Canvas {
	c.drawString(x, y, utl.FmtOrToStr(fmtOrArg))
	return c
}

func (c *Canvas) PrintLinesInsideOf(area geo.Area, lines []string) *Canvas {
	txtW, txtH := c.font.MeasureLines(lines)

	x := area.X + c.align.HAnchor().CalcOffset(area.W, txtW)
	y := area.Y + c.align.VAnchor().CalcOffset(area.H, txtH)

	for _, line := range lines {
		lineW := c.font.MeasureLineWidth(line)
		lineX := x + c.align.HAnchor().CalcOffset(txtW, lineW)
		c.drawString(lineX, y, line)
		y += c.font.LineSkip()
	}

	return c
}

func (c *Canvas) drawString(x, y int, s string) {
	if s == "" {
		return
	}

	surface, err := c.font.SDLFont().RenderTextBlended(s, sdl.Color(c.printColor))
	if err != nil {
		printWarning("Text-Rendering fehlgeschlagen", err)
		return
	}
	defer surface.Destroy()

	texture, err := App.renderer.CreateTextureFromSurface(surface)
	if err != nil {
		printWarning("Text-Textur-Erstellung fehlgeschlagen", err)
		return
	}
	defer texture.Destroy()

	if err = texture.SetBlendMode(sdl.BLENDMODE_BLEND); err != nil {
		printWarning("Setzen des Texture-Blend-Modus fehlgeschlagen", err)
	}

	dst := &sdl.FRect{
		X: float32(x), Y: float32(y), W: float32(surface.W), H: float32(surface.H),
	}

	if err := App.renderer.RenderTexture(texture, nil, dst); err != nil {
		printWarning("Text zeichnen fehlgeschlagen", err)
	}
}

func (c *Canvas) PrintInsideOf(area geo.Area, fmtOrArg ...any) *Canvas {
	txt := utl.FmtOrToStr(fmtOrArg)

	txtW := c.font.MeasureLineWidth(txt)
	txtH := c.font.Height()

	x := area.X + c.align.HAnchor().CalcOffset(txtW, area.W)
	y := area.Y + c.align.VAnchor().CalcOffset(txtH, area.H)

	c.drawString(x, y, txt)

	return c
}

//--------------------------------------------------------------------------------
// Image
//--------------------------------------------------------------------------------

func (c *Canvas) DrawImageAt(img *Image, x, y int) *Canvas {
	dst := &sdl.FRect{
		X: float32(x), Y: float32(y),
		W: float32(img.Width()), H: float32(img.Height()),
	}
	texturesCache.withTextureForImage(img, func(texture *sdl.Texture) {
		err := App.renderer.RenderTexture(texture, nil, dst)
		if err != nil {
			printWarning("Renderen der Image-Textur fehlgeschlagen", err)
		}
	})
	return c
}

func (c *Canvas) DrawImageInsideOf(img *Image, area geo.Area, align geo.Align, flags DrawImageFlags) *Canvas {
	imgW, imgH := img.WidthAndHeight()
	imgArea := geo.Area{X: area.X, Y: area.Y, W: imgW, H: imgH}

	if flags.IsShrinkToFit() && (imgW > area.W || imgH > area.H) {
		if flags.IsKeepAspectRatio() {
			imgArea.ResizeAndKeepAspectRatio(area.W, area.H)
		} else {
			imgArea.W = area.W
			imgArea.H = area.H
		}
	} else if flags.IsGrowToFit() && (imgW < area.W || imgH < area.H) {
		if flags.IsKeepAspectRatio() {
			imgArea.ResizeAndKeepAspectRatio(area.W, area.H)
		} else {
			imgArea.W = area.W
			imgArea.H = area.H
		}
	} else if imgW > area.W || imgH > area.H {
		imgArea = imgArea.CenterInsideOf(area)
		c.Clipped(area, func() {
			c.DrawImageAt(img, imgArea.X, imgArea.Y)
		})
		return c
	}

	imgArea = imgArea.AlignInsideOf(area, align)

	dst := &sdl.FRect{
		X: float32(imgArea.X),
		Y: float32(imgArea.Y),
		W: float32(imgArea.W),
		H: float32(imgArea.H),
	}

	texturesCache.withTextureForImage(img, func(texture *sdl.Texture) {
		texture.SetScaleMode(sdl.SCALEMODE_LINEAR)
		err := App.renderer.RenderTexture(texture, nil, dst)
		if err != nil {
			printWarning("Rendern der Image-Texture fehlgeschlagen", err)
		}
	})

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
func (c *Canvas) Clipped(clipArea geo.Area, cb func()) *Canvas {
	c.clips = append(c.clips, clipArea)
	c.applyClips()
	cb()
	c.clips = c.clips[:len(c.clips)-1]
	c.applyClips()
	return c
}

func (c *Canvas) applyClips() {
	if len(c.clips) == 0 {
		App.renderer.SetClipRect(nil)
		return
	}

	a := c.clips[0]

	if len(c.clips) > 1 {
		for _, ca := range c.clips[1:] {
			a = a.Intersect(ca)
		}
	}

	App.renderer.SetClipRect(&sdl.Rect{
		X: int32(a.X),
		Y: int32(a.Y),
		W: int32(a.W),
		H: int32(a.H),
	})
}

//--------------------------------------------------------------------------------
// Helper
//--------------------------------------------------------------------------------

func areaToFRect(a geo.Area) *sdl.FRect {
	return &sdl.FRect{
		X: float32(a.X),
		Y: float32(a.Y),
		W: float32(a.W),
		H: float32(a.H),
	}
}

func colorToFColor(c clr.Color) sdl.FColor {
	ff := float32(255)
	return sdl.FColor{
		R: float32(c.R) / ff,
		G: float32(c.G) / ff,
		B: float32(c.B) / ff,
		A: float32(c.A) / ff,
	}
}

func setDrawColor(c clr.Color) {
	App.renderer.SetDrawColor(c.R, c.G, c.B, c.A)
}

// Erzeugt die Kontur eines abgerundeten Rechtecks.
// inset > 0 verkleinert, inset < 0 vergrößert die Kontur.
// (chatgpt)
func roundAreaContour(a geo.Area, radius int, inset float32) []sdl.FPoint {
	x := float32(a.X) + inset
	y := float32(a.Y) + inset
	w := float32(a.W) - 2*inset
	h := float32(a.H) - 2*inset
	r := float32(radius) - inset

	const segments = 10

	corners := [4]struct {
		x, y, angle float32
	}{
		{x + w - r, y + r, -90},
		{x + w - r, y + h - r, 0},
		{x + r, y + h - r, 90},
		{x + r, y + r, 180},
	}

	points := make([]sdl.FPoint, 0, 4*(segments+1))

	for _, c := range corners {
		for i := 0; i <= segments; i++ {
			a := float64(c.angle + 90*float32(i)/segments)
			a *= math.Pi / 180

			points = append(points, sdl.FPoint{
				X: c.x + r*float32(math.Cos(a)),
				Y: c.y + r*float32(math.Sin(a)),
			})
		}
	}

	return points
}
