package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestPause(t *testing.T) {
	t.Run("resumes the play on Escape", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Press(input.KeyEscape)
		g.Press(input.KeyEscape)
		g.Step(1)
		assert.False(t, shows(g, p.game, "Paused"))
		x := heroOf(p).at.X
		g.Hold(input.KeyArrowRight, 10)
		assert.Greater(t, heroOf(p).at.X, x)
	})
	t.Run("resumes the play on its button", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Press(input.KeyEscape)
		g.Step(1)
		g.Press(input.KeyEnter)
		g.Step(1)
		assert.False(t, shows(g, p.game, "Paused"))
	})
	t.Run("opens the settings, and returns to the pause from them", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Press(input.KeyEscape)
		g.Step(1)
		g.Press(input.KeyArrowDown)
		g.Press(input.KeyEnter)
		g.Step(1)
		assert.True(t, shows(g, p.game, "Settings"))
		g.Press(input.KeyEscape)
		g.Step(1)
		assert.True(t, shows(g, p.game, "Paused"))
	})
	t.Run("leaves the run for the title, playing its tune", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Press(input.KeyEscape)
		g.Step(1)
		g.Press(input.KeyArrowDown)
		g.Press(input.KeyArrowDown)
		g.Press(input.KeyEnter)
		g.Step(1)
		assert.True(t, shows(g, p.game, "PLATFORMER"))
		assert.False(t, shows(g, p.game, "Paused"))
		assert.Equal(t, p.game.tune.clip, p.game.tunes.title.clip)
	})
}
