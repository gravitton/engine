package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
)

func TestSetup(t *testing.T) {
	e, err := engine.New(config, setup, driver.Features{})
	assert.NoError(t, err)
	d := headless.New()

	assert.NoError(t, d.Step(e, 1))
	assert.Length(t, d.Frame.Creates, 1)
}
