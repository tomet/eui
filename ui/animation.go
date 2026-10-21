package ui

import (
	"sync/atomic"
	"time"
)

// Repräsentiert eine laufende Animation.
//
// Eine nil-Animation gilt als fertige Animation: [Animation.IsDone] liefert `true` und
// [Animation.Progress] liefert 1.0.
type Animation struct {
	startTime time.Time
	done      atomic.Bool
	config    AnimationConfig
}


// Wurde die Animation mit [AnimationConfig.WithReverse] == `true` gestartet?
//
// Falls ja, zählt [Animation.Progress] von 1.0 bis 0.0 runter.
func (anim *Animation) IsReverse() bool {
	return anim != nil && anim.config.reverse
}

// Ist die Animation abgeschlossen?
func (anim *Animation) IsDone() bool {
	return anim == nil || anim.done.Load()
}

// Liefert einen Wert von 0.0 bis 1.0 bzw.
// von 1.0 bis 0.0, falls die Animation mit [AnimationConfig.WithReverse] == `true` gestartet wurde.
func (anim *Animation) Progress() float64 {
	elapsed := time.Since(anim.startTime)
	
	if elapsed >= anim.config.duration {
		if anim.IsReverse() {
			return 0.0
		}
		return 1.0
	}

	progress := elapsed.Seconds() / anim.config.duration.Seconds()

	if anim.config.eased {
		progress = progress * progress * (3.0 - 2.0*progress)
	}
	
	if anim.config.reverse {
		progress = 1.0 - progress
	}
	
	if progress > 1.0 {
		return 1.0
	} else if progress < 0.0 {
		return 0.0
	}

	return progress
}
