package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestTitle(t *testing.T) {
	t.Run("names the game and asks to start", func(t *testing.T) {
		g, opened := titled(t)

		assert.Equal(t, texts(g, opened.game.font), []string{"ASTEROIDS", "PRESS SPACE OR CLICK"})
	})
	t.Run("blinks the prompt", func(t *testing.T) {
		g, opened := titled(t)

		g.Step(titleBlink)
		assert.Equal(t, texts(g, opened.game.font), []string{"ASTEROIDS"})
	})
	t.Run("shows how the last game ended", func(t *testing.T) {
		g, opened := titled(t)
		opened.result = "SCORE 120 - WAVE 2"

		g.Step(1)
		assert.Contains(t, texts(g, opened.game.font), "SCORE 120 - WAVE 2")
	})
	t.Run("fades into the play on Space, Enter or a click", func(t *testing.T) {
		starts := []func(t *testing.T){
			func(t *testing.T) {
				g, opened := titled(t)
				g.Press(input.KeySpace)
				assertPlaying(t, g, opened)
			},
			func(t *testing.T) {
				g, opened := titled(t)
				g.Press(input.KeyEnter)
				assertPlaying(t, g, opened)
			},
			func(t *testing.T) {
				g, opened := titled(t)
				g.Click(input.MouseButtonLeft, g.Input.Cursor)
				assertPlaying(t, g, opened)
			},
		}
		for _, start := range starts {
			start(t)
		}
	})
	t.Run("quits on Escape", func(t *testing.T) {
		g, _ := titled(t)

		g.Press(input.KeyEscape)
		assert.True(t, g.IsEnded())
	})
}
