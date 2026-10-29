package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	// dieser anonyme Import ist sehr wichtig,
	// da sonst die GPU-Beschleunigung nicht
	// aktiviert wird!!!
	_ "github.com/gogpu/gg/gpu"

	"github.com/gogpu/gogpu"
	"github.com/tomet/eui/keys"
)

// Definiert die Einstellungen, mit denen die [Application] gestartet werden soll.
//
// [AppConfig] liefert die [DefaultApplicationConfig], welche z.B. mit den `With*`-Methoden
// angepaßt werden kann.
//
// Die [*ApplicationConfig] wird dann an [Application.Run] übergeben.
type ApplicationConfig struct {
	wmTitle   string
	width     int
	height    int
	minWidth  int
	minHeight int
	maxWidth  int
	maxHeight int
	resizable bool
}

// Liefert den Basisnamen des Executables.
func ExecutableName() string {
	name, err := os.Executable()
	if err != nil {
		return "unknown-eui-application"
	}
	return filepath.Base(name)
}

// Liefert ein Default-*ApplicationConfig-Objekt, welches
// dann angepaßt werden kann. Beispiel:
//
//			ui.AppConfig().
//			  SetSize(1000, 900).
//			  SetMinSize(400, 200).
//			  SetWmTitle("MySuperiorApp").
//	          Run(appFn)
func AppConfig() *ApplicationConfig {
	return &ApplicationConfig{
		wmTitle:   ExecutableName(),
		width:     800,
		height:    600,
		minWidth:  50,
		minHeight: 30,
		maxWidth:  0,
		maxHeight: 0,
		resizable: true,
	}
}

// Setzt die initiale Größe des Application-Fensters.
//
// Default ist 800 x 600 Pixel.
func (cfg *ApplicationConfig) SetSize(w, h int) *ApplicationConfig {
	cfg.width = w
	cfg.height = h
	return cfg
}

// Setzt die minimale Größe des Application-Fensters.
//
// Default ist 50 x 30 Pixel.
func (cfg *ApplicationConfig) SetMinSize(w, h int) *ApplicationConfig {
	cfg.minWidth = w
	cfg.minHeight = h
	return cfg
}

// Setzt die maximale Größe des Application-Fensters.
//
// Default ist 0 x 0 (keine Beschränkung).
func (cfg *ApplicationConfig) SetMaxSize(w, h int) *ApplicationConfig {
	cfg.maxWidth = w
	cfg.maxHeight = h
	return cfg
}

// Ist das Fenster in der Größe veränderbar?
//
// Default ist `true`.
func (cfg *ApplicationConfig) SetResizable(resizable bool) *ApplicationConfig {
	cfg.resizable = resizable
	return cfg
}

// Setzt den Wayland-Fenster-Titel.
func (cfg *ApplicationConfig) SetWmTitle(title string) *ApplicationConfig {
	cfg.wmTitle = title
	return cfg
}

func (cfg *ApplicationConfig) toGgConfig() gogpu.Config {
	// Wichtig: Unbedingt Vulkan als GPU-Schnittstelle verwenden!
	// GLES funktioniert nicht richtig und Software ist beim Text-Rendering
	// viel zu langsam!
	//
	// Es muß unbedingt ein Vulkan-Treiber installiert sein:
	// Arch-Pakete: vulkan-intel vulkan-icd-leader und vulkan-tools
	//
	// 'vulkaninfo --summary' liefert infos zur Grafikkarte.
	ggCfg := gogpu.DefaultConfig().
		WithGraphicsAPI(gogpu.GraphicsAPIVulkan)

	ggCfg.Width = cfg.width
	ggCfg.Height = cfg.height
	ggCfg.MinWidth = cfg.minWidth
	ggCfg.MinHeight = cfg.minHeight
	ggCfg.MaxWidth = cfg.maxWidth
	ggCfg.MaxHeight = cfg.maxHeight
	ggCfg.Title = cfg.wmTitle
	ggCfg.Resizable = cfg.resizable

	return ggCfg
}

// Startet die Anwendung mit den Einstellungen der [ApplicationConfig].
//
// Dabei wird das Application-Singleton-Objekt erzeugt, auf welches mit [App]
// aus allen Bereichen der Anwendung heraus einfach zugegriffen werden kann.
//
// `appThreadFn` wird in einem eigenen App-Thread ausgeführt.
//
// Dieser Thread wird mit dem Main-Thread, in welchem gogpu läuft
// synchronisiert: Wann immer Code im Application-Thread ausgeführt wird,
// ist der Main-Thread angehalten.
//
// Der Code zum Rendern der UI ([Widget.Draw]) wird im separaten Render-Thread ausgeführt.
// [Widget.Draw] darf nur den Status der Widgets/App auslesen und entsprechend darstellen,
// den Status aber NICHT verändern! Während [Widget.Draw] ausgeführt wird, ist jedoch
// sichergestellt, daß der App-Thread angehalten ist und sich der Status nicht verändert!
//
// Es laufen also insgesamt 3 Threads: Der Main-Thread in dem die gogpu Logik und das Event-System läuft.
// Der App-Thread welcher die Events vom Main-Thread erhält und in dem die gesamte restliche Anwendung läuft.
// Und schließlich der gogpu-Render-Thread, der nur für die Darstellung der Widgets zuständig ist.
// Die Aufrufe von [Widget.Draw] finden ausschließlich im Render-Thread statt.
//
// Der separate App-Thread ist notwendig, um die gesamte Anwendung sequentiell ablaufen zu lassen.
// So ist es möglich, einfach auf die Fertigstellung eines modalen Dialogs zu warten:
//
//	ok := dlg.Confirm("Wirklich löschen?")
//
// Ansonsten wären überall Callback-Funktionen notwendig:
//
//	dlg.Confirm("Wirklich löschen?", onResultCallback)
//
// Es ist unbedingt notwendig, daß innerhalb er `appThreadFn` [Application.RunNewLoop] aufgerufen
// wird, denn die Application wartet mit dem Erzeugen des Fenster auf den Aufruf dieser Methode!
func (cfg *ApplicationConfig) Run(appThreadFn func()) {
	ggCfg := cfg.toGgConfig()

	// kleiner Hack: ggConfig.Width/Height werden ignoriert
	// sobald gg.ApplicationConfig.MinWidth/MinHeight gesetzt sind!
	// Deshalb bei Start MinWidth/MinHeight auf Width/Height setzten
	// und nachdem das erste Frame gerendert wurde, App().SetMinSize() aufrufen
	// um die ursprüngliche Mindestgröße zu setzen.
	if cfg.width > 0 && cfg.resizable {
		ggCfg.MinWidth = cfg.width
		ggCfg.MinHeight = cfg.height
	}

	app := &Application{
		ggApp:        gogpu.NewApp(ggCfg),
		ackFirstLoop: make(chan struct{}),
		layers:       []*layer{newLayer()},
	}

	keys.ChainFunc = func(km keys.KeyMap) {
		app.subKeyMap = km
	}

	app.ggApp.OnDraw(app.onDraw)
	app.ggApp.OnResize(app.onResize)
	app.ggApp.OnUpdate(app.onUpdate)
	
	// die Mindest-Größe erst 1 Sekunde nach dem Start setzen
	if cfg.minWidth > 0 || cfg.minHeight > 0 {
		app.AddTimer(time.Millisecond * 1000, func() {
			app.ggApp.SetMinSize(cfg.minWidth, cfg.minHeight)
		})
	}
	
	application = app

	go func() {
		appThreadFn()
		app.ggApp.Quit()
	}()

	// warten bis appThreadFn() zu ersten mal ui.RunNewLoop() aufruft.
	// Erst dann das Fenster öffnen.
	<-app.ackFirstLoop

	app.AddCallback(func() {
		// ein zweiter Aufruf von AddCallback() stellt sicher, daß bereits ein
		// Frame gerendert wurde und das Fenster sichtbar ist.
		app.AddCallback(func() {
			app.ggAppRunning = true
			// Die gobar-WindowId ermitteln
			go func() {
				pidOpt := fmt.Sprintf("--pid=%d", os.Getpid())
				for retry := 0; retry < 10; retry++ {
					cmd := exec.Command("gobar", "win", "list", pidOpt, "id")
					data, err := cmd.CombinedOutput()
					if err == nil {
						lines := splitLines(data)
						if len(lines) == 1 {
							app.AddCallback(func() {
								app.winId = lines[0]
							}).RequestUpdate()
							return
						}
					}
					time.Sleep(time.Millisecond * 500)
				}
			}()

			// Window-OnClose-Event-Handler setzen
			app.ggApp.PrimaryWindow().SetOnClose(app.onWindowClose)
		}).RequestUpdate()
	})

	app.ggApp.Run()
}
