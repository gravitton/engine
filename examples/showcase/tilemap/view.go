package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	// margin is the room in pixels the map leaves at the edges of the screen it is framed in.
	margin = 24
	// zoomStep is how much a notch of the wheel zooms the map.
	zoomStep = 1.25
	// minZoom is how far out the map zooms, against the zoom that fits it to the screen.
	minZoom = 0.5
	// maxZoom is how far in the map zooms, against the zoom that fits it to the screen.
	maxZoom = 8.0
	// turnTicks is how many ticks Q or E held take to turn the map a quarter turn.
	turnTicks = 60
)

// view is the camera the map is drawn through, moved by the input of each tick and drawn between
// where its last two ticks left it, and what it needs of the tick before: whether it has framed the
// map yet, and its zoom against the one that fits it.
type view struct {
	camera engine.Interpolated[draw.Camera]
	framed bool
	level  float64
}

// advance moves the camera a tick on: framing the bounds on the first tick, then turned by Q and E
// held, panned by the right mouse button dragged, and zoomed about the cursor by the wheel.
func (v *view) advance(bounds geom.Box[float64], context *engine.Context) {
	if !v.framed {
		v.frame(bounds, context.Screen)
	}

	camera := v.turn(v.camera.Current(), context.Input.Keys.Held)
	camera = v.pan(camera, context.Input.Mouse)
	v.camera.Set(v.zoom(camera, context.Screen, context.Input.Mouse))
}

// frame sets the camera that fits the bounds to the screen, unturned, with nothing drawn between
// it and the camera before.
func (v *view) frame(bounds geom.Box[float64], screen geom.Size[int]) {
	v.camera.Reset(fitted(bounds, screen))
	v.level = 1
	v.framed = true
}

// turn returns the camera turned with Q and E held: a quarter turn in turnTicks, Q against
// increasing angle and E by it, and not at all for both.
func (v *view) turn(camera draw.Camera, keys input.Set[input.Key]) draw.Camera {
	if keys.Contains(input.KeyQ) {
		camera = camera.Rotate(-math.Pi / 2 / turnTicks)
	}
	if keys.Contains(input.KeyE) {
		camera = camera.Rotate(math.Pi / 2 / turnTicks)
	}

	return camera
}

// pan returns the camera moved with the right mouse button dragged, keeping the point of the world
// under the cursor as it moves. A drag runs from the tick the button went down to the tick it came
// up: the button was down the tick before where it is held or was just released, and was not just
// pressed.
func (v *view) pan(camera draw.Camera, mouse input.Mouse) draw.Camera {
	dragged := mouse.Buttons.Held.Union(mouse.Buttons.Released).Difference(mouse.Buttons.Pressed)
	if dragged.Contains(input.MouseButtonRight) {
		camera = camera.Pan(mouse.Delta)
	}

	return camera
}

// zoom returns the camera zoomed about the cursor by zoomStep a notch of the wheel scrolled up,
// and out a notch scrolled down, between minZoom and maxZoom of the zoom that fits the map.
func (v *view) zoom(camera draw.Camera, screen geom.Size[int], mouse input.Mouse) draw.Camera {
	if mouse.Wheel.Y == 0 {
		return camera
	}
	level := min(max(v.level*math.Pow(zoomStep, mouse.Wheel.Y), minZoom), maxZoom)
	camera = camera.ZoomAt(screen, mouse.Cursor, level/v.level)
	v.level = level

	return camera
}

// at returns the camera to draw through between where its last two ticks left it, or the one that
// fits the bounds to the screen before the first tick has framed them.
func (v *view) at(bounds geom.Box[float64], screen geom.Size[int], alpha float64) draw.Camera {
	if !v.framed {
		return fitted(bounds, screen)
	}

	return v.camera.At(alpha, draw.Camera.Lerp)
}

// fitted returns the camera that fits the bounds to the screen within the margin.
func fitted(bounds geom.Box[float64], screen geom.Size[int]) draw.Camera {
	return draw.CameraFitting(screen.Grow(-2*margin), bounds)
}
