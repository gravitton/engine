package engine

import "github.com/gravitton/engine/driver"

// Run runs the game of setup on the driver until the user asks to close the window, the last
// scene is popped or the driver fails, and returns the error of New or the failure. It must be
// called on the main goroutine.
func Run(config Config, setup Setup, d driver.Driver) error {
	e, err := New(setup)
	if err != nil {
		return err
	}

	return d.Run(config.Config, e)
}

// Config is the configuration of a game: the window the driver opens, and nothing more yet. Its
// zero value is an untitled window of the default size.
type Config struct {
	driver.Config
}

// Setup returns the scene a game starts with, from the services of the engine, or the error that
// keeps the game from starting.
type Setup func(services Services) (Scene, error)

// Services are the services of the engine a game keeps for the lifetime of its scenes, none yet.
type Services struct{}
