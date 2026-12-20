package ui

type RadioGroup[T comparable] struct {
	value     T
	buttons   []*Button
	values    []T
	onChanged func()
}

func NewRadioGroup[T comparable]() *RadioGroup[T] {
	return &RadioGroup[T]{}
}

func (rg *RadioGroup[T]) AddButton(btn *Button, value T) *RadioGroup[T] {
	rg.buttons = append(rg.buttons, btn)
	rg.values = append(rg.values, value)
	if btn.checked {
		rg.value = value
	}
	btn.activateRadioButton = func() {
		rg.SetValue(value)
	}
	return rg
}

func (rg *RadioGroup[T]) ButtonValue(btn *Button) T {
	for i, btn2 := range rg.buttons {
		if btn == btn2 {
			return rg.values[i]
		}
	}
	var none T
	return none
}

func (rg *RadioGroup[T]) SetValue(val T) *RadioGroup[T] {
	changed := rg.value != val
	rg.value = val
	for i, btnVal := range rg.values {
		rg.buttons[i].checked = btnVal == val
	}
	if changed && rg.onChanged != nil {
		rg.onChanged()
	}
	App.WakeUp()
	return rg
}

func (rg *RadioGroup[T]) Value() T {
	return rg.value
}

func (rg *RadioGroup[T]) OnChanged(cb func()) *RadioGroup[T] {
	rg.onChanged = cb
	return rg
}
