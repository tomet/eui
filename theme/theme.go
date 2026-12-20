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
	RowHeight = 32

	// Breite von Text- und Text/Icon-Buttons.
	// Reine Icon-Buttons haben eine Breite von [RowHeight]
	ButtonWidth = 140

	// Der Radius der Ecken von Buttons.
	CornerRadius = 5

	// Die Höhe unde Breite eines Icons, z.B. in einem Button.
	IconSize = 24

	// Die Breite einer vertikalen Scrollbar bzw. die Höhe einer horizontalen
	// Scrollbar
	ScrollbarWidth = 18

	// Die Mindest-Größe des Scrollbar-Handles. Das ist die Breite bei
	// horizontalen Scrollbars bzw. die Höhe bei vertikalen Scrollbars.
	ScrollbarHandleMinSize = 10

	// Die Größe des Pfeils (Dreiecks) bei Sortier-Tabellen-Columnen.
	ArrowSize = 12

	//--------------------------------------------------------------------------------
	// Abstände
	//--------------------------------------------------------------------------------
	//
	// Default-Abstand (Bar.Spacing)
	Space = 8

	// Kleiner Abstand (innerhalb von [ui.Edit]).
	SmallSpace = 5

	// Großer Abstand (Padding oder zwischen Button-Gruppen)
	BigSpace = 20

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
	Font = fnt.DejaVuSans.GetFont(16)

	// Kleinere Schriftart für Tooltips, Table-Header, Edit-Hints, ...
	SmallFont = Font.Family().GetFont(15)

	// Der Standard Mono-Space-Font.
	MonoFont = fnt.DejaVuSansMono.GetFont(Font.PtSize())

	//--------------------------------------------------------------------------------
	// Buttons
	//--------------------------------------------------------------------------------
	//
	Button_Background_Color = SecondaryBlue
	Button_Text_Color       = White

	PrimaryButton_Background_Color = PrimaryBlue

	Button_KnobFrame_Color = DarkGray

	Button_CheckedKnob_Color   = Green
	Button_UncheckedKnob_Color = Gray

	Button_Knob_Inset    = 3
	Button_Knob_Diameter = IconSize - (2 * Button_Knob_Inset)

	CheckButton_KnobFrame_Diameter = IconSize - 2

	RadioButton_KnobFrame_Width  = IconSize + geo.RoundedHalf(IconSize)
	RadioButton_KnobFrame_Height = IconSize

	//--------------------------------------------------------------------------------
	// ToolTips
	//--------------------------------------------------------------------------------
	//
	Tip_Background_Color = DarkGray
	Tip_Text_Color       = White
	Tip_Font             = SmallFont

	Tip_Padding = SmallPadding

	Tip_Shortcut_Font             = Tip_Font
	Tip_Shortcut_Background_Color = SecondaryBlue
	Tip_Shortcut_CornerRadius     = CornerRadius
	Tip_Shortcut_Text_Color       = White
	Tip_Shortcut_Padding          = geo.Sides{Top: 2, Bottom: 2, Left: 3, Right: 3}

	//--------------------------------------------------------------------------------
	// ImageView
	//--------------------------------------------------------------------------------
	//
	ImageView_Background_Color = DarkGray
	ImageView_Border_Color     = SecondaryBlue
	ImageView_Borders          = geo.SidesAll(2)
	ImageView_Align            = geo.Center
)
