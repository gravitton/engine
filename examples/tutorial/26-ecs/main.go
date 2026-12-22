// ECS is fireworks: rockets rise from the bottom of the night, one every half second and a volley
// on Space, and each bursts into a ring of sparks where its fuse burns down, the sparks falling,
// shrinking and gone once burned out. Rockets and sparks are entities of a world, made of
// components, and the tick runs systems over them: functions that range queries of the entities
// with some components and change them, the rockets ended and their sparks made while ranged.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/ecs"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

const (
	seed        = 2026
	interval    = clock.TickRate / 2
	volley      = 3
	minFuse     = 50
	maxFuse     = 80
	climb       = 4
	drift       = 0.6
	sparks      = 48
	minSpeed    = 1
	maxSpeed    = 3
	life        = 70
	gravity     = 0.05
	drag        = 0.98
	rocketSize  = 3
	sparkRadius = 2.5
	margin      = 8
	help        = "Space launches a volley"
)

const (
	_ input.Action = iota
	launchVolley
)

const (
	orderRocket int32 = iota
	orderSpark
	orderText
)

var (
	config     = engine.Config{Title: "ECS", Size: geom.Sz(640, 360), Seed: seed}
	field      = geom.BoxFromSize(geom.Sz(640.0, 360.0))
	background = draw.RGB(10, 10, 30)
	white      = draw.RGB(240, 240, 240)
	hues       = [...]draw.Color{draw.RGB(250, 90, 90), draw.RGB(250, 200, 70), draw.RGB(90, 220, 130), draw.RGB(110, 160, 250)}
)

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	w := ecs.NewWorld()
	s := &scene{
		font:      text.BasicFont(services.Textures),
		world:     w,
		launching: clock.Every(interval),
		rockets:   ecs.NewMapper3[body, motion, fuse](w),
		sparks:    ecs.NewMapper4[body, motion, spark, heavy](w),
		moving:    ecs.NewQuery2[body, motion](w),
		falling:   ecs.NewQuery1[motion](w).With[heavy](),
		burning:   ecs.NewQuery2[body, fuse](w),
		glowing:   ecs.NewQuery2[body, spark](w),
	}
	s.bindings.BindKeys(launchVolley, input.KeySpace)

	return s, nil
}

// scene is the night: its font, bindings and paths; its state, which it snapshots, the world of
// the rockets and sparks and the ticks to the next launch; and the mappers that make the rockets and
// the sparks and the queries its systems range, kept from one tick to the next.
type scene struct {
	font      text.Font
	bindings  input.Bindings
	rocket    draw.Path
	glows     [len(hues)]draw.Path
	world     *ecs.World
	launching clock.Ticker
	rockets   *ecs.Mapper3[body, motion, fuse]
	sparks    *ecs.Mapper4[body, motion, spark, heavy]
	moving    *ecs.Query2[body, motion]
	falling   *ecs.Query1[motion]
	burning   *ecs.Query2[body, fuse]
	glowing   *ecs.Query2[body, spark]
	view      engine.View
}

func (s *scene) Bindings() *input.Bindings {
	return &s.bindings
}

//engine:simulation
func (s *scene) Snapshot(visit func(pointer any)) {
	s.world.Snapshot(visit)
	visit(&s.launching)
}

//engine:simulation
func (s *scene) Enter(context *engine.Context) error {
	s.launch(context.Random, volley)

	return nil
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	if context.Actions.Pressed.Contains(launchVolley) {
		s.launch(context.Random, volley)
	}
	if s.launching.Tick() {
		s.launch(context.Random, 1)
	}

	s.fall()
	s.move()
	s.burn(context.Random)
	s.fade()
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	s.view.Look(screen, draw.CameraFitting(screen.Size(), field))

	s.drawRockets(&s.view, alpha)
	s.drawSparks(&s.view, alpha)
	s.drawCount(screen)
}

// launch makes the number of rockets at random places along the bottom, each climbing with a
// little drift and a fuse of its own.
//
//engine:simulation
func (s *scene) launch(rand *random.Rand, count int) {
	for range count {
		at := geom.Pt(rand.Range(field.Width()/6, field.Width()*5/6), field.Height())
		velocity := geom.Vec(rand.Range(-drift, drift), -climb)
		s.rockets.New(bodyAt(at), motion{velocity: velocity}, fuse{ticks: rand.IntN(maxFuse-minFuse) + minFuse})
	}
}

// fall pulls every heavy entity down and slows it, a table at a time.
//
//engine:simulation
func (s *scene) fall() {
	for table := range s.falling.Tables() {
		motions := table.Get()
		for i := range motions {
			velocity := &motions[i].velocity
			*velocity = velocity.Add(geom.Vec(0, gravity)).Multiply(drag)
		}
	}
}

// move moves every entity by its velocity.
//
//engine:simulation
func (s *scene) move() {
	for row := range s.moving.All() {
		b, m := row.Get()
		b.moveTo(b.at.Add(m.velocity))
	}
}

// burn burns down the fuse of every rocket, and bursts a rocket whose fuse is out: it ends, and a
// ring of sparks of one hue takes its place. Both are asked while the rockets are ranged, and made
// when the range ends.
//
//engine:simulation
func (s *scene) burn(rand *random.Rand) {
	for row := range s.burning.All() {
		b, f := row.Get()
		if f.ticks--; f.ticks > 0 {
			continue
		}

		s.world.Delete(row.Entity())
		s.burst(rand, b.at)
	}
}

// burst makes a ring of sparks of a random hue at the point, each flying a random way.
//
//engine:simulation
func (s *scene) burst(rand *random.Rand, at geom.Point[float64]) {
	hue := uint8(rand.IntN(len(hues)))
	for range sparks {
		direction := geom.Vec(rand.Range(-1, 1), rand.Range(-1, 1)).Normalize()
		velocity := direction.Multiply(rand.Range(minSpeed, maxSpeed))
		s.sparks.New(bodyAt(at), motion{velocity: velocity}, spark{ticks: life, hue: hue}, heavy{})
	}
}

// fade burns every spark down, and ends one burned out.
//
//engine:simulation
func (s *scene) fade() {
	for row := range s.glowing.All() {
		_, sp := row.Get()
		if sp.ticks--; sp.ticks == 0 {
			s.world.Delete(row.Entity())
		}
	}
}

// drawRockets fills a small square at every rocket.
func (s *scene) drawRockets(world *engine.View, alpha float64) {
	s.rocket.Reset()
	for row := range s.burning.All() {
		b, _ := row.Get()
		s.rocket.Box(geom.BoxFromCenter(b.shownAt(alpha), geom.Sz[float64](rocketSize, rocketSize)))
	}
	world.Fill(&s.rocket, geom.IdentityMatrix[float64](), draw.Style{Order: orderRocket, Tint: white})
}

// drawSparks fills every spark in its hue, smaller the more it burned down.
func (s *scene) drawSparks(world *engine.View, alpha float64) {
	for i := range s.glows {
		s.glows[i].Reset()
	}
	for row := range s.glowing.All() {
		b, sp := row.Get()
		s.glows[sp.hue].Circle(geom.Circ(b.shownAt(alpha), sparkRadius*float64(sp.ticks)/life))
	}
	for i := range s.glows {
		world.Fill(&s.glows[i], geom.IdentityMatrix[float64](), draw.Style{Order: orderSpark, Tint: hues[i]})
	}
}

// drawCount draws the number of rockets and sparks in the top left corner, and a line of help in
// the bottom left one.
func (s *scene) drawCount(screen *engine.Screen) {
	count := fmt.Sprintf("%d rockets   %d sparks", s.burning.Len(), s.glowing.Len())
	s.font.Draw(screen, count, geom.TopLeft, geom.TranslationMatrix[float64](margin, margin), draw.Style{Order: orderText, Tint: white})

	bottom := float64(screen.Size().Height) - margin - s.font.LineHeight()
	s.font.Draw(screen, help, geom.TopLeft, geom.TranslationMatrix[float64](margin, bottom), draw.Style{Order: orderText, Tint: white})
}

// body is where an entity is, in units of the field, and is drawn between where it was and is: at
// is where the tick moved it, shown where it is drawn from.
type body struct {
	shown clock.Interpolated[geom.Point[float64]]
	at    geom.Point[float64]
}

// bodyAt returns the body at the point, drawn there from the start.
//
//engine:simulation
func bodyAt(at geom.Point[float64]) body {
	b := body{at: at}
	b.shown.Reset(at)

	return b
}

// moveTo moves the body to the point, and shows it there.
//
//engine:simulation
func (b *body) moveTo(at geom.Point[float64]) {
	b.at = at
	b.shown.Set(at)
}

// shownAt returns where the body is drawn at the alpha.
func (b *body) shownAt(alpha float64) geom.Point[float64] {
	return b.shown.At(alpha, geom.Point[float64].Lerp)
}

// motion is the velocity of an entity, in units of the field a tick.
type motion struct {
	velocity geom.Vector[float64]
}

// fuse is what makes an entity a rocket: the ticks before it bursts.
type fuse struct {
	ticks int
}

// spark is what makes an entity a spark: the ticks before it burns out, and its hue, an index of
// hues.
type spark struct {
	ticks int
	hue   uint8
}

// heavy is the tag of an entity gravity pulls down.
type heavy struct{}
