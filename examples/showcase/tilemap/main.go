// Tilemap is the map the gravitton libraries draw, on a grid of each layout: a scout walks to the
// goal a click sets, along the cheapest path around the walls and through the rough ground,
// lighting what it sees. The keys 1 to 4 switch the cells between squares, diamonds, and flat-top
// and pointy-top hexagons.
package main

import (
	"embed"
	"image/png"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	geom "github.com/gravitton/geometry"
)

//go:embed assets
var assets embed.FS

var config = engine.Config{Title: "Tilemap", Size: geom.Sz(960, 540)}

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	square, err := load(services.Textures, "assets/square.png")
	if err != nil {
		return nil, err
	}
	hexagon, err := load(services.Textures, "assets/hexagon.png")
	if err != nil {
		return nil, err
	}

	return newScene(square, hexagon), nil
}

func load(textures *engine.Textures, path string) (draw.Texture, error) {
	file, err := assets.Open(path)
	if err != nil {
		return draw.Texture{}, err
	}
	defer file.Close()

	picture, err := png.Decode(file)
	if err != nil {
		return draw.Texture{}, err
	}

	return textures.CreateFromImage(picture), nil
}
