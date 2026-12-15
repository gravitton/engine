package raylib

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/errors"
)

func TestGame_Fill(t *testing.T) {
	t.Run("toggles the window each frame asks for other than the frame before", func(t *testing.T) {
		toggles := 0
		g := &game{toggleFullscreen: func() {
			toggles++
		}}

		for _, fullscreen := range []bool{false, true, true, false, false} {
			g.frame.Fullscreen = fullscreen
			g.fill()
		}
		assert.Equal(t, toggles, 2)
	})
}

func TestGame_Result(t *testing.T) {
	t.Run("ends with nil for an ErrQuit", func(t *testing.T) {
		assert.NoError(t, (&game{}).result(driver.ErrQuit))
	})
	t.Run("ends with nil for a wrapped ErrQuit", func(t *testing.T) {
		assert.NoError(t, (&game{}).result(errors.Newf("done: %w", driver.ErrQuit)))
	})
	t.Run("returns any other error as it is", func(t *testing.T) {
		failure := errors.Sentinel("failure")

		assert.Same(t, (&game{}).result(failure), failure)
	})
}
