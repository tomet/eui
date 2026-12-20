package ui

import "github.com/Zyko0/go-sdl3/sdl"

// Kopiert Text ins Clipboard.
func SetClipboardText(s string) {
	if err := sdl.SetClipboardText(s); err != nil {
		printWarning("Fehler beim Kopieren ins Clipboard", err)
	}
}

// Liefert den aktuellen Text im Clipboard.
func GetClipboardText() string {
	s, err := sdl.GetClipboardText()
	if err != nil {
		printWarning("Fehler beim Lesen des Clipboards", err)
	}
	return s
}
