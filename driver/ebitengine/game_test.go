package ebitengine

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestGame_Result(t *testing.T) {
	t.Run("terminates for an ErrQuit", func(t *testing.T) {
		assert.ErrorIs(t, (&game{}).result(driver.ErrQuit), ebiten.Termination)
	})
	t.Run("terminates for a wrapped ErrQuit", func(t *testing.T) {
		assert.ErrorIs(t, (&game{}).result(errors.Newf("done: %w", driver.ErrQuit)), ebiten.Termination)
	})
	t.Run("returns any other error as it is", func(t *testing.T) {
		failure := errors.Sentinel("failure")

		assert.Same(t, (&game{}).result(failure), failure)
	})
}

func TestGame_Fill(t *testing.T) {
	t.Run("asks Ebitengine for the window each frame asks for other than the frame before", func(t *testing.T) {
		var asked []bool
		g := &game{setFullscreen: func(fullscreen bool) {
			asked = append(asked, fullscreen)
		}}

		for _, fullscreen := range []bool{false, true, true, false, false} {
			g.frame.Fullscreen = fullscreen
			g.fill()
		}
		assert.Equal(t, asked, []bool{true, false})
	})
}

func TestGame_Point(t *testing.T) {
	t.Run("hides or shows the cursor where a frame asks for other than the frame before", func(t *testing.T) {
		var asked []bool
		g := &game{setCursorHidden: func(hidden bool) {
			asked = append(asked, hidden)
		}}

		for _, hidden := range []bool{false, true, true, false, false} {
			g.frame.CursorHidden = hidden
			g.point()
		}
		assert.Equal(t, asked, []bool{true, false})
	})
}

func TestGame_Layout(t *testing.T) {
	g := unmonitored()

	assert.Equal(t, geom.Sz(g.Layout(641, 360)), geom.Sz(641, 360))
}

func TestGame_LayoutF(t *testing.T) {
	t.Run("makes the screen the outside size on no monitor", func(t *testing.T) {
		g := unmonitored()

		assert.Equal(t, geom.Sz(g.LayoutF(640, 360)), geom.Sz(640.0, 360.0))
		assert.Equal(t, g.input.Screen, geom.Sz(640, 360))
		assert.Equal(t, g.input.Scale, 1.0)
	})
	t.Run("rounds the screen of the input up", func(t *testing.T) {
		g := unmonitored()
		g.LayoutF(640.25, 359.5)

		assert.Equal(t, g.input.Screen, geom.Sz(641, 360))
	})
}

// unmonitored returns a game whose window is on no monitor.
func unmonitored() *game {
	return &game{monitor: func() *ebiten.MonitorType {
		return nil
	}}
}
