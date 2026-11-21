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
	side  = 60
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
	gone engine.Interpolated[float64]
}

func (m *motion) Tick(*engine.Context) {
	m.gone.Set(m.gone.Current() + speed)
}

func (m *motion) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	size := screen.Size()
	gone := m.gone.At(alpha, geom.Lerp)
	x := math.Mod(gone, float64(size.Width+side)) - side/2
	transform := geom.TranslationMatrix(float32(x), float32(size.Height)/2)
	screen.Sprite(draw.SolidSprite(geom.SzU(side)), transform, draw.Style{Tint: draw.RGB(240, 130, 60)})
}
