// Picture is the crate, a texture made from an embedded picture: drawn whole on the left, and its
// top-left quarter alone on the right.
package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	geom "github.com/gravitton/geometry"
)

//go:embed assets/crate.png
var crate []byte

var background = draw.RGB(24, 24, 40)

func main() {
	if err := engine.Run(engine.Config{Title: "Picture"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	picture, err := png.Decode(bytes.NewReader(crate))
	if err != nil {
		return nil, err
	}

	return scene{crate: services.Textures.CreateFromImage(picture)}, nil
}

type scene struct {
	crate draw.Texture
}

func (scene) Tick(*engine.Context) {
}

func (s scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	size := screen.Bounds().Size()
	x, y := size.Width/3, size.Height/2
	screen.Sprite(s.crate.Sprite(), geom.TranslationMatrix(x, y).Scale(4, 4), draw.Style{})

	quarter := draw.Sprite{Texture: s.crate, Region: geom.BoxFromSize(s.crate.Size.Scale(0.5))}
	screen.Sprite(quarter, geom.TranslationMatrix(2*x, y).Scale(8, 8), draw.Style{})
}
