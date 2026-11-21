package main

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestScene(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setup)

	g.Step(1)
	assert.Length(t, g.Commands(), 1)
	box := g.Commands()[0]
	t.Run("draws a solid sprite", func(t *testing.T) {
		assert.Equal(t, box.Sprite, draw.SolidSprite(geom.Sz(120, 80)))
	})
	t.Run("centers it on the screen", func(t *testing.T) {
		assert.Equal(t, enginetest.Center(box), geom.Pt[float32](320, 180))
	})
	t.Run("turns it an eighth of a turn", func(t *testing.T) {
		geomtest.AssertAngle(t, box.Transform.Angle(), math.Pi/4)
	})
}
