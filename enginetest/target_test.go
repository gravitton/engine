package enginetest_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	geom "github.com/gravitton/geometry"
)

var _ engine.Target = (*enginetest.Target)(nil)

func TestTarget_Draw(t *testing.T) {
	var target enginetest.Target
	target.Draw(draw.UnitSprite(), geom.TranslationMatrix[float64](2, 3), draw.Style{Order: 1})

	assert.Equal(t, target.Commands, []draw.Command{{Sprite: draw.UnitSprite(), Transform: geom.TranslationMatrix[float32](2, 3), Style: draw.Style{Order: 1}}})
}

func TestTarget_Fill(t *testing.T) {
	var path draw.Path
	path.Box(geom.BoxFromSize(geom.Sz(2.0, 2)))
	var target enginetest.Target
	target.Draw(draw.UnitSprite(), geom.IdentityMatrix[float64](), draw.Style{})
	target.Fill(&path, geom.TranslationMatrix[float64](1, 1), draw.Style{})
	path.Reset()

	t.Run("records a fill at the place of its shape", func(t *testing.T) {
		assert.Equal(t, target.Commands[1], draw.Command{Kind: draw.KindFill, Transform: geom.TranslationMatrix[float32](1, 1)})
	})
	t.Run("keeps a copy of the path the caller changes", func(t *testing.T) {
		assert.False(t, target.Shapes[0].Path.IsEmpty())
	})
}

func TestTarget_Stroke(t *testing.T) {
	var path draw.Path
	path.Box(geom.BoxFromSize(geom.Sz(2.0, 2)))
	stroke := draw.Stroke{Width: 2}
	var target enginetest.Target
	target.Stroke(&path, stroke, geom.IdentityMatrix[float64](), draw.Style{})

	assert.Equal(t, target.Commands, []draw.Command{{Kind: draw.KindStroke, Transform: geom.IdentityMatrix[float32]()}})
	assert.Equal(t, target.Shapes[0].Stroke, stroke)
}

func TestTarget_Annotate(t *testing.T) {
	t.Run("annotates the last commands recorded", func(t *testing.T) {
		var target enginetest.Target
		target.Draw(draw.UnitSprite(), geom.IdentityMatrix[float64](), draw.Style{})
		target.Draw(draw.UnitSprite(), geom.IdentityMatrix[float64](), draw.Style{})
		target.Annotate("one", 1)

		assert.Equal(t, target.Annotations, []draw.Annotation{{Text: "one", First: 1, Count: 1}})
	})
	t.Run("keeps the count within the commands recorded", func(t *testing.T) {
		var target enginetest.Target
		target.Draw(draw.UnitSprite(), geom.IdentityMatrix[float64](), draw.Style{})
		target.Annotate("all", 5)
		target.Annotate("none", -1)

		assert.Equal(t, target.Annotations, []draw.Annotation{{Text: "all", First: 0, Count: 1}, {Text: "none", First: 1}})
	})
}

func TestTarget_Reset(t *testing.T) {
	var path draw.Path
	path.Box(geom.BoxFromSize(geom.Sz(2.0, 2)))
	var target enginetest.Target
	target.Fill(&path, geom.IdentityMatrix[float64](), draw.Style{})
	target.Annotate("box", 1)

	target.Reset()
	assert.Empty(t, target.Commands)
	assert.Empty(t, target.Shapes)
	assert.Empty(t, target.Annotations)
}
