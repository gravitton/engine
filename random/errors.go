package random

import "errors"

// ErrBound is the panic of Rand.IntN given a bound below one.
var ErrBound = errors.New("random: bound below one")
