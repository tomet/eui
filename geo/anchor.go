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
// Dabei ist egal, ob `a` oder `b` der größere Wert ist.
//
//	totalW := 100.0
//	w := 10.0
//	Start.CalcOffset(totalW, w) // 0.0
//	End.CalcOffset(totalW, w) // 90.0
//	Center.CalcOffset(totalW, w) // 45.0
//
//	// Oder:
//	End.CalcOffset(w, totalW) // 90.0
func (an Anchor) CalcOffset(sizeA, sizeB float64) float64 {
	switch an {
	case Middle:
		return CenterOffset(sizeA, sizeB)
	case End:
		return EndOffset(sizeA, sizeB)
	default:
		return 0.0
	}
}
