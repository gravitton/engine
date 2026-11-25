package input

import "errors"

var (
	// ErrNotState is returned by State.UnmarshalBinary for bytes State.AppendBinary did not append.
	ErrNotState = errors.New("input: not a state of input")
	// ErrModifier is the panic of Bindings.BindModifiedKeys and Bindings.BindModifiedMouseButtons
	// given modifiers other than those of the Modifier constants.
	ErrModifier = errors.New("input: unknown modifier")
)
