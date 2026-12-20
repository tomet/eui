package evt

import (
	"fmt"

	"github.com/tomet/eui/geo"
)

type Dragging struct {
	source any
	start  geo.Point
}

func (d *Dragging) IsSource(source any) bool {
	if d == nil {
		return false
	}
	return d.source == source
}

func (d *Dragging) Source() any {
	if d == nil {
		return nil
	}
	return d.source
}

func (d *Dragging) Start() geo.Point {
	if d == nil {
		return geo.NoPoint
	}
	return d.start
}

func (d *Dragging) String() string {
	if d == nil {
		return "not dragging"
	}
	return fmt.Sprintf("dragging %v from %s", d.source, d.start)
}
