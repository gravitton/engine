package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/examples/scenes"
	geom "github.com/gravitton/geometry"
)

func start(t *testing.T, first engine.Scene) *engine.Engine {
	t.Helper()
	e, err := engine.New(func(engine.Services) (engine.Scene, error) {
		return first, nil
	})
	assert.NoError(t, err)

	return e
}

func screen() *headless.Driver {
	return &headless.Driver{Input: driver.Input{Window: driver.Window{Size: scenes.Config().Size}}}
}

func sprites(d *headless.Driver) int {
	return len(d.Frame.Vertices) / 4
}

func corner(d *headless.Driver, sprite int) geom.Point[float32] {
	return d.Frame.Vertices[4*sprite].Position
}
