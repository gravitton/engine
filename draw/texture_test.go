package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

func TestTexture_Sprite(t *testing.T) {
	texture := draw.Texture{ID: 3, Size: geom.Sz(16, 8)}

	assert.Equal(t, texture.Sprite(), draw.Sprite{Texture: texture, Region: geom.BoxFromSize(geom.Sz(16, 8))})
}
