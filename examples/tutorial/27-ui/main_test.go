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

func TestTitle(t *testing.T) {
	t.Run("opens with the play button focused, greeting a stranger", func(t *testing.T) {
		_, title := start(t)

		assert.Equal[ui.Widget](t, title.root.Focused(), &title.play)
		assert.Equal(t, title.greeting.Text, "Welcome, stranger")
	})
	t.Run("plays on Enter, and returns to the title on Escape", func(t *testing.T) {
		g, title := start(t)

		g.Press(input.KeyEnter)
		assert.True(t, shows(g, title, "The game plays here: Escape returns to the title."))
		g.Press(input.KeyEscape)
		assert.True(t, shows(g, title, "My Game"))
		assert.Equal[ui.Widget](t, title.root.Focused(), &title.play)
	})
	t.Run("greets the player by the name the settings give", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.settings)
		settings := title.options
		g.Type("Ada")
		click(t, g, &settings.root, &settings.back)
		assert.Equal(t, title.greeting.Text, "Welcome, Ada")
	})
	t.Run("asks before quitting, and stays on no", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.quit)
		assert.Equal[ui.Widget](t, title.popup.root.Focused(), &title.popup.no)
		g.Press(input.KeyEnter)
		assert.True(t, shows(g, title, "My Game"))
		assert.False(t, shows(g, title, "Quit the game?"))
		assert.False(t, g.IsEnded())
	})
	t.Run("ends the game on yes", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.quit)
		click(t, g, &title.popup.root, &title.popup.yes)
		assert.True(t, g.IsEnded())
	})
	t.Run("is driven by a gamepad alone", func(t *testing.T) {
		g, title := start(t)

		g.PressGamepadButton(0, input.GamepadButtonDpadDown)
		assert.Equal[ui.Widget](t, title.root.Focused(), &title.settings)
		g.PressGamepadButton(0, input.GamepadButtonSouth)
		assert.True(t, shows(g, title, "Settings"))
		g.PressGamepadButton(0, input.GamepadButtonEast)
		assert.True(t, shows(g, title, "My Game"))
	})
	t.Run("allocates nothing to tick and draw the title", func(t *testing.T) {
		g, _ := start(t)

		g.Step(2)
		assert.Allocates(t, func() {
			g.Step(1)
		}, 0)
	})
}

func TestSettings(t *testing.T) {
	t.Run("sets the volume by its slider, in steps of two decibels", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.settings)
		settings := title.options
		settings.root.Focus(&settings.volume)
		g.Step(1)
		g.Press(input.KeyArrowLeft)
		assert.Equal(t, title.app.volume, -12.0)
		assert.Equal(t, settings.decibels.Text, "-12 dB")
	})
	t.Run("keeps its place whatever the volume", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.settings)
		settings := title.options
		settings.root.Focus(&settings.volume)
		g.Step(1)
		for range 5 {
			g.Press(input.KeyArrowRight)
		}
		loud, _ := settings.root.Bounds(&settings.volume)
		assert.Equal(t, settings.decibels.Text, "0 dB")
		for range 20 {
			g.Press(input.KeyArrowLeft)
		}
		quiet, _ := settings.root.Bounds(&settings.volume)
		assert.Equal(t, settings.decibels.Text, "-40 dB")
		assert.Equal(t, quiet, loud)
	})
	t.Run("turns the sound off, which disables the volume", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.settings)
		settings := title.options
		click(t, g, &settings.root, &settings.sound)
		assert.False(t, title.app.sound)
		assert.True(t, settings.volume.Disabled)
	})
	t.Run("plays a sound at the volume set", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.settings)
		settings := title.options
		bounds, _ := settings.root.Bounds(&settings.knock)
		g.Input.Cursor = bounds.Center()
		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		g.Step(1)
		assert.Length(t, g.Plays(), 1)
		assert.Equal(t, g.Plays()[0].Clip, title.app.knock)
	})
	t.Run("fills the display by its checkbox", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.settings)
		settings := title.options
		click(t, g, &settings.root, &settings.full)
		assert.True(t, title.app.window.IsFullscreen())
	})
	t.Run("leaves out the sound and the full screen on a driver that provides neither", func(t *testing.T) {
		g, title := startOn(t, false)

		click(t, g, &title.root, &title.settings)
		settings := title.options
		_, volume := settings.root.Bounds(&settings.volume)
		_, sound := settings.root.Bounds(&settings.sound)
		_, full := settings.root.Bounds(&settings.full)
		_, back := settings.root.Bounds(&settings.back)
		assert.False(t, volume)
		assert.False(t, sound)
		assert.False(t, full)
		assert.True(t, back)
	})
	t.Run("returns to the title by Escape, even from the name", func(t *testing.T) {
		g, title := start(t)

		click(t, g, &title.root, &title.settings)
		g.Press(input.KeyEscape)
		assert.True(t, shows(g, title, "My Game"))
	})
}

// start returns a game of the title, stepped to its first tick.
func start(t *testing.T) (*enginetest.Game, *title) {
	t.Helper()

	return startOn(t, true)
}

// startOn returns a game of the title on a driver that plays sound and fills the display, or does
// neither, stepped to its first tick.
func startOn(t *testing.T, audible bool) (*enginetest.Game, *title) {
	t.Helper()
	var opened *title
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		services.Features.Audio = audible
		services.Features.Fullscreen = audible
		first, err := setup(services)
		opened, _ = first.(*title)

		return first, err
	})
	g.Step(2)

	return g, opened
}

// shows reports whether the last frame of the game drew the text.
func shows(g *enginetest.Game, opened *title, text string) bool {
	return slices.Contains(slices.Collect(opened.app.theme.Label.Font.Texts(g.Annotations(), g.Commands())), text)
}

// click clicks the left mouse button on the middle of the widget of the root.
func click(t *testing.T, g *enginetest.Game, root *ui.Root, widget ui.Widget) {
	t.Helper()
	bounds, ok := root.Bounds(widget)
	assert.True(t, ok, "the widget is laid out: ")
	g.Click(input.MouseButtonLeft, bounds.Center())
	g.Step(1)
}
