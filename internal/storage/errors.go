package storage

import "github.com/gravitton/errors"

var (
	// ErrNoStorage is returned by Store.Write for a store that keeps no saves, and by
	// Store.Read, Store.Write and Store.Delete in a page with no local storage, with the name of
	// the save as a field.
	ErrNoStorage = errors.Sentinel("engine: no storage for saves")
	// ErrInvalidName is returned by Store.Read, Store.Write and Store.Delete for a name no save is
	// kept under, with the name as a field.
	ErrInvalidName = errors.Sentinel("engine: invalid save name")
)
