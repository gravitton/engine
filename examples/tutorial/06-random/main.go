// Random is a scene of boxes scattered at random places, sizes and colors as it enters, and a left
// click scatters another, all from the random source of the engine, seeded by the config.
package main

import (
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	geom "github.com/gravitton/geometry"
)

const (
	seed     = 2026
	count    = 24
	minSide  = 20
	maxSide  = 80
	minShade = 96
)

var (
	background = draw.RGB(24, 24, 40)
	unit       = draw.SolidSprite(geom.SzU(1))
)

func main() {
	if err := engine.Run(engine.Config{Title: "Random", Seed: seed}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &scene{}, nil
}

type scene struct {
	boxes []box
}

type box struct {
	bounds geom.Box[float64]
	tint   draw.Color
}

func (s *scene) Enter(context *engine.Context) error {
	s.boxes = s.scatter(context.Random, context.Screen)

	return nil
}

func (s *scene) Tick(context *engine.Context) {
	if context.Input.Mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		s.boxes = s.scatter(context.Random, context.Screen)
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	for _, b := range s.boxes {
		screen.Sprite(unit, b.bounds.Matrix(), draw.Style{Tint: b.tint})
	}
}

func (s *scene) scatter(rand *random.Rand, screen geom.Size[int]) []box {
	boxes := make([]box, count)
	for i := range boxes {
		side := float64(minSide + rand.IntN(maxSide-minSide+1))
		center := geom.Pt(rand.Range(0, float64(screen.Width)), rand.Range(0, float64(screen.Height)))
		tint := draw.RGB(s.shade(rand), s.shade(rand), s.shade(rand))
		boxes[i] = box{bounds: geom.BoxFromSize(geom.SzU(side)).MoveTo(center), tint: tint}
	}

	return boxes
}

func (s *scene) shade(rand *random.Rand) uint8 {
	return uint8(minShade + rand.IntN(256-minShade))
}
