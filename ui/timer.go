package ui

import "time"

type timer struct {
	timeout  time.Time
	callback func()
}

func (t *timer) expired() bool {
	return !time.Now().Before(t.timeout)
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
