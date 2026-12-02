// Sprite is a scene in the middle of the screen: one solid sprite, tinted and turned.
package main

import (
	"log/slog"
	"math"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	geom "github.com/gravitton/geometry"
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Sprite"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return scene{}, nil
}

type scene struct{}

func (scene) Tick(*engine.Context) {
}

func (scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	middle := screen.Bounds().Center()
	transform := geom.TranslationMatrix(middle.XY()).Rotate(math.Pi / 4)
	screen.Sprite(draw.SolidSprite(geom.Sz(120, 80)), transform, draw.Style{Tint: orange})
}
