package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestSettings(t *testing.T) {
	t.Run("sets the volume of the music by its slider, in steps of a tenth", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.settings)
		s := opened.game.settings
		s.root.Focus(&s.music.slider)
		g.Step(1)
		g.Press(input.KeyArrowLeft)
		assert.EqualDelta(t, opened.game.profile.music, 0.4, 1e-9)
		assert.Equal(t, s.music.share.Text, "40%")
		assert.Equal(t, opened.game.profile.effects, 0.7)
	})
	t.Run("sets the volume of the effects by its slider, in steps of a tenth", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.settings)
		s := opened.game.settings
		s.root.Focus(&s.effects.slider)
		g.Step(1)
		g.Press(input.KeyArrowRight)
		assert.EqualDelta(t, opened.game.profile.effects, 0.8, 1e-9)
		assert.Equal(t, s.effects.share.Text, "80%")
		assert.Equal(t, opened.game.profile.music, 0.5)
	})
	t.Run("turns the sound off, which disables the volumes", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.settings)
		s := opened.game.settings
		click(t, g, &s.root, &s.sound)
		assert.False(t, opened.game.profile.sound)
		assert.True(t, s.music.slider.Disabled)
		assert.True(t, s.effects.slider.Disabled)
	})
	t.Run("fills the display by its checkbox", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.settings)
		s := opened.game.settings
		click(t, g, &s.root, &s.full)
		assert.True(t, opened.game.window.IsFullscreen())
	})
	t.Run("keeps the settings in the profile as they are left", func(t *testing.T) {
		directory := t.TempDir()
		g, opened := titledIn(t, directory)

		click(t, g, &opened.root, &opened.settings)
		s := opened.game.settings
		click(t, g, &s.root, &s.sound)
		click(t, g, &s.root, &s.back)
		closeGame(g)
		assert.False(t, profileIn(t, directory).sound)
	})
}
