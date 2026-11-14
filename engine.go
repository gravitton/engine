package engine

import (
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/render"
)

// Engine runs a stack of scenes, as the driver.Handler of its driver. It is made by New; the zero
// value has no scene and is not ready to use.
type Engine struct {
	scenes   Scenes
	context  Context
	renderer render.Renderer
}

// New returns the engine of a stack holding the scene of setup alone, ready to be run by a driver,
// or the error of setup. It returns ErrNoScene when setup returns neither a scene nor an error.
func New(setup Setup) (*Engine, error) {
	scene, err := setup(Services{})
	if err != nil {
		return nil, err
	}
	if scene == nil {
		return nil, ErrNoScene
	}

	e := &Engine{}
	e.context.Scenes = &e.scenes
	e.scenes.pushEntry(scene, KeepNone)

	return e, nil
}

// Frame runs one display frame: it ticks the top scene, applies the changes of the stack it
// queued, and fills the frame with what the scenes draw. It returns driver.ErrQuit, presenting
// nothing, when the user asks to close the window or the stack is empty.
func (e *Engine) Frame(input *driver.Input, frame *driver.Frame) error {
	frame.Reset()
	if input.Close || e.scenes.isEmpty() {
		return driver.ErrQuit
	}

	e.scenes.tick(&e.context)
	e.scenes.apply()
	if e.scenes.isEmpty() {
		return driver.ErrQuit
	}

	e.renderer.Resize(input.Window.Size)
	e.scenes.draw(e.renderer.List())
	e.renderer.Flush(frame)

	return nil
}
