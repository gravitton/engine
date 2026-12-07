package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestKind_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.KindSprite.String(), "Sprite")
		assert.Equal(t, draw.KindFill.String(), "Fill")
		assert.Equal(t, draw.KindStroke.String(), "Stroke")
	})
	t.Run("out of range", func(t *testing.T) {
		assert.Equal(t, draw.Kind(7).String(), "Kind(7)")
	})
}
