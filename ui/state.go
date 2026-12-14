package ui

// State is how a widget is drawn at a tick, the flags it holds: those the pointer and the focus
// leave it in, which the root sets, disabled, which a widget adds of its own, and checked, which a
// button adds while it is toggled on.
// The zero state is a widget the pointer is not over, without the focus.
type State uint8

const (
	// StateHovered is a handler the pointer is over.
	StateHovered State = 1 << iota
	// StatePressed is a handler pressed with the left button and not yet released, while the
	// pointer is over it.
	StatePressed
	// StateDisabled is a widget that ignores the pointer.
	StateDisabled
	// StateChecked is a widget toggled on, drawn as pressed.
	StateChecked
	// StateFocused is a widget with the focus.
	StateFocused
)

// IsHovered reports whether the state holds StateHovered.
func (s State) IsHovered() bool {
	return s&StateHovered != 0
}

// IsPressed reports whether the state holds StatePressed.
func (s State) IsPressed() bool {
	return s&StatePressed != 0
}

// IsDisabled reports whether the state holds StateDisabled.
func (s State) IsDisabled() bool {
	return s&StateDisabled != 0
}

// IsChecked reports whether the state holds StateChecked.
func (s State) IsChecked() bool {
	return s&StateChecked != 0
}

// IsFocused reports whether the state holds StateFocused.
func (s State) IsFocused() bool {
	return s&StateFocused != 0
}

// States is a value of a style for each state a widget is drawn in.
type States[T any] struct {
	// Normal is the value of a widget the pointer is not over.
	Normal T
	// Hovered is the value of a widget the pointer is over.
	Hovered T
	// Pressed is the value of a widget pressed, or checked.
	Pressed T
	// Disabled is the value of a disabled widget.
	Disabled T
}

// In returns the value for the state, disabled before pressed or checked before hovered.
func (s States[T]) In(state State) T {
	switch {
	case state.IsDisabled():
		return s.Disabled
	case state.IsPressed() || state.IsChecked():
		return s.Pressed
	case state.IsHovered():
		return s.Hovered
	default:
		return s.Normal
	}
}
