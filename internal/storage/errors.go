package storage

import "github.com/gravitton/errors"

// ErrNoStorage is returned by Store.Write for a store that keeps no saves, and by Store.Read and
// Store.Write in a page with no local storage, with the name of the save as a field.
var ErrNoStorage = errors.Sentinel("engine: no storage for saves")
