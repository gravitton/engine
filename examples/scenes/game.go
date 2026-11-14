// Package scenes is a game of four scenes on a stack: a title that gives way to a box sliding
// across the screen, which a pause covers from time to time, freezing the box beneath it, and a
// banner crosses in between, the box sliding on beneath it.
package scenes

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

// Setup starts the game with the title.
func Setup(_ engine.Services) (engine.Scene, error) {
	return &scene.Title{}, nil
}

// Config returns the window of the game.
func Config() engine.Config {
	return engine.Config{Title: "Scenes", Size: geom.Sz(640, 360)}
}
