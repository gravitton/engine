package engine_test

import (
	"errors"
	"fmt"
	"image/color"
	"log"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/render"
)

var _ driver.Handler = (*engine.Engine)(nil)

var (
	dark              = color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	darkPremultiplied = color.RGBA{R: 24, G: 24, B: 40, A: 255}
)

var errSetup = errors.New("setup")

func TestNew(t *testing.T) {
	t.Run("calls setup once, running no frame", func(t *testing.T) {
		var log []string
		calls := 0
		_, err := engine.New(func(engine.Services) (engine.Scene, error) {
			calls++

			return &scripted{log: &log}, nil
		})

		assert.NoError(t, err)
		assert.Equal(t, calls, 1)
		assert.Empty(t, log)
	})
	t.Run("returns the error of setup", func(t *testing.T) {
		e, err := engine.New(failing)

		assert.ErrorIs(t, err, errSetup)
		assert.Nil(t, e)
	})
	t.Run("returns ErrNoScene for a setup without a scene", func(t *testing.T) {
		e, err := engine.New(setup(nil))

		assert.ErrorIs(t, err, engine.ErrNoScene)
		assert.Nil(t, e)
	})
}

func ExampleNew() {
	d := &headless.Driver{}

	e, err := engine.New(hello)
	if err != nil {
		log.Fatal(err)
	}

	err = d.Step(e, 1)
	fmt.Println(err, d.Frame.Clears)
	// Output: <nil> [{{24 24 40 255}}]
}

func TestEngine_Frame(t *testing.T) {
	t.Run("ticks the scene, then fills the frame with what it draws", func(t *testing.T) {
		var log []string
		d := &headless.Driver{}

		assert.NoError(t, d.Step(start(t, &scripted{log: &log}), 1))
		assert.Equal(t, log, []string{"tick", "draw"})
		assert.Equal(t, d.Frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
	})
	t.Run("resets the frame first", func(t *testing.T) {
		d := &headless.Driver{}

		assert.NoError(t, d.Step(start(t, &scripted{}), 3))
		assert.Equal(t, d.Frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
	})
	t.Run("quits on a close request, ticking and presenting nothing", func(t *testing.T) {
		d := &headless.Driver{}
		scene := &scripted{}
		e := start(t, scene)
		assert.NoError(t, d.Step(e, 1))
		d.Input.Close = true

		assert.ErrorIs(t, d.Step(e, 1), driver.ErrQuit)
		assert.Empty(t, d.Frame.Clears)
		assert.Equal(t, scene.ticks, 1)
	})
	t.Run("allocates nothing in the steady state", func(t *testing.T) {
		d := &headless.Driver{}
		e := start(t, &scripted{})
		assert.NoError(t, d.Step(e, 1))

		allocations := testing.AllocsPerRun(100, func() {
			_ = d.Step(e, 1)
		})

		assert.Equal(t, allocations, 0.0)
	})
}

func start(t *testing.T, scene engine.Scene) *engine.Engine {
	t.Helper()
	e, err := engine.New(setup(scene))
	assert.NoError(t, err)

	return e
}

func setup(scene engine.Scene) engine.Setup {
	return func(engine.Services) (engine.Scene, error) {
		return scene, nil
	}
}

func hello(engine.Services) (engine.Scene, error) {
	return &scripted{}, nil
}

func failing(engine.Services) (engine.Scene, error) {
	return nil, errSetup
}

// scripted is a scene that counts its ticks, logs its calls when given a log, and clears the
// screen.
type scripted struct {
	log   *[]string
	ticks int
}

func (s *scripted) Tick(*engine.Context) {
	s.note("tick")
	s.ticks++
}

func (s *scripted) Draw(list *render.List) {
	s.note("draw")
	list.Clear(dark)
}

func (s *scripted) note(event string) {
	if s.log != nil {
		*s.log = append(*s.log, event)
	}
}
