package ui

import (
	"fmt"
	"strings"

	"github.com/tomet/buttons/dbg"
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
)

type drawArgs struct {
	canvas *Canvas
	area   geo.Area
}

type loop struct {
	index   int
	drawCh  chan *drawArgs
	eventCh chan evt.Event
	ackCh   chan struct{}

	eventDone bool
	done      bool
}

func newLoop(index int) *loop {
	return &loop{
		index:   index,
		drawCh:  make(chan *drawArgs),
		eventCh: make(chan evt.Event),
		ackCh:   make(chan struct{}),
	}
}

func (l *loop) run() {
	name := strings.Repeat("    ", l.index) + l.String()
	dbg.Info(DebugLoops, "%s started.", name)
	for !l.done {
		select {
		case drawArgs, ok := <-l.drawCh:
			if ok {
				for _, layer := range Win.layers {
					layer.Draw(drawArgs.canvas, drawArgs.area)
				}
			}
			l.ackCh <- struct{}{}
		case event, ok := <-l.eventCh:
			l.eventDone = false
			if ok {
				if layer := Win.TopLayer(); layer != nil {
					_, mouseMoved := event.(*evt.MouseMovedEvent)
					if !mouseMoved {
						dbg.Info(DebugLoops, "%s handle event %s.", name, event)
					}
					layer.HandleEvent(event)
					if !mouseMoved {
						dbg.Info(DebugLoops, "%s event handled. IsConsumed=%v", name, event.IsConsumed())
					}
				}
			}
			if !l.eventDone {
				l.ackCh <- struct{}{}
			}
		}
	}
	App.loops = App.loops[:len(App.loops)-1]
	dbg.Info(DebugLoops, "%s done.", name)
}

func (l *loop) quit() {
	l.done = true
}

func (l *loop) String() string {
	return fmt.Sprintf("Loop-%d", l.index)
}
