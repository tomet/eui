package clr

var (
	Black = RGB(0, 0, 0)
	White = RGB(255, 255, 255)

	// Keine Farbe -> ist ein unsichtbares Schwarz (Alpha == 0)
	NoColor Color
)

// Liefert ein Rot mit dem entsprechenden Farbwert.
//
// Ist gleich mit [FromRGB](redValue, 0, 0).
func Red(redValue uint8) Color {
	return RGB(redValue, 0, 0)
}

// Liefert ein Blue mit dem entsprechenden Farbwert.
//
// ist gleich mit [RGB](0, 0, blueValue)
func Blue(blueValue uint8) Color {
	return RGB(0, 0, blueValue)
}

// Liefert ein Grün mit dem ensprechenden Farbwert.
//
// Ist gleich mit [RGB](0, greenValue, 0)
func Green(greenValue uint8) Color {
	return RGB(0, greenValue, 0)
}

// Liefert eine Graue Farbe mit einem Farbwert von `value`, jeweils für Rot, Grün und Blau.
//
// Ist gleich mit [RGB](value, value, value)
func Gray(value uint8) Color {
	return RGB(value, value, value)
}

// Liefert eine gelbe Farbe mit einem Farbwert von `value` für Rot und Grün.
//
// Ist gleich mit [RGB](redGreenValue, redGreenValue, 0)
func Yellow(redGreenValue uint8) Color {
	return RGB(redGreenValue, redGreenValue, 0)
}

// Liefert eine Magenta-Farbe mit einem Farbwert von `value` für Rot und Blau.
//
// Ist gleich mit [RGB](redBlueValue, 0, redBlueValue)
func Magenta(redBlueValue uint8) Color {
	return RGB(redBlueValue, 0, redBlueValue)
}

// Liefert eine Cyan-Farbe mit einem Farbwert von `value` für Grün und Blau.
//
// Ist gleich mit [RGB](0, greenBlueValue, greenBlueValue)
func Cyan(greenBlueValue uint8) Color {
	return RGB(0, greenBlueValue, greenBlueValue)
}
