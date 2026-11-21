// Hello is the smallest game: a window cleared to one color, until it is closed.
package main

import (
	"log"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
)

func main() {
	if err := engine.Run(engine.Config{Title: "Hello"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(engine.Services) (engine.Scene, error) {
	return hello{}, nil
}

type hello struct{}

func (hello) Tick(*engine.Context) {
}

func (hello) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(draw.RGB(24, 24, 40))
}
