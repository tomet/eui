package ui

import "time"

type AnimationConfig struct {
	// Die Dauer der Animation
	duration time.Duration
	// Soll der Progress von 1.0 bis 0.0 rückwärts laufen?
	reverse bool
	// Soll der Progress langsam starten, schneller werden und dann
	// wieder langsamer werden?
	eased bool
	// Wird nach dem Ende der Animation als Callback im App-Thread
	// aufgerufen
	onDone func()
}

// Liefert eine Kopie der Default-Konfiguration ([DefaultAnimationConfig]).
//
//		animation := AnimConfig().
//	                   WithDuration(time.Millisecond * 900).
//		               WithReverse(true).
//		               WithOnDone(func() { print("Animation done\n") }.
//		               Start()
func AnimConfig() *AnimationConfig {
	return &AnimationConfig{
		duration: time.Millisecond * 400,
		eased:    true,
	}
}

// Setzt die Dauer der *AnimationConfig.
//
// Default sind 600 Millisekunden.
func (ac *AnimationConfig) SetDuration(dur time.Duration) *AnimationConfig {
	ac.duration = dur
	return ac
}

// Soll die Animation rückwärts verlaufen?
//
// Falls `reverse` `true` ist, verläuft der [Animation.Progress] von 1.0 bis 0.0.
//
// Default ist `false`.
func (ac *AnimationConfig) SetReverse(reverse bool) *AnimationConfig {
	ac.reverse = reverse
	return ac
}

// Callback-Funktion, welche aufgerufen werden soll, sobald die [Animation] fertig
// ist ([Animation.IsDone] liefert `true`).
//
// Der Callback wird mittels [App().AddCallback] und [App().RequestUpdate] in App-Thread ausgeführt.
func (ac *AnimationConfig) OnDone(cb func()) *AnimationConfig {
	ac.onDone = cb
	return ac
}

// Soll die [Animation] langsam starten, dann schneller werden und wieder
// langsam enden (easing)?
//
// Default ist `true`.
func (ac *AnimationConfig) SetEased(eased bool) *AnimationConfig {
	ac.eased = eased
	return ac
}

// Startet die [Animation] mit den Einstellungen der [*AnimationConfig].
//
// Danach wird [Application.RequestRedraw] alle 1/60 Sekunden aufgerufen,
// bis [Animation.IsDone] `true` liefert.
//
// Über das zurückgebene [Animation]-Objekt kann dann der Fortschritt ([Animation.Progress])
// der Animation abgefragt werden.
func (ac *AnimationConfig) Start() *Animation {
	var checkTimer func()

	anim := &Animation{
		startTime: time.Now(),
		config:    *ac,
	}

	stopTime := anim.startTime.Add(ac.duration)

	checkTimer = func() {
		if time.Now().Before(stopTime) {
			App().AddCallback(checkTimer).
				RequestUpdate().
				RequestRedraw()
		} else {
			anim.done.Store(true)
			if anim.config.onDone != nil {
				App().AddCallback(anim.config.onDone).
					RequestUpdate()
			}
			App().RequestRedraw()
		}
	}

	checkTimer()

	return anim
}
