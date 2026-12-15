package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	geom "github.com/gravitton/geometry"
)

func TestScreenshots_Capture(t *testing.T) {
	t.Run("asks the frame it is asked in for the pixels of the screen, once", func(t *testing.T) {
		g, screenshots := startShooting(t)

		screenshots.Capture()
		g.step(1)
		assert.True(t, g.Frame.Capture)
		g.step(1)
		assert.False(t, g.Frame.Capture)
	})
	t.Run("asks nothing of a frame where no capture was asked", func(t *testing.T) {
		g, _ := startShooting(t)

		g.step(1)
		assert.False(t, g.Frame.Capture)
	})
}

func TestScreenshots_Last(t *testing.T) {
	t.Run("returns the pixels the driver gave from the next frame on", func(t *testing.T) {
		g, screenshots := startShooting(t)

		screenshots.Capture()
		g.step(1)
		_, ok := screenshots.Last()
		assert.False(t, ok)
		g.step(1)
		screenshot, ok := screenshots.Last()
		assert.True(t, ok)
		assert.Equal(t, screenshot.Size, g.Input.Screen)
		assert.Equal(t, screenshot.Pixels[:4], []byte{10, 20, 30, 255})
	})
	t.Run("keeps the last through the frames that capture none", func(t *testing.T) {
		g, screenshots := startShooting(t)

		screenshots.Capture()
		g.step(4)
		screenshot, ok := screenshots.Last()
		assert.True(t, ok)
		assert.Equal(t, screenshot.Pixels[:4], []byte{10, 20, 30, 255})
	})
	t.Run("returns false before any capture", func(t *testing.T) {
		g, screenshots := startShooting(t)

		g.step(2)
		_, ok := screenshots.Last()
		assert.False(t, ok)
	})
}

// startShooting returns a game of a scene clearing the screen to one color, and the screenshots of
// its services.
func startShooting(t *testing.T) (*game, *engine.Screenshots) {
	t.Helper()
	var screenshots *engine.Screenshots
	e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		screenshots = services.Screenshots

		return sceneFunc(func(screen *engine.Screen) {
			screen.Clear(draw.RGB(10, 20, 30))
		}), nil
	}, driver.Features{})
	assert.NoError(t, err)
	d := headless.New()
	d.Input.Screen = geom.Sz(4, 2)

	return &game{Driver: d, t: t, engine: e}, screenshots
}
