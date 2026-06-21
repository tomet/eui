package utl

import (
	"fmt"
)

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
