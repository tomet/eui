package dim

type Dim struct {
	W int
	H int
}

var (
	Zero = Dim{W: 0, H: 0}
)

func (d Dim) Size() (w, h int) {
	return d.W, d.H
}

func (d Dim) Width() int {
	return d.W
}

func (d Dim) Height() int {
	return d.H
}

func (d Dim) IsZero() bool {
	return d == Zero
}

