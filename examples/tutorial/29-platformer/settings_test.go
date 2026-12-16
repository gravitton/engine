package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestSettings(t *testing.T) {
	t.Run("sets the volume of the music by its slider, in steps of two decibels", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.settings)
		s := opened.game.settings
		s.root.Focus(&s.music.slider)
		g.Step(1)
		g.Press(input.KeyArrowLeft)
		assert.Equal(t, opened.game.profile.music, -14.0)
		assert.Equal(t, s.music.decibels.Text, "-14 dB")
		assert.Equal(t, opened.game.profile.effects, -6.0)
	})
	t.Run("sets the volume of the effects by its slider, in steps of two decibels", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.settings)
		s := opened.game.settings
		s.root.Focus(&s.effects.slider)
		g.Step(1)
		g.Press(input.KeyArrowRight)
		assert.Equal(t, opened.game.profile.effects, -4.0)
		assert.Equal(t, s.effects.decibels.Text, "-4 dB")
		assert.Equal(t, opened.game.profile.music, -12.0)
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
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.settings)
		s := opened.game.settings
		click(t, g, &s.root, &s.sound)
		click(t, g, &s.root, &s.back)
		closeGame(g)
		kept := newProfile()
		assert.NoError(t, kept.load(opened.game.profileFile))
		assert.False(t, kept.sound)
	})
}
