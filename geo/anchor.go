package geo

// Definiert die Position entlang einer Achse/Linie.
type Anchor int

const (
	// am Anfang der Achse
	Start = Anchor(iota)
	// in der Mitte der Achse
	Middle
	// am Ende der Achse
	End
)

// Berechnet den Offset für die entsprechende Ausrichtung.
//
// Dabei wird immer `src` an `dst` ausgerichtet.
//
// Wenn `src` grösser als `dst` ist, kann auch ein negativer
// Offset geliefert werden!
//
//	totalW := 100.0
//	w := 10.0
//	Start.CalcOffset(w, totalW) // 0
//	End.CalcOffset(w, totalW) // 90
//	Center.CalcOffset(w, totalW) // 45
func (an Anchor) CalcOffset(src, dst int) int {
	switch an {
	case Middle:
		return CenterOffset(src, dst)
	case End:
		return EndOffset(src, dst)
	default:
		return 0
	}
}
