package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestPause(t *testing.T) {
	t.Run("goes back to the play on Escape or P", func(t *testing.T) {
		for _, key := range []input.Key{input.KeyEscape, input.KeyP} {
			g, _, p := playing(t, func(p *play) {
				fly(p, geom.Pt(149.0, 140.0), geom.Vec(0.0, -2.0))
			})
			g.Press(input.KeyEscape)
			at := p.ball.Current()

			g.Press(key)
			g.Step(1)
			assert.Less(t, p.ball.Current().Y, at.Y, key.String()+": ")
		}
	})
	t.Run("lowers the mix while it stands, and brings it back", func(t *testing.T) {
		g, shared, _ := playing(t, nil)

		g.Press(input.KeyEscape)
		assert.Equal(t, shared.lowered, float32(pauseLower))
		g.Press(input.KeyEscape)
		assert.Equal(t, shared.lowered, float32(0))
	})
	t.Run("ends the game on Q, the music stopped and the mix back", func(t *testing.T) {
		g, shared, p := playing(t, nil)
		g.Press(input.KeyEscape)

		g.Press(input.KeyQ)
		assert.Contains(t, texts(g, shared.font), "GAME ENDED - SCORE 0")
		assert.Equal(t, p.tune, 0)
		assert.Equal(t, shared.lowered, float32(0))
	})
}
