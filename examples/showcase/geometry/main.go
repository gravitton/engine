// Geometry is a lab of the shapes of gravitton/geometry, live and drawn as paths: one shape of
// every kind standing in a field, a ray cast from its left edge toward the cursor and reflected off
// whatever it reaches, balls bouncing off the shapes and each other, a diamond dragged with the
// left mouse button filled where it overlaps the polygons, and a pellet Space fires, swept so it
// stops at the first shape in its way however fast it flies. The right mouse button dragged pans
// the field and the wheel zooms it about the cursor.
package main

import (
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

var config = engine.Config{Title: "Geometry", Size: geom.Sz(960, 540)}

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	return newScene(text.BasicFont(services.Textures)), nil
}
