package dlg

import "github.com/tomet/buttons/keys"

var (
	Close = NewCancelAction("Schließen").
		SetShortcut(keys.Return).
		SetTip("Dialog schließen.")

	Save = NewConfirmAction("Speichern").
		SetShortcut(keys.F10).
		SetTip("Eingaben speichern")

	DontSave = NewRejectAction("Verwerfen").
			SetTip("Eingabe NICHT speichern.")

	Cancel = NewCancelAction("Abbrechen").
		SetShortcut(keys.Escape).
		SetTip("Dialog abbrechen.")
)
