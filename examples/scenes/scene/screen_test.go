package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/examples/scenes"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

// game is a game run by a headless driver on the screen of the example: the engine started with a
// scene, and the recording of what it draws.
type game struct {
	*headless.Driver
	t         *testing.T
	engine    *engine.Engine
	recording *engine.Recording
}

// start returns the game that starts with the scene, its frames a tick long.
func start(t *testing.T, first engine.Scene) *game {
	t.Helper()
	recording := &engine.Recording{}
	e, err := engine.New(engine.Config{Recorder: recording}, func(engine.Services) (engine.Scene, error) {
		return first, nil
	})
	assert.NoError(t, err)
	d := headless.New()
	d.Input.Screen = scenes.Config().Size

	return &game{Driver: d, t: t, engine: e, recording: recording}
}

// step runs the given number of display frames of the game, failing the test on an error.
func (g *game) step(frames int) {
	g.t.Helper()
	assert.NoError(g.t, g.Step(g.engine, frames))
}

// quits runs the given number of display frames of the game, failing the test unless the last
// one quits.
func (g *game) quits(frames int) {
	g.t.Helper()
	assert.ErrorIs(g.t, g.Step(g.engine, frames), driver.ErrQuit)
}

func at(x, y float32) geom.Matrix[float32] {
	return geom.TranslationMatrix(x, y)
}

// crate is a texture of the size of the crate of the example.
var crate = draw.Texture{ID: 1, Size: geom.Sz(16, 16)}

// crateAt returns the transform of the crate centred at the point.
func crateAt(x, y float32) geom.Matrix[float32] {
	return at(x, y).Scale(scene.CrateScale, scene.CrateScale)
}

// layers returns the layers of the sprites the recording kept, in the order recorded.
func layers(recording *engine.Recording) []uint32 {
	var result []uint32
	for _, c := range recording.Commands {
		result = append(result, c.Layer)
	}

	return result
}
