package dlg

import "github.com/tomet/buttons/keys"

var (
	nextActionId = 0
)

type Action struct {
	text     string
	tip      string
	shortcut keys.Key
	result   Result
}

func NewConfirmAction(text string) *Action {
	return &Action{text: text, result: Confirmed}
}

func NewRejectAction(text string) *Action {
	return &Action{text: text, result: Rejected}
}

func NewCancelAction(text string) *Action {
	return &Action{text: text, result: Canceled}
}

func (act *Action) SetShortcut(key keys.Key) *Action {
	act.shortcut = key
	return act
}

func (act *Action) SetTip(tip string) *Action {
	act.tip = tip
	return act
}

func (act *Action) Result() Result {
	return act.result
}
