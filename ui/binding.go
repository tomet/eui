package ui

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
	
	"github.com/tomet/eui/utl"
)

//--------------------------------------------------------------------------------
// Binding
//--------------------------------------------------------------------------------

// Das Interface, mit dem das Widget arbeitet ([TableColumn.SetBinding])
type Binding[T any] interface {
	Text(T) string
	Compare(a, b T) int
}

//--------------------------------------------------------------------------------
// ValueBinding
//--------------------------------------------------------------------------------

// Binding für Wert-Typen, wie z.B `string` oder `int`.
type ValueBinding[VAL any] struct {
	formatter func(VAL) string
	comparer  func(VAL, VAL) int
}

// Erzeugt eine neue Wert-Bindung.
//
//	strBinding := NewValueBinding[string]().SetFormat("%20s")
//	floatBinding := NewValueBinding[float64].SetFormat("%5.2f")
func NewValueBinding[VAL any]() *ValueBinding[VAL] {
	return &ValueBinding[VAL]{}
}

// Diese Comparer-Funktion anstatt von [cmp.Compare] verwenden.
func (b *ValueBinding[VAL]) SetComparer(comparer func(VAL, VAL) int) *ValueBinding[VAL] {
	b.comparer = comparer
	return b
}

// Erzeugt einen Formatter, welcher den Wert mittels [fmt.Sprintf](`format`) formattiert.
func (b *ValueBinding[VAL]) SetFormat(format string) *ValueBinding[VAL] {
	b.formatter = func(v VAL) string {
		return fmt.Sprintf(format, v)
	}
	return b
}

func (b *ValueBinding[VAL]) SetFormatter(formatter func(VAL) string) *ValueBinding[VAL] {
	b.formatter = formatter
	return b
}

func (b *ValueBinding[VAL]) Text(v VAL) string {
	if b.formatter == nil {
		return fmt.Sprintf("%v", v)
	}
	return b.formatter(v)
}

func (b *ValueBinding[VAL]) Compare(valA, valB VAL) int {
	if b.comparer == nil {
		return 0
	}
	return b.comparer(valA, valB)
}

//--------------------------------------------------------------------------------
// PropertyBinding
//--------------------------------------------------------------------------------

// Binding für Eigenschaften eines Objekts.
type PropertyBinding[OBJ, VAL any] struct {
	getter    func(OBJ) VAL
	formatter func(VAL) string
	comparer  func(VAL, VAL) int
}

// Verwendet den `getter` um den Wert eines Objekts zu holen.
//
//	nameBinding := NewPropertyBinding((*Person).Name)
func NewPropertyBinding[OBJ, VAL any](getter func(OBJ) VAL) *PropertyBinding[OBJ, VAL] {
	return &PropertyBinding[OBJ, VAL]{
		getter: getter,
	}
}

func (b *PropertyBinding[OBJ, VAL]) SetFormatter(formatter func(VAL) string) *PropertyBinding[OBJ, VAL] {
	b.formatter = formatter
	return b
}

func (b *PropertyBinding[OBJ, VAL]) SetFormat(format string) *PropertyBinding[OBJ, VAL] {
	b.formatter = func(v VAL) string {
		return fmt.Sprintf(format, v)
	}
	return b
}

func (b *PropertyBinding[OBJ, VAL]) SetComparer(comparer func(valA, valB VAL) int) *PropertyBinding[OBJ, VAL] {
	b.comparer = comparer
	return b
}

func (b *PropertyBinding[OBJ, VAL]) Text(obj OBJ) string {
	if b.formatter == nil {
		return fmt.Sprintf("%v", b.getter(obj))
	}
	return b.formatter(b.getter(obj))
}

func (b *PropertyBinding[OBJ, VAL]) Compare(objA, objB OBJ) int {
	if b.comparer == nil {
		return 0
	}
	return b.comparer(b.getter(objA), b.getter(objB))
}

//--------------------------------------------------------------------------------
// StringPropertyBinding
//--------------------------------------------------------------------------------

// Erzeugt eine Bindung an ein String-Property.
//
// Dabei wird ein Comparer gesetzt, welcher die Strings zuerst ein
// Kleinbuchstaben wandelt und dann mittels [github.com/tomet/eui/utl.CompareStringsGerman] vergleicht.
func StringPropertyBinding[OBJ any](getter func(OBJ) string) *PropertyBinding[OBJ, string] {
	return NewPropertyBinding(getter).
		SetComparer(func(a, b string) int {
			return utl.CompareStringsGerman(strings.ToLower(a), strings.ToLower(b))
		}).
		SetFormatter(func(s string) string { return s })
}

//--------------------------------------------------------------------------------
// IntPropertyBinding
//--------------------------------------------------------------------------------

// Erzeugt eine Bindung an eine int-Property.
//
// Als Comparer wird [cmp.Compare] verwendet.
//
// Als Formatter wird [strconv.Itoa] verwendet.
func IntPropertyBinding[OBJ any](getter func(OBJ) int) *PropertyBinding[OBJ, int] {
	return NewPropertyBinding(getter).
		SetComparer(cmp.Compare).
		SetFormatter(strconv.Itoa)
}
