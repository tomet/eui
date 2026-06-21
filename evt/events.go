package evt

import (
	"fmt"

	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/keys"
)

//--------------------------------------------------------------------------------
// MouseMoved
//--------------------------------------------------------------------------------

type MouseMovedEvent struct {
	// die aktuelle Mauszeiger-Position
	X, Y     float64
	// der Tip-Text welcher für die aktuelle
	// Mauszeiger-Position angezeigt werden soll.
	Tip      string
	// der Shortcut, welcher für die aktuelle
	// Mauszeiger-Position neben dem Tip-Text angezeigt werden soll.
	Shortcut keys.Key
	consumed bool
}

func (e *MouseMovedEvent) IsConsumed() bool {
	return e.consumed
}

func (e *MouseMovedEvent) Consume() {
	e.consumed = true
}

func (e *MouseMovedEvent) Pos() (x, y float64) {
	return e.X, e.Y
}

func (e *MouseMovedEvent) IsOver(area geo.Area) bool {
	return area.ContainsPoint(e.X, e.Y)
}

func (e *MouseMovedEvent) String() string {
	return fmt.Sprintf("MouseMoved to X=%.f Y=%.f Shortcut=%s Tip=%q", e.X, e.Y, e.Shortcut, e.Tip)
}

//--------------------------------------------------------------------------------
// MouseWheelEvent
//--------------------------------------------------------------------------------

type MouseWheelEvent struct {
	// die Mauszeiger-Position während des drehens des Mausrandes
	X, Y     float64
	// wie weit wurde das Mausrad in X- und/oder Y-Richtung gedreht
	XOffset  float64
	YOffset  float64
	consumed bool
}

func (e *MouseWheelEvent) IsConsumed() bool {
	return e.consumed
}

func (e *MouseWheelEvent) Consume() {
	e.consumed = true
}

func (e *MouseWheelEvent) Pos() (x, y float64) {
	return e.X, e.Y
}

func (e *MouseWheelEvent) IsOver(area geo.Area) bool {
	return area.ContainsPoint(e.X, e.Y)
}

func (e *MouseWheelEvent) String() string {
	return fmt.Sprintf("MouseWheel at X=%.f Y=%.f  XOffset=%.f YOffset=%.f", e.X, e.Y, e.XOffset, e.YOffset)
}

//--------------------------------------------------------------------------------
// ButtonEvent
//--------------------------------------------------------------------------------

// Maustasten Event: Pressed, Released, Left, Right
type ButtonEvent struct {
	X, Y      float64
	// die Modifier-Tasten, die im Moment des Drückens/Loslassens
	// der Maustaste gedrückt waren
	Modifiers keys.Modifiers
	// Pressed oder Released
	State     ButtonState
	// LeftButton oder RightButton
	Button    MouseButton

	dragSource any

	consumed bool
}

func (be *ButtonEvent) IsConsumed() bool {
	return be.consumed
}

func (be *ButtonEvent) Consume() {
	be.consumed = true
}

func (be *ButtonEvent) Pos() (x, y float64) {
	return be.X, be.Y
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

func (be *ButtonEvent) LeftPressedWithin(area geo.Area) bool {
	return be.IsLeft() && be.IsPressed() && be.IsOver(area)
}

// Startet eine Drag/Drop-Aktion.
// 
// Also `source` wird normalerweise das Widget, welches StartDragging
// aufruft, angegeben.
func (be *ButtonEvent) StartDragging(source any) *ButtonEvent {
	if be.IsLeft() {
		be.consumed = true
		be.dragSource = source
	}
	return be
}

func (be *ButtonEvent) DragSource() any {
	return be.dragSource
}

func (be *ButtonEvent) IsDraggingStarted() bool {
	return be.dragSource != nil
}

// Befindet sich der Mauszeiger über der `area`.
func (be *ButtonEvent) IsOver(area geo.Area) bool {
	return area.ContainsPoint(be.Pos())
}

func (be *ButtonEvent) String() string {
	return fmt.Sprintf("%s %s X=%.f Y=%.f", be.Button, be.State, be.X, be.Y)
}

//--------------------------------------------------------------------------------
// DragEvent
//--------------------------------------------------------------------------------

type DragEvent struct {
	// die Position, an der die Maustaste niedergedrückt wurde.
	StartX, StartY float64
	// die aktuelle Position des Mauszeigers; also
	// während die Maustaste noch immer gedrückt ist
	X, Y           float64
	// ein Zeiger auf die Quelle des Drag-Events.
	// Ist normalerweise ein Zeiger auf ein Widget.
	Source         any

	consumed bool
}

func (e *DragEvent) Pos() (x, y float64) {
	return e.X, e.Y
}

func (e *DragEvent) StartPos() (x, y float64) {
	return e.StartX, e.StartY
}

func (e *DragEvent) Consume() {
	e.consumed = true
}

func (e *DragEvent) IsConsumed() bool {
	return e.consumed
}

func (e *DragEvent) IsSource(source any) bool {
	return e.Source == source
}

func (e *DragEvent) IsOver(area geo.Area) bool {
	return area.ContainsPoint(e.X, e.Y)
}

//--------------------------------------------------------------------------------
// DropEvent
//--------------------------------------------------------------------------------

type DropEvent struct {
	// die Position, an der die Maustaste gedrückt wurde
	StartX, StartY float64
	// die Position, an der die Maustaste losgelassen wurde
	X, Y           float64
	// ein Zeiger auf die Quelle des Drop-Events
	Source         any

	consumed bool
}

func (e *DropEvent) Pos() (x, y float64) {
	return e.X, e.Y
}

func (e *DropEvent) StartPos() (x, y float64) {
	return e.StartX, e.StartY
}

func (e *DropEvent) Consume() {
	e.consumed = true
}

func (e *DropEvent) IsConsumed() bool {
	return e.consumed
}

func (e *DropEvent) IsSource(source any) bool {
	return e.Source == source
}

func (ev *DropEvent) IsOver(area geo.Area) bool {
	return area.ContainsPoint(ev.X, ev.Y)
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
// ClickEvent
//--------------------------------------------------------------------------------

// Wird nach dem Loslassen einer Maustaste ausgelöst.
//
// Es wird die Position beim Drücken UND die Position beim Loslassen
// der Taste aufgezeichnet.
//
// Es gibt Single- und Double-Klicks.
type ClickEvent struct {
	// die Position beim Drücken und beim Loslassen
	// der Maustasten bestimmen den Bereich des Klicks.
	geo.Area
	// die Modifier-Tasten, die beim Loslassen der Maustaste
	// gedrückt waren
	Modifiers keys.Modifiers
	// LeftButton oder RightButton
	Button    MouseButton
	// die Anzahl der Klicks (1 oder 2).
	Clicks    int
	
	consumed  bool
}

func (e *ClickEvent) IsConsumed() bool {
	return e.consumed
}

func (e *ClickEvent) Consume() {
	e.consumed = true
}

func (e *ClickEvent) IsLeft() bool {
	return e.Button == LeftButton
}

func (e *ClickEvent) IsRight() bool {
	return e.Button == RightButton
}

func (e *ClickEvent) IsDouble() bool {
	return e.Clicks == 2
}

func (e *ClickEvent) IsSingle() bool {
	return e.Clicks == 1
}

func (e *ClickEvent) IsPressed() bool {
	return e.Clicks == 0
}

func (e *ClickEvent) LeftClickedWithin(area geo.Area) bool {
	return e.IsLeft() && e.IsSingle() && e.IsOver(area)
}

func (e *ClickEvent) LeftDoubleClickedWithin(area geo.Area) bool {
	return e.IsLeft() && e.IsDouble() && e.IsOver(area)
}

func (e *ClickEvent) RightClickedWithin(area geo.Area) bool {
	return e.IsRight() && e.IsSingle() && e.IsOver(area)
}

func (e *ClickEvent) IsOver(area geo.Area) bool {
	return area.ContainsArea(e.Area)
}

func (e *ClickEvent) String() string {
	if e.IsDouble() {
		return fmt.Sprintf("%s DoubleClicked %s", e.Button, e.Area)
	}
	return fmt.Sprintf("%s Clicked %s", e.Button, e.Area)
}

//--------------------------------------------------------------------------------
// InputEvent
//--------------------------------------------------------------------------------

// Wird bei der Eingabe eines druckbaren Zeichens ausgelöst.
//
// Tastenwiederholungen werden von ebitengine selbst generiert.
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
// WindowConfigure
//--------------------------------------------------------------------------------

type WindowConfigEvent struct {
	// bestimmt den aktuellen Fenstertitel
	// ein leerer String ändert den Fenstertitel NICHT
	Title     string
	// soll das Fenster aktuell durch den Close-Button der
	// Titelleiste bzw. durch den Window-Manager schließbar sein?
	Closeable bool
	
	consumed  bool
}

func (c *WindowConfigEvent) IsConsumed() bool {
	return c.consumed
}

func (c *WindowConfigEvent) Consume() {
	c.consumed = true
}

func (c *WindowConfigEvent) String() string {
	return fmt.Sprintf("WindowConfig Title=%q Closeable=%v", c.Title, c.Closeable)
}
