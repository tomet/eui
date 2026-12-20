package evt

import (
	"github.com/tomet/eui/geo"
	"github.com/tomet/eui/keys"
)

// Wird nur als Markierungsinterface für [MouseMovedEvent] benötigt.
type TipLike interface {
	Text() string
	Shortcut() keys.Key
	WidgetArea() geo.Area
}
