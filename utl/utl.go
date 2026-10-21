package utl

import (
	"cmp"
	"fmt"
	"iter"
	"unicode/utf8"
)

func Max[T cmp.Ordered](a, b T) T {
	if b > a {
		return b
	}
	return a
}

func FmtOrToStr(args []any) string {
	if len(args) == 0 {
		return ""
	}

	if len(args) > 1 {
		return fmt.Sprintf(ToStr(args[0]), args[1:]...)
	}

	return ToStr(args[0])
}

func ToStr(arg any) string {
	switch v := arg.(type) {
	case string:
		return v
	case rune:
		return string(v)
	case []rune:
		return string(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func ToStrs(args []any) []string {
	strs := make([]string, len(args))
	for i, arg := range args {
		strs[i] = ToStr(arg)
	}
	return strs
}

//--------------------------------------------------------------------------------
// German
//--------------------------------------------------------------------------------

var (
	umlautsMap = map[rune]rune{
		'ä': 'a',
		'ü': 'u',
		'ö': 'o',
		'Ä': 'A',
		'Ü': 'U',
		'Ö': 'O',
		'ß': 's',
	}
)

// Vergleicht zwei Zeichen und liefert -1, falls `c1` kleiner als `c2` (A < Z) ist.
//
// Bei zwei gleichen Zeichen wird 0 geliefert. Falls `c1` größer als `c2` ist (Z > A) wird 1 geliefert.
//
// Es werden auch deutsche Umlaute berücksichtigt, wobei Umlaute immer nach den entsprechenen Vokalen
// gereiht werden (A < Ä).
func CompareRunesGerman(c1, c2 rune) int {
	if c1 == c2 {
		return 0
	}

	if tr, ok := umlautsMap[c1]; ok {
		if c2 == tr {
			return 1
		}
		c1 = tr
	}

	if tr, ok := umlautsMap[c2]; ok {
		if c1 == tr {
			return -1
		}
		c2 = tr
	}

	if c1 < c2 {
		return -1
	}

	return 1
}

// Vergleicht zwei Strings unter Berücksichtigung der deutschen Umlaute (siehe [CompareCharGerman]).
//
// Liefert -1, 0, oder 1.
func CompareStringsGerman(s1, s2 string) int {
	for len(s1) > 0 && len(s2) > 0 {
		r1, i1 := utf8.DecodeRuneInString(s1)
		r2, i2 := utf8.DecodeRuneInString(s2)

		diff := CompareRunesGerman(r1, r2)
		if diff != 0 {
			return diff
		}

		s1 = s1[i1:]
		s2 = s2[i2:]
	}

	return len(s1) - len(s2)
}

func ExpandTabs(rs []rune, tabWidth int) []rune {
	expanded := make([]rune, 0, len(rs))

	for _, r := range rs {
		if r == '\t' {
			spaces := tabWidth - (len(expanded) % tabWidth)
			for spaces > 0 {
				expanded = append(expanded, ' ')
				spaces--
			}
		} else {
			expanded = append(expanded, r)
		}
	}

	return expanded
}

func CountColumns(rs []rune, tabWidth int) int {
	cols := 0
	for _, r := range rs {
		if r == '\t' {
			cols += (tabWidth - (cols % tabWidth))
		} else {
			cols++
		}
	}
	return cols
}

func ReversedSeq2[S ~[]T, T any](s S) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i := len(s) - 1; i >= 0; i-- {
			if !yield(i, s[i]) {
				return
			}
		}
	}
}

func NextTabStop(col, tabWidth int) int {
	return col + (tabWidth - (col % tabWidth))
}
