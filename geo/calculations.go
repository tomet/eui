package geo

import "cmp"

type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func Max[T cmp.Ordered](a, b T) T {
	if b > a {
		return b
	}
	return a
}

func Min[T cmp.Ordered](a, b T) T {
	if b < a {
		return b
	}
	return a
}

func MinMax[T cmp.Ordered](a, b T) (min, max T) {
	if b < a {
		return b, a
	}
	return a, b
}

func CenterOffset(a, b float64) float64 {
	b, a = MinMax(a, b)
	return (a - b) / 2.0
}

func EndOffset(a, b float64) float64 {
	b, a = MinMax(a, b)
	return a - b
}

func Limit[T Numeric](v, min, max T) T {
	if v < min {
		return min
	} else if v > max {
		return max
	}
	return v
}
