// Keyboard is a box steered by the arrow keys held, its color switched by Space pressed, on a
// screen lit while any key is held.
package main

import (
	"log"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const speed = 4

var (
	background = draw.RGB(24, 24, 40)
	lit        = draw.RGB(40, 40, 64)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Keyboard"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &scene{}, nil
}

type scene struct {
	offset geom.Vector[float64]
	blue   bool
	lit    bool
}

func (s *scene) Tick(context *engine.Context) {
	keys := context.Input.Keys
	direction := geom.DirectionFromAxes(
		keys.Held.Contains(input.KeyArrowLeft),
		keys.Held.Contains(input.KeyArrowRight),
		keys.Held.Contains(input.KeyArrowUp),
		keys.Held.Contains(input.KeyArrowDown),
	)
	s.offset = s.offset.Add(direction.Vector[float64](speed))
	if keys.Pressed.Contains(input.KeySpace) {
		s.blue = !s.blue
	}
	s.lit = !keys.Held.IsEmpty()
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	fill := background
	if s.lit {
		fill = lit
	}
	screen.Clear(fill)

	tint := orange
	if s.blue {
		tint = blue
	}
	at := screen.Bounds().Center().Add(s.offset)
	screen.Sprite(draw.SolidSprite(geom.SzU(60)), geom.TranslationMatrix(at.XY()), draw.Style{Tint: tint})
}
