package main

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
)

func TestHello(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setup)

	g.Step(1)
	assert.Equal(t, g.Clears(), []color.NRGBA{{R: 24, G: 24, B: 40, A: 255}})
	assert.Empty(t, g.Commands())
}
