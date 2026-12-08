package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

const (
	followRate = 0.12
	turnRate   = 0.08
	zoomStep   = 1.15
	mostZoom   = 2.5
)

// follow moves the camera toward the copy of the ship nearest it, so it crosses an edge of the
// world with the ship, and turns it with the ship's heading, the ship pointing up, where the player
// asked it to, or back upright; the wheel zooms it about the cursor, never out past where the
// view, turned any way, would show more than the world. The camera is only drawn through and feeds
// nothing a tick reads, so it is presentation, out of the snapshot and of the simulation.
func (p *play) follow(context *engine.Context) {
	screen, mouse := context.Screen, context.Input.Mouse
	if context.Actions.Pressed.Contains(turnView) {
		p.turning = !p.turning
	}

	camera := p.camera.Current()
	camera.Center = camera.Center.Lerp(world.nearest(p.ship.position, camera.Center), followRate)

	upright := 0.0
	if p.turning {
		upright = p.ship.heading.Angle() + math.Pi/2
	}
	camera.Angle = geom.NormalizeAngle(geom.LerpAngle(camera.Angle, upright, turnRate))

	zoom := geom.Clamp(camera.Zoom*geom.Pow(zoomStep, mouse.Wheel.Y), p.leastZoom(screen), mostZoom)
	p.camera.Set(camera.ZoomAt(screen, mouse.Cursor, zoom/camera.Zoom))
}

// leastZoom returns the zoom at which the diagonal of a screen of the size spans the shorter side
// of the world, so a view turned any way shows each body once or across an edge, never twice.
func (p *play) leastZoom(screen geom.Size[int]) float64 {
	diagonal := math.Hypot(float64(screen.Width), float64(screen.Height))

	return diagonal / min(world.bounds.Width(), world.bounds.Height())
}

// view returns the camera of the frame at the alpha, and the box of the world it shows.
func (p *play) view(screen geom.Size[int], alpha float64) (draw.Camera, geom.Box[float64]) {
	camera := p.camera.At(alpha, draw.Camera.Lerp)

	return camera, camera.WorldView(screen).Bounds()
}
