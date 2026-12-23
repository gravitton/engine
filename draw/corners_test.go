package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

func TestCorners_Has(t *testing.T) {
	corners := []geom.Direction{geom.DirectionUpLeft, geom.DirectionUpRight, geom.DirectionDownRight, geom.DirectionDownLeft}

	t.Run("holds the corners named alone", func(t *testing.T) {
		for i, set := range []draw.Corners{{TopLeft: true}, {TopRight: true}, {BottomRight: true}, {BottomLeft: true}} {
			for j, corner := range corners {
				assert.Equal(t, set.Has(corner), i == j)
			}
		}
	})
	t.Run("holds every corner for the zero value", func(t *testing.T) {
		for _, corner := range corners {
			assert.True(t, draw.Corners{}.Has(corner))
		}
	})
	t.Run("holds no side", func(t *testing.T) {
		for _, side := range []geom.Direction{geom.DirectionUp, geom.DirectionRight, geom.DirectionDown, geom.DirectionLeft, geom.DirectionNone} {
			assert.False(t, draw.Corners{}.Has(side))
		}
	})
}
