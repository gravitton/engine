// Mouse is a box under the cursor: a left click leaves a copy of it where it is, and the wheel grows
// and shrinks it.
package main

import (
	"log/slog"
	"math"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	startSide = 60
	minSide   = 10
	maxSide   = 200
	growStep  = 1.25
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
	unit       = draw.SolidSprite(geom.SzU(1))
)

func main() {
	if err := engine.Run(engine.Config{Title: "Mouse"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &scene{box: geom.BoxFromSize(geom.SzU[float64](startSide))}, nil
}

type scene struct {
	box    geom.Box[float64]
	copies []geom.Box[float64]
}

func (s *scene) Tick(context *engine.Context) {
	mouse := context.Input.Mouse
	side := geom.Clamp(s.box.Width()*math.Pow(growStep, mouse.Wheel.Y), minSide, maxSide)
	s.box = s.box.MoveTo(mouse.Cursor).Resize(geom.SzU(side))
	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		s.copies = append(s.copies, s.box)
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	for _, c := range s.copies {
		screen.Sprite(unit, c.Matrix(), draw.Style{Tint: blue})
	}
	screen.Sprite(unit, s.box.Matrix(), draw.Style{Tint: orange})
}
