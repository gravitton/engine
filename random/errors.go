package random

import "github.com/gravitton/errors"

// ErrInvalidBound is the panic of Rand.IntN given a bound below one.
var ErrInvalidBound = errors.Sentinel("random: bound below one")
