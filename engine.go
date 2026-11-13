package engine

import (
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/render"
)

// Engine runs a scene, as the driver.Handler of its driver. It is made by New; the zero value has
// no scene and is not ready to use.
type Engine struct {
	scene    Scene
	context  Context
	renderer render.Renderer
}

// New returns the engine of the scene of setup, ready to be run by a driver, or the error of
// setup. It returns ErrNoScene when setup returns neither a scene nor an error.
func New(setup Setup) (*Engine, error) {
	scene, err := setup(Services{})
	if err != nil {
		return nil, err
	}
	if scene == nil {
		return nil, ErrNoScene
	}

	return &Engine{scene: scene}, nil
}

// Frame runs one display frame: it ticks the scene and fills the frame with what it draws. It
// returns driver.ErrQuit, presenting nothing, when the user asks to close the window.
func (e *Engine) Frame(input *driver.Input, frame *driver.Frame) error {
	frame.Reset()
	if input.Close {
		return driver.ErrQuit
	}

	e.scene.Tick(&e.context)
	e.scene.Draw(e.renderer.List())
	e.renderer.Flush(frame)

	return nil
}
