package input

import "errors"

// ErrNotState is returned by State.UnmarshalBinary for bytes State.AppendBinary did not append.
var ErrNotState = errors.New("input: not a state of input")
