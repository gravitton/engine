package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestScene(t *testing.T) {
	t.Run("fills the star and strokes its outline, closed", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		star := g.CommandsOfOrder(orderStar)
		assert.Length(t, star, 2)
		assert.Equal(t, star[0].Stroke, draw.Stroke{})
		assert.Equal(t, star[1].Stroke, draw.Stroke{Width: outlineWidth})
		assert.Equal(t, contours(star[1].Path), []contour{{points: 2 * points, closed: true}})
	})
	t.Run("bends the line at the cursor", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Input.Cursor = geom.Pt(300.0, 120.0)

		g.Step(1)
		line := g.CommandsOfOrder(orderLine)[0].Path
		for c := range line.Contours() {
			assert.Equal(t, c.AppendPolyline(nil, 0)[1], geom.Pt(300.0, 120.0))
		}
		assert.Equal(t, contours(line), []contour{{points: 3}})
	})
	t.Run("switches the join of every stroke with J", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Press(input.KeyJ)
		assert.Equal(t, g.CommandsOfOrder(orderStar)[1].Stroke.Join, draw.JoinBevel)
		assert.Equal(t, g.CommandsOfOrder(orderLine)[0].Stroke.Join, draw.JoinBevel)

		g.Press(input.KeyJ)
		assert.Equal(t, g.CommandsOfOrder(orderLine)[0].Stroke.Join, draw.JoinMiter)
	})
	t.Run("switches the cap of the line with C", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Press(input.KeyC)
		assert.Equal(t, g.CommandsOfOrder(orderLine)[0].Stroke.Cap, draw.CapSquare)

		g.Press(input.KeyC)
		assert.Equal(t, g.CommandsOfOrder(orderLine)[0].Stroke.Cap, draw.CapButt)
	})
	t.Run("allocates nothing in a frame once it has drawn one", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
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
		result = append(result, contour{points: len(c.AppendPolygon(nil, 0)), closed: c.IsClosed()})
	}

	return result
}
