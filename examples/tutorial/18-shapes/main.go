// Shapes is a star filled and outlined and a wide line bent at the cursor, both drawn as paths: J
// switches the join of every stroke between a miter and a bevel, and C the cap of the line between
// butt and square.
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
	points       = 5
	outerRadius  = 90
	innerRadius  = 38
	lineWidth    = 36
	outlineWidth = 8
	guideWidth   = 2
)

const (
	orderStar int32 = iota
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
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return &scene{join: draw.JoinMiter, cap: draw.CapButt}, nil
}

type scene struct {
	cursor geom.Point[float64]
	join   draw.Join
	cap    draw.Cap
	path   draw.Path
}

func (s *scene) Tick(context *engine.Context) {
	keys := context.Input.Keys
	s.cursor = context.Input.Mouse.Cursor

	if keys.Pressed.Contains(input.KeyJ) {
		s.join = s.nextJoin()
	}
	if keys.Pressed.Contains(input.KeyC) {
		s.cap = s.nextCap()
	}
}

func (s *scene) nextJoin() draw.Join {
	if s.join == draw.JoinMiter {
		return draw.JoinBevel
	}

	return draw.JoinMiter
}

func (s *scene) nextCap() draw.Cap {
	if s.cap == draw.CapButt {
		return draw.CapSquare
	}

	return draw.CapButt
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	size := screen.Size().Float()

	s.drawStar(screen, geom.Pt(size.Width/2, size.Height/3))
	s.drawLine(screen, geom.Pt(size.Width/5, size.Height*3/4), geom.Pt(size.Width*4/5, size.Height*3/4))
}

func (s *scene) drawStar(screen *engine.Screen, center geom.Point[float64]) {
	s.path.Reset()
	for i := range 2 * points {
		radius := float64(outerRadius)
		if i%2 == 1 {
			radius = innerRadius
		}
		angle := float64(i)*math.Pi/points - math.Pi/2
		s.path.Point(center.Add(geom.Vec(radius, 0).Rotate(angle)))
	}
	s.path.Close()

	identity := geom.IdentityMatrix[float64]()
	screen.Fill(&s.path, identity, draw.Style{Order: orderStar, Tint: orange})
	screen.Stroke(&s.path, draw.Stroke{Width: outlineWidth, Join: s.join}, identity, draw.Style{Order: orderStar, Tint: blue})
}

func (s *scene) drawLine(screen *engine.Screen, left, right geom.Point[float64]) {
	s.path.Reset()
	s.path.Point(left)
	s.path.Point(s.cursor)
	s.path.Point(right)

	identity := geom.IdentityMatrix[float64]()
	screen.Stroke(&s.path, draw.Stroke{Width: lineWidth, Join: s.join, Cap: s.cap}, identity, draw.Style{Order: orderLine, Tint: green})
	screen.Stroke(&s.path, draw.Stroke{Width: guideWidth, Join: draw.JoinBevel}, identity, draw.Style{Order: orderGuide, Tint: white})
}
