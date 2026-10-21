// Definiert Farben.
package clr

import "image/color"

type Color color.NRGBA

// Liefert eine Farbe mit den entsprechenden RGB-Werten und einem
// Alpha-Wert von 255.
func RGB(r, g, b uint8) Color {
	return Color{
		R: r,
		G: g,
		B: b,
		A: 0xff,
	}
}

// Wandelt die Farbe in eine [color.RGBA]-Farbe.
func (c Color) RGBA() (r, g, b, a uint32) {
	return color.NRGBA(c).RGBA()
}

// Wandelt die Farbe in eine [color.NRGBA]-Farbe.
func (c Color) NRGBA() color.NRGBA {
	return color.NRGBA(c)
}

// Liefert eine neue Farbe mit einem Alpha-Wert von `alpha`.
func (c Color) WithAlpha(alpha uint8) Color {
	c.A = uint8(alpha)
	return c
}

// Multipliziert die RGB-Werte mit `scale`.
func (c Color) ScaleBrightness(scale float64) Color {
	return Color{
		R: scaleColorValue(c.R, scale),
		G: scaleColorValue(c.G, scale),
		B: scaleColorValue(c.B, scale),
		A: c.A,
	}
}

func scaleColorValue(v uint8, multiplier float64) uint8 {
	f := float64(v) * multiplier
	if f <= 0.0 {
		return 0
	}
	if f >= 255.0 {
		return 255
	}
	return uint8(f)
}

// Hat die Farbe einen Alpha-Wert von 0?
func (c Color) IsInvisible() bool {
	return c.A == 0
}

// Hat die Farbe einen Alpha-Wert > 0 ?
func (c Color) IsVisible() bool {
	return !c.IsInvisible()
}

// Ist die Farbe != [NoColor]?
func (c Color) IsSome() bool {
	return c != NoColor
}

// Ist die Farbe == [NoColor]?
func (c Color) IsNone() bool {
	return c == NoColor
}

// func Parse(s string) (Color, error) {
// 
// }