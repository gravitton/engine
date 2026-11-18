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
