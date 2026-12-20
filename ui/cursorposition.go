package ui

import (
	"strconv"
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
		return 0, 0
	}

	x, _ = strconv.Atoi(lines[0])
	y, _ = strconv.Atoi(lines[1])

	return x, y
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
		return 2560, 1440
	}

	w, _ = strconv.Atoi(lines[0])
	h, _ = strconv.Atoi(lines[1])

	return w, h
}
