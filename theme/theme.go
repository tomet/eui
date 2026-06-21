package theme

import (
	"github.com/tomet/buttons/clr"
	"github.com/tomet/buttons/fnt"
	"github.com/tomet/buttons/geo"
)

var (

	//--------------------------------------------------------------------------------
	// Farben
	//--------------------------------------------------------------------------------
	//
	// Text-Farbe für Labels, Button-Texte, Daten-Zellen, ...
	White = clr.Gray(0xd0)

	// Hintergrund für Secondary Buttons ("Abbrechen", "Nein")
	Gray = clr.RGB(40, 50, 65)
	// Hintergrund für Dialog-Boxen, TableRow-Hover, ...
	DarkGray = Gray.ScaleBrightness(0.55)

	// Hintergrund für Primary-Buttons
	Blue = clr.RGB(0x00, 0x66, 0x99)

	// Für grüne Buttons
	Green = clr.RGB(0x00, 0x85, 0x25)

	// Für Warnungs-Texte und -Ränder
	Red = clr.RGB(0x85, 0x00, 0x25)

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
	Padding = geo.InsetAll(BigSpace)

	// Padding für Tabellen-Zellen
	CellPadding = geo.Inset{
		Top:    SmallSpace,
		Bottom: SmallSpace,
		Left:   Space,
		Right:  Space,
	}

	//--------------------------------------------------------------------------------
	// Schriften
	//--------------------------------------------------------------------------------
	//
	// Der Standard-Font (proportional).
	Font = fnt.NewFont(fnt.DejaVuSans, 16.0)

	// Kleinere Schriftart für Tooltips, Table-Header, Edit-Hints, ...
	SmallFont = Font.WithSize(15.0)

	// Der Standard Mono-Space-Font.
	MonoFont = fnt.NewFont(fnt.DejaVuSansMono, 16.0)
)
