package tracker_test

import (
	"math"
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
	t.Run("presses a button of a gamepad on the frame it goes down, and holds it", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(pad(1, input.GamepadButtonSouth), 1)

		assert.Equal(t, tracking.State().Gamepads[1].Buttons, input.Buttons[input.GamepadButton]{
			Held:    input.SetOf(input.GamepadButtonSouth),
			Pressed: input.SetOf(input.GamepadButtonSouth),
		})
		assert.True(t, tracking.State().Gamepads[1].Connected)
		assert.False(t, tracking.State().Gamepads[0].Connected)
	})
	t.Run("releases a button of a gamepad on the frame it goes up", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(pad(0, input.GamepadButtonEast), 1)
		tracking.Clear()
		tracking.Sample(pad(0), 1)

		assert.Equal(t, tracking.State().Gamepads[0].Buttons, input.Buttons[input.GamepadButton]{Released: input.SetOf(input.GamepadButtonEast)})
	})
	t.Run("takes the axes of the latest frame", func(t *testing.T) {
		var tracking tracker.Tracker
		report := pad(0)
		report.Gamepads[0].Axes[input.GamepadAxisLeftX] = -0.5
		tracking.Sample(report, 1)
		report.Gamepads[0].Axes[input.GamepadAxisLeftX] = 1
		tracking.Sample(report, 1)

		assert.Equal(t, tracking.State().Gamepads[0].Axes[input.GamepadAxisLeftX], 1.0)
	})
	t.Run("centers a stick within its dead zone, whatever its direction", func(t *testing.T) {
		assert.Equal(t, sticks(0.08, 0.08), [2]float64{0, 0})
		assert.Equal(t, sticks(0, -0.125), [2]float64{0, 0})
	})
	t.Run("rescales a stick between its zones along its direction", func(t *testing.T) {
		assert.Equal(t, sticks(0.525, 0), [2]float64{0.5, 0})
		assert.Equal(t, sticks(0, -0.525), [2]float64{0, -0.5})
	})
	t.Run("pushes a stick all the way past its full zone", func(t *testing.T) {
		assert.Equal(t, sticks(1, 0), [2]float64{1, 0})
		assert.Equal(t, sticks(0, -0.95), [2]float64{0, -1})
	})
	t.Run("holds an axis past its range, an infinite one too, to its end", func(t *testing.T) {
		assert.Equal(t, sticks(0, -2), [2]float64{0, -1})
		assert.Equal(t, sticks(math.Inf(1), 0), [2]float64{1, 0})
	})
	t.Run("keeps a stick pushed all the way within a length of one", func(t *testing.T) {
		for _, stick := range [][2]float64{{1, 1}, {0.6, 0.8}, {-0.8, 0.6}, {1, -0.3}} {
			sampled := sticks(stick[0], stick[1])

			assert.LessOrEqual(t, math.Sqrt(sampled[0]*sampled[0]+sampled[1]*sampled[1]), 1.0)
		}
	})
	t.Run("reads a stick and its mirror alike", func(t *testing.T) {
		for _, stick := range [][2]float64{{0.3, 0.1}, {0.9, -0.2}, {0.05, 0.7}, {0.13, 0}} {
			x, y := sticks(stick[0], stick[1]), sticks(-stick[0], -stick[1])

			assert.Equal(t, [2]float64{-x[0], -x[1]}, y)
		}
	})
	t.Run("reads a stick of NaN on either axis as centered", func(t *testing.T) {
		assert.Equal(t, sticks(math.NaN(), 0.5), [2]float64{0, 0})
		assert.Equal(t, sticks(0.5, math.NaN()), [2]float64{0, 0})
	})
	t.Run("reads an axis stepped to zero as positive zero", func(t *testing.T) {
		assert.False(t, math.Signbit(sticks(-0.001, 0.9)[0]))
	})
	t.Run("lets a trigger go within its dead zone and pulls it in past its full zone", func(t *testing.T) {
		assert.Equal(t, triggers(0.1), 0.0)
		assert.Equal(t, triggers(0.525), 0.5)
		assert.Equal(t, triggers(0.95), 1.0)
		assert.Equal(t, triggers(math.Inf(1)), 1.0)
		assert.Equal(t, triggers(-1), 0.0)
		assert.Equal(t, triggers(math.NaN()), 0.0)
	})
	t.Run("reads the right stick and trigger as the left", func(t *testing.T) {
		sampled := sample(axes{0.6, 0.3, 0.6, 0.3, 0.7, 0.7})

		assert.Equal(t, sampled[input.GamepadAxisRightX:input.GamepadAxisRightY+1], sampled[input.GamepadAxisLeftX:input.GamepadAxisLeftY+1])
		assert.Equal(t, sampled[input.GamepadAxisRightTrigger], sampled[input.GamepadAxisLeftTrigger])
	})
	t.Run("steps every axis toward zero by 1/128", func(t *testing.T) {
		assert.Equal(t, triggers(0.135), 1.0/128)
		assert.Equal(t, sticks(0.135, 0), [2]float64{1.0 / 128, 0})
		assert.Equal(t, sticks(-0.135, 0), [2]float64{-1.0 / 128, 0})
	})
	t.Run("steps a stick the same on every architecture", func(t *testing.T) {
		assert.Equal(t, sticks(0.7, 0.5), [2]float64{95.0 / 128, 68.0 / 128})
		assert.Equal(t, sticks(0.6, 0.8), [2]float64{76.0 / 128, 102.0 / 128})
	})
	t.Run("adds the text of every frame up to the tick", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Text: input.Text{}.Add('a')}, 1)
		tracking.Sample(&driver.Input{Text: input.Text{}.Add('b')}, 1)

		assert.Equal(t, tracking.State().Text.String(), "ab")
	})
	t.Run("starts the text of the next tick empty", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Text: input.Text{}.Add('a')}, 1)
		tracking.Clear()

		assert.True(t, tracking.State().Text.IsEmpty())
	})
	for _, row := range []struct {
		name   string
		inputs []driver.Input
		last   input.Device
	}{
		{"uses no device before any", []driver.Input{{}}, input.DeviceNone},
		{"uses the keyboard a key goes down on", []driver.Input{{Keys: input.SetOf(input.KeyA)}}, input.DeviceKeyboard},
		{"uses the keyboard text is typed on", []driver.Input{{Text: input.Text{}.Add('a')}}, input.DeviceKeyboard},
		{"uses the mouse a button goes down on", []driver.Input{{MouseButtons: input.SetOf(input.MouseButtonLeft)}}, input.DeviceMouse},
		{"uses the mouse the wheel turns", []driver.Input{{Wheel: geom.Vec(0.0, 1)}}, input.DeviceMouse},
		{"uses the mouse the cursor moves far on", []driver.Input{{Cursor: geom.Pt(0.0, 0)}, {Cursor: geom.Pt(0.0, 4)}}, input.DeviceMouse},
		{"uses no device for a nudge of the cursor", []driver.Input{{Cursor: geom.Pt(0.0, 0)}, {Cursor: geom.Pt(0.0, 3)}}, input.DeviceNone},
		{"uses the gamepad a button goes down on", []driver.Input{{Gamepads: gamepads(input.SetOf(input.GamepadButtonSouth), 0)}}, input.DeviceGamepad},
		{"uses the gamepad a stick is pushed half way on", []driver.Input{{Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0.6)}}, input.DeviceGamepad},
		{"uses no device for a stick barely pushed", []driver.Input{{Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0.3)}}, input.DeviceNone},
		{"keeps the device used last while nothing else is", []driver.Input{{Keys: input.SetOf(input.KeyA)}, {Keys: input.SetOf(input.KeyA)}, {}}, input.DeviceKeyboard},
		{"takes a key held as no use again", []driver.Input{{Keys: input.SetOf(input.KeyA)}, {Keys: input.SetOf(input.KeyA), MouseButtons: input.SetOf(input.MouseButtonLeft)}}, input.DeviceMouse},
		{"takes a button held as no use again", []driver.Input{{MouseButtons: input.SetOf(input.MouseButtonLeft)}, {MouseButtons: input.SetOf(input.MouseButtonLeft), Keys: input.SetOf(input.KeyA)}, {MouseButtons: input.SetOf(input.MouseButtonLeft), Keys: input.SetOf(input.KeyA)}}, input.DeviceKeyboard},
		{"uses no device for where the cursor is in the first frame", []driver.Input{{Cursor: geom.Pt(100.0, 100)}}, input.DeviceNone},
		{"uses the mouse a slow drag adds up to far", []driver.Input{{Cursor: geom.Pt(0.0, 0)}, {Cursor: geom.Pt(0.0, 2)}, {Cursor: geom.Pt(0.0, 4)}}, input.DeviceMouse},
		{"takes the keyboard of a key and the mouse in one frame", []driver.Input{{Keys: input.SetOf(input.KeyA), MouseButtons: input.SetOf(input.MouseButtonLeft)}}, input.DeviceKeyboard},
		{"takes the mouse of the mouse and a gamepad in one frame", []driver.Input{{MouseButtons: input.SetOf(input.MouseButtonLeft), Gamepads: gamepads(input.SetOf(input.GamepadButtonSouth), 0)}}, input.DeviceMouse},
		{"uses the gamepad a stick is pushed exactly half way on", []driver.Input{{Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0.53)}}, input.DeviceGamepad},
		{"uses the gamepad a stick is pushed back on", []driver.Input{{Gamepads: gamepads(input.Set[input.GamepadButton]{}, -0.9)}}, input.DeviceGamepad},
		{"uses the gamepad a trigger is pulled on", []driver.Input{{Gamepads: pulled(input.GamepadAxisLeftTrigger, 0.9)}}, input.DeviceGamepad},
		{"uses the gamepad of any place", []driver.Input{{Gamepads: pulled(input.GamepadAxisRightX, 0.9, 1)}}, input.DeviceGamepad},
		{"keeps the mouse used after a stick that stays held", []driver.Input{{Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0.9)}, {Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0.9), Cursor: geom.Pt(0.0, 5)}, {Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0.9), Cursor: geom.Pt(0.0, 5)}}, input.DeviceMouse},
	} {
		t.Run(row.name, func(t *testing.T) {
			var tracking tracker.Tracker
			for i := range row.inputs {
				tracking.Sample(&row.inputs[i], 1)
				tracking.Clear()
			}

			assert.Equal(t, tracking.State().Last, row.last)
		})
	}
	t.Run("presses a push as the stick crosses half way, holds it and releases it as it comes back", func(t *testing.T) {
		var tracking tracker.Tracker
		right := input.PushOf(input.StickLeft, geom.DirectionRight)
		tracking.Sample(&driver.Input{Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0.9)}, 1)
		pressed := tracking.State().Gamepads[0].Pushes
		tracking.Clear()
		tracking.Sample(&driver.Input{Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0.9)}, 1)
		held := tracking.State().Gamepads[0].Pushes
		tracking.Clear()
		tracking.Sample(&driver.Input{Gamepads: gamepads(input.Set[input.GamepadButton]{}, 0)}, 1)

		assert.Equal(t, pressed, input.Buttons[input.Push]{Held: input.SetOf(right), Pressed: input.SetOf(right)})
		assert.Equal(t, held, input.Buttons[input.Push]{Held: input.SetOf(right)})
		assert.Equal(t, tracking.State().Gamepads[0].Pushes, input.Buttons[input.Push]{Released: input.SetOf(right)})
	})
	t.Run("measures how far the cursor travels since a button went down, the frame of the press too", func(t *testing.T) {
		var tracking tracker.Tracker
		left := input.SetOf(input.MouseButtonLeft)
		tracking.Sample(&driver.Input{Cursor: geom.Pt(0.0, 0)}, 1)
		tracking.Sample(&driver.Input{MouseButtons: left, Cursor: geom.Pt(3.0, 0)}, 1)
		tracking.Clear()
		tracking.Sample(&driver.Input{MouseButtons: left, Cursor: geom.Pt(3.0, 4)}, 1)
		tracking.Clear()
		tracking.Sample(&driver.Input{Cursor: geom.Pt(3.0, 6)}, 1)

		assert.Equal(t, tracking.State().Mouse.Travel, travelOf(input.MouseButtonLeft, 9))
	})
	t.Run("forgets the travel of a button let go once a tick has seen it", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{MouseButtons: input.SetOf(input.MouseButtonLeft)}, 1)
		tracking.Sample(&driver.Input{Cursor: geom.Pt(5.0, 0)}, 1)
		tracking.Clear()
		tracking.Sample(&driver.Input{Cursor: geom.Pt(9.0, 0)}, 1)

		assert.Equal(t, tracking.State().Mouse.Travel, [input.MouseButtonMax + 1]float64{})
	})
	t.Run("starts the travel anew at a press after a release within one tick", func(t *testing.T) {
		var tracking tracker.Tracker
		left := input.SetOf(input.MouseButtonLeft)
		tracking.Sample(&driver.Input{MouseButtons: left}, 1)
		tracking.Sample(&driver.Input{MouseButtons: left, Cursor: geom.Pt(6.0, 0)}, 1)
		tracking.Sample(&driver.Input{Cursor: geom.Pt(6.0, 0)}, 1)
		tracking.Sample(&driver.Input{MouseButtons: left, Cursor: geom.Pt(6.0, 2)}, 1)

		assert.Equal(t, tracking.State().Mouse.Travel, travelOf(input.MouseButtonLeft, 2))
	})
	t.Run("measures the travel in points of the scale", func(t *testing.T) {
		var tracking tracker.Tracker
		left := input.SetOf(input.MouseButtonLeft)
		tracking.Sample(&driver.Input{MouseButtons: left}, 2)
		tracking.Sample(&driver.Input{MouseButtons: left, Cursor: geom.Pt(8.0, 0)}, 2)

		assert.Equal(t, tracking.State().Mouse.Travel, travelOf(input.MouseButtonLeft, 4))
	})
	t.Run("starts the travel anew at the next press", func(t *testing.T) {
		var tracking tracker.Tracker
		right := input.SetOf(input.MouseButtonRight)
		tracking.Sample(&driver.Input{MouseButtons: right}, 1)
		tracking.Sample(&driver.Input{MouseButtons: right, Cursor: geom.Pt(8.0, 0)}, 1)
		tracking.Sample(&driver.Input{Cursor: geom.Pt(8.0, 0)}, 1)
		tracking.Clear()
		tracking.Sample(&driver.Input{MouseButtons: right, Cursor: geom.Pt(8.0, 1)}, 1)

		assert.Equal(t, tracking.State().Mouse.Travel, travelOf(input.MouseButtonRight, 1))
	})
}

func TestTracker_Unfocused(t *testing.T) {
	t.Run("is unfocused as the latest frame is, through a clear", func(t *testing.T) {
		var tracking tracker.Tracker
		tracking.Sample(&driver.Input{Unfocused: true}, 1)
		tracking.Clear()
		assert.True(t, tracking.State().Unfocused)

		tracking.Sample(&driver.Input{}, 1)
		assert.False(t, tracking.State().Unfocused)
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
		Last: input.DeviceMouse,
		Keys: input.Buttons[input.Key]{Held: input.SetOf(input.KeyA)},
		Mouse: input.Mouse{
			Buttons: input.Buttons[input.MouseButton]{Held: input.SetOf(input.MouseButtonLeft)},
			Cursor:  geom.Pt(15.0, 20.0),
			Travel:  travelOf(input.MouseButtonLeft, 5),
		},
	})
}

// travelOf returns the travel of the mouse buttons of the one given alone.
func travelOf(button input.MouseButton, distance float64) [input.MouseButtonMax + 1]float64 {
	var travel [input.MouseButtonMax + 1]float64
	travel[button] = distance

	return travel
}

// keys returns the input of a frame with the keys held alone.
func keys(held ...input.Key) *driver.Input {
	return &driver.Input{Keys: input.SetOf(held...)}
}

// pad returns the input of a frame of one gamepad connected in the place, its buttons held.
func pad(place int, buttons ...input.GamepadButton) *driver.Input {
	var report driver.Input
	report.Gamepads[place] = driver.Gamepad{Connected: true, Buttons: input.SetOf(buttons...)}

	return &report
}

// axes are the axes of a gamepad, by input.GamepadAxis.
type axes = [input.GamepadAxisMax + 1]float64

// sticks returns the left stick of a tick after a frame of it at the axes.
func sticks(x, y float64) [2]float64 {
	var raw axes
	raw[input.GamepadAxisLeftX], raw[input.GamepadAxisLeftY] = x, y
	sampled := sample(raw)

	return [2]float64{sampled[input.GamepadAxisLeftX], sampled[input.GamepadAxisLeftY]}
}

// triggers returns the left trigger of a tick after a frame of it at the pull.
func triggers(pull float64) float64 {
	var raw axes
	raw[input.GamepadAxisLeftTrigger] = pull

	return sample(raw)[input.GamepadAxisLeftTrigger]
}

// sample returns the axes of a tick after a frame of a gamepad at the axes.
func sample(raw axes) axes {
	var tracking tracker.Tracker
	report := pad(0)
	report.Gamepads[0].Axes = raw
	tracking.Sample(report, 1)

	return tracking.State().Gamepads[0].Axes
}

// gamepads returns the gamepads of a report of one connected, holding the buttons, its left stick
// pushed right as far as given.
func gamepads(buttons input.Set[input.GamepadButton], push float64) [input.MaxGamepads]driver.Gamepad {
	var pads [input.MaxGamepads]driver.Gamepad
	pads[0] = driver.Gamepad{Connected: true, Buttons: buttons}
	pads[0].Axes[input.GamepadAxisLeftX] = push

	return pads
}

// pulled returns the gamepads of a report of one connected, in the place given or the first, the
// axis at the value.
func pulled(axis input.GamepadAxis, value float64, place ...int) [input.MaxGamepads]driver.Gamepad {
	var pads [input.MaxGamepads]driver.Gamepad
	at := 0
	if len(place) > 0 {
		at = place[0]
	}
	pads[at].Connected = true
	pads[at].Axes[axis] = value

	return pads
}
