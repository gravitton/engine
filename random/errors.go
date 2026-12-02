package random

import "github.com/gravitton/errors"

// ErrBound is the panic of Rand.IntN given a bound below one.
var ErrBound = errors.Sentinel("random: bound below one")
