// Package scenes is a game of four scenes on a stack: a title that gives way to a box moved
// across the screen, steered with the arrow keys, dragged with the mouse and nudged with the
// wheel, which a pause covers while Escape or a right click toggles it, freezing the box beneath
// it, and a banner crosses from time to time, the box moving on beneath it.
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
