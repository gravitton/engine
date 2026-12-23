package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
)

func TestWindow_SetFullscreen(t *testing.T) {
	t.Run("asks every frame from the next on for the window the game asked for", func(t *testing.T) {
		g, window := startWindowed(t)

		g.step(1)
		assert.False(t, g.Frame.Fullscreen)
		window.SetFullscreen(true)
		g.step(2)
		assert.True(t, g.Frame.Fullscreen)
		window.SetFullscreen(false)
		g.step(1)
		assert.False(t, g.Frame.Fullscreen)
	})
}

func TestWindow_IsFullscreen(t *testing.T) {
	t.Run("reports what the game asked for", func(t *testing.T) {
		var window engine.Window

		assert.False(t, window.IsFullscreen())
		window.SetFullscreen(true)
		assert.True(t, window.IsFullscreen())
	})
}

func TestWindow_SetCursorHidden(t *testing.T) {
	t.Run("asks every frame from the next on for the cursor the game asked for", func(t *testing.T) {
		g, window := startWindowed(t)

		g.step(1)
		assert.False(t, g.Frame.CursorHidden)
		window.SetCursorHidden(true)
		g.step(2)
		assert.True(t, g.Frame.CursorHidden)
		window.SetCursorHidden(false)
		g.step(1)
		assert.False(t, g.Frame.CursorHidden)
	})
}

func TestWindow_IsCursorHidden(t *testing.T) {
	t.Run("reports what the game asked for", func(t *testing.T) {
		var window engine.Window

		assert.False(t, window.IsCursorHidden())
		window.SetCursorHidden(true)
		assert.True(t, window.IsCursorHidden())
	})
}

// startWindowed returns a game of a scene drawing nothing, and the window of its services.
func startWindowed(t *testing.T) (*game, *engine.Window) {
	t.Helper()
	var window *engine.Window
	e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		window = services.Window

		return sceneFunc(func(*engine.Screen) {}), nil
	}, driver.Features{})
	assert.NoError(t, err)

	return &game{Driver: headless.New(), t: t, engine: e}, window
}
