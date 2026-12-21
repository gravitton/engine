package main

import (
	"testing"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestScene(t *testing.T) {
	t.Run("fills the shapes and strokes their outlines, each a closed contour", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		shapes := g.CommandsOfOrder(orderShape)
		assert.Length(t, shapes, 2)
		assert.Equal(t, shapes[0].Kind, draw.KindFill)
		assert.Equal(t, g.Shape(shapes[1]).Stroke, draw.Stroke{Width: outlineWidth})
		assert.Length(t, contours(g.Shape(shapes[1]).Path), 6)
		assert.Equal(t, contours(g.Shape(shapes[1]).Path)[0], contour{points: 2 * points, closed: true})
		for _, c := range contours(g.Shape(shapes[1]).Path) {
			assert.True(t, c.closed)
		}
	})
	t.Run("turns every shape but the circle, a quarter turn every two seconds", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		before := polygons(g.Shape(g.CommandsOfOrder(orderShape)[0]).Path)

		g.Step(2 * clock.TickRate)
		after := polygons(g.Shape(g.CommandsOfOrder(orderShape)[0]).Path)
		for i := range before {
			if i == 2 {
				assert.Equal(t, after[i], before[i])
				continue
			}
			assert.NotEqual(t, after[i], before[i])
		}
		geomtest.AssertPoint(t, after[0][0], geom.Pt(-270.0+outerRadius, shapesY))
	})
	t.Run("strokes the track wide, over its pieces, and thin over itself", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		track := g.CommandsOfOrder(orderTrack)
		assert.Length(t, track, 1)
		assert.Equal(t, g.Shape(track[0]).Stroke, draw.Stroke{Width: trackWidth})
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderGuide)[0]).Stroke, draw.Stroke{Width: guideWidth, Join: draw.JoinBevel})
		drawn := g.Shape(track[0])
		for c := range drawn.Path.Contours() {
			line := c.AppendPolyline(nil, 0.25)
			assert.Equal(t, line[0], geom.Pt(-280.0, 130.0))
			assert.Equal(t, line[len(line)-1], geom.Pt(280.0, 130.0))
		}
		assert.Length(t, contours(g.Shape(track[0]).Path), 1)
		assert.False(t, contours(g.Shape(track[0]).Path)[0].closed)
	})
	t.Run("draws no line before a click", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		assert.Length(t, g.CommandsOfOrder(orderLine), 0)
	})
	t.Run("strokes a line through the points clicked to the point of the world under the cursor", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(100.0, 180.0))
		g.Click(input.MouseButtonLeft, geom.Pt(200.0, 100.0))
		g.Input.Cursor = geom.Pt(400.0, 120.0)

		g.Step(1)
		line := g.CommandsOfOrder(orderLine)
		assert.Length(t, line, 1)
		assert.Equal(t, g.Shape(line[0]).Stroke, draw.Stroke{Width: lineWidth})
		drawn := g.Shape(line[0])
		for c := range drawn.Path.Contours() {
			assert.Equal(t, c.AppendPolyline(nil, 0), []geom.Point[float64]{geom.Pt(-220.0, 0.0), geom.Pt(-120.0, -80.0), geom.Pt(80.0, -60.0)})
		}
	})
	t.Run("takes the last point clicked back with Backspace", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(100.0, 180.0))
		g.Click(input.MouseButtonLeft, geom.Pt(200.0, 100.0))

		g.Press(input.KeyBackspace)
		assert.Equal(t, contours(g.Shape(g.CommandsOfOrder(orderLine)[0]).Path), []contour{{points: 2}})

		g.Press(input.KeyBackspace)
		assert.Length(t, g.CommandsOfOrder(orderLine), 0)

		g.Press(input.KeyBackspace)
		assert.Length(t, g.CommandsOfOrder(orderLine), 0)
	})
	t.Run("pans with the right mouse button dragged", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Drag(input.MouseButtonRight, geom.Pt(300.0, 200.0), geom.Pt(340.0, 225.0))
		assert.Equal(t, g.CommandsOfOrder(orderShape)[0].Transform.Translation(), geom.Vec[float32](360, 205))
	})
	t.Run("zooms about the cursor with the wheel", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Scroll(1, geom.Pt(400.0, 120.0))
		assert.EqualDelta(t, g.CommandsOfOrder(orderShape)[0].Transform.MaxScale(), zoomStep, 1e-6)
	})
	t.Run("switches the join of every stroke with J, through every join", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(100.0, 180.0))

		g.Press(input.KeyJ)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderShape)[1]).Stroke.Join, draw.JoinBevel)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderTrack)[0]).Stroke.Join, draw.JoinBevel)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderLine)[0]).Stroke.Join, draw.JoinBevel)

		g.Press(input.KeyJ)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderTrack)[0]).Stroke.Join, draw.JoinRound)

		g.Press(input.KeyJ)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderTrack)[0]).Stroke.Join, draw.JoinMiter)
	})
	t.Run("switches the cap of the track and the line with C, through every cap", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(100.0, 180.0))

		g.Press(input.KeyC)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderTrack)[0]).Stroke.Cap, draw.CapSquare)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderLine)[0]).Stroke.Cap, draw.CapSquare)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderGuide)[0]).Stroke.Cap, draw.CapButt)

		g.Press(input.KeyC)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderTrack)[0]).Stroke.Cap, draw.CapRound)

		g.Press(input.KeyC)
		assert.Equal(t, g.Shape(g.CommandsOfOrder(orderTrack)[0]).Stroke.Cap, draw.CapButt)
	})
	t.Run("allocates nothing in a frame once it has drawn one, a line included", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(100.0, 180.0))
		g.Step(1)

		assert.Allocates(t, func() {
			g.Step(1)
		}, 0)
	})
}

type contour struct {
	points int
	closed bool
}

func contours(path draw.Path) []contour {
	var result []contour
	for c := range path.Contours() {
		result = append(result, contour{points: len(c.AppendPolygon(nil, 0.25)), closed: c.IsClosed()})
	}

	return result
}

func polygons(path draw.Path) [][]geom.Point[float64] {
	var result [][]geom.Point[float64]
	for c := range path.Contours() {
		result = append(result, c.AppendPolygon(nil, 0.25))
	}

	return result
}
