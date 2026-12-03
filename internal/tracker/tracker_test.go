package tracker_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/internal/tracker"
	geom "github.com/gravitton/geometry"
)

func TestTracker_Sample(t *testing.T) {
	t.Run("holds the keys held", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(keys(input.KeySpace), 1)

		assert.Equal(t, tracking.State().Keys.Held, input.SetOf(input.KeySpace))
	})
	t.Run("presses a key on the frame it goes down", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(keys(input.KeySpace), 1)

		assert.Equal(t, tracking.State().Keys.Pressed, input.SetOf(input.KeySpace))
	})
	t.Run("presses a held key once", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(keys(input.KeySpace), 1)
		tracking.Clear()
		tracking.Sample(keys(input.KeySpace), 1)

		assert.Equal(t, tracking.State().Keys, input.Buttons[input.Key]{Held: input.SetOf(input.KeySpace)})
	})
	t.Run("releases a key on the frame it goes up", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(keys(input.KeySpace), 1)
		tracking.Clear()
		tracking.Sample(keys(), 1)

		assert.Equal(t, tracking.State().Keys, input.Buttons[input.Key]{Released: input.SetOf(input.KeySpace)})
	})
	t.Run("adds up the presses of frames until they are cleared", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(keys(input.KeyA), 1)
		tracking.Sample(keys(input.KeyA, input.KeyB), 1)

		assert.Equal(t, tracking.State().Keys.Pressed, input.SetOf(input.KeyA, input.KeyB))
	})
	t.Run("presses and releases a key that goes down and up between two ticks", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(keys(input.KeyA), 1)
		tracking.Sample(keys(), 1)

		assert.Equal(t, tracking.State().Keys, input.Buttons[input.Key]{
			Pressed:  input.SetOf(input.KeyA),
			Released: input.SetOf(input.KeyA),
		})
	})
	t.Run("presses and releases the mouse buttons apart from the keys", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{MouseButtons: input.SetOf(input.MouseButtonLeft)}, 1)
		pressed := tracking.State()
		tracking.Clear()
		tracking.Sample(&driver.Input{}, 1)

		assert.Equal(t, pressed.Mouse.Buttons, input.Buttons[input.MouseButton]{
			Held:    input.SetOf(input.MouseButtonLeft),
			Pressed: input.SetOf(input.MouseButtonLeft),
		})
		assert.Equal(t, pressed.Keys, input.Buttons[input.Key]{})
		assert.Equal(t, tracking.State().Mouse.Buttons, input.Buttons[input.MouseButton]{
			Released: input.SetOf(input.MouseButtonLeft),
		})
	})
	t.Run("puts the cursor where the last frame has it", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Cursor: geom.Pt(10.0, 20.0)}, 1)
		tracking.Sample(&driver.Input{Cursor: geom.Pt(30.5, 40.0)}, 1)

		assert.Equal(t, tracking.State().Mouse.Cursor, geom.Pt(30.5, 40.0))
	})
	t.Run("presses where the frame before had the cursor, the frame seeing the press with the moves after it", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Cursor: geom.Pt(10.0, 20.0)}, 1)
		tracking.Sample(&driver.Input{MouseButtons: input.SetOf(input.MouseButtonLeft), Cursor: geom.Pt(30.0, 40.0)}, 1)

		assert.Equal(t, tracking.State().Mouse.PressedAt, geom.Pt(10.0, 20.0))
	})
	t.Run("presses where the first frame has the cursor", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{MouseButtons: input.SetOf(input.MouseButtonLeft), Cursor: geom.Pt(10.0, 20.0)}, 2)

		assert.Equal(t, tracking.State().Mouse.PressedAt, geom.Pt(5.0, 10.0))
	})
	t.Run("keeps where the first press since the tick before went down", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Cursor: geom.Pt(10.0, 20.0)}, 1)
		tracking.Sample(&driver.Input{MouseButtons: input.SetOf(input.MouseButtonLeft), Cursor: geom.Pt(30.0, 40.0)}, 1)
		tracking.Sample(&driver.Input{MouseButtons: input.SetOf(input.MouseButtonLeft, input.MouseButtonRight), Cursor: geom.Pt(50.0, 60.0)}, 1)

		assert.Equal(t, tracking.State().Mouse.PressedAt, geom.Pt(10.0, 20.0))
	})
	t.Run("presses nowhere while no mouse button is pressed", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{MouseButtons: input.SetOf(input.MouseButtonLeft), Cursor: geom.Pt(10.0, 20.0)}, 1)
		tracking.Clear()
		tracking.Sample(&driver.Input{MouseButtons: input.SetOf(input.MouseButtonLeft), Cursor: geom.Pt(30.0, 40.0)}, 1)

		assert.Equal(t, tracking.State().Mouse.PressedAt, geom.Point[float64]{})
	})
	t.Run("puts the cursor in points of the scale, and moves it by them", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Cursor: geom.Pt(10.0, 20.0)}, 2)
		tracking.Sample(&driver.Input{Cursor: geom.Pt(30.0, 40.0)}, 2)

		assert.Equal(t, tracking.State().Mouse.Cursor, geom.Pt(15.0, 20.0))
		assert.Equal(t, tracking.State().Mouse.Delta, geom.Vec(10.0, 10.0))
	})
	t.Run("moves the cursor nowhere on the first frame", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Cursor: geom.Pt(10.0, 20.0)}, 1)

		assert.Equal(t, tracking.State().Mouse.Delta, geom.Vector[float64]{})
	})
	t.Run("adds up the moves of the cursor of frames until they are cleared", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Cursor: geom.Pt(10.0, 20.0)}, 1)
		tracking.Sample(&driver.Input{Cursor: geom.Pt(30.5, 40.0)}, 1)
		tracking.Sample(&driver.Input{Cursor: geom.Pt(25.5, 45.0)}, 1)

		assert.Equal(t, tracking.State().Mouse.Delta, geom.Vec(15.5, 25.0))
	})
	t.Run("adds up the wheel of frames until it is cleared", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Wheel: geom.Vec(0.0, 1.0)}, 1)
		tracking.Sample(&driver.Input{Wheel: geom.Vec(0.5, -0.25)}, 1)

		assert.Equal(t, tracking.State().Mouse.Wheel, geom.Vec(0.5, 0.75))
	})
}

func TestTracker_State(t *testing.T) {
	var tracking tracker.Tracker

	assert.Equal(t, tracking.State(), input.State{})
}

func TestTracker_Clear(t *testing.T) {
	var tracking tracker.Tracker
	tracking.Sample(&driver.Input{
		Keys:         input.SetOf(input.KeyA),
		MouseButtons: input.SetOf(input.MouseButtonLeft),
		Cursor:       geom.Pt(10.0, 20.0),
		Wheel:        geom.Vec(0.0, 1.0),
	}, 1)
	tracking.Sample(&driver.Input{
		Keys:         input.SetOf(input.KeyA),
		MouseButtons: input.SetOf(input.MouseButtonLeft),
		Cursor:       geom.Pt(15.0, 20.0),
	}, 1)
	tracking.Clear()

	assert.Equal(t, tracking.State(), input.State{
		Keys: input.Buttons[input.Key]{Held: input.SetOf(input.KeyA)},
		Mouse: input.Mouse{
			Buttons: input.Buttons[input.MouseButton]{Held: input.SetOf(input.MouseButtonLeft)},
			Cursor:  geom.Pt(15.0, 20.0),
		},
	})
}

// keys returns the input of a frame with the keys held alone.
func keys(held ...input.Key) *driver.Input {
	return &driver.Input{Keys: input.SetOf(held...)}
}
