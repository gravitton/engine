package main

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestNewScene(t *testing.T) {
	g, s := start(t)

	g.Step(1)
	t.Run("fills and outlines one shape of every kind, and outlines the field", func(t *testing.T) {
		field := g.CommandsOfOrder(orderField)
		assert.Length(t, field, 3)
		filled := g.Shape(field[0])
		assert.Equal(t, field[0].Kind, draw.KindFill)
		assert.Length(t, slices.Collect(filled.Path.Contours()), len(newField()))
		assert.Equal(t, field[1].Kind, draw.KindStroke)
		assert.Equal(t, g.Shape(field[1]).Stroke, draw.Stroke{Width: outlineWidth, Join: draw.JoinRound})
	})
	t.Run("draws the legend below the field, naming every call", func(t *testing.T) {
		assert.Equal(t, slices.Collect(s.font.Texts(g.Annotations(), g.Commands())), []string{legend})
	})
}

func TestScene_Tick(t *testing.T) {
	t.Run("pans with the right mouse button dragged", func(t *testing.T) {
		g, _ := start(t)

		g.Drag(input.MouseButtonRight, geom.Pt(300.0, 200.0), geom.Pt(340.0, 225.0))
		assert.Equal(t, g.CommandsOfOrder(orderField)[0].Transform.Translation(), geom.Vec[float32](520, 295))
	})
	t.Run("zooms about the cursor with the wheel", func(t *testing.T) {
		g, _ := start(t)

		g.Scroll(1, geom.Pt(300.0, 200.0))
		assert.EqualDelta(t, g.CommandsOfOrder(orderField)[0].Transform.MaxScale(), zoomStep, 1e-6)
	})
	t.Run("drags the diamond with the left mouse button, filled where it overlaps a polygon", func(t *testing.T) {
		g, s := start(t)
		g.Step(1)
		assert.Empty(t, g.CommandsOfOrder(orderClip))

		g.Drag(input.MouseButtonLeft, screenAt(newProbe().center), screenAt(geom.Pt(-230.0, -120.0)))
		geomtest.AssertPoint(t, s.probe.center, geom.Pt(-230.0, -120.0))
		clip := g.Shape(g.CommandsOfOrder(orderClip)[0])
		assert.Length(t, slices.Collect(clip.Path.Contours()), 1)
	})
	t.Run("outlines the diamond tinted where it overlaps a shape", func(t *testing.T) {
		g, s := start(t)
		g.Step(1)
		assert.Equal(t, outlineOf(g).Style.Tint, probeEdge)

		g.Drag(input.MouseButtonLeft, screenAt(newProbe().center), screenAt(geom.Pt(230.0, 95.0)))
		assert.Equal(t, outlineOf(g).Style.Tint, touched)
		geomtest.AssertPoint(t, s.probe.center, geom.Pt(230.0, 95.0))
	})
	t.Run("fires the pellet from the source toward the cursor with Space", func(t *testing.T) {
		g, s := start(t)
		g.Input.Cursor = screenAt(source.AddXY(100, 0))

		g.Press(input.KeySpace)
		assert.True(t, s.pellet.fired)
		assert.Equal(t, s.pellet.velocity, geom.Vec(pelletSpeed, 0.0))
	})
}

func TestScene_Draw(t *testing.T) {
	t.Run("tints a ball touching a shape and draws the normal of the contact", func(t *testing.T) {
		g, s := start(t)
		s.field, s.balls = field{geom.Bx(geom.Pt(0.0, -50.0), geom.Pt(20.0, 50.0))}, []ball{newBall(geom.Pt(-12.0, 0.0), 10, geom.Vec(4.0, 0.0))}

		g.Step(1)
		assert.True(t, slices.ContainsFunc(g.CommandsOfOrder(orderMoving), func(command draw.Command) bool {
			return command.Style.Tint == touched && command.Kind == draw.KindFill
		}))
		assert.True(t, slices.ContainsFunc(g.CommandsOfOrder(orderRay), func(command draw.Command) bool {
			return command.Style.Tint == normalTint
		}))
	})
	t.Run("tints the pellet once it has stopped", func(t *testing.T) {
		g, s := start(t)
		s.field, s.balls = field{geom.Seg(geom.Pt(-400.0, -100.0), geom.Pt(-400.0, 100.0))}, nil
		g.Input.Cursor = screenAt(source.AddXY(100, 0))

		g.Press(input.KeySpace)
		g.Step(1)
		assert.False(t, s.pellet.flying)
		assert.True(t, slices.ContainsFunc(g.CommandsOfOrder(orderMoving), func(command draw.Command) bool {
			return command.Style.Tint == touched
		}))
	})
}

func TestScene_drawRay(t *testing.T) {
	t.Run("ends at the edge of the field where it reaches nothing", func(t *testing.T) {
		g, s := start(t)
		s.field, s.balls = nil, nil
		g.Input.Cursor = screenAt(source.AddXY(100, 0))

		g.Step(1)
		assert.Equal(t, s.line, []geom.Point[float64]{source, geom.Pt(bounds.Max.X, source.Y)})
	})
	t.Run("reflects where it hits, with the normal there", func(t *testing.T) {
		g, s := start(t)
		s.field, s.balls = field{geom.Bx(geom.Pt(0.0, -100.0), geom.Pt(20.0, 100.0))}, nil
		g.Input.Cursor = screenAt(source.AddXY(100, 0))

		g.Step(1)
		assert.Equal(t, s.line, []geom.Point[float64]{source, geom.Pt(0.0, source.Y), source})
		assert.Equal(t, s.hits[0].Normal, geom.Vec(-1.0, 0.0))
	})
	t.Run("reflects off a ball, with the normal there", func(t *testing.T) {
		g, s := start(t)
		s.field, s.balls = nil, []ball{newBall(geom.Pt(0.0, source.Y), 10, geom.Vector[float64]{})}
		g.Input.Cursor = screenAt(source.AddXY(100, 0))

		g.Step(1)
		geomtest.AssertPoint(t, s.hits[0].Point, geom.Pt(-10.0, source.Y))
		geomtest.AssertVector(t, s.hits[0].Normal, geom.Vec(-1.0, 0.0))
	})
	t.Run("reflects no more than bounces times", func(t *testing.T) {
		g, s := start(t)
		floor, ceiling := geom.Bx(geom.Pt(-460.0, 0.0), geom.Pt(460.0, 10.0)), geom.Bx(geom.Pt(-460.0, -80.0), geom.Pt(460.0, -70.0))
		s.field, s.balls = field{floor, ceiling}, nil
		g.Input.Cursor = screenAt(source.AddXY(10, 10))

		g.Step(1)
		assert.Length(t, s.hits, bounces)
		assert.Length(t, s.line, bounces+2)
	})
	t.Run("ends where it reaches a shape after the last reflection, never passing through it", func(t *testing.T) {
		g, s := start(t)
		floor, ceiling := geom.Bx(geom.Pt(-460.0, 0.0), geom.Pt(460.0, 10.0)), geom.Bx(geom.Pt(-460.0, -80.0), geom.Pt(460.0, -70.0))
		s.field, s.balls = field{floor, ceiling}, nil
		g.Input.Cursor = screenAt(source.AddXY(10, 10))

		g.Step(1)
		assert.EqualDelta(t, s.line[len(s.line)-1].Y, floor.Min.Y, 1e-9)
	})
	t.Run("reflects across the notch of a polygon, reaching it again", func(t *testing.T) {
		g, s := start(t)
		notch := geom.Pol([]geom.Point[float64]{
			geom.Pt(0.0, 100.0), geom.Pt(100.0, 100.0), geom.Pt(100.0, 0.0), geom.Pt(70.0, 0.0),
			geom.Pt(70.0, 70.0), geom.Pt(30.0, 70.0), geom.Pt(30.0, 0.0), geom.Pt(0.0, 0.0),
		})
		s.field, s.balls = field{notch}, nil
		g.Input.Cursor = screenAt(geom.Pt(30.0, -0.5))

		g.Step(1)
		assert.GreaterOrEqual(t, len(s.hits), 2)
		assert.EqualDelta(t, s.hits[0].Point.X, 70, 1e-9)
		assert.EqualDelta(t, s.hits[1].Point.X, 30, 1e-9)
	})
}

func TestBall_offsetAt(t *testing.T) {
	b := newBall(geom.Pt(0.0, 0.0), 10, geom.Vec(4.0, 0.0))
	b.advance()
	b.shown.Set(b.at)

	t.Run("is the way back to where the ball was at the tick before", func(t *testing.T) {
		assert.Equal(t, b.offsetAt(0), geom.Vec(-4.0, 0.0))
	})
	t.Run("is none at the tick", func(t *testing.T) {
		assert.Equal(t, b.offsetAt(1), geom.Vector[float64]{})
	})
}

func TestScene_moveBalls(t *testing.T) {
	t.Run("bounces a ball off a shape it reaches, moved out of it", func(t *testing.T) {
		s := newScene(text.Font{})
		wall := geom.Bx(geom.Pt(0.0, -50.0), geom.Pt(20.0, 50.0))
		s.field, s.balls = field{wall}, []ball{newBall(geom.Pt(-12.0, 0.0), 10, geom.Vec(4.0, 0.0))}

		s.moveBalls()
		assert.Less(t, s.balls[0].velocity.X, 0.0)
		assert.Equal(t, s.balls[0].tinted, tintTicks)
		assert.EqualDelta(t, geom.Distance[float64](s.balls[0].circle(), wall), 0, 1e-9)
		assert.Length(t, s.touches, 1)
	})
	t.Run("keeps a ball tinted for a while after it touched something", func(t *testing.T) {
		s := newScene(text.Font{})
		s.field, s.balls = field{geom.Bx(geom.Pt(0.0, -50.0), geom.Pt(20.0, 50.0))}, []ball{newBall(geom.Pt(-12.0, 0.0), 10, geom.Vec(4.0, 0.0))}
		s.moveBalls()
		s.field = nil

		for range tintTicks - 1 {
			s.moveBalls()
		}
		assert.Greater(t, s.balls[0].tinted, 0)
		s.moveBalls()
		assert.Equal(t, s.balls[0].tinted, 0)
	})
	t.Run("parts two balls and swaps what they close by", func(t *testing.T) {
		s := newScene(text.Font{})
		s.field, s.balls = nil, []ball{newBall(geom.Pt(0.0, 0.0), 10, geom.Vec(2.0, 0.0)), newBall(geom.Pt(21.0, 0.0), 10, geom.Vec(-2.0, 0.0))}

		s.moveBalls()
		assert.Equal(t, s.balls[0].velocity, geom.Vec(-2.0, 0.0))
		assert.Equal(t, s.balls[1].velocity, geom.Vec(2.0, 0.0))
		assert.Equal(t, s.balls[1].at.X-s.balls[0].at.X, 20.0)
	})
	t.Run("turns a ball back off the edge of the field", func(t *testing.T) {
		s := newScene(text.Font{})
		s.field, s.balls = nil, []ball{newBall(geom.Pt(bounds.Max.X-11, 0.0), 10, geom.Vec(4.0, 0.0))}

		s.moveBalls()
		assert.Equal(t, s.balls[0].velocity, geom.Vec(-4.0, 0.0))
		assert.Equal(t, s.balls[0].at.X, bounds.Max.X-10)

		s.balls = []ball{newBall(geom.Pt(0.0, bounds.Min.Y+11), 10, geom.Vec(0.0, -4.0))}
		s.moveBalls()
		assert.Equal(t, s.balls[0].velocity, geom.Vec(0.0, 4.0))
		assert.Equal(t, s.balls[0].at.Y, bounds.Min.Y+10)
	})
	t.Run("leaves balls apart and away from every shape untouched", func(t *testing.T) {
		s := newScene(text.Font{})
		s.field, s.balls = nil, []ball{newBall(geom.Pt(0.0, 0.0), 10, geom.Vec(1.0, 1.0))}

		s.moveBalls()
		assert.Equal(t, s.balls[0].at, geom.Pt(1.0, 1.0))
		assert.Equal(t, s.balls[0].tinted, 0)
		assert.Empty(t, s.touches)
	})
}

func TestScene_clipOf(t *testing.T) {
	s := newScene(text.Font{})
	shapes := newField()
	for _, row := range []struct {
		name   string
		shape  geom.Shape[float64]
		center geom.Point[float64]
	}{
		{"clips a box", shapes[0], geom.Pt(-280.0, -160.0)},
		{"clips a rectangle", shapes[1], geom.Pt(-55.0, -135.0)},
		{"clips a regular polygon", shapes[2], geom.Pt(40.0, -165.0)},
		{"clips a polygon", shapes[3], geom.Pt(235.0, -150.0)},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Greater(t, len(s.clipOf(diamondAt(row.center), row.shape)), 2)
		})
	}
	for _, row := range []struct {
		name   string
		shape  geom.Shape[float64]
		center geom.Point[float64]
	}{
		{"clips no circle", shapes[4], geom.Pt(-290.0, 85.0)},
		{"clips no capsule", shapes[5], geom.Pt(-120.0, 85.0)},
		{"clips no sector", shapes[6], geom.Pt(60.0, 90.0)},
		{"clips no ellipse", shapes[7], geom.Pt(230.0, 95.0)},
		{"clips no segment", shapes[8], geom.Pt(390.0, 30.0)},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Empty(t, s.clipOf(diamondAt(row.center), row.shape))
		})
	}
}

func TestPellet_fire(t *testing.T) {
	var p pellet
	p.fire(source.AddXY(100, 0))
	p.advance(nil)

	p.fire(source.AddXY(0, 100))
	assert.Equal(t, p.at, source)
	assert.Equal(t, p.velocity, geom.Vec(0.0, pelletSpeed))
	assert.True(t, p.flying)
}

func TestPellet_advance(t *testing.T) {
	t.Run("stops at a wall thinner than a tick of its flight, touching it", func(t *testing.T) {
		wall := geom.Seg(geom.Pt(-400.0, -100.0), geom.Pt(-400.0, 100.0))
		var p pellet
		p.fire(source.AddXY(100, 0))

		p.advance(field{wall})
		assert.False(t, p.flying)
		assert.True(t, p.fired)
		assert.EqualDelta(t, p.at.X, -400-pelletRadius, 1e-6)
	})
	t.Run("stays where it stopped", func(t *testing.T) {
		var p pellet
		p.fire(source.AddXY(100, 0))
		p.advance(field{geom.Seg(geom.Pt(-400.0, -100.0), geom.Pt(-400.0, 100.0))})
		stopped := p.at

		p.advance(nil)
		assert.Equal(t, p.at, stopped)
	})
	t.Run("is gone once it leaves the field", func(t *testing.T) {
		var p pellet
		p.fire(source.AddXY(-100, 0))

		p.advance(nil)
		assert.False(t, p.fired)
	})
	t.Run("flies on where it touches nothing", func(t *testing.T) {
		var p pellet
		p.fire(source.AddXY(100, 0))

		p.advance(nil)
		assert.Equal(t, p.at, source.AddXY(pelletSpeed, 0))
		assert.True(t, p.flying)
	})
}

func start(t *testing.T) (*enginetest.Game, *scene) {
	var s *scene
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		first, err := setup(services)
		s, _ = first.(*scene)

		return first, err
	})

	return g, s
}

// outlineOf returns the outline of the diamond the game drew last.
func outlineOf(g *enginetest.Game) draw.Command {
	moving := g.CommandsOfOrder(orderMoving)
	index := slices.IndexFunc(moving, func(command draw.Command) bool {
		return g.Shape(command).Stroke.Width == outlineWidth
	})

	return moving[index]
}

// diamondAt returns the polygon of the diamond with its center at the point.
func diamondAt(center geom.Point[float64]) geom.Polygon[float64] {
	return geom.RegPol(center, geom.Sz[float64](probeRadius, probeRadius), 4, 0, 0).Polygon()
}

// screenAt returns the point of the screen a point of the world lies at through the camera as it
// starts, the origin of the world in the middle of the screen.
func screenAt(point geom.Point[float64]) geom.Point[float64] {
	return point.AddXY(float64(config.Size.Width)/2, float64(config.Size.Height)/2)
}
