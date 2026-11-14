package engine_test

import (
	"errors"
	"fmt"
	"image/color"
	"log"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	geom "github.com/gravitton/geometry"
)

var _ driver.Handler = (*engine.Engine)(nil)

var (
	dark              = color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	darkPremultiplied = color.RGBA{R: 24, G: 24, B: 40, A: 255}
	faint             = color.NRGBA{R: 128, A: 64}
	unit              = draw.Solid(geom.Sz(1, 1))
)

var errSetup = errors.New("setup")

// tick is the duration of a tick of the engine.
const tick = time.Second / 60

func TestNew(t *testing.T) {
	t.Run("calls setup once, running no frame", func(t *testing.T) {
		var log []string
		calls := 0
		_, err := engine.New(engine.Config{}, func(engine.Services) (engine.Scene, error) {
			calls++

			return &scripted{log: &log}, nil
		})

		assert.NoError(t, err)
		assert.Equal(t, calls, 1)
		assert.Empty(t, log)
	})
	t.Run("returns the error of setup", func(t *testing.T) {
		e, err := engine.New(engine.Config{}, failing)

		assert.ErrorIs(t, err, errSetup)
		assert.Nil(t, e)
	})
	t.Run("returns ErrNoScene for a setup without a scene", func(t *testing.T) {
		e, err := engine.New(engine.Config{}, setup(nil))

		assert.ErrorIs(t, err, engine.ErrNoScene)
		assert.Nil(t, e)
	})
}

func ExampleNew() {
	d := headless.New()

	recording := &engine.Recording{}

	e, err := engine.New(engine.Config{Recorder: recording}, hello)
	if err != nil {
		log.Fatal(err)
	}

	err = d.Step(e, 1)
	fmt.Println(err, recording.Clears, d.Frame.Clears)
	// Output: <nil> [{24 24 40 255}] [{{24 24 40 255}}]
}

func TestEngine_Frame(t *testing.T) {
	t.Run("resets the frame first", func(t *testing.T) {
		d := headless.New()

		assert.NoError(t, d.Step(start(t, &scripted{}), 3))
		assert.Equal(t, d.Frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
	})
	t.Run("quits on a close request, ticking and presenting nothing", func(t *testing.T) {
		d := headless.New()
		scene := &scripted{}
		e := start(t, scene)
		assert.NoError(t, d.Step(e, 1))
		d.Input.Close = true

		assert.ErrorIs(t, d.Step(e, 1), driver.ErrQuit)
		assert.Empty(t, d.Frame.Clears)
		assert.Equal(t, scene.ticks, 1)
	})
	t.Run("ticks the scene, then fills the frame with what it draws", func(t *testing.T) {
		var log []string
		d := headless.New()

		assert.NoError(t, d.Step(start(t, &scripted{name: "a", log: &log}), 1))
		assert.Equal(t, log, []string{"a tick", "a draw"})
		assert.Equal(t, d.Frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
		assert.Length(t, d.Frame.Vertices, 4)
	})
	t.Run("runs no tick in a frame shorter than a tick, and draws it all the same", func(t *testing.T) {
		var log []string
		d := headless.New()
		d.Input.Elapsed = tick / 2
		scene := &scripted{name: "a", log: &log}

		assert.NoError(t, d.Step(start(t, scene), 1))
		assert.Equal(t, log, []string{"a draw"})
		assert.Equal(t, scene.alpha, 0.5)
	})
	t.Run("runs the ticks the time of a frame owes, carrying the rest to the next", func(t *testing.T) {
		d := headless.New()
		d.Input.Elapsed = tick + tick/2
		scene := &scripted{}
		e := start(t, scene)

		assert.NoError(t, d.Step(e, 1))
		assert.Equal(t, scene.ticks, 1)
		assert.NoError(t, d.Step(e, 1))
		assert.Equal(t, scene.ticks, 3)
	})
	t.Run("runs at most four ticks after a hitch", func(t *testing.T) {
		d := headless.New()
		d.Input.Elapsed = time.Second
		scene := &scripted{}

		assert.NoError(t, d.Step(start(t, scene), 1))
		assert.Equal(t, scene.ticks, 4)
		assert.Equal(t, scene.alpha, 0.0)
	})
	t.Run("drops the time beyond the four ticks, keeping none of it for later", func(t *testing.T) {
		d := headless.New()
		d.Input.Elapsed = time.Second
		scene := &scripted{}
		e := start(t, scene)
		assert.NoError(t, d.Step(e, 1))
		d.Input.Elapsed = tick / 2

		assert.NoError(t, d.Step(e, 1))
		assert.Equal(t, scene.ticks, 4)
		assert.Equal(t, scene.alpha, 0.5)
	})
	t.Run("runs no tick for a negative time", func(t *testing.T) {
		d := headless.New()
		d.Input.Elapsed = -time.Second
		scene := &scripted{}

		assert.NoError(t, d.Step(start(t, scene), 1))
		assert.Equal(t, scene.ticks, 0)
		assert.Equal(t, scene.alpha, 0.0)
	})
	t.Run("quits in the tick that pops the last scene, running no further tick", func(t *testing.T) {
		d := headless.New()
		d.Input.Elapsed = 4 * tick
		scene := &scripted{script: map[int]func(*engine.Context){2: pop}}

		assert.ErrorIs(t, d.Step(start(t, scene), 1), driver.ErrQuit)
		assert.Equal(t, scene.ticks, 2)
	})
	t.Run("quits once the last scene is popped, presenting nothing", func(t *testing.T) {
		d := headless.New()
		e := start(t, &scripted{script: map[int]func(*engine.Context){2: pop}})

		assert.NoError(t, d.Step(e, 1))
		assert.ErrorIs(t, d.Step(e, 1), driver.ErrQuit)
		assert.Empty(t, d.Frame.Clears)
		assert.ErrorIs(t, d.Step(e, 1), driver.ErrQuit)
	})
	t.Run("draws the top scene the fraction of a tick past its last", func(t *testing.T) {
		d := headless.New()
		d.Input.Elapsed = tick + tick/2
		scene := &scripted{}

		assert.NoError(t, d.Step(start(t, scene), 1))
		assert.Equal(t, scene.alpha, 0.5)
	})
	t.Run("draws the scenes kept drawn below at their last tick", func(t *testing.T) {
		d := headless.New()
		d.Input.Elapsed = tick + tick/2
		b := &scripted{}
		a := &scripted{script: map[int]func(*engine.Context){1: push(b, engine.KeepBelowDrawn)}}

		assert.NoError(t, d.Step(start(t, a), 1))
		assert.Equal(t, a.alpha, 1.0)
		assert.Equal(t, b.alpha, 0.5)
	})
	t.Run("draws the scenes kept ticking below at the fraction of a tick past their last", func(t *testing.T) {
		d := headless.New()
		d.Input.Elapsed = tick + tick/2
		b := &scripted{}
		a := &scripted{script: map[int]func(*engine.Context){1: push(b, engine.KeepBelowDrawn|engine.KeepBelowTicking)}}

		assert.NoError(t, d.Step(start(t, a), 1))
		assert.Equal(t, a.alpha, 0.5)
		assert.Equal(t, b.alpha, 0.5)
	})
	t.Run("gives the recorder what the scenes drew", func(t *testing.T) {
		d := headless.New()
		recording := &engine.Recording{}
		b := &scripted{order: 2}
		a := &scripted{script: map[int]func(*engine.Context){1: push(b, engine.KeepBelowDrawn)}}
		e, err := engine.New(engine.Config{Recorder: recording}, setup(a))
		assert.NoError(t, err)

		assert.NoError(t, d.Step(e, 1))
		assert.Equal(t, recording.Clears, []color.NRGBA{dark, dark})
		assert.Equal(t, recording.Commands, []draw.Command{
			{Sprite: unit, Transform: at(0), Style: draw.Style{}},
			{Sprite: unit, Transform: at(2), Style: draw.Style{Order: 2}, Layer: 1},
		})
	})
	t.Run("allocates nothing in the steady state", func(t *testing.T) {
		d := headless.New()
		b := &scripted{}
		a := &scripted{}
		e, err := engine.New(engine.Config{Recorder: &engine.Recording{}}, setup(a))
		assert.NoError(t, err)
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
	e, err := engine.New(engine.Config{}, setup(scene))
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
// step on every tick; it clears the screen, draws one sprite at its order, keeps the alpha of its
// last draw, and logs its calls when given a log.
type scripted struct {
	name   string
	log    *[]string
	order  int32
	script map[int]func(*engine.Context)
	every  func(*engine.Context)
	ticks  int
	alpha  float64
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

func (s *scripted) Draw(canvas *engine.Canvas, alpha float64) {
	s.note("draw")
	s.alpha = alpha
	canvas.Clear(dark)
	canvas.Sprite(draw.Solid(geom.Sz(1, 1)), geom.TranslationMatrix(float32(s.order), 0), draw.Style{Order: s.order})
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

func orders(frame driver.Frame) []float32 {
	var xs []float32
	for i := 0; i < len(frame.Vertices); i += 4 {
		xs = append(xs, (frame.Vertices[i].Position.X+frame.Vertices[i+2].Position.X)/2)
	}

	return xs
}
