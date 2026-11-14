package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

func TestSolid(t *testing.T) {
	assert.Equal(t, draw.Solid(geom.Sz(4, 5)).Region, geom.BoxFromSize(geom.Sz(4, 5)))
}
