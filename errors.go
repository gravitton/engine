package engine

import "errors"

var (
	// ErrNoScene is returned by New and Run when the setup returns no scene and no error, and is
	// the panic of Scenes.Push and Scenes.Replace given no scene.
	ErrNoScene = errors.New("engine: no scene")
	// ErrNoScreen is the panic of View.Sprite on a view Screen.View did not make.
	ErrNoScreen = errors.New("engine: view with no screen")
)
