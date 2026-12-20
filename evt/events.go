package evt

import (
	"fmt"

	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
)

//--------------------------------------------------------------------------------
// MouseMoved
//--------------------------------------------------------------------------------

type MouseMovedEvent struct {
	// die aktuelle Mauszeiger-Position
	geo.Point

	Dragging *Dragging

	tip TipLike

	consumed bool
}

func (e *MouseMovedEvent) IsConsumed() bool {
	return e.consumed
}

func (e *MouseMovedEvent) Consume() {
	e.consumed = true
}

func (e *MouseMovedEvent) SetTip(tip TipLike) *MouseMovedEvent {
	e.tip = tip
	return e
}

func (e *MouseMovedEvent) Tip() TipLike {
	return e.tip
}

func (e *MouseMovedEvent) String() string {
	return fmt.Sprintf("MouseMoved Point=%s Dragging=%v Tip=%s", e.Point, e.Dragging, e.tip)
}

//--------------------------------------------------------------------------------
// MouseWheelEvent
//--------------------------------------------------------------------------------

type MouseWheelEvent struct {
	// die Mauszeiger-Position während des drehens des Mausrandes
	geo.Point

	// wie weit wurde das Mausrad in X- und/oder Y-Richtung gedreht
	Offset geo.Point

	consumed bool
}

func (e *MouseWheelEvent) IsConsumed() bool {
	return e.consumed
}

func (e *MouseWheelEvent) Consume() {
	e.consumed = true
}

func (e *MouseWheelEvent) String() string {
	return fmt.Sprintf("MouseWheel Point=%s Offset=%s", e.Point, e.Offset)
}

//--------------------------------------------------------------------------------
// ButtonEvent
//--------------------------------------------------------------------------------

// Wird bei jedem Press und jedem Release eines Maus-Buttons ausgelöst.
//
// [ButtonEvent] behandelt Klicks (Single/Double/Trippe), Releases
type ButtonEvent struct {
	// aktuelle die Position der Maus.
	geo.Point

	// Die Anzahl der Klicks: 1 für Single-Click, 2 für Double-Click, usw.
	Clicks int

	// die Modifier-Tasten, die im Moment des Drückens/Loslassens
	// der Maustaste gedrückt waren
	Modifiers keys.Modifiers
	// Pressed oder Released
	State ButtonState
	// LeftButton oder RightButton
	Button MouseButton

	dragging *Dragging

	consumed bool
}

func (be *ButtonEvent) IsConsumed() bool {
	return be.consumed
}

func (be *ButtonEvent) Consume() {
	be.consumed = true
}

func (be *ButtonEvent) IsLeft() bool {
	return be.Button == LeftButton
}

func (be *ButtonEvent) IsRight() bool {
	return be.Button == RightButton
}

func (be *ButtonEvent) IsPressed() bool {
	return be.State == Pressed
}

func (be *ButtonEvent) IsReleased() bool {
	return be.State == Released
}

func (be *ButtonEvent) IsSingleClick() bool {
	return be.IsPressed() && be.Clicks == 1
}

func (be *ButtonEvent) IsDoubleClick() bool {
	return be.IsPressed() && be.Clicks == 2
}

func (be *ButtonEvent) IsTrippleClick() bool {
	return be.IsPressed() && be.Clicks == 3
}

func (be *ButtonEvent) IsLeftClickedOn(area geo.Area) bool {
	return be.IsLeft() && be.IsSingleClick() && area.ContainsPoint(be.Point)
}

func (be *ButtonEvent) IsRightClickedOn(area geo.Area) bool {
	return be.IsRight() && be.IsSingleClick() && area.ContainsPoint(be.Point)
}

func (be *ButtonEvent) IsLeftDoubleClickedOn(area geo.Area) bool {
	return be.IsLeft() && be.IsDoubleClick() && area.ContainsPoint(be.Point)
}

func (be *ButtonEvent) IsLeftTrippleClickedOn(area geo.Area) bool {
	return be.IsLeft() && be.IsTrippleClick() && area.ContainsPoint(be.Point)
}

func (be *ButtonEvent) IsDroppedOver(targetWidget any, area geo.Area) bool {
	return be.IsReleased() && be.IsLeft() && be.dragging.IsSource(targetWidget) && area.ContainsPoint(be.Point)
}

// Startet eine Drag/Drop-Aktion.
//
// Also `source` wird normalerweise das Widget, welches den Drag-Vorgang startet
// angegeben.
func (be *ButtonEvent) StartDragging(sourceWidget any) *ButtonEvent {
	if be.IsLeft() {
		be.consumed = true
		be.dragging = &Dragging{
			source: sourceWidget,
			start:  be.Point,
		}
	}
	return be
}

func (be *ButtonEvent) Dragging() *Dragging {
	return be.dragging
}

func (be *ButtonEvent) IsDroppedOn(area geo.Area) bool {
	return be.IsLeft() && be.IsReleased() && area.ContainsPoint(be.Point)
}

func (be *ButtonEvent) String() string {
	return fmt.Sprintf("Button=%s Clicks=%d Modifiers=%s State=%s Dragging=%s", be.Button, be.Clicks, be.Modifiers, be.State, be.dragging)
}

//--------------------------------------------------------------------------------
// ShortcutEvent
//--------------------------------------------------------------------------------

type ShortcutEvent struct {
	Key      keys.Key
	consumed bool
}

func (e *ShortcutEvent) IsConsumed() bool {
	return e.consumed
}

func (e *ShortcutEvent) Consume() {
	e.consumed = true
}

func (e *ShortcutEvent) String() string {
	return fmt.Sprintf("Shortcut Pressed: %s", e.Key)
}

//--------------------------------------------------------------------------------
// InputEvent
//--------------------------------------------------------------------------------

// Wird bei der Eingabe eines druckbaren Zeichens ausgelöst.
type InputEvent struct {
	// das eingegebene Zeichen
	Char     rune
	consumed bool
}

func (c *InputEvent) IsConsumed() bool {
	return c.consumed
}

func (c *InputEvent) Consume() {
	c.consumed = true
}

func (c *InputEvent) String() string {
	return fmt.Sprintf("Input '%c' \\u%04x", c.Char, c.Char)
}

//--------------------------------------------------------------------------------
// FocusEvent
//--------------------------------------------------------------------------------

type FocusEvent struct {
	Focused bool
}

func (e *FocusEvent) IsConsumed() bool {
	return false
}

func (e *FocusEvent) Consume() {
}

func (e *FocusEvent) String() string {
	return fmt.Sprintf("Focus Focused=%v", e.Focused)
}
