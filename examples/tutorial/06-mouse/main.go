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
	growStep = 1.25
	minSize  = 10
	maxSize  = 200
)

func main() {
	if err := engine.Run(engine.Config{Title: "Mouse"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &boxes{box: box{size: 60}}, nil
}

type boxes struct {
	box    box
	copies []box
}

type box struct {
	at   geom.Point[float64]
	size float64
}

func (b *boxes) Tick(context *engine.Context) {
	mouse := context.Input.Mouse
	b.box.at = mouse.Cursor
	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		b.copies = append(b.copies, b.box)
	}
	b.box.size = min(max(b.box.size*math.Pow(growStep, mouse.Wheel.Y), minSize), maxSize)
}

func (b *boxes) Draw(canvas *engine.Canvas, _ float64) {
	canvas.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	for _, c := range b.copies {
		c.draw(canvas, draw.TintNRGBA(90, 170, 250, 255))
	}
	b.box.draw(canvas, draw.TintNRGBA(240, 130, 60, 255))
}

func (b box) draw(canvas *engine.Canvas, tint draw.Tint) {
	transform := geom.TranslationMatrix(float32(b.at.X), float32(b.at.Y)).Scale(b.size, b.size)
	canvas.Sprite(draw.Solid(geom.Sz(1, 1)), transform, draw.Style{Tint: tint})
}
