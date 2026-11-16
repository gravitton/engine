package raylib

import (
	"testing"

	"github.com/gravitton/assert"
)

func TestVertexLayout(t *testing.T) {
	t.Run("is two points of float32 and a color", func(t *testing.T) {
		assert.Equal(t, vertexStride, int32(20))
	})
	t.Run("holds the texel after the position", func(t *testing.T) {
		assert.Equal(t, vertexTexel, int32(8))
	})
	t.Run("holds the color after the texel", func(t *testing.T) {
		assert.Equal(t, vertexColor, int32(16))
	})
}
