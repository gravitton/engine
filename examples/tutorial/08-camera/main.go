// Camera is a field of boxes in the world, seen through a camera: dragged with the right mouse
// button, zoomed about the cursor by the wheel, turned about it by Q and E, and put back by R. A
// left click marks the point of the world under the cursor, which stays on that point however the
// camera moves.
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
	spacing  = 80
	zoomStep = 1.25
	turnStep = math.Pi / 2 / 60
)

const (
	orderBox int32 = iota
	orderMark
)

func main() {
	if err := engine.Run(engine.Config{Title: "Camera"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &field{}, nil
}

type field struct {
	camera   draw.Camera
	previous draw.Camera
	cursor   geom.Point[float64]
	marks    []geom.Point[float64]
}

func (f *field) Tick(context *engine.Context) {
	screen, keys, mouse := context.Screen, context.Input.Keys, context.Input.Mouse
	f.previous = f.camera

	if keys.Pressed.Contains(input.KeyR) {
		f.camera = draw.Camera{}
	}
	if keys.Held.Contains(input.KeyQ) {
		f.camera = f.camera.RotateAt(screen, mouse.Cursor, -turnStep)
	}
	if keys.Held.Contains(input.KeyE) {
		f.camera = f.camera.RotateAt(screen, mouse.Cursor, turnStep)
	}

	if mouse.Buttons.Held.Contains(input.MouseButtonRight) && !mouse.Buttons.Pressed.Contains(input.MouseButtonRight) {
		f.camera = f.camera.Pan(mouse.Cursor.Subtract(f.cursor))
	}
	f.cursor = mouse.Cursor

	f.camera = f.camera.ZoomAt(screen, mouse.Cursor, math.Pow(zoomStep, mouse.Wheel.Y))

	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		f.marks = append(f.marks, f.camera.WorldAt(screen, mouse.Cursor))
	}
}

func (f *field) Draw(canvas *engine.Canvas, alpha float64) {
	canvas.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})
	world := canvas.Viewport(f.previous.Lerp(f.camera, alpha))

	for row := -4; row <= 4; row++ {
		for column := -4; column <= 4; column++ {
			tint := draw.TintNRGBA(240, 130, 60, 255)
			if (row+column)%2 != 0 {
				tint = draw.TintNRGBA(90, 170, 250, 255)
			}
			transform := geom.TranslationMatrix(float32(column*spacing), float32(row*spacing))
			world.Sprite(draw.Solid(geom.Sz(60, 60)), transform, draw.Style{Order: orderBox, Tint: tint})
		}
	}

	for _, mark := range f.marks {
		transform := geom.TranslationMatrix(float32(mark.X), float32(mark.Y))
		world.Sprite(draw.Solid(geom.Sz(12, 12)), transform, draw.Style{Order: orderMark})
	}
}
