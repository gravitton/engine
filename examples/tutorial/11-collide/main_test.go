package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestScene(t *testing.T) {
	t.Run("moves the ball by its velocity a tick", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		before := ball(g).Center

		g.Step(1)
		geomtest.AssertPoint(t, ball(g).Center, before.Add(geom.Vec[float32](5, 3)))
	})
	t.Run("puts a box where it is clicked", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Click(input.MouseButtonLeft, geom.Pt(560.0, 300.0))
		boxes := boxes(g)
		assert.Length(t, boxes, 4)
		geomtest.AssertPoint(t, boxes[3].Center(), geom.Pt[float32](560, 300))
	})
	t.Run("turns the ball back from a box in its way", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(160.0, 110.0))
		g.Step(5)
		before := ball(g).Center

		g.Step(1)
		assert.Less(t, ball(g).Center.X, before.X)
	})
	t.Run("keeps the ball on the screen and out of every box", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		screen := geom.BoxFromSize(geom.Sz[float32](640, 360))

		for range 3600 {
			g.Step(1)
			ball := ball(g)
			assert.True(t, screen.ContainsCircle(ball))
			for _, box := range boxes(g) {
				contact, _ := ball.CollideBox(box)
				assert.EqualDelta(t, contact.Depth, 0, 1e-4)
			}
		}
	})
}

func TestScene_Tick(t *testing.T) {
	s := &scene{velocity: geom.Vec(5.0, 3.0), boxes: []geom.Box[float64]{geom.Bx(geom.Pt(230.0, 150.0), geom.Pt(410.0, 210.0))}}
	s.ball.Reset(geom.Circ(geom.Pt(225.0, 180.0), ballRadius))
	context := engine.Context{Screen: geom.Sz(640, 360)}

	assert.Allocates(t, func() {
		s.Tick(&context)
	}, 0)
}

func ball(g *enginetest.Game) geom.Circle[float32] {
	commands := g.Commands()
	command := commands[len(commands)-1]

	return geom.Circ(enginetest.Center(command), float32(command.Sprite.Region.Width())/2)
}

func boxes(g *enginetest.Game) []geom.Box[float32] {
	commands := g.Commands()
	boxes := make([]geom.Box[float32], 0, len(commands)-1)
	for _, command := range commands[:len(commands)-1] {
		boxes = append(boxes, bounds(command))
	}

	return boxes
}

func bounds(command draw.Command) geom.Box[float32] {
	size := command.Transform.Scaling()

	return geom.BoxFromSize(geom.Sz(size.X, size.Y)).MoveTo(enginetest.Center(command))
}
