package dlg

import (
	"slices"

	"github.com/tomet/buttons/clr"
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
	"github.com/tomet/buttons/keys"
	"github.com/tomet/buttons/theme"
	"github.com/tomet/buttons/ui"
)

type Dialog struct {
	anim *geo.Anim

	eventArea *ui.EventArea
	box       *ui.Bar
	content   *ui.Bar
	buttons   *ui.Bar

	actions []*Action
	result  Result
}

func NewDialog() *Dialog {
	eventArea := ui.NewEventArea().SetWindowCloseable(false)

	buttons := ui.Row().SetWidth(ui.Fit)
	content := ui.VBar().SetWidth(ui.Fit).SetHeight(ui.Fit)

	box := ui.VBar().
		SetPadding(theme.Padding).
		SetWidth(ui.Fit).
		SetHeight(ui.Fit).
		SetBg(theme.DarkGray).
		SetCornerRadius(theme.CornerRadius).
		Add(content).
		AddSpace(theme.BigSpace).
		Add(buttons)

	eventArea.SetChild(box)

	return &Dialog{
		eventArea: eventArea,
		box:       box,
		content:   content,
		buttons:   buttons,
	}
}

func (dlg *Dialog) Keymap() keys.Keymap {
	return dlg.eventArea.Keymap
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
	dlg.anim = geo.NewAnim().SetReverse(true)
}

func (dlg *Dialog) Run() Result {
	oldCloseable := ui.Win.Closeable()
	ui.Win.SetCloseable(false)
	defer ui.Win.SetCloseable(oldCloseable)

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

		btn.SetTip(action.tip).
			SetShortcut(action.shortcut)

		dlg.buttons.Add(btn)
	}

	dlg.anim = geo.NewAnim()

	ui.Win.PushLayer(dlg)
	ui.App.RunNewLoop()
	ui.Win.PopLayer()

	return dlg.result
}

func (dlg *Dialog) PreferredSize() (w, h float64) {
	return -1.0, -1.0
}

func (dlg *Dialog) Draw(c *ui.Canvas, area geo.Area) {
	c.SetFillColor(clr.Black.WithAlpha(0x80)).
		FillArea(area)

	if dlg.anim == nil {
		return
	}

	boxArea := geo.AreaOfSize(dlg.box.PreferredSize()).CenterInsideOf(area)

	if dlg.anim.IsDone() {
		if dlg.anim.IsReverse() {
			dlg.anim = nil
			ui.App.QuitTopLoop()
			return
		}
	} else {
		maxYOffset := area.Y2() - boxArea.Y
		yOffset := maxYOffset * (1.0 - dlg.anim.EasedProgress())
		boxArea.Y += yOffset
		dlg.anim.Step()
	}

	dlg.box.Draw(c, boxArea)
}

func (dlg *Dialog) HandleEvent(event evt.Event) {
	if dlg.anim == nil || dlg.anim.IsDone() {
		dlg.eventArea.HandleEvent(event)
	}
}
