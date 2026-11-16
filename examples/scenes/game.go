// Package scenes is a game of four scenes on a stack: a title that gives way to a crate moved
// across the screen, steered with the arrow keys, dragged with the mouse and nudged with the
// wheel, which a pause covers while Escape or a right click toggles it, freezing the crate
// beneath it, and a banner crosses from time to time, the crate moving on beneath it.
package scenes

import (
	"embed"
	"image/png"
	"io/fs"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

// Setup returns the setup that starts the game with the title, creating the texture of the crate
// from its embedded picture.
func Setup() engine.Setup {
	return SetupFrom(assets)
}

// SetupFrom returns the setup that starts the game with the title, creating the texture of the
// crate from assets/crate.png of the files, or the error of reading it.
func SetupFrom(files fs.FS) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		file, err := files.Open("assets/crate.png")
		if err != nil {
			return nil, err
		}
		defer file.Close()

		picture, err := png.Decode(file)
		if err != nil {
			return nil, err
		}

		return &scene.Title{Crate: services.Textures.CreateFromImage(picture)}, nil
	}
}

// Config returns the window of the game.
func Config() engine.Config {
	return engine.Config{Title: "Scenes", Size: geom.Sz(640, 360)}
}

//go:embed assets
var assets embed.FS
