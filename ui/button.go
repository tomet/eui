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

const (
	pressedDelay = time.Millisecond * 500
)

type Button struct {
	area geo.Area

	font            *fnt.Font
	backgroundColor clr.Color
	textColor       clr.Color
	dimColor        clr.Color

	checkedBg clr.Color
	checked   bool
	checkAnim *Animation

	fitW bool
	w    int
	h    int

	text string
	icon *Image

	tipText          string
	tipMode          TipLocation
	tipLocationIsSet bool
	shortcut         keys.Key
	localTip         bool

	mode buttonMode

	hovered     bool
	pressed     bool
	pressedTime time.Time
	enabled     bool

	activateRadioButton func()

	onClicked      func()
	onRightClicked func()
	onToggled      func(checked bool)
}

//--------------------------------------------------------------------------------
// Konstruktoren
//--------------------------------------------------------------------------------

func newDefaultButton() *Button {
	return &Button{
		font:            theme.Font,
		textColor:       theme.Button_Text_Color,
		backgroundColor: theme.Button_Background_Color,
		checkedBg:       theme.Green,
		enabled:         true,
	}
}

// Liefert einen neuen Button mit dem Text oder dem Image als Inhalt.
func NewButton[T string | *Image](textOrIcon T, onClicked func()) *Button {
	btn := newDefaultButton()

	switch v := any(textOrIcon).(type) {
	case *Image:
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
func PrimaryButton[T string | *Image](textOrIcon T, onClicked func()) *Button {
	btn := NewButton(textOrIcon, onClicked)
	btn.backgroundColor = theme.PrimaryButton_Background_Color
	return btn
}

// Liefert einen neuen Button im CheckButton-Modus.
func CheckButton(text string) *Button {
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

func (btn *Button) SetIcon(icon *Image) *Button {
	btn.icon = icon
	return btn
}

// Die Breite in Pixel oder als Gewichtung.
//
// Default ist [github.com/tomet/eui/theme.ButtonWidth].
//
// Mit [Fit] wird die Breite des Buttons dem Inhalt angepaßt.
func (btn *Button) SetWidth(sizeOrWeight int) *Button {
	btn.w = sizeOrWeight
	return btn
}

// Die Höhe in Pixel oder als Gewichtung.
//
// Default ist [github.com/tomet/eui/theme.RowHeight].
//
// [Fit] wird NICHT unterstützt!
func (btn *Button) SetHeight(sizeOrWeight int) *Button {
	btn.h = sizeOrWeight
	return btn
}

// Die Hintergrundfarbe des Buttons.
func (btn *Button) SetBackgroundColor(bgColor clr.Color) *Button {
	btn.backgroundColor = bgColor
	return btn
}

// Die Textfarbe des Buttons.
func (btn *Button) SetTextColor(textColor clr.Color) *Button {
	btn.textColor = textColor
	return btn
}

// Nach dem vollständigen Zeichnen des Buttons kann der Button
// mit einer teil-transparenten `dimColor` gefüllt werden.
//
// So kann ein Button nur OPTISCH deaktiviert werden. `dimColor`
// hat aber KEINE Auswirkung auf die Funktion des Buttons.
func (btn *Button) SetDimColor(dimColor clr.Color) *Button {
	btn.dimColor = dimColor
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
func (btn *Button) SetTipText(fmtOrArg ...any) *Button {
	btn.tipText = utl.FmtOrToStr(fmtOrArg)
	return btn
}

// Wo soll der Tooltip angezeigt werden?
//
// Per Default wird die Einstellung aus [Application.TipLocation] verwendet, das
// wiederum per Default [TipBottomLeft] ist.
func (btn *Button) SetTipLocation(mode TipLocation) *Button {
	btn.tipMode = mode
	btn.tipLocationIsSet = true
	return btn
}

func (btn *Button) TipLocation() TipLocation {
	return btn.tipMode
}

func (btn *Button) IsTopModeSet() bool {
	return btn.tipLocationIsSet
}

// Setzt den Shortcut des Buttons.
//
// Wird auch im Tooltip angezeigt.
func (btn *Button) SetShortcut(shortcut keys.Key) *Button {
	btn.shortcut = shortcut
	return btn
}

//--------------------------------------------------------------------------------
// Radio- oder CheckButton-Modus
//--------------------------------------------------------------------------------

// Bestimmt, ob ein [CheckButton] oder ein [RadioButton] abgehakt ist oder nicht.
//
// Bei Radio-Buttons wird die [RadioGroup] entsprechend angepaßt.
func (btn *Button) SetChecked(checked bool) *Button {
	btn.checked = checked
	if btn.mode.isRadioButton() && btn.activateRadioButton != nil {
		btn.activateRadioButton()
	}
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

func (btn *Button) press() {
	btn.pressed = true
	btn.pressedTime = time.Now()
	btn.hovered = false
}

func (btn *Button) hover() {
	btn.hovered = true
	btn.pressed = false
}

func (btn *Button) release() {
	btn.pressed = false
	btn.hovered = false
}

func (btn *Button) click() {
	if btn.mode.isCheckButton() {
		btn.checked = !btn.checked

		animCfg := AnimConfig().SetDuration(time.Millisecond * 300)

		if !btn.checked {
			animCfg.SetReverse(true)
		}

		btn.checkAnim = animCfg.Start()

		if btn.onToggled != nil {
			btn.onToggled(btn.checked)
		}
	} else if btn.mode.isRadioButton() {
		if !btn.checked {
			if btn.activateRadioButton != nil {
				btn.activateRadioButton()
			}
		}
	}
	if btn.onClicked != nil {
		btn.onClicked()
	}
}

func (btn *Button) rightClick() {
	if btn.onRightClicked != nil {
		btn.onRightClicked()
	}
}

func (btn *Button) OnClicked(cb func()) *Button {
	btn.onClicked = cb
	return btn
}

func (btn *Button) OnRightClicked(cb func()) *Button {
	btn.onRightClicked = cb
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

func (btn *Button) PreferredSize() (prefW, prefH int) {
	w := theme.ButtonWidth
	h := theme.RowHeight

	if btn.w == Fit {
		w = 2 * theme.Space
		switch {
		case btn.mode.isCheckButton():
			w += theme.IconSize + geo.DivideAndRound(theme.IconSize, 2) + theme.Space + btn.font.MeasureLineWidth(btn.text)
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

	c.SetFillColor(btn.backgroundColor)

	if btn.enabled {
		if btn.pressed && time.Since(btn.pressedTime) <= pressedDelay && !btn.mode.isCheckButton() {
			c.SetFillColor(btn.backgroundColor.ScaleBrightness(0.8))
		} else if btn.hovered {
			c.SetFillColor(btn.backgroundColor.ScaleBrightness(1.2))
		}
	}

	c.FillRoundArea(area, theme.CornerRadius)

	c.SetFont(theme.Font).
		SetPrintColor(btn.textColor)

	switch {
	case btn.mode.isRadioButton():
		frameArea := geo.SquareOfSize(theme.CheckButton_KnobFrame_Diameter).
			AlignInsideOf(area, geo.CenterLeft).
			MoveRight(theme.Space)

		c.SetFillColor(theme.Button_KnobFrame_Color).
			FillCircleArea(frameArea)

		knobArea := geo.SquareOfSize(theme.Button_Knob_Diameter).
			CenterInsideOf(frameArea)

		if btn.checked {
			c.SetFillColor(theme.Button_CheckedKnob_Color)
		} else {
			c.SetFillColor(theme.Button_UncheckedKnob_Color)
		}
		c.FillCircleArea(knobArea)

		textArea := area.ShrinkLeft(theme.Space + frameArea.W + theme.Space).
			ShrinkRight(theme.Space)

		c.SetAlign(geo.CenterLeft).
			PrintInsideOf(textArea, btn.text)

	case btn.mode.isCheckButton():
		frameArea := geo.AreaOfSize(theme.RadioButton_KnobFrame_Width, theme.RadioButton_KnobFrame_Height).
			AlignInsideOf(area, geo.CenterLeft).
			MoveRight(theme.Space)

		c.SetFillColor(theme.DarkGray).
			FillRoundArea(frameArea, geo.RoundedHalf(frameArea.H))

		knobArea := geo.SquareOfSize(theme.Button_Knob_Diameter).
			AlignInsideOf(frameArea, geo.CenterLeft).
			MoveRight(theme.Button_Knob_Inset)

		knobDistance := frameArea.W - (2 * theme.Button_Knob_Inset) - theme.Button_Knob_Diameter

		if btn.checkAnim.IsRunning() {
			progress := btn.checkAnim.Progress()
			knobArea = knobArea.MoveRight(geo.MultiplyAndRound(knobDistance, progress))

			c.SetFillColor(theme.Button_UncheckedKnob_Color).
				FillCircleArea(knobArea)

			c.SetFillColor(theme.Button_CheckedKnob_Color.WithAlpha(uint8(float64(0xff) * progress))).
				FillCircleArea(knobArea)
		} else if btn.checked {
			knobArea = knobArea.MoveRight(knobDistance)
			c.SetFillColor(theme.Button_CheckedKnob_Color).
				FillCircleArea(knobArea)
		} else {
			c.SetFillColor(theme.Button_UncheckedKnob_Color).
				FillCircleArea(knobArea)
		}

		textArea := area.MoveRightOf(frameArea).MoveRight(theme.Space)
		c.SetPrintColor(btn.textColor).
			SetAlign(geo.CenterLeft).
			PrintInsideOf(textArea, btn.text)
	case btn.hasIconAndText():
		textW := btn.font.MeasureLineWidth(btn.text)
		contentW := theme.IconSize + theme.Space + textW
		contentX := area.X + geo.CenterOffset(contentW, area.W)
		iconY := area.Y + geo.CenterOffset(theme.IconSize, area.H)
		c.DrawImageAt(btn.icon, contentX, iconY)

		textArea := area
		textArea.X = contentX + theme.IconSize + theme.Space
		textArea.W -= textW
		c.SetFont(btn.font).
			SetPrintColor(btn.textColor).
			SetAlign(geo.CenterLeft).
			PrintInsideOf(textArea, btn.text)
	case btn.hasIcon():
		iconArea := geo.AreaOfSize(btn.icon.WidthAndHeight()).CenterInsideOf(area)
		c.DrawImageAt(btn.icon, iconArea.X, iconArea.Y)
	default:
		c.SetFont(theme.Font).
			SetAlign(geo.Center).
			SetPrintColor(btn.textColor).
			PrintInsideOf(area, btn.text)
	}

	if btn.dimColor.IsVisible() {
		c.SetFillColor(btn.dimColor).
			FillRoundArea(area, theme.CornerRadius)
	} else if !btn.enabled {
		c.SetFillColor(clr.Black.WithAlpha(0x50)).
			FillRoundArea(area, theme.CornerRadius)
	}
}

func (btn *Button) HandleEvent(event evt.Event) {
	if btn.IsEnabled() {
		switch ev := event.(type) {
		case *evt.MouseMovedEvent:
			btn.release()
			if ev.IsOver(btn.area) {
				btn.hover()
				if btn.shortcut.IsSome() || btn.tipText != "" {
					tip := NewTip(btn.area).
						SetShortcut(btn.shortcut).
						SetText(btn.tipText)

					if btn.tipLocationIsSet {
						tip.SetLocation(btn.tipMode)
					}

					ev.SetTip(tip)
				}
			}
		case *evt.ButtonEvent:
			btn.release()
			if ev.IsLeftClickedOn(btn.area) {
				btn.press()
				btn.click()
				ev.Consume()
			} else if ev.IsRightClickedOn(btn.area) {
				if btn.onRightClicked != nil {
					btn.press()
					btn.rightClick()
					ev.Consume()
				}
			} else {
				if ev.IsOver(btn.area) {
					btn.hover()
				}
			}
		case *evt.ShortcutEvent:
			if btn.shortcut == ev.Key {
				btn.press()
				btn.click()
				ev.Consume()
			}
		}
	}
}
