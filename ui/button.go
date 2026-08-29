package ui

import (
	"time"

	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/fnt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
	"github.com/tomet/eui/theme"
	"github.com/tomet/eui/utl"
)

type Button struct {
	area geo.Area

	font *fnt.Font
	bg   clr.Color
	fg   clr.Color

	checkedBg   clr.Color
	checked     bool
	checkedAnim *geo.Anim

	fitW bool
	w    float64
	h    float64

	text string
	icon *Icon

	tip      string
	shortcut keys.Key

	mode buttonMode

	hovered bool
	pressed bool
	enabled bool

	onClicked func()
	onToggled func(checked bool)
}

//--------------------------------------------------------------------------------
// Konstruktoren
//--------------------------------------------------------------------------------

func newDefaultButton() *Button {
	return &Button{
		font:      theme.Font,
		fg:        theme.White,
		bg:        theme.SecondaryBlue,
		checkedBg: theme.Green,
		enabled:   true,
	}
}

// Liefert einen neuen Button mit dem Text oder dem Icon als Inhalt.
func NewButton[T string | *Icon](textOrIcon T, onClicked func()) *Button {
	btn := newDefaultButton()

	switch v := any(textOrIcon).(type) {
	case *Icon:
		btn.icon = v
	case string:
		btn.text = v
	}

	btn.onClicked = onClicked

	return btn
}

// Liefert einen "Primary"-Button.
//
// Primary-Buttons sind blau ([github.com/tomet/eui/theme.PrimaryBlue]).
func PrimaryButton[T string | *Icon](textOrIcon T, onClicked func()) *Button {
	btn := NewButton(textOrIcon, onClicked)
	btn.bg = theme.PrimaryBlue
	return btn
}

// Liefert einen neuen Button im CheckBox-Modus.
func CheckBox(text string) *Button {
	btn := newDefaultButton()
	btn.text = text
	btn.mode = checkBoxMode
	return btn
}

// Liefert einen neuen Button im RadioButton-Modus.
func RadioButton(text string) *Button {
	btn := newDefaultButton()
	btn.text = text
	btn.mode = radioButtonMode
	return btn
}

//--------------------------------------------------------------------------------
// Einstellungen
//--------------------------------------------------------------------------------

func (btn *Button) SetText(fmtOrArg ...any) *Button {
	btn.text = utl.FmtOrToStr(fmtOrArg)
	return btn
}

func (btn *Button) SetIcon(icon *Icon) *Button {
	btn.icon = icon
	return btn
}

// Die Breite in Pixel oder als Gewichtung.
//
// Default ist [github.com/tomet/eui/theme.ButtonWidth].
//
// Mit [Fit] wird die Breite des Buttons dem Inhalt angepaßt.
func (btn *Button) SetWidth(sizeOrWeight float64) *Button {
	btn.w = sizeOrWeight
	return btn
}

// Die Höhe in Pixel oder als Gewichtung.
//
// Default ist [github.com/tomet/eui/theme.RowHeight].
//
// [Fit] wird NICHT unterstützt!
func (btn *Button) SetHeight(sizeOrWeight float64) *Button {
	btn.h = sizeOrWeight
	return btn
}

// Ist per Default [github.com/tomet/eui/theme.PrimaryBlue] und
// für Check- und Radio-Buttons [github.com/tomet/eui/theme.SecondaryBlue]
func (btn *Button) SetBg(bgColor clr.Color) *Button {
	btn.bg = bgColor
	return btn
}

// Die Hintergrundfarbe für aktivierte (checked) Check- und
// RadioButtons.
//
// Default ist [github.com/tomet/eui/theme.Green].
func (btn *Button) SetCheckedBg(bg clr.Color) *Button {
	btn.checkedBg = bg
	return btn
}

// Ist per Default [github.com/tomet/button/theme.White].
func (btn *Button) SetFg(fgColor clr.Color) *Button {
	btn.fg = fgColor
	return btn
}

func (btn *Button) SetFont(font *fnt.Font) *Button {
	btn.font = font
	return btn
}

// Kann der Button gedrückt werden (enabled) oder ist er
// deaktiviert (disabled)?
func (btn *Button) SetEnabled(enabled bool) *Button {
	btn.enabled = enabled
	return btn
}

func (btn *Button) IsEnabled() bool {
	return btn.enabled
}

func (btn *Button) IsDisabled() bool {
	return !btn.enabled
}

// Setzt den Tooltip-Text des Buttons.
func (btn *Button) SetTip(tip string) *Button {
	btn.tip = tip
	return btn
}

// Setzt den Shortcut des Buttons.
//
// Wird auch im Tooltip angezeigt.
func (btn *Button) SetShortcut(shortcut keys.Key) *Button {
	btn.shortcut = shortcut
	return btn
}

//--------------------------------------------------------------------------------
// Radio- oder CheckBox-Modus
//--------------------------------------------------------------------------------

// Bestimmt, ob eine [CheckBox] oder ein [RadioButton] abgehakt ist oder nicht.
func (btn *Button) SetChecked(checked bool) *Button {
	btn.checked = checked
	return btn
}

func (btn *Button) IsChecked() bool {
	return btn.checked
}

func (btn *Button) ToggleChecked() *Button {
	btn.SetChecked(!btn.checked)
	return btn
}

//--------------------------------------------------------------------------------
// Events
//--------------------------------------------------------------------------------

func (btn *Button) click() {
	if btn.mode.isCheckBox() || btn.mode.isRadioButton() {
		btn.checked = !btn.checked
		btn.checkedAnim = geo.NewAnim().
			SetReverse(!btn.checked).
			SetDuration(time.Millisecond * 300)
		if btn.onToggled != nil {
			btn.onToggled(btn.checked)
		}
	}
	if btn.onClicked != nil {
		btn.onClicked()
	}
}

func (btn *Button) OnClicked(onClicked func()) *Button {
	btn.onClicked = onClicked
	return btn
}

func (btn *Button) OnToggled(onToggled func(checked bool)) *Button {
	btn.onToggled = onToggled
	return btn
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (btn *Button) hasIcon() bool {
	return btn.icon != nil
}

func (btn *Button) hasText() bool {
	return btn.text != ""
}

func (btn *Button) hasIconAndText() bool {
	return btn.icon != nil && btn.text != ""
}

func (btn *Button) PreferredSize() (prefW, prefH float64) {
	w := theme.ButtonWidth
	h := theme.RowHeight

	if btn.w == Fit {
		w = 2 * theme.Space
		switch {
		case btn.mode.isCheckBox():
			w += theme.IconSize + (theme.IconSize / 2.0) + theme.Space + btn.font.MeasureLineWidth(btn.text)
		case !btn.mode.isClickButton() || btn.hasIconAndText():
			w += theme.IconSize + theme.Space + btn.font.MeasureLineWidth(btn.text)
		case btn.hasIcon():
			w += theme.IconSize
		default:
			w += btn.font.MeasureLineWidth(btn.text)
		}
	} else {
		if btn.hasIcon() && !btn.hasText() {
			w = theme.RowHeight
		}

		if btn.w != 0.0 {
			w = btn.w
		}
	}

	if btn.h != 0.0 {
		h = btn.h
	}

	return w, h
}

func (btn *Button) Draw(c *Canvas, area geo.Area) {
	btn.area = area

	fg := btn.fg
	bg := btn.bg

	if btn.pressed && !btn.mode.isCheckBox() {
		bg = bg.ScaleBrightness(0.8)
	} else if btn.hovered {
		bg = bg.ScaleBrightness(1.2)
	}

	c.SetFillColor(bg).
		FillRoundArea(area, theme.CornerRadius)

	switch {
	case btn.mode.isCheckBox():
		strokeWidth := 2.0
		halfStrokeWidth := strokeWidth / 2.0
		iconSize := theme.IconSize

		switchArea := geo.Area{W: iconSize + (iconSize / 2.0), H: iconSize}.
			AlignInsideOf(area, geo.CenterLeft).
			MoveRight(theme.Space).
			MoveDown(halfStrokeWidth)
		switchBg := btn.bg.ScaleBrightness(0.8)

		c.SetFillColor(switchBg).
			FillCircleArea(switchArea.LeftInsideBar(iconSize)).
			FillCircleArea(switchArea.RightInsideBar(iconSize)).
			FillArea(geo.Area{W: iconSize / 2.0, H: iconSize}.CenterInsideOf(switchArea))

		knobArea := switchArea.LeftInsideBar(iconSize)
		knobBg := btn.bg.ScaleBrightness(0.6)

		if btn.checkedAnim != nil {
			btn.checkedAnim.Step()
			progress := btn.checkedAnim.EasedProgress()
			knobArea = knobArea.MoveRight((iconSize / 2.0) * progress)

			c.SetFillColor(knobBg).
				FillCircleArea(knobArea)

			c.SetFillColor(btn.checkedBg.WithAlpha(uint8(float64(0xff) * progress))).
				FillCircleArea(knobArea)

			if btn.checkedAnim.IsDone() {
				btn.checkedAnim = nil
			}
		} else if btn.checked {
			knobArea = knobArea.AlignInsideOf(switchArea, geo.CenterRight)
			c.SetFillColor(btn.checkedBg).
				FillCircleArea(knobArea)
		} else {
			c.SetFillColor(knobBg).
				FillCircleArea(knobArea)
		}

		textArea := geo.AreaOfSize(btn.font.MeasureText(btn.text)).
			VAlignRelativeTo(area, geo.VCenter).
			MoveRightOf(switchArea).
			MoveRight(theme.Space)
		c.SetPrintColor(fg).
			PrintAt(textArea.X, textArea.Y, btn.text)
	case btn.hasIconAndText():
		textW := btn.font.MeasureLineWidth(btn.text)
		contentW := theme.IconSize + theme.Space + textW
		contentX := area.X + geo.CenterOffset(area.W, contentW)
		iconY := area.Y + geo.CenterOffset(area.H, theme.IconSize)
		c.DrawImageAt(contentX, iconY, btn.icon.Image())

		textArea := area
		textArea.X = contentX + theme.IconSize + theme.Space
		textArea.W -= textW
		c.SetFont(btn.font).
			SetPrintColor(fg).
			SetAlign(geo.CenterLeft).
			PrintInsideOf(textArea, btn.text)
	case btn.hasIcon():
		iconArea := geo.AreaOfSize(btn.icon.Size()).CenterInsideOf(area)
		c.DrawImageAt(iconArea.X, iconArea.Y, btn.icon.image)
	default:
		c.SetFont(theme.Font).
			SetAlign(geo.Center).
			SetPrintColor(fg).
			PrintInsideOf(area, btn.text)
	}

	if !btn.enabled {
		c.SetFillColor(clr.Black.WithAlpha(0x70)).
			FillRoundArea(area, theme.CornerRadius)
	}
}

func (btn *Button) HandleEvent(event evt.Event) {
	if btn.IsEnabled() {
		switch ev := event.(type) {
		case *evt.MouseMovedEvent:
			btn.hovered = ev.IsOver(btn.area)
			if btn.hovered {
				ev.Tip = btn.tip
				ev.Shortcut = btn.shortcut
			}
		case *evt.ButtonEvent:
			btn.pressed = false
			if ev.IsLeftSingleClickedOn(btn.area) {
				btn.pressed = true
				btn.click()
				ev.Consume()
			} else if ev.IsLeft() && ev.IsReleased() {
				btn.pressed = false
			}
		case *evt.ShortcutEvent:
			if btn.shortcut == ev.Key {
				btn.click()
				ev.Consume()
			}
		}
	}
}
