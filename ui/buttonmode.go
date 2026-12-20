package ui

type buttonMode int

const (
	clickButtonMode = buttonMode(iota)
	checkBoxMode
	radioButtonMode
)

func (m buttonMode) isCheckButton() bool {
	return m == checkBoxMode
}

func (m buttonMode) isRadioButton() bool {
	return m == radioButtonMode
}

func (m buttonMode) isClickButton() bool {
	return m == clickButtonMode
}
