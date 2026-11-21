package snapshot

import "errors"

// ErrNotPlain is the panic of Stream.Value given a type that is not plain data.
var ErrNotPlain = errors.New("snapshot: not plain data")
