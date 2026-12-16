package main

import (
	"testing"

	"github.com/gravitton/engine/examples/internal/demo"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g, p := playing(t, 0)
	screencast := demo.NewScreencastEvery(g, 5)

	for range 300 {
		pilot(g, p)
	}
	demo.Write(t, "screencast.gif", screencast)
}
