package ui

import "github.com/hajimehoshi/ebiten/v2"

type game struct{}

func (g *game) Update() error {
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
}

func (g *game) Layout(w, h int) (w, h int) {
	return w, h
}
