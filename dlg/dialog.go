package dlg

import (
	"slices"

	"github.com/tomet/eui/keys"
	"github.com/tomet/eui/theme"
	"github.com/tomet/eui/ui"
)

type Dialog struct {
	page *ui.Page

	content *ui.Bar
	buttons *ui.Bar

	actions []*Action
	result  Result
}

func NewDialog() *Dialog {
	buttons := ui.Row().SetWidth(ui.Fit)
	content := ui.VBar().SetWidth(ui.Fit).SetHeight(ui.Fit)

	box := ui.VBar().
		SetPadding(theme.Padding).
		SetWidth(ui.Fit).
		SetHeight(ui.Fit).
		SetBg(theme.Gray).
		SetCornerRadius(theme.CornerRadius).
		Add(
			content,
			ui.Space(theme.BigSpace),
			buttons,
		)

	background := ui.VBar().Add(
		ui.Space(-1),
		box,
		ui.Space(-1),
	)

	page := ui.NewPage().
		SetWindowClosable(false).
		SetChild(background)

	return &Dialog{
		page:    page,
		content: content,
		buttons: buttons,
	}
}

func (dlg *Dialog) KeyMap() keys.KeyMap {
	return dlg.page.KeyMap()
}

func (dlg *Dialog) Content() *ui.Bar {
	return dlg.content
}

func (dlg *Dialog) SetActions(actions ...*Action) *Dialog {
	slices.SortFunc(actions, func(a, b *Action) int {
		return int((-a.result) - (-b.result))
	})
	dlg.actions = actions
	return dlg
}

func (dlg *Dialog) InvokeAction(action *Action) {
	dlg.result = action.result
	ui.App.PopPage()
}

func (dlg *Dialog) Run() Result {
	dlg.buttons.Clear()

	var btn *ui.Button

	for i, action := range dlg.actions {
		cb := func() {
			dlg.InvokeAction(action)
		}

		if i == 0 {
			btn = ui.PrimaryButton(action.text, cb)
		} else {
			btn = ui.NewButton(action.text, cb)
		}

		btn.SetTipText(action.tip).
			SetShortcut(action.shortcut)

		dlg.buttons.Add(btn)
	}

	ui.App.PushPageOnNewLayer(dlg.page)

	return dlg.result
}
