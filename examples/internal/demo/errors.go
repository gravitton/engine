package demo

import "github.com/gravitton/errors"

// ErrEnded is the error of a picture of a game that ended before a frame of it was captured.
var ErrEnded = errors.Sentinel("demo: the game ended before it was captured")
