package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/errors"
)

// game is the loop of a handler on raylib, each display frame an update and then a draw.
type game struct {
	handler  driver.Handler
	input    driver.Input
	frame    driver.Frame
	clock    clock
	sampler  sampler
	renderer *renderer
}

// newGame returns the loop of the handler with a renderer whose shader the function compiles, and
// ErrNoShader where it does not compile.
func newGame(handler driver.Handler, compile func(vertex, fragment string) rl.Shader) (*game, error) {
	r, err := newRenderer(compile)
	if err != nil {
		return nil, err
	}

	return &game{handler: handler, renderer: r}, nil
}

// update measures the time since the previous frame, none for the first, samples the input with the
// screenshot the previous draw read, runs the frame and applies its textures. It returns the error
// of the handler as it is.
func (g *game) update() error {
	g.input.Elapsed = g.clock.elapsed()
	g.sampler.sample(&g.input)
	g.input.Screenshot = g.renderer.screenshot

	if err := g.handler.Frame(&g.input, &g.frame); err != nil {
		return err
	}

	g.renderer.apply(&g.frame)

	return nil
}

// result returns what Run returns for the error of the handler: nil for an ErrQuit, and any other
// error as it is.
func (g *game) result(err error) error {
	if errors.Is(err, driver.ErrQuit) {
		return nil
	}

	return err
}

// draw presents the frame on the screen, and reads the screen back when the frame asks for it.
func (g *game) draw() {
	rl.BeginDrawing()
	g.renderer.draw(&g.frame, g.input.Screen)
	rl.EndDrawing()
}
