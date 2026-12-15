package engine

import (
	"io/fs"
	"time"

	"github.com/gravitton/engine/driver"
)

// Run runs the game of setup on the driver until the user asks to close the window, the last
// scene is popped or the driver fails, and returns the error of New or the failure. It must be
// called on the main goroutine.
func Run(config Config, setup Setup, d driver.Driver) error {
	e, err := New(config, setup, d.Features())
	if err != nil {
		return err
	}

	return d.Run(config.Config, e)
}

// Config is the configuration of a game. Its zero value is an untitled window of the default size,
// its random source seeded by zero, no history kept, its run neither recorded nor played back, no
// files, and its frames recorded by nothing.
type Config struct {
	// Config is the window the driver opens.
	driver.Config

	// Seed seeds the random source of the Context, so one seed draws the same numbers on every
	// run. PlayFrom replaces it with its own.
	Seed uint64
	// RecordTo, when set, is emptied and given the seed and the history of the game, and then
	// records every tick: its input, the screen and the hash of the state it leaves.
	RecordTo *Replay
	// PlayFrom, when set, is played in place of the input: the game runs from its seed and with its
	// history, each tick given the input and the screen recorded, and ends after the last tick
	// recorded. A tick that leaves another state than it left when recorded ends the frame with
	// ErrDiverged.
	PlayFrom *Replay
	// Rewind is how long a history the Timeline keeps, in whole ticks, a capture of each. Zero or
	// less keeps none and costs nothing. PlayFrom replaces it with its own.
	Rewind time.Duration

	// Files are the files the Assets load from. They may be nil for a game of no files.
	Files fs.FS
	// HotReload looks at the files loaded twice a second while the game runs, and loads again those
	// that changed before the next tick. A value of Load loaded again ends the recording of
	// RecordTo, which keeps the ticks before it, since what follows is no longer the game it
	// recorded; a picture or a sound loaded again changes nothing a tick reads, and the recording
	// goes on.
	HotReload bool

	// FrameRecorder is given what the scenes drew and played in every frame. It may be nil.
	FrameRecorder FrameRecorder
}

// Setup returns the scene a game starts with, from the services of the engine, or the error that
// keeps the game from starting.
type Setup func(services Services) (Scene, error)

// Services are the services of the engine a game keeps for the lifetime of its scenes.
type Services struct {
	// Textures creates the textures the scenes draw.
	Textures *Textures
	// Audio plays the clips the scenes sound.
	Audio *Audio
	// Assets loads the files of the game.
	Assets *Assets
	// Screenshots asks for the pixels of the screen.
	Screenshots *Screenshots
	// Window asks for the window to fill its display.
	Window *Window
	// Features are what the driver provides beyond the contract, so a game leaves out what it
	// lacks, a volume where it plays no sound; never read by a tick, which plays the same on every
	// driver.
	Features driver.Features
}
