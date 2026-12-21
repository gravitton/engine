// Crowd is a field of circles drifting from one seed and kept apart where they meet: every tick a
// spatial hash of their boxes gives the pairs that may touch, and the circles of each pair that
// overlap are pushed apart and bounce. Space adds a burst of circles at the center, and H shows
// the broad phase: the cells of the hash, a line between the circles of every pair it gives, and
// the lines of those that touch.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/spatial"
)

const (
	seed      = 2026
	crowd     = 240
	burst     = 24
	most      = 480
	minRadius = 4
	maxRadius = 9
	cellSize  = 2 * maxRadius
	minSpeed  = 0.5
	maxSpeed  = 2
	spread    = 4
	margin    = 8
	lineWidth = 1
	help      = "Space adds circles, H shows the broad phase"
)

const (
	_ input.Action = iota
	addCircles
	showBroadPhase
)

const (
	orderCell int32 = iota
	orderCircle
	orderTouching
	orderPair
	orderContact
	orderText
)

var (
	config     = engine.Config{Title: "Crowd", Size: geom.Sz(640, 360), Seed: seed}
	field      = geom.BoxFromSize(geom.Sz(640.0, 360.0))
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
	muted      = draw.RGB(70, 70, 100)
	white      = draw.RGB(240, 240, 240)
)

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	s := &scene{
		font:    text.BasicFont(services.Textures),
		hash:    spatial.NewHash[int](float64(cellSize)),
		circles: make([]circle, 0, most),
	}
	s.bindings.BindKeys(addCircles, input.KeySpace)
	s.bindings.BindKeys(showBroadPhase, input.KeyH)

	return s, nil
}

// scene is the field: its font, bindings and broad phase; its state, which it snapshots, the
// circles and whether the broad phase is shown; and what each tick leaves for the frames to draw,
// the pairs the hash gave and those of them that touch, and the path the frames reuse.
type scene struct {
	font     text.Font
	bindings input.Bindings
	hash     *spatial.Hash[int, float64]
	circles  []circle
	shown    bool
	pairs    []spatial.Pair[int]
	contacts []spatial.Pair[int]
	path     draw.Path
	view     engine.View
}

func (s *scene) Bindings() *input.Bindings {
	return &s.bindings
}

//engine:simulation
func (s *scene) Snapshot(visit func(pointer any)) {
	visit(&s.circles)
	visit(&s.shown)
}

//engine:simulation
func (s *scene) Enter(context *engine.Context) error {
	for range crowd {
		s.spawn(context.Random, geom.Pt(context.Random.Range(0, field.Width()), context.Random.Range(0, field.Height())))
	}

	return nil
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	actions := context.Actions
	if actions.Pressed.Contains(addCircles) {
		s.burst(context.Random)
	}
	if actions.Pressed.Contains(showBroadPhase) {
		s.shown = !s.shown
	}

	for i := range s.circles {
		s.circles[i].advance()
	}
	s.separate()
	for i := range s.circles {
		s.circles[i].settle()
	}
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	s.view.Look(screen, draw.CameraFitting(screen.Size(), field))

	s.drawCircles(&s.view, alpha, false, orderCircle, blue)
	s.drawCircles(&s.view, alpha, true, orderTouching, orange)
	if s.shown {
		s.drawCells(&s.view)
		s.drawLines(&s.view, alpha, s.pairs, orderPair, white)
		s.drawLines(&s.view, alpha, s.contacts, orderContact, orange)
	}
	s.drawCount(screen)
}

// burst adds circles about the center of the field, up to the most it holds.
//
//engine:simulation
func (s *scene) burst(rand *random.Rand) {
	for range burst {
		s.spawn(rand, field.Center().Add(geom.Vec(rand.Range(-spread, spread), rand.Range(-spread, spread))))
	}
}

// spawn adds a circle of a random radius at the point, moving a random way at a random speed,
// unless the field holds the most circles already.
//
//engine:simulation
func (s *scene) spawn(rand *random.Rand, at geom.Point[float64]) {
	if len(s.circles) == most {
		return
	}

	direction := geom.Vec(rand.Range(-1, 1), rand.Range(-1, 1)).Normalize()
	c := circle{at: at, radius: rand.Range(minRadius, maxRadius), velocity: direction.Multiply(rand.Range(minSpeed, maxSpeed))}
	c.shown.Reset(at)
	s.circles = append(s.circles, c)
}

// separate pushes apart the circles that overlap, by half the depth each, and bounces those of
// them moving toward each other, pair by pair in the order the hash gives: the hash is filled anew
// every tick, so that order follows the circles alone.
//
//engine:simulation
func (s *scene) separate() {
	s.hash.Clear()
	for i := range s.circles {
		s.hash.Set(i, s.circles[i].circle().Bounds())
	}
	s.pairs = s.hash.AppendPairs(s.pairs[:0])

	s.contacts = s.contacts[:0]
	for _, pair := range s.pairs {
		a, b := &s.circles[pair.A], &s.circles[pair.B]
		contact, ok := a.circle().CollideCircle(b.circle())
		if !ok {
			continue
		}
		s.contacts = append(s.contacts, pair)
		a.touching, b.touching = true, true

		push := contact.Normal.Multiply(contact.Depth / 2)
		a.at, b.at = a.at.Add(push), b.at.Add(push.Negate())
		if closing := a.velocity.Subtract(b.velocity).Dot(contact.Normal); closing < 0 {
			exchange := contact.Normal.Multiply(closing)
			a.velocity, b.velocity = a.velocity.Subtract(exchange), b.velocity.Add(exchange)
		}
	}
}

// drawCircles fills the circles that touched another in the last tick, or those that did not.
func (s *scene) drawCircles(world *engine.View, alpha float64, touching bool, order int32, tint draw.Color) {
	s.path.Reset()
	for i := range s.circles {
		if c := &s.circles[i]; c.touching == touching {
			s.path.Circle(c.circleAt(alpha))
		}
	}
	world.Fill(&s.path, geom.IdentityMatrix[float64](), draw.Style{Order: order, Tint: tint})
}

// drawCells strokes the borders of the cells of the hash across the field.
func (s *scene) drawCells(world *engine.View) {
	s.path.Reset()
	for x := 0.0; x <= field.Width(); x += cellSize {
		s.path.Segment(geom.Seg(geom.Pt(x, 0), geom.Pt(x, field.Height())))
		s.path.Break()
	}
	for y := 0.0; y <= field.Height(); y += cellSize {
		s.path.Segment(geom.Seg(geom.Pt(0, y), geom.Pt(field.Width(), y)))
		s.path.Break()
	}
	world.Stroke(&s.path, draw.Stroke{Width: lineWidth}, geom.IdentityMatrix[float64](), draw.Style{Order: orderCell, Tint: muted})
}

// drawLines strokes a line between the centers of the circles of each pair.
func (s *scene) drawLines(world *engine.View, alpha float64, pairs []spatial.Pair[int], order int32, tint draw.Color) {
	s.path.Reset()
	for _, pair := range pairs {
		s.path.Segment(geom.Seg(s.circles[pair.A].centerAt(alpha), s.circles[pair.B].centerAt(alpha)))
		s.path.Break()
	}
	world.Stroke(&s.path, draw.Stroke{Width: lineWidth}, geom.IdentityMatrix[float64](), draw.Style{Order: order, Tint: tint})
}

// drawCount draws the number of circles, of the pairs the hash gave and of those that touch in
// the top left corner, and a line of help in the bottom left one.
func (s *scene) drawCount(screen *engine.Screen) {
	count := fmt.Sprintf("%d circles   %d pairs   %d contacts", len(s.circles), len(s.pairs), len(s.contacts))
	s.font.Draw(screen, count, geom.TopLeft, geom.TranslationMatrix[float64](margin, margin), draw.Style{Order: orderText, Tint: white})

	bottom := float64(screen.Size().Height) - margin - s.font.LineHeight()
	s.font.Draw(screen, help, geom.TopLeft, geom.TranslationMatrix[float64](margin, bottom), draw.Style{Order: orderText, Tint: white})
}

// circle is a circle moving at a velocity, in units of the field a tick, and drawn between where
// it was and is: at is where the tick moves it, shown where it is drawn from. Touching is whether
// it overlapped another in the last tick.
type circle struct {
	shown    clock.Interpolated[geom.Point[float64]]
	at       geom.Point[float64]
	radius   float64
	velocity geom.Vector[float64]
	touching bool
}

// circle returns the circle where the tick moved it.
//
//engine:simulation
func (c *circle) circle() geom.Circle[float64] {
	return geom.Circ(c.at, c.radius)
}

// centerAt returns the center of the circle where it is drawn at the alpha.
func (c *circle) centerAt(alpha float64) geom.Point[float64] {
	return c.shown.At(alpha, geom.Point[float64].Lerp)
}

// circleAt returns the circle where it is drawn at the alpha.
func (c *circle) circleAt(alpha float64) geom.Circle[float64] {
	return geom.Circ(c.centerAt(alpha), c.radius)
}

// advance moves the circle by its velocity, turning it back off an edge of the field it passed,
// and forgets what it touched.
//
//engine:simulation
func (c *circle) advance() {
	c.at = c.at.Add(c.velocity)
	c.touching = false

	inside := c.inside()
	if c.at.X < inside.Min.X || c.at.X > inside.Max.X {
		c.velocity.X = -c.velocity.X
	}
	if c.at.Y < inside.Min.Y || c.at.Y > inside.Max.Y {
		c.velocity.Y = -c.velocity.Y
	}
}

// settle keeps the circle within the field, wherever its neighbours pushed it, and shows it there.
//
//engine:simulation
func (c *circle) settle() {
	c.at = c.inside().Nearest(c.at)
	c.shown.Set(c.at)
}

// inside returns the box the center of the circle stays in to keep it within the field.
//
//engine:simulation
func (c *circle) inside() geom.Box[float64] {
	return field.Shrink(2 * c.radius)
}
