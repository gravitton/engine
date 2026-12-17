package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

func TestSolidSprite(t *testing.T) {
	assert.Equal(t, draw.SolidSprite(geom.Sz(4, 5)).Region, geom.BoxFromSize(geom.Sz(4, 5)))
}

func TestUnitSprite(t *testing.T) {
	assert.Equal(t, draw.UnitSprite(), draw.Sprite{Region: geom.BoxFromSize(geom.SzU(1))})
}

func TestSprite_Anchored(t *testing.T) {
	sprite := draw.SolidSprite(geom.Sz(4, 6))
	for _, test := range []struct {
		name   string
		anchor geom.Direction
		origin geom.Point[float64]
	}{
		{"center", geom.DirectionNone, geom.Pt(0.0, 0.0)},
		{"bottom edge", geom.Bottom, geom.Pt(0.0, 3.0)},
		{"top left corner", geom.TopLeft, geom.Pt(-2.0, -3.0)},
		{"bottom right corner", geom.BottomRight, geom.Pt(2.0, 3.0)},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, sprite.Anchored(test.anchor), draw.Sprite{Region: sprite.Region, Origin: test.origin})
		})
	}
	t.Run("keeps the texture and the region", func(t *testing.T) {
		sheet := draw.Sheet{Texture: draw.Texture{ID: 3}, Cell: geom.Sz(8, 8)}
		anchored := sheet.Sprite(1, 2).Anchored(geom.Top)
		assert.Equal(t, anchored.Texture, sheet.Texture)
		assert.Equal(t, anchored.Region, sheet.Sprite(1, 2).Region)
	})
}
