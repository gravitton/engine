// Sprite is a box in the middle of the screen: one solid sprite, tinted and turned.
package main

import (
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

func (box) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(draw.RGB(24, 24, 40))

	size := screen.Size()
	transform := geom.TranslationMatrix(float32(size.Width)/2, float32(size.Height)/2).Rotate(math.Pi / 4)
	screen.Sprite(draw.SolidSprite(geom.Sz(120, 80)), transform, draw.Style{Tint: draw.RGB(240, 130, 60)})
}
