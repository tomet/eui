package dlg

import (
	"github.com/tomet/eui/theme"
	"github.com/tomet/eui/ui"
	"github.com/tomet/eui/utl"
)

func Info(fmtOrArg ...any) {
	msg := utl.FmtOrToStr(fmtOrArg)
	dlg := NewDialog()

	msgLbl := ui.NewLabel(msg).SetHeight(ui.Fit).SetWidth(ui.Fit)

	dlg.Content().Add(msgLbl)
	dlg.SetActions(Close)

	dlg.Run()
}

func Warn(fmtOrArg ...any) {
	msg := utl.FmtOrToStr(fmtOrArg)
	dlg := NewDialog()

	msgLbl := ui.NewLabel(msg).SetHeight(ui.Fit).SetWidth(ui.Fit).SetFg(theme.Red)

	dlg.Content().Add(msgLbl)
	dlg.SetActions(Close)

	dlg.Run()
}
