package ui

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	win *Window
)

type Window struct {
	layers []*Layer
}

func Run(winW, winH int, layer *Layer) {
	win = &Window{
		layers: []*Layer{layer},
	}

	ebiten.SetWindowSize(winW, winH)

	if err := ebiten.RunGame(&game{}); err != nil {
		log.Fatal(err)
	}
}
