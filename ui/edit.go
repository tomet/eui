package ui

import (
	"math"
	"sync"
	"time"

	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
	"github.com/tomet/eui/theme"
	"github.com/tomet/eui/utl"
	"github.com/tomet/tabstops"

	"github.com/tomet/runes"
)

const (
	maxUndoSteps = 10
)

var (
	cursorOn          bool
	cursorToggleTime  time.Time
	cursorOnDuration  = time.Millisecond * 250
	cursorOffDuration = time.Millisecond * 150
	cursorMutex       sync.Mutex
)

type Edit struct {
	w, h    float64
	padding geo.Sides
	area    geo.Area

	undoBufs [][]rune
	redoBufs [][]rune

	buf       []rune
	cursor    int
	mark      int
	targetCol int

	maxLines int
	bols     []int

	keyCmds *EditKeyCmds
	keyMap  keys.KeyMap

	scroller *Scroller

	charWidth   float64
	tabWidth    int
	tabsEnabled bool
	focused     bool

	onChanged func()
}

// Sorgt dafür, daß der Edit-Cursor blinkt.
// func init() {
// go func() {
// cursorOn = true
// cursorToggleTime = time.Now().Add(cursorOnDuration)
// for {
// now := time.Now()
// cursorMutex.Lock()
// oldCursorOn := cursorOn
// if now.After(cursorToggleTime) {
// if !App().IsActive() {
// cursorOn = true
// cursorToggleTime = now.Add(cursorOffDuration)
// } else if cursorOn {
// cursorOn = false
// cursorToggleTime = now.Add(cursorOffDuration)
// } else {
// cursorOn = true
// cursorToggleTime = now.Add(cursorOnDuration)
// }
// }
// cursorMutex.Unlock()
// if oldCursorOn != cursorOn {
// App().RequestRedraw()
// }
// time.Sleep(time.Millisecond * 10)
// }
// }()
// }
// 
// // blendet den Cursor ein und setzt cursorToggleTime auf einen
// Zeitpunkt in cursorOnDuration Millisekunden.
func resetCursorOnTimer() {
	cursorMutex.Lock()
	cursorToggleTime = time.Now().Add(cursorOnDuration)
	cursorOn = true
	cursorMutex.Unlock()
}

// Liefert eine neues [Edit] für eine einzelne Zeile.
//
// Die Höhe ist [github.com/tomet/eui/theme.RowHeight].
//
// [Edit.MaxLines] ist 1.
func SingleLineEdit() *Edit {
	return newEdit().SetMaxLines(1).SetHeight(theme.RowHeight)
}

// Liefert eine neues [Edit] für beliebig viele Zeilen.
//
// Bei bedarf werden Scroll-Leisten eingeblendet.
//
// Breite und Höhe ist jeweils -1.0.
//
// [Edit.MaxLines] ist 0.
func MultiLineEdit() *Edit {
	return newEdit().SetMaxLines(0)
}

func newEdit() *Edit {
	e := &Edit{
		charWidth: theme.MonoFont.MeasureLineWidth("x"),
		bols:      []int{0},
		mark:      -1,
		tabWidth:  4,
		w:         -1,
		h:         -1,
	}

	cmds := &EditKeyCmds{edit: e}
	e.keyCmds = cmds

	e.keyMap = keys.KeyMap{
		keys.M.WithAlt(): keys.Chain(keys.KeyMap{
			keys.A: cmds.JumpToBOL,
			keys.I: cmds.JumpToIOL,
			keys.E: cmds.JumpToEOL,
			keys.B: keys.Chain(keys.KeyMap{
				keys.A: cmds.JumpToBOB,
				keys.E: cmds.JumpToEOB,
			}),
		}),
		keys.Left:                     cmds.JumpLeft,
		keys.Right:                    cmds.JumpRight,
		keys.Down:                     cmds.JumpDown,
		keys.Up:                       cmds.JumpUp,
		keys.Delete:                   cmds.Delete,
		keys.End:                      cmds.JumpToEOL,
		keys.Home:                     cmds.JumpToBOL,
		keys.Home.WithCtrl():          cmds.JumpToBOB,
		keys.End.WithCtrl():           cmds.JumpToEOB,
		keys.H.WithAlt():              cmds.Delete,
		keys.H.WithAlt().WithShift():  cmds.DeleteToNextWord,
		keys.Backspace:                cmds.Backspace,
		keys.Backspace.WithAlt():      cmds.DeleteToPrevWord,
		keys.L.WithAlt():              cmds.JumpRight,
		keys.L.WithAlt().WithShift():  cmds.JumpToNextWord,
		keys.J.WithAlt().WithShift():  cmds.JumpToPrevWord,
		keys.J.WithAlt():              cmds.JumpLeft,
		keys.G.WithCtrl():             cmds.Cancel,
		keys.I.WithAlt():              cmds.JumpUp,
		keys.K.WithAlt():              cmds.JumpDown,
		keys.J.WithCtrl():             cmds.InsertLineBelow,
		keys.O.WithCtrl():             cmds.InsertLineAbove,
		keys.K.WithCtrl():             cmds.CutToEOL,
		keys.B.WithCtrl():             cmds.CutToBOL,
		keys.D.WithAlt():              cmds.Cut,
		keys.Z.WithCtrl():             cmds.Undo,
		keys.Z.WithCtrl().WithShift(): cmds.Redo,
		keys.Z.WithCtrl().WithAlt():   cmds.Redo,
		keys.Period.WithAlt():         cmds.MarkWord,
		keys.Tab:                      cmds.IndentOrFocusNext,
		keys.Tab.WithShift():          cmds.UnIndentOrFocusPrev,
		keys.Return:                   cmds.InsertNewLine,
		keys.Space.WithAlt():          cmds.SetMark,
		keys.A.WithCtrl():             cmds.MarkAll,
	}

	e.scroller = RowScroller(theme.MonoFont.Ascent() + theme.MonoFont.Descent() + theme.MonoFont.LineGap())

	e.updateLines()

	return e
}

//--------------------------------------------------------------------------------
// Size
//--------------------------------------------------------------------------------

func (e *Edit) SetWidth(sizeOrWeight float64) *Edit {
	e.w = sizeOrWeight
	return e
}

func (e *Edit) SetHeight(sizeOrWeight float64) *Edit {
	e.h = sizeOrWeight
	return e
}

//--------------------------------------------------------------------------------
// MaxLines
//--------------------------------------------------------------------------------

func (e *Edit) SetMaxLines(n int) *Edit {
	e.maxLines = geo.Limit(n, 0, math.MaxInt)
	return e
}

func (e *Edit) MaxLines() int {
	return e.maxLines
}

func (e *Edit) MaxLinesReached() bool {
	if e.maxLines == 0 {
		return false
	}
	return e.LinesCount() >= e.maxLines
}

//--------------------------------------------------------------------------------
// Cursor-Position
//--------------------------------------------------------------------------------

func (e *Edit) EOB() int {
	return len(e.buf)
}

// Setzt die aktuelle Cursor-Position. Wird auf einen gültigen Wert limitiert (0 bis inklusive [Edit.EOB]).
//
// Es wird NUR die Cursor-Position verändert, jedoch NICHT zur Position gescrollt!
// Dafür ist [Edit.JumpTo] zuständig.
func (e *Edit) SetCursor(cursor int) *Edit {
	e.cursor = e.LimitPosition(cursor)
	e.updateTargetCol()
	App().RequestRedraw()
	return e
}

// Liefert die Cursor-Position an am Punkt x, y oder -1.
func (e *Edit) PointToPosition(point geo.Point) int {
	if !e.scroller.ViewClipArea().ContainsPoint(point) {
		return -1
	}

	if row := e.scroller.RowAt(point.XY()); row >= 0 {
		line := row + 1
		xOffset := point.X - e.scroller.ViewArea().X
		col := int(xOffset / e.charWidth)
		cursor := e.ColumnToPosition(line, col)
		// falls der Punkt hinter EOL liegt, einfach EOL liefern
		return geo.Min(cursor, e.EOL(line))
	}

	// falls der Punkt innerhalb des Edit-Bereichs ist, jedoch
	// hinter EOB liegt, einfach EOB liefern.
	return e.EOB()
}

func (e *Edit) updateTargetCol() {
	e.targetCol = e.cursor - e.BOL(e.CurrentLine())
}

// Liefert die aktuelle Cursor-Position (0 bis inklusive [Edit.EOB]).
func (e *Edit) Cursor() int {
	return e.cursor
}

// Limitiert `cursor` auf einer Wert von 0 bis inklusive [Edit.EOB].
func (e *Edit) LimitPosition(cursor int) int {
	if cursor < 0 {
		return 0
	}
	if cursor > len(e.buf) {
		return len(e.buf)
	}
	return cursor
}

// Setzt die Cursor-Position mittels [Edit.SetCursor] und scrollt dann
// mittels [Edit.ScrollToCursor] zu dieser Position.
func (e *Edit) JumpTo(cursor int) *Edit {
	e.SetCursor(cursor)
	e.ScrollToCursor()
	return e
}

// Liefert von `pos` an die nächste Wort-Position oder -1.
//
// `pos` wird zuvor mittels [Edit.LimitPosition] getrimmt.
func (e *Edit) NextWordPosition(pos int) int {
	pos = e.LimitPosition(pos)
	return runes.NextBoundary(e.buf, pos, runes.IsGermanWordChar)
}

// Liefert von `pos` an die vorige Wort-Position oder -1.
//
// `pos` wird zuvor mittels [Edit.LimitPosition] getrimmt.
func (e *Edit) PrevWordPosition(pos int) int {
	pos = e.LimitPosition(pos)
	return runes.PrevBoundary(e.buf, pos, runes.IsGermanWordChar)
}

//--------------------------------------------------------------------------------
// Mark
//--------------------------------------------------------------------------------

// Falls ein Bereich markiert ist ([Edit.HasMark]) wird dieser
// als `from` bis `exclTo`-Position geliefert.
//
// Dabei ist `from` immer <= `exclTo`.
//
// Falls KEINE Markierung vorhanden ist, wird die Cursor-Position ([Edit.Cursor]) als
// `from` und als `exclTo` zurückgegeben (also ein 0-Bereich).
func (e *Edit) MarkedRange() (from, exclTo int) {
	if !e.HasMark() {
		return e.cursor, e.cursor
	}
	min, max := geo.MinMax(e.mark, e.cursor)
	return min, max
}

func (e *Edit) HasMark() bool {
	return e.mark >= 0
}

func (e *Edit) Mark() int {
	return e.mark
}

func (e *Edit) SetMark(mark int) *Edit {
	e.mark = e.LimitPosition(mark)
	App().RequestRedraw()
	return e
}

func (e *Edit) ClearMark() *Edit {
	e.mark = -1
	App().RequestRedraw()
	return e
}

func (e *Edit) MarkAll() *Edit {
	e.mark = 0
	e.cursor = e.EOB()
	e.ScrollToCursor()
	App().RequestRedraw()
	return e
}

//--------------------------------------------------------------------------------
// Text
//--------------------------------------------------------------------------------

func (e *Edit) SetText(text string) *Edit {
	e.buf = []rune(text)
	e.undoBufs = e.undoBufs[:0]
	e.redoBufs = e.redoBufs[:0]
	e.cursor = 0
	e.mark = -1
	e.updateLines()
	App().RequestRedraw()
	return e
}

func (e *Edit) Text() string {
	return string(e.buf)
}

//--------------------------------------------------------------------------------
// Draw
//--------------------------------------------------------------------------------

func (e *Edit) drawRow(row int, c *Canvas, a geo.Area) {
	line := row + 1

	if e.HasMark() {
		e.drawMark(line, c, a)
	}

	e.drawRunes(utl.ExpandTabs(e.LineRunes(line), e.tabWidth), c, a)

	cursorMutex.Lock()
	on := cursorOn
	cursorMutex.Unlock()
	if on && e.focused {
		e.drawCursor(line, c, a)
	}
}

func (e *Edit) drawRunes(rs []rune, c *Canvas, a geo.Area) {
	c.SetFont(theme.MonoFont).
		SetAlign(geo.CenterLeft).
		SetPrintColor(theme.White).
		PrintInsideOf(a, rs)
}

func (e *Edit) drawMark(line int, c *Canvas, a geo.Area) {
	from, to := e.MarkedRange()
	bol, eol := e.LineRange(line)

	if from > eol || to < bol {
		return
	}

	markEOL := to > eol

	from = geo.Limit(from, bol, eol)
	to = geo.Limit(to, bol, eol)

	fromCol := e.PositionToColumn(from)
	toCol := e.PositionToColumn(to)

	a.X += float64(fromCol) * e.charWidth
	a.W = float64(toCol-fromCol) * e.charWidth

	if markEOL {
		a.W += e.charWidth
	}

	if App().IsActive() && e.focused {
		c.SetFillColor(theme.PrimaryBlue)
	} else {
		c.SetFillColor(theme.SecondaryBlue)
	}

	c.FillArea(a)
}

func (e *Edit) drawCursor(line int, c *Canvas, a geo.Area) {
	if e.LineContainsPosition(line, e.cursor) {
		col := e.PositionToColumn(e.cursor)
		x := float64(col) * e.charWidth

		cursorArea := a.LeftInsideBar(3.0).MoveRight(x)

		if App().IsActive() {
			c.SetFillColor(theme.CursorColor)
		} else {
			c.SetFillColor(theme.SecondaryBlue)
		}

		c.FillArea(cursorArea)
	}
}

//--------------------------------------------------------------------------------
// Chars
//--------------------------------------------------------------------------------

// Liefert die Rune an Position `cursor`. Falls `cursor` ungültig ist, wird rune(0) geliefert.
func (e *Edit) RuneAt(cursor int) rune {
	if cursor < 0 || cursor >= len(e.buf) {
		return rune(0)
	}
	return e.buf[cursor]
}

//--------------------------------------------------------------------------------
// Lines
//--------------------------------------------------------------------------------

func (e *Edit) updateLines() {
	e.bols = e.bols[:0]

	line := 1
	addBOL := true

	for pos, c := range e.buf {
		if addBOL {
			e.bols = append(e.bols, pos)
			line++
			addBOL = c == '\n'
		} else if c == '\n' {
			addBOL = true
		}
	}

	if addBOL {
		e.bols = append(e.bols, len(e.buf))
	}

	maxColumns := 0
	for line := 1; line <= e.LinesCount(); line++ {
		columns := utl.CountColumns(e.LineRunes(line), e.tabWidth)
		maxColumns = geo.Max(maxColumns, columns)
	}

	if e.LinesCount() == 1 {
		// falls zur eine Zeile vorhanden ist, zur
		// Breite in Zeichen hinzuzählen, damit der Cursor am
		// Zeilenende sichtbar ist!
		maxColumns++
	}

	e.scroller.SetDataWidth(float64(maxColumns) * e.charWidth)
	e.scroller.SetDataRows(e.LinesCount())
}

// Bewegt den Cursor zur Zeile `line` und versucht dabei
// den Cursor auf die "Target-Column" zu plazieren.
//
// So bleibt der Cursor beim Navigieren über Zeilen hinweg
// immer nach Möglichkeit an der gleichen Spalte.
//
// Es wird auch [Edit.ScrollToCursor] aufgerufen.
//
// `line` wird zuvor mittels [Edit.LimitLine] auf eine
// gültige Zeilennummer getrimmt.
func (e *Edit) JumpToLine(line int) *Edit {
	line = e.LimitLine(line)
	bol, eol := e.LineRange(line)
	e.cursor = geo.Min(bol+e.targetCol, eol)
	e.ScrollToCursor()
	return e
}

// Liefert die Länge der Zeile `line` in Runes.
//
// `line` wird zuvor mittels [Edit.LimitLine] auf eine
// gültige Zeilennummer getrimmt.
//
// Dabei wird das ggf. vorhandene NewLine-Zeichen NICHT
// mitgezählt.
//
// Das Ergebenis entspricht also:
//
//	edit.EOL(line) - e.BOL(line)
func (e *Edit) LineLen(line int) int {
	bol, eol := e.LineRange(line)
	return eol - bol
}

// Liefert die Position des ersten Zeichens einer Zeile. Dies
// kann auch ein NewLine-Zeichen sein, falls die Zeile leer ist.
//
// In einer leeren letzen Zeile ist das Ergebnis gleich [Edit.EOB].
func (e *Edit) BOL(line int) int {
	return e.bols[e.LimitLine(line)-1]
}

// Liefert die Position des ersten Nicht-Space/Tab-Zeichens der Zeile.
//
// Dies kann ein Wert von BOL bis einschließlich EOL sein.
func (e *Edit) IOL(line int) int {
	bol, eol := e.LineRange(line)
	for pos := bol; pos < eol; pos++ {
		r := e.buf[pos]
		if r != ' ' && r != '\t' {
			return pos
		}
	}
	return eol
}

// Liefert die Position des letzten Zeichens einer Zeile.
//
// Das ist normalerweise ein NewLine. In der letzten Zeile zeigt
// EOL auf den Ende des Buffers ([Edit.EOB]).
//
// `line` wird dabei zuvor auf eine gültige Zeilennummer getrimmt.
func (e *Edit) EOL(line int) int {
	if line >= e.LinesCount() {
		return e.EOB()
	}
	if line < 1 {
		return 0
	}
	return e.bols[line] - 1
}

// Liefert den Bereich von BOL bis EOL, wobei EOL
// auch auf den Ende des Buffers zeigen kann ([Edit.EOB]).
//
// [Edit.RunesRange](eol, bol) liefert dann also den
// Text der Zeile OHNE NewLine!
//
// `line` wird dabei mittels [Edit.LimitLine] auf eine gültige
// Zeilennummer getrimmt.
func (e *Edit) LineRange(line int) (bol, eol int) {
	line = e.LimitLine(line)
	if line == e.LinesCount() {
		return e.bols[line-1], e.EOB()
	}
	return e.bols[line-1], e.bols[line] - 1
}

// Liefert den Wort-Bereich an der angegebenen Cursor-Position.
//
// Falls sich an der Position kein Wort befinden, wird -1, -1 zurückgegeben.
func (e *Edit) WordRangeAt(pos int) (from, exclTo int) {
	start, length := runes.WordRangeAt(e.buf, pos, runes.IsGermanWordChar)
	if length == 0 {
		return -1, -1
	}
	return start, start + length
}

// Liefert alle Runen von Position `from` bis exklusive `exclTo`.
//
// `from` und `exclTo` werden dabei mit [Edit.LimitPosition] auf eine gültige Position
// getrimmt.
func (e *Edit) RunesRange(from, exclTo int) []rune {
	from, exclTo = geo.MinMax(e.LimitPosition(from), e.LimitPosition(exclTo))
	if from >= len(e.buf) {
		return nil
	}
	return e.buf[from:exclTo]
}

// Liefert alle Runen einer Zeile OHNE das ggf. vorhandene NewLine-Zeichen.
func (e *Edit) LineRunes(line int) []rune {
	bol, eol := e.LineRange(line)
	return e.buf[bol:eol]
}

// Liefert den Text einer Zeile OHNE das ggf. vorhandene NewLine-Zeichen.
func (e *Edit) LineText(line int) string {
	return string(e.LineRunes(line))
}

// Liefert die Anzahl der Zeilen. Ist immer ein Wert >= 1.
func (e *Edit) LinesCount() int {
	return len(e.bols)
}

// Liefert die aktuelle Zeilennummer.
func (e *Edit) CurrentLine() int {
	return e.PositionToLine(e.cursor)
}

// Liefert die Zeile der Position `pos`.
//
// `pos` wird zuvor mit [Edit.LimitPosition] auf einen gültigen Wert
// getrimmt.
func (e *Edit) PositionToLine(pos int) int {
	pos = e.LimitPosition(pos)
	for i, bol := range utl.ReversedSeq2(e.bols) {
		if pos >= bol {
			return i + 1
		}
	}
	return 1
}

// Trimmt `line` auf eine gültige Zeilennummer.
//
// Es wird also ein Wert von 1 bis [Edit.LinesCount] geliefert.
func (e *Edit) LimitLine(line int) int {
	return geo.Limit(line, 1, e.LinesCount())
}

// Prüft, ob sich die Cursor-Position `pos` ein der Zeile `line` befindet.
func (e *Edit) LineContainsPosition(line, pos int) bool {
	bol, eol := e.LineRange(line)
	return pos >= bol && pos <= eol
}

//--------------------------------------------------------------------------------
// Events
//--------------------------------------------------------------------------------

func (e *Edit) OnChanged(cb func()) *Edit {
	e.onChanged = cb
	return e
}

func (e *Edit) changed() {
	if e.onChanged != nil {
		e.onChanged()
	}
}

//--------------------------------------------------------------------------------
// Edit-Funktionen
//--------------------------------------------------------------------------------

// Alle Änderungen am Buffer (e.buf) müssen über diese Funktion
// durchgeführt werden. Diese Funktion hält e.bols syncron und
// ruft ggf. OnChanged auf!
func (e *Edit) replaceRange(from, exclTo int, runes []rune) {
	from = e.LimitPosition(from)
	if exclTo < from {
		exclTo = from
	} else {
		exclTo = e.LimitPosition(exclTo)
	}

	// falls nichts verändert wird, einfach abbrechen.
	if exclTo <= from && len(runes) == 0 {
		return
	}

	App().RequestRedraw()

	e.undoBufs = e.pushStep(e.undoBufs)
	e.redoBufs = e.redoBufs[:0]

	nLines := e.LinesCount()

	// Bereich from bis exclTo löschen
	if diff := exclTo - from; diff > 0 {
		// falls die Zeilenanzahl begrenzt ist...
		if e.maxLines > 0 {
			// wieviele Zeilen werden gelöscht?
			for _, c := range e.buf[from:exclTo] {
				if c == '\n' {
					nLines--
				}
			}
		}

		if e.cursor > from {
			if e.cursor < exclTo {
				e.cursor = from
			} else {
				e.cursor -= diff
			}
		}
		if e.HasMark() && e.mark > from {
			if e.mark < exclTo {
				e.mark = from
			} else {
				e.mark -= diff
			}
		}
		e.buf = append(e.buf[:from], e.buf[exclTo:]...)
	}

	// runes nun einfügen
	if len(runes) > 0 {

		// falls die Anzahl der Zeilen begrenzt ist
		if e.maxLines > 0 {
			// alle überzähligen NewLines in ein Space umwandeln
			copiedRunes := make([]rune, len(runes))
			for i, c := range runes {
				if c == '\n' {
					if nLines >= e.maxLines {
						copiedRunes = copiedRunes[:len(copiedRunes)-1]
						continue
					} else {
						nLines++
					}
				}
				copiedRunes[i] = c
			}

			runes = copiedRunes
		}

		if e.cursor >= from {
			e.cursor += len(runes)
		}
		if e.HasMark() && e.mark >= from {
			e.mark += len(runes)
		}

		before := e.buf[:from]
		after := e.buf[from:]
		runes = append(runes, after...)
		e.buf = append(before, runes...)
	}

	e.updateLines()
	e.updateTargetCol()
	e.changed()
}

// Fügt den Text an der Postion `pos` ein.
//
// Es wird NICHT zur Cursor-Position gescrollt.
//
// [Edit.ScrollToCursor] muss also ggf. separat aufgerufen werden.
func (e *Edit) InsertAt(cursor int, fmtOrArg ...any) *Edit {
	e.replaceRange(cursor, cursor, []rune(utl.FmtOrToStr(fmtOrArg)))
	return e
}

// Löscht den Text von `from` bis exklusive `exclTo`.
//
// Es wird NICHT zur Cursor-Position gescrollt.
//
// [Edit.ScrollToCursor] muss also ggf. separat aufgerufen werden.
func (e *Edit) DeleteRange(from, exclTo int) *Edit {
	e.replaceRange(from, exclTo, nil)
	return e
}

// Ersetzt den Text im Bereich von Position `from` bis exklusive `exclTo` durch
// den angegeben Text.
//
// Der Text wird nur ersetzt, es wird jedoch NICHT zur Cursor-Position gescrollt!
//
// [Edit.ScrollToCursor] muss also ggf. separat aufgerufen werden.
func (e *Edit) ReplaceRange(from, exclTo int, fmtOrArg ...any) *Edit {
	e.replaceRange(from, exclTo, []rune(utl.FmtOrToStr(fmtOrArg)))
	return e
}

// Fügt den Text an der aktuellen Cursor-Position ein bzw. überschreibt
// eine ggf. vorhandene Markierung.
//
// Danach wird die Markierung entfernt und zur Cursor-Position gescrollt.
func (e *Edit) Input(fmtOrArg ...any) *Edit {
	from, to := e.MarkedRange()
	e.replaceRange(from, to, []rune(utl.FmtOrToStr(fmtOrArg)))
	e.ClearMark()
	e.ScrollToCursor()
	return e
}

func (e *Edit) RelativeAreaOfPosition(pos int) geo.Area {
	line := e.PositionToLine(pos)
	rowH := e.scroller.RowHeight()
	col := e.PositionToColumn(pos)

	a := geo.Area{
		X: float64(col) * e.charWidth,
		Y: float64(line-1) * rowH,
		W: e.charWidth,
		H: rowH,
	}

	return a
}

func (e *Edit) ScrollToCursor() *Edit {
	resetCursorOnTimer()
	relArea := e.RelativeAreaOfPosition(e.cursor)
	e.scroller.ScrollToRelativeArea(relArea)
	App().RequestRedraw()
	return e
}

//--------------------------------------------------------------------------------
// Tabs
//--------------------------------------------------------------------------------

// Definiert, was passiert, das Edit-Widget den Focus hat und die
// Tab- bzw. Shift-Tab Taste gedrückt wird.
//
// Falls `enabled` true ist, wird die Zeile eingerückt bzw. mit Shift-Tab ausgerückt.
//
// Ansonsten wird das nächste/vorige Widget focusiert.
func (e *Edit) SetTabsEnabled(enabled bool) *Edit {
	e.tabsEnabled = enabled
	return e
}

func (e *Edit) TabsEnabled() bool {
	return e.tabsEnabled
}

// Setzt die Tabulator-Breite.
//
// Ist per Default 4.
//
// Wird auf einen Wert von 1 bis math.MaxInt getrimmt.
func (e *Edit) SetTabWidth(spaces int) *Edit {
	e.tabWidth = geo.Limit(spaces, 1, math.MaxInt)
	return e
}

func (e *Edit) TabWidth() int {
	return e.tabWidth
}

//--------------------------------------------------------------------------------
// Columns
//--------------------------------------------------------------------------------

// Wandelt die angegeben Cursor-Position in einen Spalten-Index.
func (e *Edit) PositionToColumn(pos int) int {
	line := e.PositionToLine(pos)
	bol := e.BOL(line)
	return tabstops.PositionToColumn(e.LineRunes(line), pos-bol, e.tabWidth)
}

// Wandelt einen Spalten-Index der angegebenen Zeile in eine Cursor-Position.
func (e *Edit) ColumnToPosition(line, col int) int {
	return e.BOL(line) + tabstops.ColumnToPosition(e.LineRunes(line), col, e.tabWidth)
}

//--------------------------------------------------------------------------------
// Undo
//--------------------------------------------------------------------------------

func (e *Edit) cloneBuf() []rune {
	clone := make([]rune, len(e.buf))
	copy(clone, e.buf)
	return clone
}

func (e *Edit) pushStep(steps [][]rune) [][]rune {
	steps = append(steps, e.cloneBuf())
	if len(steps) > maxUndoSteps {
		steps = steps[1:len(steps)]
	}
	return steps
}

func (e *Edit) popStep(steps [][]rune) [][]rune {
	if len(steps) == 0 {
		return steps
	}

	e.buf = steps[len(steps)-1]
	steps = steps[:len(steps)-1]

	e.cursor = e.LimitPosition(e.cursor)
	if e.HasMark() {
		e.mark = e.LimitPosition(e.mark)
	}
	e.updateLines()
	e.updateTargetCol()
	e.ScrollToCursor()
	e.changed()

	App().RequestRedraw()

	return steps
}

func (e *Edit) Undo() *Edit {
	if len(e.undoBufs) > 0 {
		e.redoBufs = e.pushStep(e.redoBufs)
		e.undoBufs = e.popStep(e.undoBufs)
	}
	return e
}

func (e *Edit) Redo() *Edit {
	if len(e.redoBufs) > 0 {
		e.undoBufs = e.pushStep(e.undoBufs)
		e.redoBufs = e.popStep(e.redoBufs)
	}
	return e
}

//--------------------------------------------------------------------------------
// Widget-Interface
//--------------------------------------------------------------------------------

func (e *Edit) PreferredSize() (w, h float64) {
	return e.w, e.h
}

func (e *Edit) Draw(c *Canvas, a geo.Area) {
	e.area = a

	c.SetFillColor(theme.DarkGray).
		FillRoundArea(a, theme.CornerRadius)

	if e.focused {
		if App().IsActive() {
			c.SetStrokeColor(theme.PrimaryBlue)
		} else {
			c.SetStrokeColor(theme.SecondaryBlue)
		}
	} else {
		c.SetStrokeColor(theme.Gray)
	}
	c.SetStrokeWidth(2.0).
		StrokeRoundArea(a, theme.CornerRadius)

	a = a.Shrink(theme.SmallPadding)

	e.scroller.CalculateAreas(e.scroller.DataWidth(), e.scroller.DataWidth(), a)

	e.scroller.Draw(c, a)
	
	c.Clipped(e.scroller.ViewClipArea(), func() {
		for row, rowArea := range e.scroller.RowsAndAreasSeq() {
			e.drawRow(row, c, rowArea)
		}
	})
}

func (e *Edit) HandleEvent(event evt.Event) {
	switch ev := event.(type) {
	case *evt.FocusEvent:
		e.focused = ev.Focused
		return
	case *evt.ShortcutEvent:
		if e.keyMap.Contains(ev.Key) {
			e.keyMap.Invoke(ev.Key)
			ev.Consume()
			return
		}
	case *evt.InputEvent:
		e.Input(ev.Char)
		ev.Consume()
		return
	case *evt.ButtonEvent:
		if ev.IsLeftSingleClickedOn(e.area) {
			App().CurrentPage().FocusWidget(e)
			if pos := e.PointToPosition(ev.Point); pos >= 0 {
				e.ClearMark()
				e.JumpTo(pos)
				print("Start dragging: ", pos, "\n")
				ev.StartDragging(e)
				ev.Consume()
			}
		} else if ev.IsLeftDoubleClickedWithin(e.area) {
			if pos := e.PointToPosition(ev.Point); pos >= 0 {
				if from, to := e.WordRangeAt(pos); from >= 0 {
					e.SetMark(from)
					e.JumpTo(to)
					ev.Consume()
				}
			}
		} else if ev.IsLeftTrippleClickedWithin(e.area) {
			if pos := e.PointToPosition(ev.Point); pos >= 0 {
				line := e.PositionToLine(pos)
				e.SetMark(e.BOL(line))
				e.JumpTo(e.EOL(line))
				ev.Consume()
			}
		}
	case *evt.MouseMovedEvent:
		if ev.IsDraggingSource(e) {
			print("Dragging ", ev.Point.String(), " ", ev.DragStart.String(), "\n")
			if startPos := e.PointToPosition(ev.DragStart); startPos >= 0 {
				if pos := e.PointToPosition(ev.Point); pos >= 0 {
					print(" Mark from ", startPos, " to ", pos, "\n")
					if startPos != pos {
						if !e.HasMark() {
							e.SetMark(startPos)
						}
						e.JumpTo(pos)
						App().RequestRedraw()
						ev.Consume()
					}
				}
			}
		}
	}

	if !event.IsConsumed() {
		e.scroller.HandleEvent(event)
	}
}
