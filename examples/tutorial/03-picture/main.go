// Picture is the crate, a texture made from an embedded picture: drawn whole on the left, and its
// top-left quarter alone on the right.
package main

import (
	"bytes"
	_ "embed"
	"image/color"
	"image/png"
	"log"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	geom "github.com/gravitton/geometry"
)

//go:embed crate.png
var crate []byte

func main() {
	if err := engine.Run(engine.Config{Title: "Picture"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	picture, err := png.Decode(bytes.NewReader(crate))
	if err != nil {
		return nil, err
	}

	return pictures{crate: services.Textures.CreateFromImage(picture)}, nil
}

type pictures struct {
	crate draw.Texture
}

func (pictures) Tick(*engine.Context) {
}

func (p pictures) Draw(canvas *engine.Canvas, _ float64) {
	canvas.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	screen := canvas.Screen()
	x, y := float32(screen.Width)/3, float32(screen.Height)/2
	canvas.Sprite(p.crate.Sprite(), geom.TranslationMatrix(x, y).Scale(4, 4), draw.Style{})

	quarter := draw.Sprite{Texture: p.crate, Region: geom.BoxFromSize(p.crate.Size.Scale(0.5))}
	canvas.Sprite(quarter, geom.TranslationMatrix(2*x, y).Scale(8, 8), draw.Style{})
}
