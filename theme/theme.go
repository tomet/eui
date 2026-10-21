package theme

import (
	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/fnt"
	"github.com/tomet/eui/geo"
)

var (

	//--------------------------------------------------------------------------------
	// Farben
	//--------------------------------------------------------------------------------
	//
	// Text-Farbe für Labels, Icons, Button-Texte, Daten-Zellen, ...
	White = clr.Gray(0xd0)
	// Table-Header
	DarkWhite = clr.Gray(0x90)

	// Hintergrund für Dialog-Boxen
	Gray = clr.RGB(50, 52, 54)
	// Hintergrund für TableRow-Hover, Disabled-Button-Hintergrund...
	DarkGray = clr.RGB(34, 38, 39)

	// Hintergrund für Primary-Buttons
	PrimaryBlue = clr.RGB(0x00, 0x66, 0x99)
	// Hintergrund für Secondary Buttons ("Abbrechen", "Nein")
	SecondaryBlue = clr.RGB(50, 60, 75)

	// Für grüne Buttons oder Checkbox-Knöpfe
	Green = clr.RGB(0x00, 0x85, 0x25)

	// Für Fehler-Texte und -Ränder
	Red = clr.RGB(0x85, 0x00, 0x25)

	// Für Warnungs-Texte
	Yellow = clr.RGB(0x85, 0x85, 0x00)

	// Für den Text-Cursor
	CursorColor = clr.RGB(0x00, 0x99, 0xff)

	// QuickSearch-Highlight Hintergrundfarbe (Table-Filter)
	HighlightColor = clr.RGB(0x00, 0x90, 0x10)

	//--------------------------------------------------------------------------------
	// Dimensionen
	//--------------------------------------------------------------------------------
	//
	// Die Höhe von Zeilen, Buttons, Labels, ...
	RowHeight float64 = 32.0

	// Breite von Text- und Text/Icon-Buttons.
	// Reine Icon-Buttons haben eine Breite von [RowHeight]
	ButtonWidth float64 = 140.0

	// Der Radius der Ecken von Buttons.
	CornerRadius = 5.0

	// Die Höhe unde Breite eines Icons, z.B. in einem Button.
	IconSize = 24.0

	// Die Breite einer vertikalen Scrollbar bzw. die Höhe einer horizontalen
	// Scrollbar
	ScrollbarWidth = 18.0

	// Die Größe des Pfeils (Dreiecks) bei Sortier-Tabellen-Columnen.
	ArrowSize = 12.0

	//--------------------------------------------------------------------------------
	// Abstände
	//--------------------------------------------------------------------------------
	//
	// Default-Abstand (Bar.Spacing)
	Space = 8.0

	// Kleiner Abstand (innerhalb von [ui.Edit]).
	SmallSpace = 5.0

	// Großer Abstand (Padding oder zwischen Button-Gruppen)
	BigSpace = 20.0

	//--------------------------------------------------------------------------------
	// Padding
	//--------------------------------------------------------------------------------
	//
	// Default-Padding für das Window oder Dialog-Boxen.
	Padding = geo.SidesAll(BigSpace)

	// Padding für Tabellen-Zellen
	CellPadding = geo.Sides{
		Top:    SmallSpace,
		Bottom: SmallSpace,
		Left:   Space,
		Right:  Space,
	}

	// Padding für Edit-Felder zwischen Rand und Text
	SmallPadding = geo.SidesAll(SmallSpace)

	//--------------------------------------------------------------------------------
	// Schriften
	//--------------------------------------------------------------------------------
	//
	// Der Standard-Font (proportional) mit einer Größe von 14 Pixel.
	Font = fnt.DejaVuSans.OfSize(13.0)

	// Kleinere Schriftart für Tooltips, Table-Header, Edit-Hints, ...
	SmallFont = Font.WithSize(12.0)

	// Der Standard Mono-Space-Font.
	MonoFont = fnt.DejaVuSansMono.OfSize(Font.Size())
)
