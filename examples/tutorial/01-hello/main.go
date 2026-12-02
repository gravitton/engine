// Hello is the smallest game: a window cleared to one color, until it is closed.
package main

import (
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
)

var background = draw.RGB(24, 24, 40)

func main() {
	if err := engine.Run(engine.Config{Title: "Hello"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return scene{}, nil
}

type scene struct{}

func (scene) Tick(*engine.Context) {
}

func (scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
}
