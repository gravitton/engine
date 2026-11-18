package engine

import "errors"

var (
	// ErrNoScene is returned by New and Run when the setup returns no scene and no error, and is
	// the panic of Scenes.Push and Scenes.Replace given no scene.
	ErrNoScene = errors.New("engine: no scene")
	// ErrNoCanvas is the panic of Viewport.Sprite on a viewport Canvas.Viewport did not make.
	ErrNoCanvas = errors.New("engine: viewport with no canvas")
)
