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

	// Die Quelle des Drag-Events. Ist normalerweise
	// das Widget, welches den Left-Click behandelt und das
	// Dragging ausgelöst hat ([ButtonEvent.StartDragging]).
	DragSource any
	// die Maus-Position, an der die Drag-Operation gestartet wurde.
	DragStart geo.Point

	// der Tip-Text welcher für die aktuelle
	// Mauszeiger-Position angezeigt werden soll.
	Tip string
	// der Shortcut, welcher für die aktuelle
	// Mauszeiger-Position neben dem Tip-Text angezeigt werden soll.
	Shortcut keys.Key

	consumed bool
}

func (e *MouseMovedEvent) IsConsumed() bool {
	return e.consumed
}

func (e *MouseMovedEvent) IsDraggingSource(widget any) bool {
	return e.DragSource == widget
}

func (e *MouseMovedEvent) IsDragging() bool {
	return e.DragSource != nil
}

func (e *MouseMovedEvent) Consume() {
	e.consumed = true
}

func (e *MouseMovedEvent) String() string {
	return fmt.Sprintf("MouseMoved Point=%s DragSource=%v Shortcut=%s Tip=%q", e.Point, e.DragSource, e.Shortcut, e.Tip)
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
	// aktuelle die Position der Maus. Ist vor allem für Release-Events
	// wichtig.
	geo.Point

	// enthält die Klick-Positionen für Single/Double/Tripple-Clicks
	Clicks []geo.Point

	// die Modifier-Tasten, die im Moment des Drückens/Loslassens
	// der Maustaste gedrückt waren
	Modifiers keys.Modifiers
	// Pressed oder Released
	State ButtonState
	// LeftButton oder RightButton
	Button MouseButton
	
	// Das Widget, welches den Dragging-Vorgang gestartet hat
	DragSource any
	// Die Position, an der der Dragging-Vorgang gestartet wurde.
	DragStart geo.Point

	consumed bool
}

func (be *ButtonEvent) IsConsumed() bool {
	return be.consumed
}

func (be *ButtonEvent) Consume() {
	be.consumed = true
}

func (be *ButtonEvent) Click(number int) geo.Point {
	if number < 1 || number > len(be.Clicks) {
		return geo.NoPoint
	}
	return be.Clicks[number-1]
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
	return be.IsPressed() && len(be.Clicks) == 1
}

func (be *ButtonEvent) IsDoubleClick() bool {
	return be.IsPressed() && len(be.Clicks) == 2
}

func (be *ButtonEvent) IsTrippleClick() bool {
	return be.IsPressed() && len(be.Clicks) == 3
}

func (be *ButtonEvent) IsLeftSingleClickedOn(area geo.Area) bool {
	return be.IsLeft() && be.IsSingleClick() && be.IsClickedOn(area)
}

func (be *ButtonEvent) IsRightClickedWithin(area geo.Area) bool {
	return be.IsRight() && be.IsSingleClick() && be.IsClickedOn(area)
}

func (be *ButtonEvent) IsLeftDoubleClickedWithin(area geo.Area) bool {
	return be.IsLeft() && be.IsDoubleClick() && be.IsClickedOn(area)
}

func (be *ButtonEvent) IsLeftTrippleClickedWithin(area geo.Area) bool {
	return be.IsLeft() && be.IsTrippleClick() && be.IsClickedOn(area)
}

func (be *ButtonEvent) IsDroppedOver(targetWidget any, area geo.Area) bool {
	return be.IsReleased() && be.IsLeft() && be.IsDragSource(targetWidget) && be.Point.IsOver(area)
}

// Startet eine Drag/Drop-Aktion.
//
// Also `source` wird normalerweise das Widget, welches den Drag-Vorgang startet
// angegeben.
func (be *ButtonEvent) StartDragging(sourceWidget any) *ButtonEvent {
	if be.IsLeft() {
		be.consumed = true
		be.DragSource = sourceWidget
		be.DragStart = be.Point
	}
	return be
}

func (be *ButtonEvent) IsDragSource(widget any) bool {
	return be.DragSource == widget
}

func (be *ButtonEvent) IsDragging() bool {
	return be.DragSource != nil
}

func (be *ButtonEvent) IsDroppedOn(area geo.Area) bool {
	return be.IsLeft() && be.IsReleased() && be.Point.IsOver(area)
}

func (be *ButtonEvent) IsClickedOn(area geo.Area) bool {
	for _, click := range be.Clicks {
		if !click.IsOver(area) {
			return false
		}
	}
	return true
}

func (be *ButtonEvent) String() string {
	s := fmt.Sprintf("Button=%s Modifiers=%s State=%s", be.Button, be.Modifiers, be.State)

	if be.DragSource != nil {
		s += fmt.Sprintf(" DragSource=%T", be.DragSource)
	}

	if len(be.Clicks) > 0 {
		s += fmt.Sprintf(" Click(1)=%s", be.Click(1))

	}
	if len(be.Clicks) >= 2 {
		s += fmt.Sprintf(" Click(2)=%s", be.Click(2))
	}
	if len(be.Clicks) >= 3 {
		s += fmt.Sprintf(" Click(3)=%s", be.Click(3))
	}

	return s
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
// WindowCloseEvent
//--------------------------------------------------------------------------------

// Wird beim Drücken auf den Close-Button der Titelleiste oder
// beim Versuch, das Fenster durch den Window-Manager zu schließen, ausgelöst.
type WindowCloseEvent struct {
	consumed bool
}

func (c *WindowCloseEvent) IsConsumed() bool {
	return c.consumed
}

func (c *WindowCloseEvent) Consume() {
	c.consumed = true
}

func (c *WindowCloseEvent) String() string {
	return "WindowClose"
}

//--------------------------------------------------------------------------------
// WindowFocusEvent
//--------------------------------------------------------------------------------

// Wird ausgelöst, wenn das Fenster selbst den Focus erhalten oder verloren hat.
//
// Das hat NICHTS mit dem Widget-Focus zu tun!
//
// Das Event kann auch nicht konsumiert werden.
type WindowFocusEvent struct{
	// Hat das Fenster den Focus erhalten (true) oder verloren (false)?
	Focused bool
}

// Liefert immer `false`.
func (c *WindowFocusEvent) IsConsumed() bool {
	return false
}

// Wird ignoriert.
func (c *WindowFocusEvent) Consume() {
}

func (c *WindowFocusEvent) String() string {
	return fmt.Sprintf("WindowFocus Focused=%v", c.Focused)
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

