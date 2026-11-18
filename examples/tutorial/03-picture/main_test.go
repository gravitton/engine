package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	geom "github.com/gravitton/geometry"
)

func TestPictures(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setup)

	g.Step(1)
	whole, quarter := g.Commands()[0].Sprite, g.Commands()[1].Sprite
	t.Run("draws the whole crate from its texture", func(t *testing.T) {
		assert.Equal(t, whole, whole.Texture.Sprite())
		assert.Equal(t, whole.Texture.Size, geom.Sz(16, 16))
	})
	t.Run("draws a quarter of the same texture", func(t *testing.T) {
		assert.Equal(t, quarter.Texture, whole.Texture)
		assert.Equal(t, quarter.Region, geom.BoxFromSize(geom.Sz(8, 8)))
	})
}
