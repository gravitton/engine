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
// map yet, its zoom against the one that fits it, and where the cursor was.
type view struct {
	camera   draw.Camera
	previous draw.Camera
	framed   bool
	level    float64
	cursor   geom.Point[float64]
}

// advance moves the camera a tick on: framing the bounds on the first tick, then turned by Q and E
// held, panned by the right mouse button dragged, and zoomed about the cursor by the wheel.
func (v *view) advance(bounds geom.Box[float64], context *engine.Context) {
	if !v.framed {
		v.frame(bounds, context.Screen)
	}
	v.previous = v.camera

	v.turn(context.Input.Keys.Held)
	v.pan(context.Screen, context.Input.Mouse)
	v.zoom(context.Screen, context.Input.Mouse)
}

// frame sets the camera that fits the bounds to the screen, unturned.
func (v *view) frame(bounds geom.Box[float64], screen geom.Size[int]) {
	v.camera = fitted(bounds, screen)
	v.level = 1
	v.framed = true
}

// turn turns the camera with Q and E held: a quarter turn in turnTicks, Q against increasing angle
// and E by it, and not at all for both.
func (v *view) turn(keys input.Set[input.Key]) {
	if keys.Contains(input.KeyQ) {
		v.camera = v.camera.Rotate(-math.Pi / 2 / turnTicks)
	}
	if keys.Contains(input.KeyE) {
		v.camera = v.camera.Rotate(math.Pi / 2 / turnTicks)
	}
}

// pan moves the camera with the right mouse button dragged, keeping the point of the world under
// the cursor as it moves, and keeps where the cursor is for the next tick.
func (v *view) pan(screen geom.Size[int], mouse input.Mouse) {
	buttons := mouse.Buttons
	if buttons.Held.Contains(input.MouseButtonRight) && !buttons.Pressed.Contains(input.MouseButtonRight) {
		v.camera = v.camera.Pan(mouse.Cursor.Subtract(v.cursor))
	}
	v.cursor = mouse.Cursor
}

// zoom zooms the camera about the cursor by zoomStep a notch of the wheel scrolled up, and out a
// notch scrolled down, between minZoom and maxZoom of the zoom that fits the map.
func (v *view) zoom(screen geom.Size[int], mouse input.Mouse) {
	if mouse.Wheel.Y == 0 {
		return
	}
	level := min(max(v.level*math.Pow(zoomStep, mouse.Wheel.Y), minZoom), maxZoom)
	v.camera = v.camera.ZoomAt(screen, mouse.Cursor, level/v.level)
	v.level = level
}

// at returns the camera to draw through between where its last two ticks left it, or the one that
// fits the bounds to the screen before the first tick has framed them.
func (v *view) at(bounds geom.Box[float64], screen geom.Size[int], alpha float64) draw.Camera {
	if !v.framed {
		return fitted(bounds, screen)
	}

	return v.previous.Lerp(v.camera, alpha)
}

// fitted returns the camera that fits the bounds to the screen within the margin.
func fitted(bounds geom.Box[float64], screen geom.Size[int]) draw.Camera {
	return draw.CameraFitting(bounds, screen.Grow(-2*margin))
}
