package clock

import "github.com/gravitton/errors"

// ErrInvalidRate is the panic of AtRate given a rate of ticks below one.
var ErrInvalidRate = errors.Sentinel("clock: rate below one")
