// Package enginetest runs a game in its tests: started from its setup on a headless driver, stepped
// a frame at a time with the input the test sets, and read back from the recording of its last
// frame. A test asserts what the game asked to draw, its sprites, their transforms and styles,
// rather than the pixels they became, and the clips it asked to play rather than their samples;
// Capture gives the pixels where the picture itself matters, and Watch every picture the game
// draws.
//
// Start fails the test on an error of the setup, and Step on an error of a frame, such as a replay
// that diverged, through Fatalf, so a game is started in the test or the section that steps it. A
// game that ends, its last scene popped or its window asked to close, fails nothing: it runs no
// further frame, and reads back as a game that drew and played nothing. A game still running when
// its test is done is ended then, its window closed, so the files it asked to write land before the
// directories of the test are removed. The saves of a config whose Saves is not an absolute path
// are kept in a directory of the test, never among the user's own.
//
// CheckReplay records a game through the steps a test gives and plays the recording back, failing
// the test where the playback parts from the recording: a tick that diverges, or a value of the
// scene that ends otherwise. CheckReplayFile plays back a recording kept in a file, so a run
// recorded on one architecture is checked on another. CheckRewind restores a game to a capture and
// runs the same steps again, failing the test where the scene ends otherwise than a game run on: a
// value no snapshot holds.
package enginetest

import (
	"image"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// settleFrames is how many frames Settle waits for a transition.
const settleFrames = 10 * clock.TickRate

// Game is a game run by a headless driver, its frames a tick long unless the test changes
// Input.Elapsed.
type Game struct {
	// Input is what the following frames are given, which the test changes between them.
	Input *driver.Input
	// Watch, where set, is called after every frame the game runs, by Step, a gesture or Capture,
	// with the picture Capture returns of it, and every frame asks for its pixels. It is not called
	// for the frame the game ends in.
	Watch func(picture *image.RGBA)

	t           testing.TB
	driver      *headless.Driver
	engine      *engine.Engine
	recording   *engine.LastFrame
	screenshots *engine.Screenshots
	ended       bool
}

// Start returns the game of the setup and the config, its frames watched before the game's own
// watchers, on a screen of the size of its window, the setup given the features of the headless
// driver.
func Start(t testing.TB, config engine.Config, setup engine.Setup) *Game {
	t.Helper()
	g := &Game{t: t, driver: headless.New(), recording: &engine.LastFrame{}}
	g.Input = &g.driver.Input
	g.Input.Screen = config.WindowSize()
	if config.Saves != "" && !filepath.IsAbs(config.Saves) {
		config.Saves = filepath.Join(t.TempDir(), config.Saves)
	}

	e, err := engine.New(config, g.keep(setup), g.driver.Features())
	if err != nil {
		t.Fatalf("enginetest: the setup failed: %v", failure{err})

		return g
	}
	g.engine = e
	t.Cleanup(g.end)

	return g
}

// Step runs the given number of frames, up to the one the game ends in, and none of a game that
// ended. It fails the test on an error of a frame, the game ended by it.
func (g *Game) Step(frames int) {
	g.t.Helper()
	if g.Watch != nil {
		for range frames {
			g.Capture()
		}

		return
	}

	g.run(frames)
}

// StepUntil runs frames one at a time until the condition holds, at most the limit of them, and
// reports whether it holds. It runs no frame where the condition holds already, and reports false
// where the limit runs out or the game ends first; the condition is asked before each frame and
// once after the last, and once alone for a limit of none.
func (g *Game) StepUntil(condition func() bool, limit int) bool {
	g.t.Helper()
	for range limit {
		if condition() {
			return true
		}
		if g.ended {
			return false
		}
		g.Step(1)
	}

	return condition()
}

// Settle runs frames until no scene is on its way to another, as a fade is until it has faded back
// in, and one more, in which the scene it left ticks and is drawn. It fails the test for a game
// that has not settled in ten seconds of frames.
func (g *Game) Settle() {
	g.t.Helper()
	if !g.StepUntil(g.engine.IsSettled, settleFrames) && !g.ended {
		g.t.Fatalf("enginetest: the game has not settled in %d frames", settleFrames)
	}
	g.Step(1)
}

// Press holds the key for a frame and lets it go for the next, beside the keys the test holds.
func (g *Game) Press(key input.Key) {
	g.Hold(key, 1)
}

// Hold holds the key for the given number of frames and lets it go for the next, beside the keys
// the test holds.
func (g *Game) Hold(key input.Key, frames int) {
	g.Input.Keys = g.Input.Keys.Add(key)
	g.Step(frames)
	g.Input.Keys = g.Input.Keys.Difference(input.SetOf(key))
	g.Step(1)
}

// Click moves the cursor to the point, in pixels of the display, for a frame, holds the mouse
// button there for the next and lets it go for the one after, beside the buttons the test holds, so
// the press is at the point.
func (g *Game) Click(button input.MouseButton, point geom.Point[float64]) {
	g.Input.Cursor = point
	g.Step(1)
	g.press(button)
	g.Step(1)
	g.release(button)
	g.Step(1)
}

// Drag moves the cursor to the point from, in pixels of the display as the point to is, for a
// frame, holds the mouse button there for the next, moves the cursor to the point to for the one
// after, and lets the button go for the last, beside the buttons the test holds, so the press is at
// the point from.
func (g *Game) Drag(button input.MouseButton, from, to geom.Point[float64]) {
	g.Input.Cursor = from
	g.Step(1)
	g.press(button)
	g.Step(1)
	g.Input.Cursor = to
	g.Step(1)
	g.release(button)
	g.Step(1)
}

// Scroll scrolls the wheel up the notches at the point, in pixels of the display, for a frame, down
// for a negative number, and still for the next.
func (g *Game) Scroll(notches float64, point geom.Point[float64]) {
	g.Input.Cursor = point
	g.Input.Wheel = geom.Vec(0, notches)
	g.Step(1)
	g.Input.Wheel = geom.Vector[float64]{}
	g.Step(1)
}

// Type types the text for a frame, as many of its runes as input.MaxText, and types nothing for the
// next.
func (g *Game) Type(text string) {
	g.Input.Text = input.Text{}
	for _, r := range text {
		g.Input.Text = g.Input.Text.Add(r)
	}
	g.Step(1)
	g.Input.Text = input.Text{}
	g.Step(1)
}

// PressGamepadButton connects a gamepad in the place where none is, holds its button for a frame
// and lets it go for the next, beside the buttons the test holds.
func (g *Game) PressGamepadButton(place int, button input.GamepadButton) {
	pad := &g.Input.Gamepads[place]
	pad.Connected = true
	pad.Buttons = pad.Buttons.Add(button)
	g.Step(1)
	pad.Buttons = pad.Buttons.Difference(input.SetOf(button))
	g.Step(1)
}

// Clears returns a copy of the clears of the screen and of its canvases in the last frame, in the
// order recorded.
func (g *Game) Clears() []draw.Clear {
	return slices.Clone(g.recording.Clears)
}

// Commands returns a copy of the sprites and paths of the last frame, in the order recorded, which
// the frames after it leave as it is. Shape returns the path and the stroke of a fill or a stroke.
func (g *Game) Commands() []draw.Command {
	return slices.Clone(g.recording.Commands)
}

// Annotations returns a copy of what runs of the commands of the last frame draw in words, in the
// order annotated, which the frames after it leave as it is.
func (g *Game) Annotations() []draw.Annotation {
	return slices.Clone(g.recording.Annotations)
}

// Texts returns the text of every annotation of the last frame, in the order annotated, whatever
// font drew it, a fresh slice the frames after it leave as it is.
func (g *Game) Texts() []string {
	texts := make([]string, len(g.recording.Annotations))
	for i, annotation := range g.recording.Annotations {
		texts[i] = annotation.Text
	}

	return texts
}

// CommandsOfOrder returns a copy of the sprites and paths of the last frame whose style has the
// given order, in the order recorded, which the frames after it leave as it is.
func (g *Game) CommandsOfOrder(order int32) []draw.Command {
	var commands []draw.Command
	for _, command := range g.recording.Commands {
		if command.Style.Order == order {
			commands = append(commands, command)
		}
	}

	return commands
}

// Shape returns a copy of the path and the stroke of a fill or a stroke of the last frame, with a
// path of its own, which the frames after it leave as it is, and the zero shape for a sprite.
func (g *Game) Shape(command draw.Command) draw.Shape {
	switch command.Kind {
	case draw.KindFill, draw.KindStroke:
		shape := g.recording.Shapes[command.Shape]
		var path draw.Path
		path.Path(&shape.Path)
		shape.Path = path

		return shape
	default:
		return draw.Shape{}
	}
}

// Plays returns a copy of the clips the ticks of the last frame played, in the order asked.
func (g *Game) Plays() []audio.Play {
	return slices.Clone(g.recording.Plays)
}

// Capture runs a frame that asks for the pixels of the screen and returns them, drawn in software,
// or nil where the game ended before or in that frame. The frames that do not ask draw nothing.
func (g *Game) Capture() *image.RGBA {
	g.t.Helper()
	g.screenshots.Capture()
	g.run(1)
	if g.ended {
		return nil
	}

	screenshot := g.Input.Screenshot
	picture := &image.RGBA{
		Pix:    slices.Clone(screenshot.Pixels),
		Stride: 4 * screenshot.Size.Width,
		Rect:   image.Rect(0, 0, screenshot.Size.Width, screenshot.Size.Height),
	}
	if g.Watch != nil {
		g.Watch(picture)
	}

	return picture
}

// IsEnded reports whether the game ended: its last scene was popped, or its window was asked to
// close. The frame it ended in drew and played nothing.
func (g *Game) IsEnded() bool {
	return g.ended
}

// keep returns the setup, watching the frames before the game's own watchers and keeping the
// screenshots of the services it is given for Capture.
func (g *Game) keep(setup engine.Setup) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		services.Watchers.Add(g.recording)
		g.screenshots = services.Screenshots

		return setup(services)
	}
}

// end closes the window of a game still running, so it ends and the files it asked to write land;
// it is registered after the setup ran, so it runs before the removal of any directory the setup
// asked of the test.
func (g *Game) end() {
	g.Input.Close = true
	g.run(1)
}

// run runs the given number of frames of the handler, failing the test on an error of a frame, as
// Step does.
func (g *Game) run(frames int) {
	g.t.Helper()
	if g.ended {
		return
	}

	if err := g.driver.Step(g.engine, frames); err != nil {
		g.ended = true
		*g.recording = engine.LastFrame{}
		if !errors.Is(err, driver.ErrQuit) {
			g.t.Fatalf("enginetest: the game failed: %v", failure{err})
		}
	}
}

// press adds the mouse button to those held.
func (g *Game) press(button input.MouseButton) {
	g.Input.MouseButtons = g.Input.MouseButtons.Add(button)
}

// release takes the mouse button from those held.
func (g *Game) release(button input.MouseButton) {
	g.Input.MouseButtons = g.Input.MouseButtons.Difference(input.SetOf(button))
}

// Center returns the point of the screen the center of the sprite of the command is drawn at.
func Center(command draw.Command) geom.Point[float32] {
	return command.Sprite.Origin.Cast[float32]().Vector().Negate().Point().Transform(command.Transform)
}
