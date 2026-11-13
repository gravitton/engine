package engine_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	geom "github.com/gravitton/geometry"
)

func TestRun(t *testing.T) {
	t.Run("hands the window to the driver", func(t *testing.T) {
		d := &recorder{}
		config := engine.Config{Title: "Game", Size: geom.Sz(320, 180)}

		assert.NoError(t, engine.Run(config, setup(&scripted{}), d))
		assert.Equal(t, d.config, driver.Config{Title: "Game", Size: geom.Sz(320, 180)})
	})
	t.Run("returns the error of setup, running nothing", func(t *testing.T) {
		d := &recorder{}

		assert.ErrorIs(t, engine.Run(engine.Config{Title: "Game"}, failing, d), errSetup)
		assert.Equal(t, d.config, driver.Config{})
	})
	t.Run("ends once the user asks to close the window", func(t *testing.T) {
		var log []string
		d := &headless.Driver{Input: driver.Input{Close: true}}

		assert.NoError(t, engine.Run(engine.Config{}, setup(&scripted{log: &log}), d))
		assert.Empty(t, log)
	})
	t.Run("ends once the last scene is popped", func(t *testing.T) {
		scene := &scripted{script: map[int]func(*engine.Context){3: pop}}

		assert.NoError(t, engine.Run(engine.Config{}, setup(scene), &headless.Driver{}))
		assert.Equal(t, scene.ticks, 3)
	})
}

func ExampleRun() {
	d := &headless.Driver{Input: driver.Input{Close: true}}

	err := engine.Run(engine.Config{Title: "Hello"}, hello, d)
	fmt.Println(err)
	// Output: <nil>
}

type recorder struct {
	config driver.Config
}

func (r *recorder) Run(config driver.Config, _ driver.Handler) error {
	r.config = config

	return nil
}
