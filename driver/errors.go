package driver

import "github.com/gravitton/errors"

var (
	// ErrQuit is returned by Handler.Frame to end the loop, after which Driver.Run returns nil. A
	// driver matches it with errors.Is, so a handler may wrap it.
	ErrQuit = errors.Sentinel("driver: quit")
)
