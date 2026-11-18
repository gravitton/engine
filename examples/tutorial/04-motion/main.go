// Motion is a box crossing the screen and wrapping round. It moves in Tick, sixty times a second
// whatever the display, and is drawn between where its last two ticks left it, so it moves smoothly
// and at the same speed on every screen.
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

const (
	speed = 4
	size  = 60
)

func main() {
	if err := engine.Run(engine.Config{Title: "Motion"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &motion{}, nil
}

type motion struct {
	gone     float64
	previous float64
}

func (m *motion) Tick(*engine.Context) {
	m.previous = m.gone
	m.gone += speed
}

func (m *motion) Draw(canvas *engine.Canvas, alpha float64) {
	canvas.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	screen := canvas.Screen()
	gone := geom.Lerp(m.previous, m.gone, alpha)
	x := math.Mod(gone, float64(screen.Width+size)) - size/2
	transform := geom.TranslationMatrix(float32(x), float32(screen.Height)/2)
	canvas.Sprite(draw.Solid(geom.Sz(size, size)), transform, draw.Style{Tint: draw.TintNRGBA(240, 130, 60, 255)})
}
