package ebitengine

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestRenderer_Blend(t *testing.T) {
	r := newRenderer()

	t.Run("the blends of the contract", func(t *testing.T) {
		assert.Equal(t, r.blend(draw.BlendOver), ebiten.BlendSourceOver)
		assert.Equal(t, r.blend(draw.BlendAdd), ebiten.BlendLighter)
		assert.Equal(t, r.blend(draw.BlendMultiply), blendMultiply)
	})
	t.Run("the zero blend, the source over, for one the contract does not name", func(t *testing.T) {
		assert.Equal(t, r.blend(draw.Blend(99)), ebiten.Blend{})
	})
}

func TestRenderer_Deliver(t *testing.T) {
	screenshot := driver.Screenshot{Size: geom.Sz(1, 1), Pixels: []byte{1, 2, 3, 4}}
	r := renderer{screenshot: screenshot}

	t.Run("returns the screenshot the last draw read", func(t *testing.T) {
		assert.Equal(t, r.deliver(), screenshot)
	})
	t.Run("returns none until the next draw reads one", func(t *testing.T) {
		assert.Equal(t, r.deliver(), driver.Screenshot{Pixels: []byte{}})
	})
}
