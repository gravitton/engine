package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	geom "github.com/gravitton/geometry"
)

func TestSetup(t *testing.T) {
	e, err := engine.New(config, setup)
	assert.NoError(t, err)
	d := headless.New()

	assert.NoError(t, d.Step(e, 1))
	assert.Equal(t, d.Frame.Creates, []driver.Create{{Texture: 1, Size: geom.Sz(64, 16)}, {Texture: 2, Size: geom.Sz(64, 14)}})
}
