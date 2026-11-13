package engine

import "errors"

var (
	// ErrNoScene is returned by New and Run when the setup returns no scene and no error.
	ErrNoScene = errors.New("engine: setup returned no scene")
)
