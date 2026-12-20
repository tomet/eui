package ui

import (
	"os"
	"path/filepath"
	"unicode"
)

// Auf welcher Seite soll das LayerShell-Panel angezeigt werden?
type PanelSide int

const (
	PanelTop PanelSide = iota
	PanelBottom
	PanelLeft
	PanelRight
)

type Renderer string

const (
	OpenGL   = Renderer("opengl")
	Vulkan   = Renderer("vulkan")
	Software = Renderer("software")
)

// Definiert die Einstellungen, mit denen die [Application] gestartet werden soll.
//
// Mit [ApplicationConfig.StartApp] wird die App schließlich gestartet.
//
// Die Position des Fensters wird unter Wayland immer vom Compositor bestimmt. Eine App
// hat keine Möglichkeit ihre Fensterposition zu ändern. Deshalb gibt es auch keine SetPosition()-Methode!
//
// Sollte die Position dennoch von der App geändert werden, kann auf die gobar-Funktionen zurückgegriffen
// werden!
type ApplicationConfig struct {
	renderer        Renderer
	panelSide       PanelSide
	panelSize       int
	transparent     bool
	class           string
	title           string
	width           int
	height          int
	minWidth        int
	minHeight       int
	resizable       bool
	closable        bool
	titleBarEnabled bool
	tipLocation         TipLocation
	onWindowClose   func()
}

// Liefert ein Default-*ApplicationConfig-Objekt, welches
// dann angepaßt werden kann. Beispiel:
//
//			ui.App = ui.AppConfig().
//			  SetSize(1000, 900).
//			  SetMinSize(400, 200).
//			  SetTitle("MySuperiorApp").
//	          StartApp()
func AppConfig() *ApplicationConfig {
	class := "Unknown-Eui-Application"
	executable := "unknown-eui-application"

	exe, err := os.Executable()
	if err == nil {
		executable = filepath.Base(exe)
		rs := []rune(executable)
		if len(rs) > 0 {
			rs := append([]rune{unicode.ToUpper(rs[0])}, rs[1:]...)
			class = string(rs)
		}
	}

	return &ApplicationConfig{
		renderer:        OpenGL,
		class:           class,
		title:           executable,
		width:           800,
		height:          600,
		minWidth:        50,
		minHeight:       30,
		transparent:     false,
		titleBarEnabled: false,
		resizable:       true,
		closable:        true,
		tipLocation:         TipBottomLeft,
	}
}

// Startet die App als LayerShell.
//
// `side` bestimmt wo das Panel angezeigt werden soll.
//
// `size` bestimmt die Höhe/Breite in Pixel.
func (cfg *ApplicationConfig) SetPanel(side PanelSide, size int) *ApplicationConfig {
	cfg.panelSide = side
	cfg.panelSize = size
	return cfg
}

// Soll die Application einen transparenten Hintergrund haben?
func (cfg *ApplicationConfig) SetTransparent(transparent bool) *ApplicationConfig {
	cfg.transparent = transparent
	return cfg
}

// Wo sollen Tooltips per Default angezeigt werden?
//
// Default ist [TipBottomLeft].
func (cfg *ApplicationConfig) SetTipLocation(mode TipLocation) *ApplicationConfig {
	cfg.tipLocation = mode
	return cfg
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

// Ist das Fenster in der Größe veränderbar?
//
// Default ist `true`.
func (cfg *ApplicationConfig) SetResizable(resizable bool) *ApplicationConfig {
	cfg.resizable = resizable
	return cfg
}

// Setzt die Window-Klasse (X11) bzw. die App-ID (Wayland).
//
// Default ist der Basisname des Executables, wobei der erste Buchstabe gross geschrieben wird.
func (cfg *ApplicationConfig) SetClass(wmClass string) *ApplicationConfig {
	cfg.class = wmClass
	return cfg
}

// Setzt den Titel des Fensters und den Titel in der eventuell eingeblendeten
// Titleleiste.
//
// Diese Einstellung kann durch [Application.SetDefaultTitle] oder [Page.SetTitle] überschrieben
// werden.
func (cfg *ApplicationConfig) SetTitle(title string) *ApplicationConfig {
	cfg.title = title
	return cfg
}

// Wird aufgerufen, wenn entweder der Close-Button in der Titlebar geklickt wird
// oder vom Window-Manager ein Window-Close-Request kommt.
//
// Es muß [ApplicationConfig.SetWindowClosable] `true` sein, damit dieses Callback
// verwendet wird.
//
// Diese Einstellung kann von jeder [Page] durch [Page.OnWindowClose] überschrieben
// werden!
func (cfg *ApplicationConfig) OnWindowClose(cb func()) *ApplicationConfig {
	cfg.onWindowClose = cb
	return cfg
}

// Kann die App durch den WindowManager oder durch einen Klick auf das Close-Symbol
// in einer eventuell aktivierten Titlebar geschlossen werden können?
//
// Falls `closable` true ist (Default), wird bei einem Close-Request die
// durch [ApplicationConfig.OnWindowClose] gesetzte Callback-Funktion aufgerufen.
// Falls keine Callback-Funktion gesetzt ist, wird [Application.Quit] aufgerufen.
//
// Falls `closable` false ist, der Close-Button in der Titlebar ausgegraut und auch
// Close-Requests vom Window-Manager werden ignoriert.
//
// Diese Einstellung kann von jeder [Page] durch [Page.SetWindowClosable] überschrieben werden!
func (cfg *ApplicationConfig) SetWindowClosable(closable bool) *ApplicationConfig {
	cfg.closable = closable
	return cfg
}

// Soll die Titelleiste des Fensters angezeigt werden? Das ist eine Client-Side-Decoration,
// wird also von EUI selbst gezeichnet.
//
// Default ist `false`.
func (cfg *ApplicationConfig) SetTitleBarEnabled(enabled bool) *ApplicationConfig {
	cfg.titleBarEnabled = enabled
	return cfg
}

// Setzt den zu verwendenden Renderer. Default ist [OpenGL].
func (cfg *ApplicationConfig) SetRenderer(renderer Renderer) *ApplicationConfig {
	cfg.renderer = renderer
	return cfg
}

// Startet die Anwendung und liefert die [Application].
//
// [ui.App] sollte auf den Rückgabewert gesetzt werden, damit global auf das [Application]-Singleton
// zugegriffen werden kann:
//
//	ui.App = AppConfig().SetSize(1000, 800).StartApp()
//
// Bemerkung: Im Hintergrund wird [ui.App] von StartApp() auch gesetzt, falls der User
// darauf vergisst. Es ist jedoch deutlicher, wenn ui.App explizit gesetzt wird.
func (cfg *ApplicationConfig) StartApp() *Application {
	return startApplication(cfg)
}
