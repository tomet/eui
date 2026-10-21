package ui

type timer struct {
	expired  bool
	callback func()
}

func (t *timer) done() bool {
	return t.callback == nil
}

func (t *timer) fire() {
	if t.callback != nil {
		cb := t.callback
		t.callback = nil
		cb()
	}
}
