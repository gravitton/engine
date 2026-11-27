package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

const (
	// zoomStep is how much a notch of the wheel zooms.
	zoomStep = 1.25
	// outlineWidth is the width of the outlines of the shapes, in units of the world.
	outlineWidth = 2
	// margin is how far the legend lies from the bottom-left corner of the screen, in points.
	margin = 12
)

// The orders the lab draws in, from the bottom.
const (
	// orderField is the order of the shapes standing in the field.
	orderField int32 = iota
	// orderClip is the order of the overlaps of the diamond.
	orderClip
	// orderMoving is the order of the diamond, the balls and the pellet.
	orderMoving
	// orderRay is the order of the ray and the normals.
	orderRay
	// orderLegend is the order of the legend.
	orderLegend
)

// legend names the call each part of the lab shows, and the input.
const legend = `geom.Raycast  the ray toward the cursor, reflected where it hits
geom.Collide  the balls against the shapes and each other
ClipPolygon   the diamond the left button drags, where it overlaps a polygon
geom.Sweep    the pellet Space fires, stopped at the first shape it meets
The right button dragged pans, the wheel zooms`

var (
	background = draw.RGB(24, 24, 40)
	shapeFill  = draw.RGB(52, 62, 96)
	shapeEdge  = draw.RGB(110, 140, 200)
	clipFill   = draw.NRGBA(90, 190, 140, 200)
	probeEdge  = draw.RGB(220, 220, 235)
	touched    = draw.RGB(230, 90, 60)
	ballFill   = draw.RGB(110, 140, 200)
	rayStroke  = draw.RGB(240, 200, 80)
	normalTint = draw.RGB(120, 220, 235)
	muted      = draw.RGB(150, 150, 180)
)

// scene is the lab: the shapes of the field, the balls moving among them, the diamond and the
// pellet, seen through a camera, with the ray cast toward the cursor drawn over them.
type scene struct {
	camera  engine.Interpolated[draw.Camera]
	font    text.Font
	cursor  geom.Point[float64]
	field   field
	balls   []ball
	touches []touch
	probe   probe
	pellet  pellet
	path    draw.Path
	line    []geom.Point[float64]
	hits    []geom.Hit[float64]
	clip    []geom.Point[float64]
}

// newScene returns the lab with its shapes in place, its balls at their start, the diamond below
// the shapes and no pellet, its legend in the font.
func newScene(font text.Font) *scene {
	return &scene{font: font, field: newField(), balls: newBalls(), probe: newProbe()}
}

// Tick pans and zooms the camera, takes the cursor into the world, moves the diamond under it while
// the left mouse button is held, fires the pellet on Space and moves the pellet and the balls.
func (s *scene) Tick(context *engine.Context) {
	screen, keys, mouse := context.Screen, context.Input.Keys, context.Input.Mouse
	camera := s.camera.Current()

	dragged := mouse.Buttons.Held.Union(mouse.Buttons.Released).Difference(mouse.Buttons.Pressed)
	if dragged.Contains(input.MouseButtonRight) {
		camera = camera.Pan(mouse.Delta)
	}
	s.camera.Set(camera.ZoomAt(screen, mouse.Cursor, math.Pow(zoomStep, mouse.Wheel.Y)))
	s.cursor = s.camera.Current().WorldAt(screen, mouse.Cursor)

	if mouse.Buttons.Held.Contains(input.MouseButtonLeft) {
		s.probe.center = s.cursor
	}
	if keys.Pressed.Contains(input.KeySpace) {
		s.pellet.fire(s.cursor)
	}
	s.pellet.advance(s.field)
	s.moveBalls()
}

// Draw draws the field, the diamond with its overlaps, the balls and the pellet between their last
// two ticks, the normals where the balls touch, the ray and the legend.
func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	world := screen.View(s.camera.At(alpha, draw.Camera.Lerp))

	s.drawField(world)
	s.drawProbe(world)
	s.drawBalls(world, alpha)
	s.drawPellet(world, alpha)
	s.drawRay(world, alpha)
	s.drawLegend(screen)
}

// drawLegend draws the legend in the bottom-left corner of the screen, below the field.
func (s *scene) drawLegend(screen *engine.Screen) {
	top := float64(screen.Size().Height) - margin - s.font.Measure(legend).Height
	s.font.Draw(screen, legend, geom.TranslationMatrix(margin, math.Round(top)), draw.Style{Order: orderLegend, Tint: muted})
}

// fillAndOutline fills the path and outlines it, at the order.
func (s *scene) fillAndOutline(world engine.View, fill, edge draw.Color, order int32) {
	identity := geom.IdentityMatrix[float64]()
	world.Fill(&s.path, identity, draw.Style{Order: order, Tint: fill})
	world.Stroke(&s.path, draw.Stroke{Width: outlineWidth, Join: draw.JoinRound}, identity, draw.Style{Order: order, Tint: edge})
}

// drawNormal draws the normal from the point, normalLength long.
func (s *scene) drawNormal(world engine.View, point geom.Point[float64], normal geom.Vector[float64]) {
	s.path.Reset()
	s.path.Segment(geom.Seg(point, point.Add(normal.Multiply(normalLength))))
	world.Stroke(&s.path, draw.Stroke{Width: normalWidth, Cap: draw.CapRound}, geom.IdentityMatrix[float64](), draw.Style{Order: orderRay, Tint: normalTint})
}
