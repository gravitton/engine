// Generator draws the sheets of the grid showcase into its assets, in the style of a painted hex
// map: a sheet of tiles for each layout, a row of grass, forest and mountains, each tile a block
// whose top face fills its cell, its side hanging below the face and what stands on it rising
// above, all outlined in ink; and the marker of the scout and the goal. Run it from this directory
// with go run .; it draws the same sheets every time.
package main

import (
	"image"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
)

const (
	// head is the room above the top face of a tile for what stands on it, in pixels.
	head = 48
	// depth is how far the side of a tile hangs below its top face, in pixels.
	depth = 10
	// markerSize is the width and height of the marker.
	markerSize = 64
)

func main() {
	for _, f := range faces() {
		if err := write(f.name, f.sheet()); err != nil {
			slog.Error("draw sheet", "name", f.name, "err", err)
			os.Exit(1)
		}
	}
	if err := write("marker.png", marker()); err != nil {
		slog.Error("draw sheet", "name", "marker.png", "err", err)
		os.Exit(1)
	}
}

// write encodes the picture into the file of the name in the assets.
func write(name string, picture image.Image) error {
	file, err := os.Create(filepath.Join("..", "assets", name))
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, picture)
}

// marker draws a disc, white to be tinted, outlined in ink, with a highlight.
func marker() *image.NRGBA {
	c := newCanvas(markerSize, markerSize)
	center, radius := pt(markerSize/2, markerSize/2), float64(markerSize)/2-3
	c.fillEllipse(center, radius, radius, gray(232))
	c.fillEllipse(center.add(-radius/3, -radius/3), radius/4, radius/4, gray(255))
	c.strokeEllipse(center, radius, radius, 3, ink)

	return c.image()
}
