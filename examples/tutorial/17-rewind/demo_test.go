package main

import (
	"testing"

	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, config, setup)

	set(g, 300, 320, 340, 360, 380, 400, 420, 440, 460, 480, 500, 520, 540, 560, 580)
	screencast := demo.NewScreencast(g)
	g.Step(20)
	set(g, 300)
	g.Step(120)
	g.Hold(input.KeyR, 143)
	g.Step(20)
	demo.Write(t, "screencast.gif", screencast)
}
