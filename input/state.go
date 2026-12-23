package input

import geom "github.com/gravitton/geometry"

// MaxGamepads is how many gamepads the state of a tick holds, in the places the driver gives them.
const MaxGamepads = 4

// State is the input of one tick, by device. The zero value is nothing held, pressed, moved or
// scrolled, with the cursor at the origin.
type State struct {
	// Keys are the keys held, pressed and released.
	Keys Buttons[Key]
	// Mouse is the state of the mouse.
	Mouse Mouse
	// Gamepads are the gamepads, in the places the driver gives them.
	Gamepads [MaxGamepads]Gamepad
	// Text is the text typed since the tick before.
	Text Text
	// Last is the device the player used last: the one of the latest key, button, text or turn of
	// the wheel, of the cursor moved a few points since a device was last used, or of a stick or a
	// trigger pushed past half way, kept from tick to tick and through a claim, DeviceNone before
	// any.
	Last Device
	// Unfocused is whether the window has lost the focus of the desktop, the player at another one,
	// for a game that pauses then. The ticks run on, and a driver that does not know reports none.
	Unfocused bool
}

// Without returns the state with the devices taken away: the keys of the keyboard neither held,
// pressed nor released and no text typed, the buttons, the wheel and the travel of the mouse
// neither held, pressed, released, scrolled nor traveled, and the buttons of every gamepad neither
// held, pressed nor released and its sticks and triggers let go, its pushes too. Where the cursor
// is, which gamepads are connected, the device used last and whether the window is unfocused stay.
func (s State) Without(devices Set[Device]) State {
	if devices.Contains(DeviceKeyboard) {
		s.Keys = Buttons[Key]{}
		s.Text = Text{}
	}
	if devices.Contains(DeviceMouse) {
		s.Mouse.Buttons = Buttons[MouseButton]{}
		s.Mouse.PressedAt = geom.Point[float64]{}
		s.Mouse.Wheel = geom.Vector[float64]{}
		s.Mouse.Travel = [MouseButtonMax + 1]float64{}
	}
	if devices.Contains(DeviceGamepad) {
		for i := range s.Gamepads {
			s.Gamepads[i] = Gamepad{Connected: s.Gamepads[i].Connected}
		}
	}

	return s
}

// Below returns the state the levels leave the levels after them, the top one first: without every
// source they bind or claim, held or not, as Actions.Next hides it, a nil level or Bindings taking
// nothing.
func (s State) Below(levels ...Level) State {
	var r reading
	for _, level := range levels {
		if level != nil {
			r, s = level.read(r, s)
		}
	}

	return s
}

// Mouse is the state of the mouse at a tick.
type Mouse struct {
	// Buttons are the mouse buttons held, pressed and released, embedded so that their sets read
	// as the mouse's own.
	Buttons[MouseButton]
	// Cursor is where the cursor is, in points of the screen, the space the scenes draw in; it
	// lies outside the screen while the cursor is outside the window.
	Cursor geom.Point[float64]
	// PressedAt is where the cursor was when the buttons of Pressed went down: where the frame
	// before the one that saw the first of them had it, since a frame sees a press together with
	// the moves after it, and where that frame has it if it is the first. It is the origin while
	// Pressed is empty.
	PressedAt geom.Point[float64]
	// Delta is how far the cursor moved since the previous tick, in points of the screen, nothing
	// at the first.
	Delta geom.Vector[float64]
	// Wheel is how far the wheel scrolled since the previous tick, in notches, fractional on a
	// trackpad, with positive Y scrolling up and positive X scrolling left.
	Wheel geom.Vector[float64]
	// Travel is how far the cursor has moved since each button went down, along its path, in
	// points: while the button is held and in the tick it is released, so a click is told from a
	// drag, and nothing otherwise.
	Travel [MouseButtonMax + 1]float64
}

// Gamepad is the state of a gamepad at a tick. The zero value is no gamepad connected.
type Gamepad struct {
	// Connected is whether a gamepad is in this place.
	Connected bool
	// Buttons are the buttons held, pressed and released, embedded so that their sets read as the
	// gamepad's own.
	Buttons[GamepadButton]
	// Axes are where the sticks and the triggers are, by GamepadAxis, each within its range and in
	// steps of 1/128 toward zero: a stick centered within 0.125 of its center and of length one
	// past 0.925, its length rescaled between along its direction, and a trigger let go and pulled
	// in alike.
	Axes [GamepadAxisMax + 1]float64
	// Pushes are the pushes of both sticks held, pressed and released as buttons, a diagonal held
	// together with its two sides.
	Pushes Buttons[Push]
}

// Stick returns where the stick is, its axes across and down, and no vector for a stick that is
// none of the sticks.
func (g Gamepad) Stick(stick Stick) geom.Vector[float64] {
	switch stick {
	case StickLeft:
		return geom.Vec(g.Axes[GamepadAxisLeftX], g.Axes[GamepadAxisLeftY])
	case StickRight:
		return geom.Vec(g.Axes[GamepadAxisRightX], g.Axes[GamepadAxisRightY])
	default:
		return geom.Vector[float64]{}
	}
}

// Pushed returns the pushes the sticks of the gamepad lie at least half way toward: a stick pushes
// toward a side at least half way across it, and toward a diagonal at least half way across both
// its sides.
func (g Gamepad) Pushed() Set[Push] {
	var pushes Set[Push]
	for _, stick := range [...]Stick{StickLeft, StickRight} {
		at := g.Stick(stick)
		for direction := range geom.Direction(pushDirections) {
			side := direction.Offset[float64]()
			if (side.X == 0 || side.X*at.X >= pushReach) && (side.Y == 0 || side.Y*at.Y >= pushReach) {
				pushes = pushes.Add(PushOf(stick, direction))
			}
		}
	}

	return pushes
}

// Buttons is the state of one kind of button at a tick. A button pressed and released between two
// ticks is in both Pressed and Released, and not held. The zero value is nothing held, pressed or
// released.
type Buttons[E ~uint8] struct {
	// Held are the buttons held.
	Held Set[E]
	// Pressed are the buttons pressed since the previous tick.
	Pressed Set[E]
	// Released are the buttons released since the previous tick.
	Released Set[E]
}

// HeldBefore returns the buttons held at the tick before. A button both pressed and released since
// then counts as changed twice, so it was held before exactly when it is held now.
func (b Buttons[E]) HeldBefore() Set[E] {
	onlyPressed := b.Pressed.Difference(b.Released)
	onlyReleased := b.Released.Difference(b.Pressed)

	return b.Held.Difference(onlyPressed).Union(onlyReleased)
}

// without returns the buttons with the given ones neither held, pressed nor released.
func (b Buttons[E]) without(buttons Set[E]) Buttons[E] {
	return Buttons[E]{
		Held:     b.Held.Difference(buttons),
		Pressed:  b.Pressed.Difference(buttons),
		Released: b.Released.Difference(buttons),
	}
}
