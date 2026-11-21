package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestTitle(t *testing.T) {
	newTitle := func(shared *game) engine.Scene {
		return &title{game: shared}
	}

	t.Run("names the game in its TrueType heading and asks to start", func(t *testing.T) {
		g, shared := start(t, seed, newTitle)

		g.Step(1)
		assert.Equal(t, texts(g, shared.heading), []string{"BREAKOUT"})
		assert.Equal(t, texts(g, shared.font), []string{"PRESS SPACE OR CLICK"})
	})
	t.Run("blinks the prompt", func(t *testing.T) {
		g, shared := start(t, seed, newTitle)

		g.Step(blinkTicks)
		assert.Empty(t, texts(g, shared.font))
		g.Step(blinkTicks)
		assert.Equal(t, texts(g, shared.font), []string{"PRESS SPACE OR CLICK"})
	})
	t.Run("shows how the last game ended", func(t *testing.T) {
		g, shared := start(t, seed, func(shared *game) engine.Scene {
			return &title{game: shared, result: "YOU WON - SCORE 1260"}
		})

		g.Step(1)
		assert.Contains(t, texts(g, shared.font), "YOU WON - SCORE 1260")
	})
	t.Run("turns the volume up on equals and down on minus, as far as the quietest", func(t *testing.T) {
		g, shared := start(t, seed, newTitle)

		g.Press(input.KeyEqual)
		assert.Equal(t, shared.volume, float32(volumeStep))
		for range 20 {
			g.Press(input.KeyMinus)
		}
		assert.Equal(t, shared.volume, float32(quietest))
	})
	for _, test := range []struct {
		name  string
		begin func(g *enginetest.Game)
	}{
		{"Space", func(g *enginetest.Game) {
			g.Press(input.KeySpace)
		}},
		{"Enter", func(g *enginetest.Game) {
			g.Press(input.KeyEnter)
		}},
		{"a click", func(g *enginetest.Game) {
			g.Click(input.MouseButtonLeft, geom.Pt(480.0, 270.0))
		}},
	} {
		t.Run("starts a game on "+test.name, func(t *testing.T) {
			g, shared := start(t, seed, newTitle)

			test.begin(g)
			assert.Equal(t, texts(g, shared.font), []string{"SCORE 0   LIVES 3   WAVE 1"})
		})
	}
}
