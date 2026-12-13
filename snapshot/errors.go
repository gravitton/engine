package snapshot

import "github.com/gravitton/errors"

var (
	// ErrNotPlain is the panic of a visit of a type that is not plain data.
	ErrNotPlain = errors.Sentinel("snapshot: not plain data")
	// ErrNotPointer is the panic of Stream.Visit given anything but a pointer.
	ErrNotPointer = errors.Sentinel("snapshot: not a pointer")
	// ErrMismatch is returned by Stream.Err when a restore visited other values than its capture
	// holds.
	ErrMismatch = errors.Sentinel("snapshot: values other than captured")
)
