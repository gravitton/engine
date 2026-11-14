package scenes_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/examples/scenes"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

// tick is the duration of a tick of the engine.
const tick = time.Second / 60

func TestSetup(t *testing.T) {
	reference := play(t, tick, 2*scene.SlideTicks)

	t.Run("starts with the title", func(t *testing.T) {
		first, err := scenes.Setup(engine.Services{})
		assert.NoError(t, err)

		_, isTitle := first.(*scene.Title)
		assert.True(t, isTitle)
	})
	for _, frame := range []time.Duration{tick / 2, 2 * tick, 3 * tick} {
		t.Run(fmt.Sprintf("draws the same at frames of %v", frame), func(t *testing.T) {
			assert.Equal(t, play(t, frame, int(2*scene.SlideTicks*tick/frame)), reference)
		})
	}
}

// play runs the game for the given number of frames of the given duration and returns the
// vertices of the last.
func play(t *testing.T, frame time.Duration, frames int) []driver.Vertex {
	t.Helper()
	d := headless.New()
	d.Input.Elapsed = frame
	d.Input.Window.Size = scenes.Config().Size
	e, err := engine.New(scenes.Setup)
	assert.NoError(t, err)

	assert.NoError(t, d.Step(e, frames))

	return d.Frame.Vertices
}

func TestConfig(t *testing.T) {
	assert.Equal(t, scenes.Config(), engine.Config{Title: "Scenes", Size: geom.Sz(640, 360)})
}
