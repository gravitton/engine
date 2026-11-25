package snapshot

import "errors"

var (
	// ErrNotPlain is the panic of Stream.Value given a type that is not plain data.
	ErrNotPlain = errors.New("snapshot: not plain data")
	// ErrMismatch is returned by Stream.Err when a restore visited other values than its capture
	// holds.
	ErrMismatch = errors.New("snapshot: values other than captured")
)
