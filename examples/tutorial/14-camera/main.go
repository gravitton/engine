// Camera is a scene of boxes in the world, seen through a camera: dragged with the right mouse
// button, zoomed about the cursor by the wheel, turned about it by Q and E, and put back by R. A
// left click marks the point of the world under the cursor, which stays on that point however the
// camera moves.
package main

import (
	"log"
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	spacing  = 80
	zoomStep = 1.25
	turnStep = math.Pi / 2 / 60
)

const (
	orderBox int32 = iota
	orderMark
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Camera"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &scene{}, nil
}

type scene struct {
	camera engine.Interpolated[draw.Camera]
	cursor geom.Point[float64]
	marks  []geom.Point[float64]
}

func (s *scene) Tick(context *engine.Context) {
	screen, keys, mouse := context.Screen, context.Input.Keys, context.Input.Mouse
	camera := s.camera.Current()

	if keys.Held.Contains(input.KeyQ) {
		camera = camera.RotateAt(screen, mouse.Cursor, -turnStep)
	}
	if keys.Held.Contains(input.KeyE) {
		camera = camera.RotateAt(screen, mouse.Cursor, turnStep)
	}

	if mouse.Buttons.Held.Contains(input.MouseButtonRight) && !mouse.Buttons.Pressed.Contains(input.MouseButtonRight) {
		camera = camera.Pan(mouse.Cursor.Subtract(s.cursor))
	}
	s.cursor = mouse.Cursor

	s.camera.Set(camera.ZoomAt(screen, mouse.Cursor, math.Pow(zoomStep, mouse.Wheel.Y)))
	if keys.Pressed.Contains(input.KeyR) {
		s.camera.Reset(draw.Camera{})
	}

	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		s.marks = append(s.marks, s.camera.Current().WorldAt(screen, mouse.Cursor))
	}
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	world := screen.View(s.camera.At(alpha, draw.Camera.Lerp))

	for row := -4; row <= 4; row++ {
		for column := -4; column <= 4; column++ {
			tint := orange
			if (row+column)%2 != 0 {
				tint = blue
			}
			transform := geom.TranslationMatrix(float64(column*spacing), float64(row*spacing))
			world.Sprite(draw.SolidSprite(geom.SzU(60)), transform, draw.Style{Order: orderBox, Tint: tint})
		}
	}

	for _, mark := range s.marks {
		world.Sprite(draw.SolidSprite(geom.SzU(12)), geom.TranslationMatrix(mark.XY()), draw.Style{Order: orderMark})
	}
}
