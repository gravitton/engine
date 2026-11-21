// Keyboard is a box steered by the arrow keys held, its color switched by Space pressed, on a
// screen lit while any key is held. The scene keeps the box as state and changes it in Tick, sixty
// times a second whatever the display, and draws it where it is. A key held is down at the tick,
// whatever happened before; a key pressed went down since the tick before, so it switches the color
// once however long it is held.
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
	offset geom.Vector[float64]
	blue   bool
	lit    bool
}

func (k *keyboard) Tick(context *engine.Context) {
	keys := context.Input.Keys
	direction := geom.DirectionFromAxes(
		keys.Held.Contains(input.KeyArrowLeft),
		keys.Held.Contains(input.KeyArrowRight),
		keys.Held.Contains(input.KeyArrowUp),
		keys.Held.Contains(input.KeyArrowDown),
	)
	k.offset = k.offset.Add(direction.Vector[float64](speed))
	if keys.Pressed.Contains(input.KeySpace) {
		k.blue = !k.blue
	}
	k.lit = !keys.Held.IsEmpty()
}

func (k *keyboard) Draw(screen *engine.Screen, _ float64) {
	fill := color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	if k.lit {
		fill = color.NRGBA{R: 40, G: 40, B: 64, A: 255}
	}
	screen.Clear(fill)

	tint := draw.RGB(240, 130, 60)
	if k.blue {
		tint = draw.RGB(90, 170, 250)
	}
	size := screen.Size()
	at := geom.Pt(float64(size.Width)/2, float64(size.Height)/2).Add(k.offset)
	transform := geom.TranslationMatrix(float32(at.X), float32(at.Y))
	screen.Sprite(draw.SolidSprite(geom.SzU(60)), transform, draw.Style{Tint: tint})
}
