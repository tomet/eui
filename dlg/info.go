package dlg

import (
	"github.com/tomet/buttons/ui"
	"github.com/tomet/buttons/utl"
)

func Info(fmtOrArg ...any) {
	msg := utl.FmtOrToStr(fmtOrArg)
	dlg := NewDialog()

	msgLbl := ui.NewLabel(msg).SetHeight(ui.Fit).SetWidth(ui.Fit)

	dlg.Content().Add(msgLbl)
	dlg.SetActions(Close)

	dlg.Run()
}
