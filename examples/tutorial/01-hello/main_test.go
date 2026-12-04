package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
)

func TestScene(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setup)

	g.Step(1)
	assert.Equal(t, g.Clears(), []draw.Clear{{Color: draw.RGB(24, 24, 40)}})
	assert.Empty(t, g.Commands())
}
