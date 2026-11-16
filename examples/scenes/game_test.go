package scenes_test

import (
	"fmt"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/examples/scenes"
	"github.com/gravitton/engine/examples/scenes/scene"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// tick is the duration of a tick of the engine.
const tick = time.Second / 60

// ticks is how long the game is played to compare its frames: the title, and the crate steered
// halfway across, a whole number of frames of every duration compared.
const ticks = scene.TitleTicks + scene.SlideTicks/2

func TestSetup(t *testing.T) {
	reference := play(t, tick, ticks)

	t.Run("starts with the title", func(t *testing.T) {
		var first engine.Scene
		_, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			var err error
			first, err = scenes.Setup()(services)

			return first, err
		})
		assert.NoError(t, err)

		_, isTitle := first.(*scene.Title)
		assert.True(t, isTitle)
	})
	t.Run("creates the texture of the crate in the first frame", func(t *testing.T) {
		e, err := engine.New(engine.Config{}, scenes.Setup())
		assert.NoError(t, err)
		d := headless.New()

		assert.NoError(t, d.Step(e, 1))
		assert.Equal(t, d.Frame.Creates, []driver.TextureCreate{{ID: 1, Size: geom.Sz(16, 16)}})
	})
	t.Run("returns the error of a missing picture", func(t *testing.T) {
		_, err := engine.New(engine.Config{}, scenes.SetupFrom(fstest.MapFS{}))

		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("returns the error of a picture that is no PNG", func(t *testing.T) {
		_, err := engine.New(engine.Config{}, scenes.SetupFrom(fstest.MapFS{"assets/crate.png": {Data: []byte("a crate, in words")}}))

		assert.ErrorContains(t, err, "png: invalid format")
	})
	t.Run("steers the crate with the arrow held", func(t *testing.T) {
		assert.EqualDelta(t, reference[0].Transform.C, 315.2, 1e-3)
	})
	for _, frame := range []time.Duration{tick / 2, 2 * tick, 3 * tick} {
		t.Run(fmt.Sprintf("draws the same at frames of %v", frame), func(t *testing.T) {
			assert.Equal(t, play(t, frame, int(ticks*tick/frame)), reference)
		})
	}
}

// play runs the game for the given number of frames of the given duration, the right arrow held
// throughout, and returns the sprites of the last.
func play(t *testing.T, frame time.Duration, frames int) []draw.Command {
	t.Helper()
	d := headless.New()
	d.Input.Elapsed = frame
	d.Input.Screen = scenes.Config().Size
	d.Input.Keys = input.SetOf(input.KeyArrowRight)
	recording := &engine.Recording{}
	e, err := engine.New(engine.Config{Recorder: recording}, scenes.Setup())
	assert.NoError(t, err)

	assert.NoError(t, d.Step(e, frames))

	return recording.Commands
}

func TestConfig(t *testing.T) {
	assert.Equal(t, scenes.Config(), engine.Config{Title: "Scenes", Size: geom.Sz(640, 360)})
}
