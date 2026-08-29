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
// UpdateEvent
//--------------------------------------------------------------------------------

// Wird beim jedem Update-Aufruf des ebiten-Game-Objekts ausgelöst.
//
// Somit wird das Event ca. 60 mal pro Sekunde ausgelöst.
type UpdateEvent struct {
	consumed bool
}

func (c *UpdateEvent) IsConsumed() bool {
	return c.consumed
}

func (c *UpdateEvent) Consume() {
	c.consumed = true
}

func (c *UpdateEvent) String() string {
	return "UpdateEvent"
}

//--------------------------------------------------------------------------------
// FocusRequestEvent
//--------------------------------------------------------------------------------

// Soll KEIN konkretes Widget, sondern ein Widget an einer bestimmten Position im
// der Fokus-Reihenfolge ([EventArea.SetFocusOrder]) den Focus erhalten, sind einige
// symbolische [FocusTarget]'s definieret: [FocusFirst], [FocusLast], [FocusNext] und
// [FocusPrev].
type FocusTarget any

var (
	// Das erste Widget in der Focus-Reihenfolge fokusieren
	FocusFirst = FocusTarget(&struct{}{})
	// Das letzte Widget in der Focus-Reihenfolge fokusieren
	FocusLast = FocusTarget(&struct{}{})
	// Das nächste Widget in der Focus-Reihenfolge fokusieren
	FocusNext = FocusTarget(&struct{}{})
	// Das vorige Widget in der Focus-Reihenfolge fokusieren
	FocusPrev = FocusTarget(&struct{}{})
)

// Wird von [github.com/tomet/eui/ui.Window] ausgelöst, wenn ein Widget den
// Focus anfordert oder [github.com/tomet/eui/ui.Window.FocusNext], usw. aufgerufen wurde.
//
// Wird normalerweise von [github.com/tomet/eui/ui.EventArea] verwendet, da dieses
// Widget für die Focus-Verwaltung zuständig ist.
type FocusRequestEvent struct {
	consumed bool

	// Muß leider `any` und nicht ui.Widget sein,
	// um eine zyklische Abhängigkeit von [github.com/tomet/eui/ui] zu verhindern!
	Target FocusTarget
}

func (e *FocusRequestEvent) IsConsumed() bool {
	return e.consumed
}

func (e *FocusRequestEvent) Consume() {
	e.consumed = true
}

func (e *FocusRequestEvent) String() string {
	switch e.Target {
	case FocusNext:
		return "FocusRequest Next"
	case FocusPrev:
		return "FocusRequest Prev"
	case FocusFirst:
		return "FocusRequest First"
	case FocusLast:
		return "FocusRequest Last"
	default:
		return fmt.Sprintf("FocusRequest Target=%v", e.Target)
	}
}

//--------------------------------------------------------------------------------
// FocusChangedEvent
//--------------------------------------------------------------------------------

// Wird vom [github.com/tomet/button/ui.EventArea] ausgesandt, wenn sich
// das focusierte Widget (=`Target`) verändert.
type FocusChangedEvent struct {
	// Muß leider `any` und nicht ui.Widget sein, da sonst
	// eine zyklische Abhängigkeit zu `ui` entsteht!
	Target any
}

// Prüft, ob `widget` focusiert ist.
//
// Muß leider `any` sein, da sonst eine zyklische Abhängigkeit
// zu `ui` entsteht!
func (e *FocusChangedEvent) IsFocused(widget any) bool {
	return e.Target == widget
}

// Liefert IMMER false, da auch Widget's, welche den Focus verloren
// haben benachrichtigt werden müssen.
func (e *FocusChangedEvent) IsConsumed() bool {
	return false
}

// Hat keine Funktion (siehe [FocusChangedEvent.IsConsumed]).
func (e *FocusChangedEvent) Consume() {
}

func (e *FocusChangedEvent) String() string {
	return fmt.Sprintf("FocusChanged Target=%v", e.Target)
}

//--------------------------------------------------------------------------------
// GetFocusedWidget
//--------------------------------------------------------------------------------

// Wird von [github.com/tomet/eui/ui.Window.FocusedWidget] verwendet
// um das aktuell fokusierte Widget zu finden.
//
// Dieses Event wird dann von [github.com/tomet/eui/ui.EventArea] beantwortet,
// das dieses Widget für die Focus-Verwaltung zuständig ist.
type GetFocusedWidgetEvent struct {
	FocusedWidget any

	consumed bool
}

func (e *GetFocusedWidgetEvent) Consume() {
	e.consumed = true
}

func (e *GetFocusedWidgetEvent) IsConsumed() bool {
	return e.consumed
}

func (e *GetFocusedWidgetEvent) String() string {
	return fmt.Sprintf("GetFocusedWidget FocusedWidget=%v", e.FocusedWidget)
}
