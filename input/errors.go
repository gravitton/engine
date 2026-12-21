package input

import "github.com/gravitton/errors"

var (
	// ErrNotState is returned by State.UnmarshalBinary for bytes State.AppendBinary did not append.
	ErrNotState = errors.Sentinel("input: not a state of input")
	// ErrUnknownModifier is the panic of Bindings.BindModifiedKeys and
	// Bindings.BindModifiedMouse given modifiers other than those of the Modifier constants.
	ErrUnknownModifier = errors.Sentinel("input: unknown modifier")
	// ErrUnknownStick is the panic of PushOf and Bindings.BindStick given a stick that is none of
	// the sticks.
	ErrUnknownStick = errors.Sentinel("input: unknown stick")
)
