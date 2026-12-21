// Motion is a box crossing the screen and wrapping round, moved in ticks and drawn between where
// its last two ticks left it.
package main

import (
	"log/slog"
	"math"
	"os"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	geom "github.com/gravitton/geometry"
)

const (
	speed = 4
	side  = 60
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Motion"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &scene{}, nil
}

type scene struct {
	gone clock.Interpolated[float64]
}

func (s *scene) Tick(*engine.Context) {
	s.gone.Set(s.gone.Current() + speed)
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)

	bounds := screen.Bounds()
	x := math.Mod(s.gone.At(alpha, geom.Lerp), bounds.Width()+side) - side/2
	transform := geom.TranslationMatrix(x, bounds.Center().Y)
	screen.Draw(draw.SolidSprite(geom.SzU(side)), transform, draw.Style{Tint: orange})
}
