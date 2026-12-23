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
// its random source seeded by zero, no history kept, its run neither recorded nor played back, and
// no files.
type Config struct {
	// Config is the window the driver opens.
	driver.Config

	// Seed seeds the random source of the Context, so one seed draws the same numbers on every
	// run. PlayFrom replaces it with its own.
	Seed uint64
	// RecordTo, when set, is emptied and given the seed and the history of the game, the hash of
	// the layout of its state once the first scene has entered, and then records every tick: its
	// input, the screen and the hash of the state it leaves.
	RecordTo *Replay
	// PlayFrom, when set, is played in place of the input: the game runs from its seed and with its
	// history, each tick given the input and the screen recorded, and ends after the last tick
	// recorded. State laid out otherwise than when recorded ends the first frame with
	// ErrOtherLayout once the first scene has entered, and a tick that leaves another state than
	// it left when recorded ends the frame with ErrDiverged. The saves its ticks ask for are not
	// written, since they were when recorded.
	PlayFrom *Replay
	// FastForward plays the ticks of PlayFrom unseen, every one in the first frame rather than at
	// the rate of the clock: the sounds they play are dropped, though their voices are numbered,
	// since they reached the world when recorded.
	FastForward bool
	// Resume hands the game to the input of the driver once PlayFrom has played its last tick,
	// rather than ending it. A tick that diverges and a replay of another layout are logged as a
	// warning through slog rather than ending the frame, and the replay plays on to its last tick
	// unchecked: a game rebuilt runs the whole of its input under its new code and goes on where
	// it stood.
	Resume bool
	// CheckHistory runs the ticks of the history again from each checkpoint once the next is
	// taken, unseen, and ends the frame with ErrRerunDiverged where one leaves another state than
	// it left live, for a game being made: it doubles what a tick costs. It needs a history.
	CheckHistory bool
	// History is how long a history the Timeline keeps, in whole ticks: the input of each and a
	// capture every so many. Zero or less keeps none and costs nothing. PlayFrom replaces it with
	// its own.
	History time.Duration

	// Files are the files the Assets load from. They may be nil for a game of no files.
	Files fs.FS
	// HotReload looks at the files loaded twice a second while the game runs, and loads again those
	// that changed before the next tick. RecordTo records the path and the bytes of the file of
	// every value of Assets.Load made, at its first load and at every reload, before the tick it
	// lands in, and PlayFrom makes each again from those bytes before the same tick, whatever the
	// files hold, so a run played back, or resumed after a rebuild, stands where the game stood. A
	// file a replay gave is read from the file again once it changes or the replay ends.
	HotReload bool

	// Saves places the saves the Saves keep: a directory on a desktop, under the user's
	// configuration directory unless it is an absolute path, and the prefix of the keys of the
	// local storage of the page in a browser. Empty places none: a read finds none, and a write
	// fails and is logged.
	Saves string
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
	// Watchers are given what every frame drew and played, and how it ran.
	Watchers *Watchers
	// Saves reads back the saves of the game.
	Saves *Saves
	// Shared tracks the state the scenes share, passed once beside theirs.
	Shared *Shared
	// Features are what the driver provides beyond the contract, so a game leaves out what it
	// lacks, a volume where it plays no sound; never read by a tick, which plays the same on every
	// driver.
	Features driver.Features
}
