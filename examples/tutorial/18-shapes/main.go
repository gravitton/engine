// Shapes is a row of shapes filled and outlined, all but the circle turning, a track of lines, an
// arc and Bézier curves and a line through the points clicked to the cursor, both stroked wide,
// all drawn as paths through a camera a right drag pans and the wheel zooms about the cursor, so
// the curves stay smooth at any zoom: Backspace takes the last point clicked back, J switches the
// join of every stroke between a miter, a bevel and a round, and C the cap of the track and the
// line between butt, square and round.
package main

import (
	"log/slog"
	"math"
	"os"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	points       = 5
	outerRadius  = 45
	innerRadius  = 19
	shapeRadius  = 42
	shapeSpacing = 108
	shapesY      = -80
	trackWidth   = 16
	lineWidth    = 24
	outlineWidth = 6
	guideWidth   = 1
	zoomStep     = 1.25
	spinStep     = math.Pi / 4 / clock.TickRate
)

const (
	orderShape int32 = iota
	orderTrack
	orderLine
	orderGuide
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
	green      = draw.RGB(110, 200, 120)
	white      = draw.RGB(240, 240, 240)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Shapes"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &scene{join: draw.JoinMiter, cap: draw.CapButt}, nil
}

type scene struct {
	camera clock.Interpolated[draw.Camera]
	spin   clock.Interpolated[float64]
	cursor geom.Point[float64]
	points []geom.Point[float64]
	join   draw.Join
	cap    draw.Cap
	path   draw.Path
	view   engine.View
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	screen, keys, mouse := context.Screen, context.Input.Keys, context.Input.Mouse
	camera := s.camera.Current()
	s.spin.Set(s.spin.Current() + spinStep)

	if mouse.HeldBefore().Contains(input.MouseButtonRight) {
		camera = camera.Pan(mouse.Delta)
	}
	s.camera.Set(camera.ZoomAt(screen, mouse.Cursor, geom.Pow(zoomStep, mouse.Wheel.Y)))
	s.cursor = s.camera.Current().WorldAt(screen, mouse.Cursor)

	if mouse.Pressed.Contains(input.MouseButtonLeft) {
		s.points = append(s.points, s.cursor)
	}
	if keys.Pressed.Contains(input.KeyBackspace) && len(s.points) > 0 {
		s.points = s.points[:len(s.points)-1]
	}

	if keys.Pressed.Contains(input.KeyJ) {
		joins := draw.Joins()
		s.join = joins[(int(s.join)+1)%len(joins)]
	}
	if keys.Pressed.Contains(input.KeyC) {
		caps := draw.Caps()
		s.cap = caps[(int(s.cap)+1)%len(caps)]
	}
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	s.view.Look(screen, s.camera.At(alpha, draw.Camera.Lerp))

	s.drawShapes(&s.view, s.spin.At(alpha, geom.Lerp))
	s.drawTrack(&s.view)
	s.drawLine(&s.view)
}

func (s *scene) drawShapes(world *engine.View, spin float64) {
	s.path.Reset()
	s.star(s.center(0), spin)
	s.path.RegularPolygon(geom.RegularPolygonWithOrientation(s.center(1), geom.Sz[float64](shapeRadius, shapeRadius), 6, geom.OrientationPointyTop).Rotate(-spin))
	s.path.Circle(geom.Circ(s.center(2), shapeRadius))
	s.path.Ellipse(geom.Ell(s.center(3), geom.Sz(50.0, 26.0), math.Pi/6).Rotate(spin))
	s.path.Sector(geom.Sector[float64]{Center: s.center(4), Radius: shapeRadius, Angle: math.Pi / 4, Sweep: 3 * math.Pi / 2}.Rotate(-spin))
	s.path.Capsule(geom.Cap(s.center(5).Add(geom.Vec(-28.0, 14.0)), s.center(5).Add(geom.Vec(28.0, -14.0)), 18.0).Rotate(spin))

	identity := geom.IdentityMatrix[float64]()
	world.Fill(&s.path, identity, draw.Style{Order: orderShape, Tint: orange})
	world.Stroke(&s.path, draw.Stroke{Width: outlineWidth, Join: s.join}, identity, draw.Style{Order: orderShape, Tint: blue})
}

func (s *scene) center(index int) geom.Point[float64] {
	return geom.Pt(float64((2*index-5)*shapeSpacing)/2, shapesY)
}

func (s *scene) star(center geom.Point[float64], spin float64) {
	for i := range 2 * points {
		radius := float64(outerRadius)
		if i%2 == 1 {
			radius = innerRadius
		}
		angle := float64(i)*math.Pi/points - math.Pi/2 + spin
		s.path.Point(center.Add(geom.Vec(radius, 0).Rotate(angle)))
	}
	s.path.Close()
}

func (s *scene) drawTrack(world *engine.View) {
	s.path.Reset()
	s.path.PointXY(-280, 130)
	s.path.Arc(geom.Ac(geom.Pt(-160.0, 130.0), 40.0, math.Pi, math.Pi))
	s.path.CubicBezier(geom.CubicBezier[float64]{Start: geom.Pt(-120.0, 130.0), Control1: geom.Pt(-120.0, 180.0), Control2: geom.Pt(-20.0, 40.0), End: geom.Pt(40.0, 130.0)})
	s.path.QuadraticBezier(geom.QuadraticBezier[float64]{Start: geom.Pt(80.0, 70.0), Control: geom.Pt(140.0, 190.0), End: geom.Pt(200.0, 70.0)})
	s.path.PointXY(280, 130)

	identity := geom.IdentityMatrix[float64]()
	world.Stroke(&s.path, draw.Stroke{Width: trackWidth, Join: s.join, Cap: s.cap}, identity, draw.Style{Order: orderTrack, Tint: green})
	world.Stroke(&s.path, draw.Stroke{Width: guideWidth, Join: draw.JoinBevel}, identity, draw.Style{Order: orderGuide, Tint: white})
}

func (s *scene) drawLine(world *engine.View) {
	if len(s.points) == 0 {
		return
	}

	s.path.Reset()
	for _, point := range s.points {
		s.path.Point(point)
	}
	s.path.Point(s.cursor)

	identity := geom.IdentityMatrix[float64]()
	world.Stroke(&s.path, draw.Stroke{Width: lineWidth, Join: s.join, Cap: s.cap}, identity, draw.Style{Order: orderLine, Tint: blue})
	world.Stroke(&s.path, draw.Stroke{Width: guideWidth, Join: draw.JoinBevel}, identity, draw.Style{Order: orderGuide, Tint: white})
}
