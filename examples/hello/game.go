// Package hello is the smallest game: a window cleared to one color, until it is closed.
package hello

import (
	"image/color"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/render"
)

// Setup starts the game with its scene.
func Setup(_ engine.Services) (engine.Scene, error) {
	return Scene{}, nil
}

// Config returns the window of the game.
func Config() engine.Config {
	return engine.Config{Title: "Hello"}
}

// Scene is the scene of the game.
type Scene struct{}

// Tick does nothing: the screen never changes.
func (Scene) Tick(_ *engine.Context) {
}

// Draw clears the screen to a dark blue.
func (Scene) Draw(list *render.List, _ float64) {
	list.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})
}
