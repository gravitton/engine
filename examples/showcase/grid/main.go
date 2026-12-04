// Grid is a lab of gravitton/grid, live: the map the gravitton libraries draw, on a grid of each
// layout, a scout walking to the goal a click sets along the cheapest path around the walls and
// through the rough ground, lighting what it sees, among trees and hills standing up from the map,
// a legend naming the call behind each. The keys 1 to 4 switch the cells between squares,
// diamonds, and flat-top and pointy-top hexagons.
package main

import (
	"embed"
	"image/png"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

//go:embed assets
var assets embed.FS

var config = engine.Config{Title: "Grid", Size: geom.Sz(960, 540)}

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	var sheets [4]draw.Texture
	for i, name := range []string{"square", "diamond", "hexagon-flat", "hexagon-pointy"} {
		sheet, err := load(services.Textures, "assets/"+name+".png")
		if err != nil {
			return nil, err
		}
		sheets[i] = sheet
	}
	marker, err := load(services.Textures, "assets/marker.png")
	if err != nil {
		return nil, err
	}

	return newScene(text.BasicFont(services.Textures), sheets, marker), nil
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
