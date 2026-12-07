package input

import "github.com/gravitton/errors"

var (
	// ErrNotState is returned by State.UnmarshalBinary for bytes State.AppendBinary did not append.
	ErrNotState = errors.Sentinel("input: not a state of input")
	// ErrUnknownModifier is the panic of Bindings.BindModifiedKeys and
	// Bindings.BindModifiedMouseButtons given modifiers other than those of the Modifier constants.
	ErrUnknownModifier = errors.Sentinel("input: unknown modifier")
)
