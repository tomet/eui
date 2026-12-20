package geo

import (
	"cmp"
	"math"
)

type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func MinMax[T cmp.Ordered](a, b T) (min, max T) {
	if b < a {
		return b, a
	}
	return a, b
}

func CenterOffset(src, dst int) int {
	return RoundedHalf(dst - src)
}

func EndOffset(src, dst int) int {
	return dst - src
}

func DivideAndRound[T, V Numeric](a T, b V) int {
	return int(float64(a)/float64(b) + 0.5)
}

func MultiplyAndRound[T, V Numeric](a T, b V) int {
	return int(float64(a)*float64(b) + 0.5)
}

func DivideAndFloor[T, V Numeric](a T, b V) int {
	return int(float64(a) / float64(b))
}

func DivideAndCeil[T, V Numeric](a T, b V) int {
	return int(math.Ceil(float64(a) / float64(b)))
}

func Round(v float64) int {
	return int(v + 0.5)
}

func RoundedHalf[T Numeric](v T) int {
	return int(float64(v)/2.0 + 0.5)
}

func Limit[T Numeric](v, min, max T) T {
	if v < min {
		return min
	} else if v > max {
		return max
	}
	return v
}
