package driver_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

func TestConfig_WindowSize(t *testing.T) {
	t.Run("returns the size", func(t *testing.T) {
		assert.Equal(t, driver.Config{Size: geom.Sz(1280, 720)}.WindowSize(), geom.Sz(1280, 720))
	})
	t.Run("returns the default for the zero size", func(t *testing.T) {
		assert.Equal(t, driver.Config{}.WindowSize(), geom.Sz(640, 360))
	})
	t.Run("returns the default for a size with one side zero", func(t *testing.T) {
		assert.Equal(t, driver.Config{Size: geom.Sz(800, 0)}.WindowSize(), geom.Sz(640, 360))
	})
	t.Run("returns the default for a size with a negative side", func(t *testing.T) {
		assert.Equal(t, driver.Config{Size: geom.Sz(-1, 600)}.WindowSize(), geom.Sz(640, 360))
	})
}
