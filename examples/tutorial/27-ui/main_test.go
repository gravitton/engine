package main

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
)

func TestMenu(t *testing.T) {
	t.Run("opens with the play button focused, at the middle difficulty", func(t *testing.T) {
		g, opened := start(t)

		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.play)
		assertShows(t, g, opened, "Difficulty: Normal")
	})
	t.Run("plays on Enter, and returns to the menu on Escape", func(t *testing.T) {
		g, opened := start(t)

		g.Press(input.KeyEnter)
		assertShows(t, g, opened, "Playing on Normal: Escape returns to the menu.")
		g.Press(input.KeyEscape)
		assertShows(t, g, opened, "My Game")
		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.play)
	})
	t.Run("steps the difficulty by its button, from the hardest to the easiest", func(t *testing.T) {
		g, opened := start(t)

		click(t, g, opened, &opened.difficulty)
		assertShows(t, g, opened, "Difficulty: Hard")
		click(t, g, opened, &opened.difficulty)
		assertShows(t, g, opened, "Difficulty: Easy")
	})
	t.Run("plays at the difficulty chosen, and keeps it on its return", func(t *testing.T) {
		g, opened := start(t)

		click(t, g, opened, &opened.difficulty)
		click(t, g, opened, &opened.play)
		assertShows(t, g, opened, "Playing on Hard: Escape returns to the menu.")
		g.Press(input.KeyEscape)
		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.play)
		assertShows(t, g, opened, "Difficulty: Hard")
	})
	t.Run("ends the game on quit", func(t *testing.T) {
		g, opened := start(t)

		click(t, g, opened, &opened.quit)
		assert.True(t, g.IsEnded())
	})
	t.Run("is driven by a gamepad alone", func(t *testing.T) {
		g, opened := start(t)

		g.PressGamepadButton(0, input.GamepadButtonDpadDown)
		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.difficulty)
		g.PressGamepadButton(0, input.GamepadButtonSouth)
		assertShows(t, g, opened, "Difficulty: Hard")
		g.PressGamepadButton(0, input.GamepadButtonDpadUp)
		g.PressGamepadButton(0, input.GamepadButtonSouth)
		assertShows(t, g, opened, "Playing on Hard: Escape returns to the menu.")
		g.PressGamepadButton(0, input.GamepadButtonEast)
		assertShows(t, g, opened, "My Game")
	})
	t.Run("allocates nothing to tick and draw the menu", func(t *testing.T) {
		g, _ := start(t)

		g.Step(2)
		assert.Allocates(t, func() {
			g.Step(1)
		}, 0)
	})
}

// assertShows asserts that the last frame of the game drew the text.
func assertShows(t *testing.T, g *enginetest.Game, opened *menu, text string) {
	t.Helper()
	texts := slices.Collect(opened.root.Theme.Label.Font.Texts(g.Annotations(), g.Commands()))
	assert.Contains(t, texts, text, "the last frame draws the text: ")
}

// click clicks the left mouse button on the middle of the widget of the menu.
func click(t *testing.T, g *enginetest.Game, opened *menu, widget ui.Widget) {
	t.Helper()
	bounds, ok := opened.root.Bounds(widget)
	assert.True(t, ok, "the widget is laid out: ")
	g.Click(input.MouseButtonLeft, bounds.Center())
	g.Step(1)
}

// start returns a game of the menu, stepped to its first tick.
func start(t *testing.T) (*enginetest.Game, *menu) {
	t.Helper()
	var opened *menu
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		first, err := setup(services)
		opened, _ = first.(*menu)

		return first, err
	})
	g.Step(2)

	return g, opened
}
