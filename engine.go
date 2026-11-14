package engine

import (
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/clock"
	"github.com/gravitton/engine/internal/render"
)

// Engine runs a stack of scenes, as the driver.Handler of its driver. It is made by New; the zero
// value has no scene and is not ready to use.
type Engine struct {
	clock    clock.Clock
	scenes   Scenes
	context  Context
	canvas   Canvas
	renderer render.Renderer
	recorder Recorder
}

// New returns the engine of the config and a stack holding the scene of setup alone, ready to be
// run by a driver, or the error of setup. It returns ErrNoScene when setup returns neither a scene
// nor an error. The window of the config is the driver's to open.
func New(config Config, setup Setup) (*Engine, error) {
	scene, err := setup(Services{})
	if err != nil {
		return nil, err
	}
	if scene == nil {
		return nil, ErrNoScene
	}

	e := &Engine{
		clock:    clock.AtRate(tickRate, maxTicksPerFrame),
		recorder: config.Recorder,
	}
	e.context.Scenes = &e.scenes
	e.scenes.pushEntry(scene, KeepNone)

	return e, nil
}

// Frame runs one display frame: it runs the ticks the elapsed time owes, each ticking the scenes
// and applying the changes of the stack they queued, and fills the frame with what the scenes
// draw between the last two ticks, which the recorder of the config is given first. It returns
// driver.ErrQuit, presenting nothing, when the user asks to close the window or the stack is empty.
func (e *Engine) Frame(input *driver.Input, frame *driver.Frame) error {
	frame.Reset()
	if input.Close || e.scenes.isEmpty() {
		return driver.ErrQuit
	}

	e.clock.Advance(input.Elapsed)
	for e.clock.Step() {
		e.scenes.tick(&e.context)
		e.scenes.apply()
		if e.scenes.isEmpty() {
			return driver.ErrQuit
		}
	}

	e.canvas.reset(input.Window.Size)
	e.scenes.draw(&e.canvas, e.clock.Alpha())
	e.canvas.record(e.recorder)
	e.canvas.flush(&e.renderer, frame)

	return nil
}

const (
	// tickRate is the number of ticks per second.
	tickRate = 60
	// maxTicksPerFrame bounds the catch-up ticks of a display frame after a hitch.
	maxTicksPerFrame = 4
)
