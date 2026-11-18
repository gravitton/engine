// Keyboard is a box steered by the arrow keys held, its color switched by Space pressed, on a
// screen lit while any key is held. A key held is down at the tick, whatever happened before; a
// key pressed went down since the tick before, so it switches the color once however long it is
// held.
package main

import (
	"image/color"
	"log"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const speed = 4

func main() {
	if err := engine.Run(engine.Config{Title: "Keyboard"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &keyboard{}, nil
}

type keyboard struct {
	offset   geom.Vector[float64]
	previous geom.Vector[float64]
	blue     bool
	lit      bool
}

func (k *keyboard) Tick(context *engine.Context) {
	keys := context.Input.Keys
	k.previous = k.offset
	way := geom.DirectionFromAxes(
		keys.Held.Contains(input.KeyArrowLeft),
		keys.Held.Contains(input.KeyArrowRight),
		keys.Held.Contains(input.KeyArrowUp),
		keys.Held.Contains(input.KeyArrowDown),
	)
	k.offset = k.offset.Add(way.Vector[float64](speed))
	if keys.Pressed.Contains(input.KeySpace) {
		k.blue = !k.blue
	}
	k.lit = !keys.Held.IsEmpty()
}

func (k *keyboard) Draw(canvas *engine.Canvas, alpha float64) {
	fill := color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	if k.lit {
		fill = color.NRGBA{R: 40, G: 40, B: 64, A: 255}
	}
	canvas.Clear(fill)

	tint := draw.RGB(240, 130, 60)
	if k.blue {
		tint = draw.RGB(90, 170, 250)
	}
	screen := canvas.Screen()
	at := geom.Pt(float64(screen.Width)/2, float64(screen.Height)/2).Add(k.previous.Lerp(k.offset, alpha))
	transform := geom.TranslationMatrix(float32(at.X), float32(at.Y))
	canvas.Sprite(draw.SolidSprite(geom.Sz(60, 60)), transform, draw.Style{Tint: tint})
}
