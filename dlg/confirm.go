package dlg

import (
	"github.com/tomet/buttons/keys"
	"github.com/tomet/buttons/ui"
	"github.com/tomet/buttons/utl"
)

func Confirm(actionText string, fmtOrArg ...any) bool {
	dlg := NewDialog()

	lbl := ui.NewLabel(utl.FmtOrToStr(fmtOrArg))

	dlg.Content().Add(lbl)

	confirmAction := NewConfirmAction(actionText).
		SetTip(actionText + " bestätigen.").
		SetShortcut(keys.F10)

	dlg.SetActions(confirmAction, Cancel)

	return dlg.Run().IsConfirmed()
}
