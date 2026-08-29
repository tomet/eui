package ui

import (
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tomet/eui/notify"
)

// Liefert die absoluten Bildschirmkoordinaten des Mauscursors.
//
// Verwendet 'gobar cursor get x,y --values'.
func AbsoluteCursorPosition() (x, y int) {
	lines, err := gobar("cursor", "get", "x,y", "--values")
	if err != nil {
		return 0, 0
	}

	if len(lines) != 2 {
		notify.Warn("'gobar cursor get x,y --values' lieferte eine ungültige Ausgabe: %s", strings.Join(lines, "\n"))
		return 0, 0
	}

	x, _ = strconv.Atoi(lines[0])
	y, _ = strconv.Atoi(lines[1])

	return x, y
}

// Liefert die Cursor-Position innerhalb des Fensters.
//
// Die linke, obere Ecke des Fenster-Inhalts ist 0, 0.
func CursorPosition() (x, y float64) {
	ix, iy := ebiten.CursorPosition()
	return float64(ix), float64(iy)
}

// Liefert die Bildschirmgröße in Pixel.
//
// Verwenet 'gobar screen get w,h --values'.
func ScreenSize() (w, h int) {
	lines, err := gobar("screen", "get", "w,h", "--values")
	if err != nil {
		return 2560, 1440
	}

	if len(lines) != 2 {
		notify.Warn("'gobar screen get w,h --values' lieferte eine ungültige Ausgabe: %s", strings.Join(lines, "\n"))
		return 2560, 1440
	}

	w, _ = strconv.Atoi(lines[0])
	h, _ = strconv.Atoi(lines[1])

	return w, h
}
