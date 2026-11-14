package headless_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
)

var _ driver.Driver = (*headless.Driver)(nil)

func TestNew(t *testing.T) {
	assert.Equal(t, headless.New().Input.Elapsed, time.Second/60)
}

func TestDriver_Run(t *testing.T) {
	t.Run("returns nil once the handler quits", func(t *testing.T) {
		handler := &counter{until: 3, err: driver.ErrQuit}

		assert.NoError(t, (&headless.Driver{}).Run(driver.Config{}, handler))
		assert.Equal(t, handler.frames, 3)
	})
	t.Run("returns nil for a wrapped quit", func(t *testing.T) {
		handler := &counter{until: 1, err: fmt.Errorf("game over: %w", driver.ErrQuit)}

		assert.NoError(t, (&headless.Driver{}).Run(driver.Config{}, handler))
	})
	t.Run("returns any other error as it is", func(t *testing.T) {
		failure := errors.New("failure")
		handler := &counter{until: 2, err: failure}

		assert.ErrorIs(t, (&headless.Driver{}).Run(driver.Config{}, handler), failure)
		assert.Equal(t, handler.frames, 2)
	})
	t.Run("gives the input and keeps the frame", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Close: true}}
		handler := &counter{until: 1, err: driver.ErrQuit}

		assert.NoError(t, d.Run(driver.Config{}, handler))
		assert.True(t, handler.closed)
		assert.Length(t, d.Frame.Clears, 1)
	})
}

func TestDriver_Step(t *testing.T) {
	t.Run("runs the given number of frames", func(t *testing.T) {
		d := &headless.Driver{}
		handler := &counter{until: 10, err: driver.ErrQuit}

		assert.NoError(t, d.Step(handler, 4))
		assert.Equal(t, handler.frames, 4)
	})
	t.Run("runs no frame for zero", func(t *testing.T) {
		handler := &counter{until: 10, err: driver.ErrQuit}

		assert.NoError(t, (&headless.Driver{}).Step(handler, 0))
		assert.Equal(t, handler.frames, 0)
	})
	t.Run("stops at the first error, quit included", func(t *testing.T) {
		handler := &counter{until: 2, err: driver.ErrQuit}

		assert.ErrorIs(t, (&headless.Driver{}).Step(handler, 5), driver.ErrQuit)
		assert.Equal(t, handler.frames, 2)
	})
}

// counter is a handler that counts its frames, keeps whether the last asked to close, clears every
// frame once, and returns its error on the frame of its until.
type counter struct {
	until  int
	err    error
	frames int
	closed bool
}

func (c *counter) Frame(input *driver.Input, frame *driver.Frame) error {
	c.frames++
	c.closed = input.Close
	frame.Clears = append(frame.Clears[:0], driver.Clear{})
	if c.frames == c.until {
		return c.err
	}

	return nil
}
