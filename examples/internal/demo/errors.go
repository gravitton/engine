package demo

import "errors"

// ErrEnded is the error of a picture of a game that ended before a frame of it was captured.
var ErrEnded = errors.New("demo: the game ended before it was captured")
