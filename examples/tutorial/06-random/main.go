// Random is a scene of boxes scattered at random places, sizes and colors, and a left click
// scatters another, all from one source the scene seeds once.
package main

import (
	"log"
	"math/rand/v2"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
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
	if err := engine.Run(engine.Config{Title: "Random"}, seeded(seed), window.New()); err != nil {
		log.Fatal(err)
	}
}

func seeded(seed uint64) engine.Setup {
	return func(engine.Services) (engine.Scene, error) {
		s := &scene{}
		s.source.Seed(0, seed)

		return s, nil
	}
}

type scene struct {
	source rand.PCG
	boxes  []box
}

type box struct {
	bounds geom.Box[float64]
	tint   draw.Color
}

func (s *scene) Tick(context *engine.Context) {
	if s.boxes == nil || context.Input.Mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		s.boxes = s.scatter(context.Screen)
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	for _, b := range s.boxes {
		screen.Sprite(unit, b.bounds.Matrix(), draw.Style{Tint: b.tint})
	}
}

func (s *scene) scatter(screen geom.Size[int]) []box {
	random := rand.New(&s.source)
	boxes := make([]box, count)
	for i := range boxes {
		side := float64(minSide + random.IntN(maxSide-minSide+1))
		center := geom.Pt(random.Float64()*float64(screen.Width), random.Float64()*float64(screen.Height))
		tint := draw.RGB(s.shade(random), s.shade(random), s.shade(random))
		boxes[i] = box{bounds: geom.BoxFromSize(geom.SzU(side)).MoveTo(center), tint: tint}
	}

	return boxes
}

func (s *scene) shade(random *rand.Rand) uint8 {
	return uint8(minShade + random.IntN(256-minShade))
}
