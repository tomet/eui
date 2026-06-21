package geo

import "time"

// Z.B. für den Slide-Effekt eines [ui.Pager]'s.
type Anim struct {
	progress float64
	step     float64
	reverse  bool
}

// Erzeugt eine Animation mit einer Dauer von
// 0,8 Sekunden (800 ms).
func NewAnim() *Anim {
	a := &Anim{}
	a.SetDuration(time.Millisecond * 500)
	return a
}

// Setzt die gesamte Dauer der Animation.
//
// Es wird von 60 Frames pro Sekunde ausgegeben.
func (a *Anim) SetDuration(dur time.Duration) *Anim {
	oneFrame := 1.0 / 60.0
	frames := dur.Seconds() / oneFrame
	a.step = 1.0 / frames
	return a
}

func (a *Anim) SetReverse(reverse bool) *Anim {
	a.reverse = reverse
	return a
}

func (a *Anim) IsReverse() bool {
	return a.reverse
}

// Erhöht [Anim.Progress] um einen Step.
//
// Sollte für jeden Frame einmal aufgerufen werden.
func (a *Anim) Step() *Anim {
	a.progress += a.step
	if a.progress > 1.0 {
		a.progress = 1.0
	}
	return a
}

// Ist [Anim.Progress] bereits 1.0?
func (a *Anim) IsDone() bool {
	return a.progress >= 1.0
}

// Liefert einen Wert von 0.0 bis 1.0.
func (a *Anim) Progress() float64 {
	if a.reverse {
		return 1.0 - a.progress
	}
	return a.progress
}

// Liefert einen Wert von 0.0 bis 1.0.
//
// Dabei startet der Progress langsam, wird dann schneller
// und endet wieder langsam.
func (a *Anim) EasedProgress() float64 {
	t := a.Progress()

	p := t * t * (3.0 - 2.0*t)
	
	if p > 1.0 {
		return 1.0
	} else if p < 0.0 {
		return 0.0
	}

	return p
}
