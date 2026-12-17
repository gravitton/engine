package main

import (
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
)

func TestTitle(t *testing.T) {
	t.Run("offers a new game with no level cleared, focused", func(t *testing.T) {
		_, opened := titled(t)

		_, listed := opened.root.Bounds(&opened.proceed)
		assert.False(t, listed)
		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.start)
	})
	t.Run("continues from the level after those cleared, focused", func(t *testing.T) {
		g, opened := titledIn(t, keeping(t, profileOf(profileVersion, 1, -12, -6, true)))

		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.proceed)
		assert.Equal(t, opened.proceed.Text, "Continue from cave 2")
		g.Press(input.KeyEnter)
		g.Step(1)
		assert.Equal(t, opened.game.play.status.number, 1)
		assert.True(t, shows(g, opened.game, "CAVE 2"))
	})
	t.Run("starts a new game from the first level", func(t *testing.T) {
		g, opened := titledIn(t, keeping(t, profileOf(profileVersion, 1, -12, -6, true)))

		click(t, g, &opened.root, &opened.start)
		g.Step(1)
		assert.Equal(t, opened.game.play.status.number, 0)
		assert.True(t, shows(g, opened.game, "CAVE 1"))
	})
	t.Run("opens the settings, and lists its buttons again once back", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.settings)
		assert.True(t, shows(g, opened.game, "Settings"))
		g.Press(input.KeyEscape)
		g.Step(1)
		assert.True(t, shows(g, opened.game, "PLATFORMER"))
		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.start)
	})
	t.Run("plays the tune of the title, and leaves it playing over the settings", func(t *testing.T) {
		g, opened := titled(t)
		tune := opened.game.tune

		click(t, g, &opened.root, &opened.settings)
		g.Press(input.KeyEscape)
		g.Step(1)
		assert.Equal(t, opened.game.tune.clip, opened.game.tunes.title.clip)
		assert.Equal(t, opened.game.tune, tune)
	})
	t.Run("plays the tune of the caves in place of its own as a game starts", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.start)
		g.Step(1)
		assert.Equal(t, opened.game.tune.clip, opened.game.tunes.cave.clip)
	})
	t.Run("ends the game on quit", func(t *testing.T) {
		g, opened := titled(t)

		click(t, g, &opened.root, &opened.quit)
		assert.True(t, g.IsEnded())
	})
	t.Run("is driven by a gamepad alone", func(t *testing.T) {
		g, opened := titled(t)

		g.PressGamepadButton(0, input.GamepadButtonDpadDown)
		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.settings)
		g.PressGamepadButton(0, input.GamepadButtonSouth)
		assert.True(t, shows(g, opened.game, "Settings"))
	})
	t.Run("draws in the font of the menus loaded again", func(t *testing.T) {
		files := watched()
		reloading := keptIn(t.TempDir())
		reloading.Files, reloading.HotReload = files, true
		g, opened := titledWith(t, reloading)
		replaced := opened.game.theme.Get(opened.game.assets)

		touch(files, "go-regular.ttf", files["go-regular.ttf"].Data)
		g.Input.Elapsed = time.Second / 2
		g.Step(1)

		assert.NotSame(t, opened.game.theme.Get(opened.game.assets), replaced)
		assert.True(t, shows(g, opened.game, "PLATFORMER"))
	})
}
