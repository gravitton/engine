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
	e, err := engine.New(config, setup, driver.Features{})
	assert.NoError(t, err)
	d := headless.New()

	assert.NoError(t, d.Step(e, 1))
	var created []driver.Create
	for _, sheet := range append(sheets[:], marker) {
		created = append(created, driver.Create{Texture: sheet.ID, Size: sheet.Size})
	}
	created = append(created, driver.Create{Texture: 6, Size: geom.Sz(96, 111)})
	assert.Equal(t, d.Frame.Creates, created)
}
