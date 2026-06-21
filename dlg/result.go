package dlg

// Ein [Dialog] liefert ein [Result] als Ergebnis.
//
// Es gibt drei mögliche Results: [Canceled], [Rejected] und [Confirmed].
type Result int

const (
	// für "Abbrechen"-Buttons
	Canceled = Result(iota)
	// für "Nein"- oder "Verwerfen"-Buttons 
	Rejected
	// für "Ja"- oder "Speichern"-Buttons
	Confirmed
)

func (r Result) IsConfirmed() bool {
	return r == Confirmed
}

func (r Result) IsCanceled() bool {
	return r == Canceled
}

func (r Result) IsRejected() bool {
	return r == Rejected
}
