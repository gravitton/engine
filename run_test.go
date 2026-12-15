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
		d := &stubDriver{}
		config := engine.Config{Title: "Game", Size: geom.Sz(320, 180)}

		assert.NoError(t, engine.Run(config, setup(&scripted{}), d))
		assert.Equal(t, d.config, driver.Config{Title: "Game", Size: geom.Sz(320, 180)})
	})
	t.Run("hands the setup the features of the driver", func(t *testing.T) {
		var features driver.Features
		d := &headless.Driver{Input: driver.Input{Close: true}}

		assert.NoError(t, engine.Run(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			features = services.Features

			return &scripted{}, nil
		}, d))
		assert.Equal(t, features, d.Features())
	})
	t.Run("returns the error of setup, running nothing", func(t *testing.T) {
		d := &stubDriver{}

		assert.ErrorIs(t, engine.Run(engine.Config{Title: "Game"}, failing, d), errSetup)
		assert.Equal(t, d.config, driver.Config{})
	})
	t.Run("ends once the user asks to close the window", func(t *testing.T) {
		var events []string
		d := &headless.Driver{Input: driver.Input{Close: true}}

		assert.NoError(t, engine.Run(engine.Config{}, setup(&scripted{events: &events}), d))
		assert.Empty(t, events)
	})
	t.Run("ends once the last scene is popped", func(t *testing.T) {
		scene := &scripted{script: script{3: pop}}

		assert.NoError(t, engine.Run(engine.Config{}, setup(scene), headless.New()))
		assert.Equal(t, scene.ticks, 3)
	})
}

func ExampleRun() {
	d := &headless.Driver{Input: driver.Input{Close: true}}

	err := engine.Run(engine.Config{Title: "Hello"}, setup(&scripted{}), d)
	fmt.Println(err)
	// Output: <nil>
}

// stubDriver is a driver that keeps the config it is run with and runs no frame.
type stubDriver struct {
	config driver.Config
}

func (s *stubDriver) Features() driver.Features {
	return driver.Features{}
}

func (s *stubDriver) Run(config driver.Config, _ driver.Handler) error {
	s.config = config

	return nil
}
