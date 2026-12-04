package main

import (
	"path/filepath"
	"testing"

	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g, _ := started(t, filepath.Join(t.TempDir(), "boxes.save"))

	for i := range 7 {
		g.Click(input.MouseButtonLeft, geom.Pt(float64(180+i*70), float64(90+(i%3)*60)))
	}
	g.Press(input.KeyS)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
