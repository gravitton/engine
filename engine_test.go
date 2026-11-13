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

		assert.NoError(t, d.Step(start(t, &scripted{name: "a", log: &log}), 1))
		assert.Equal(t, log, []string{"a tick", "a draw"})
		assert.Equal(t, d.Frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
	})
	t.Run("resets the frame first", func(t *testing.T) {
		d := &headless.Driver{}

		assert.NoError(t, d.Step(start(t, &scripted{}), 3))
		assert.Equal(t, d.Frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
	})
	t.Run("quits once the last scene is popped, presenting nothing", func(t *testing.T) {
		d := &headless.Driver{}
		e := start(t, &scripted{script: map[int]func(*engine.Context){2: pop}})

		assert.NoError(t, d.Step(e, 1))
		assert.ErrorIs(t, d.Step(e, 1), driver.ErrQuit)
		assert.Empty(t, d.Frame.Clears)
		assert.ErrorIs(t, d.Step(e, 1), driver.ErrQuit)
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
		b := &scripted{}
		a := &scripted{}
		e := start(t, a)
		a.every = push(b, engine.KeepBelowDrawn)
		b.every = pop
		assert.NoError(t, d.Step(e, 2))

		allocations := testing.AllocsPerRun(100, func() {
			_ = d.Step(e, 2)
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

// scripted is a scene that runs the step its script holds for each tick number, and its every
// step on every tick; it clears the screen and logs its calls when given a log.
type scripted struct {
	name   string
	log    *[]string
	script map[int]func(*engine.Context)
	every  func(*engine.Context)
	ticks  int
}

func (s *scripted) Tick(context *engine.Context) {
	s.ticks++
	s.note("tick")
	if step, ok := s.script[s.ticks]; ok {
		step(context)
	}
	if s.every != nil {
		s.every(context)
	}
}

func (s *scripted) Draw(list *render.List) {
	s.note("draw")
	list.Clear(dark)
}

func (s *scripted) note(event string) {
	if s.log != nil {
		*s.log = append(*s.log, s.name+" "+event)
	}
}

func push(scene engine.Scene, flags engine.SceneFlags) func(*engine.Context) {
	return func(context *engine.Context) {
		context.Scenes.Push(scene, flags)
	}
}

func replace(scene engine.Scene, flags engine.SceneFlags) func(*engine.Context) {
	return func(context *engine.Context) {
		context.Scenes.Replace(scene, flags)
	}
}

func pop(context *engine.Context) {
	context.Scenes.Pop()
}
