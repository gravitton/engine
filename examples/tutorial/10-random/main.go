// Random is a field of boxes scattered at random places, sizes and colors, and a left click
// scatters another. The randomness is a rand.PCG the scene holds and seeds once, never the
// functions of math/rand/v2 that draw from a source of their own: one seed scatters the same fields
// in the same order on every run, and another seed other fields.
package main

import (
	"image/color"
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

func main() {
	if err := engine.Run(engine.Config{Title: "Random"}, seeded(seed), window.New()); err != nil {
		log.Fatal(err)
	}
}

func seeded(seed uint64) engine.Setup {
	return func(engine.Services) (engine.Scene, error) {
		f := &field{}
		f.source.Seed(0, seed)

		return f, nil
	}
}

type field struct {
	source rand.PCG
	boxes  []box
}

type box struct {
	bounds geom.Box[float64]
	tint   draw.Tint
}

func (f *field) Tick(context *engine.Context) {
	if f.boxes == nil || context.Input.Mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		f.boxes = f.scatter(context.Screen)
	}
}

func (f *field) scatter(screen geom.Size[int]) []box {
	random := rand.New(&f.source)
	boxes := make([]box, count)
	for i := range boxes {
		side := float64(minSide + random.IntN(maxSide-minSide+1))
		center := geom.Pt(random.Float64()*float64(screen.Width), random.Float64()*float64(screen.Height))
		tint := draw.RGB(f.shade(random), f.shade(random), f.shade(random))
		boxes[i] = box{bounds: geom.BoxFromSize(geom.SzU(side)).MoveTo(center), tint: tint}
	}

	return boxes
}

func (f *field) shade(random *rand.Rand) uint8 {
	return uint8(minShade + random.IntN(256-minShade))
}

func (f *field) Draw(canvas *engine.Canvas, _ float64) {
	canvas.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	for _, b := range f.boxes {
		canvas.Sprite(draw.SolidSprite(geom.SzU(1)), b.bounds.Matrix().Cast[float32](), draw.Style{Tint: b.tint})
	}
}
