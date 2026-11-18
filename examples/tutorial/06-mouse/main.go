// Mouse is a box under the cursor: a left click leaves a copy of it where it is, and the wheel grows
// and shrinks it.
package main

import (
	"image/color"
	"log"
	"math"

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

func main() {
	if err := engine.Run(engine.Config{Title: "Mouse"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &boxes{box: geom.RectangleFromSize(geom.SzU[float64](startSide))}, nil
}

type boxes struct {
	box    geom.Rectangle[float64]
	copies []geom.Rectangle[float64]
}

func (b *boxes) Tick(context *engine.Context) {
	mouse := context.Input.Mouse
	side := geom.Clamp(b.box.Width()*math.Pow(growStep, mouse.Wheel.Y), minSide, maxSide)
	b.box = b.box.MoveTo(mouse.Cursor).Resize(geom.SzU(side))
	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		b.copies = append(b.copies, b.box)
	}
}

func (b *boxes) Draw(canvas *engine.Canvas, _ float64) {
	canvas.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	for _, c := range b.copies {
		b.draw(canvas, c, draw.RGB(90, 170, 250))
	}
	b.draw(canvas, b.box, draw.RGB(240, 130, 60))
}

func (b *boxes) draw(canvas *engine.Canvas, box geom.Rectangle[float64], tint draw.Tint) {
	canvas.Sprite(draw.SolidSprite(geom.SzU(1)), box.Matrix().Cast[float32](), draw.Style{Tint: tint})
}
