package dlg

import (
	"slices"

	"github.com/tomet/eui/clr"
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
	"github.com/tomet/eui/theme"
	"github.com/tomet/eui/ui"
)

type Dialog struct {
	anim *geo.Anim

	eventArea *ui.EventArea
	box       *ui.Bar
	content   *ui.Bar
	eui   *ui.Bar

	actions []*Action
	result  Result
}

func NewDialog() *Dialog {
	eui := ui.Row().SetWidth(ui.Fit)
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
			eui,
		)

	eventArea := ui.NewEventArea().
		SetWindowCloseable(false).
		SetChild(box)

	return &Dialog{
		eventArea: eventArea,
		box:       box,
		content:   content,
		eui:   eui,
	}
}

func (dlg *Dialog) KeyMap() keys.KeyMap {
	return dlg.eventArea.KeyMap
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
	dlg.eui.Clear()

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

		dlg.eui.Add(btn)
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
		maxYOffset := area.BottomY() - boxArea.Y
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
