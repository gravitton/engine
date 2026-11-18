// Package enginetest runs a game in its tests: started from its setup on a headless driver, stepped
// a frame at a time with the input the test sets, and read back from the recording of its last
// frame. A test asserts what the game asked to draw, its sprites, their transforms and styles,
// rather than the pixels they became.
//
// Every method fails the test it was given on an error of the game, through Fatalf.
package enginetest

import (
	"image/color"
	"slices"
	"testing"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Game is a game run by a headless driver, its frames a tick long unless the test changes
// Input.Elapsed.
type Game struct {
	// Input is what the following frames are given, which the test changes between them.
	Input *driver.Input

	t         testing.TB
	driver    *headless.Driver
	engine    *engine.Engine
	recording *engine.Recording
}

// Start returns the game of the setup and the config, its recorder replaced by the game's own, on
// a screen of the size of its window, failing the test on an error of the setup.
func Start(t testing.TB, config engine.Config, setup engine.Setup) *Game {
	t.Helper()
	recording := &engine.Recording{}
	config.Recorder = recording
	e, err := engine.New(config, setup)
	if err != nil {
		t.Fatalf("enginetest: the setup failed: %v", err)
	}
	d := headless.New()
	d.Input.Screen = config.WindowSize()

	return &Game{Input: &d.Input, t: t, driver: d, engine: e, recording: recording}
}

// Step runs the given number of frames, failing the test on an error.
func (g *Game) Step(frames int) {
	g.t.Helper()
	if err := g.driver.Step(g.engine, frames); err != nil {
		g.t.Fatalf("enginetest: a frame failed: %v", err)
	}
}

// Press holds the key for a frame and lets it go for the next.
func (g *Game) Press(key input.Key) {
	g.t.Helper()
	g.Hold(key, 1)
}

// Hold holds the key for the given number of frames and lets it go for the next.
func (g *Game) Hold(key input.Key, frames int) {
	g.t.Helper()
	g.Input.Keys = input.SetOf(key)
	g.Step(frames)
	g.Input.Keys = input.Set[input.Key]{}
	g.Step(1)
}

// Click moves the cursor to the point, holds the mouse button there for a frame and lets it go for
// the next.
func (g *Game) Click(button input.MouseButton, point geom.Point[float64]) {
	g.t.Helper()
	g.Input.Cursor = point
	g.Input.MouseButtons = input.SetOf(button)
	g.Step(1)
	g.Input.MouseButtons = input.Set[input.MouseButton]{}
	g.Step(1)
}

// Drag holds the mouse button at the point from for a frame, moves the cursor to the point to for
// the next, and lets the button go for the one after.
func (g *Game) Drag(button input.MouseButton, from, to geom.Point[float64]) {
	g.t.Helper()
	g.Input.Cursor = from
	g.Input.MouseButtons = input.SetOf(button)
	g.Step(1)
	g.Input.Cursor = to
	g.Step(1)
	g.Input.MouseButtons = input.Set[input.MouseButton]{}
	g.Step(1)
}

// Scroll scrolls the wheel up the notches at the point for a frame, down for a negative number, and
// still for the next.
func (g *Game) Scroll(notches float64, point geom.Point[float64]) {
	g.t.Helper()
	g.Input.Cursor = point
	g.Input.Wheel = geom.Vec(0, notches)
	g.Step(1)
	g.Input.Wheel = geom.Vector[float64]{}
	g.Step(1)
}

// Clears returns a copy of the colors the last frame cleared to, in the order recorded.
func (g *Game) Clears() []color.NRGBA {
	return slices.Clone(g.recording.Clears)
}

// Commands returns a copy of the sprites of the last frame, in the order recorded, which the frames
// after it leave as it is.
func (g *Game) Commands() []draw.Command {
	return slices.Clone(g.recording.Commands)
}

// CommandsOfOrder returns the sprites of the last frame drawn in the order of the given style, in
// the order recorded.
func (g *Game) CommandsOfOrder(order int32) []draw.Command {
	var commands []draw.Command
	for _, command := range g.recording.Commands {
		if command.Style.Order == order {
			commands = append(commands, command)
		}
	}

	return commands
}

// Center returns the point of the screen the sprite of the command is drawn centred on.
func Center(command draw.Command) geom.Point[float32] {
	return command.Transform.Translation().Point()
}
