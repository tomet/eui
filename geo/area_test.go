package geo

import (
	"testing"

	"github.com/tomet/assert"
)

func TestArea_Intersect(t *testing.T) {
	tests := []struct {
		A Area
		B Area
		C Area
	}{
		{
			A: Area{0, 0, 10, 10},
			B: Area{5, 5, 10, 10},
			C: Area{5, 5, 5, 5},
		},
		{
			A: Area{5, 5, 10, 10},
			B: Area{0, 0, 10, 10},
			C: Area{5, 5, 5, 5},
		},
		{
			A: Area{0, 0, 10, 10},
			B: Area{1, 1, 4, 4},
			C: Area{1, 1, 4, 4},
		},
		{
			A: Area{1, 1, 9, 9},
			B: Area{0, 0, 5, 5},
			C: Area{1, 1, 4, 4},
		},
		{
			A: Area{0, 0, 5, 5},
			B: Area{5, 5, 5, 5},
			C: Area{0, 0, 0, 0},
		},
		{
			A: Area{0, 0, 5, 5},
			B: Area{0, 7, 5, 5},
			C: Area{0, 0, 0, 0},
		},
		{
			A: Area{5, 0, 10, 10},
			B: Area{0, 5, 10, 10},
			C: Area{5, 5, 5, 5},
		},
	}

	for _, test := range tests {
		c := test.A.Intersect(test.B)
		t.Logf("%s %s = %s\n", test.A, test.B, test.C)
		assert.Equal(t, c.String(), test.C.String())
	}
}
