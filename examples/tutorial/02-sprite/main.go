// Sprite is a box in the middle of the screen: one solid sprite, tinted and turned.
package main

import (
	"image/color"
	"log"
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	geom "github.com/gravitton/geometry"
)

func main() {
	if err := engine.Run(engine.Config{Title: "Sprite"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return box{}, nil
}

type box struct{}

func (box) Tick(*engine.Context) {
}

func (box) Draw(canvas *engine.Canvas, _ float64) {
	canvas.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	screen := canvas.Screen()
	transform := geom.TranslationMatrix(float32(screen.Width)/2, float32(screen.Height)/2).Rotate(math.Pi / 4)
	canvas.Sprite(draw.Solid(geom.Sz(120, 80)), transform, draw.Style{Tint: draw.TintNRGBA(240, 130, 60, 255)})
}
