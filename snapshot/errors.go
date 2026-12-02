package snapshot

import "github.com/gravitton/errors"

var (
	// ErrNotPlain is the panic of Stream.Value given a type that is not plain data.
	ErrNotPlain = errors.Sentinel("snapshot: not plain data")
	// ErrMismatch is returned by Stream.Err when a restore visited other values than its capture
	// holds.
	ErrMismatch = errors.Sentinel("snapshot: values other than captured")
)
