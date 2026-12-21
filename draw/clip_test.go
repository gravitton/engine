package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

func TestClipTo(t *testing.T) {
	box, bounded := draw.ClipTo(geom.Bx(geom.Pt(1, 2), geom.Pt(3, 4))).Box()

	assert.Equal(t, box, geom.Bx(geom.Pt(1, 2), geom.Pt(3, 4)))
	assert.True(t, bounded)
}

func TestClip_Box(t *testing.T) {
	t.Run("returns false for the zero clip, the whole target", func(t *testing.T) {
		_, bounded := draw.Clip{}.Box()

		assert.False(t, bounded)
	})
	t.Run("returns the box of a clip of no area", func(t *testing.T) {
		box, bounded := draw.ClipTo(geom.Box[int]{}).Box()

		assert.Equal(t, box, geom.Box[int]{})
		assert.True(t, bounded)
	})
}

func TestClip_ClipBox(t *testing.T) {
	inside := geom.Bx(geom.Pt(2, 2), geom.Pt(6, 6))

	t.Run("returns the clip of the box for the whole target", func(t *testing.T) {
		assert.Equal(t, draw.Clip{}.ClipBox(inside), draw.ClipTo(inside))
	})
	t.Run("returns the clip of the box common to both", func(t *testing.T) {
		clip := draw.ClipTo(geom.Bx(geom.Pt(0, 0), geom.Pt(4, 4)))

		assert.Equal(t, clip.ClipBox(inside), draw.ClipTo(geom.Bx(geom.Pt(2, 2), geom.Pt(4, 4))))
	})
	t.Run("returns a clip of no area where the two share none", func(t *testing.T) {
		clip := draw.ClipTo(geom.Bx(geom.Pt(10, 10), geom.Pt(12, 12)))

		box, _ := clip.ClipBox(inside).Box()
		assert.False(t, box.Size().IsPositive())
	})
	t.Run("is the same whichever box narrows first", func(t *testing.T) {
		other := geom.Bx(geom.Pt(4, 0), geom.Pt(8, 4))

		assert.Equal(t, draw.ClipTo(inside).ClipBox(other), draw.ClipTo(other).ClipBox(inside))
	})
}
