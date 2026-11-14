package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/examples/scenes"
	geom "github.com/gravitton/geometry"
)

// start returns the engine of a game that starts with the scene, and the recording of what it
// draws.
func start(t *testing.T, first engine.Scene) (*engine.Engine, *engine.Recording) {
	t.Helper()
	recording := &engine.Recording{}
	e, err := engine.New(engine.Config{Recorder: recording}, func(engine.Services) (engine.Scene, error) {
		return first, nil
	})
	assert.NoError(t, err)

	return e, recording
}

func screen() *headless.Driver {
	d := headless.New()
	d.Input.Window.Size = scenes.Config().Size

	return d
}

func at(x, y float32) geom.Matrix[float32] {
	return geom.TranslationMatrix(x, y)
}
