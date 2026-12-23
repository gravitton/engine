package engine_test

import (
	"fmt"
	"image/color"
	"log"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// tick is the duration of a tick of the engine.
const tick = time.Second / 60

// The actions the tests bind.
const (
	_ input.Action = iota
	jump
	pause
	back
	fire
)

var _ driver.Handler = (*engine.Engine)(nil)

func TestNew(t *testing.T) {
	t.Run("calls setup once, running no frame", func(t *testing.T) {
		var events []string
		calls := 0
		_, err := engine.New(engine.Config{}, func(engine.Services) (engine.Scene, error) {
			calls++

			return &scripted{events: &events}, nil
		}, driver.Features{})

		assert.NoError(t, err)
		assert.Equal(t, calls, 1)
		assert.Empty(t, events)
	})
	t.Run("seeds the random source of the context by the config", func(t *testing.T) {
		assert.Equal(t, drawn(t, 7), drawn(t, 7))
		assert.NotEqual(t, drawn(t, 8), drawn(t, 7))
	})
	t.Run("returns the error of setup", func(t *testing.T) {
		e, err := engine.New(engine.Config{}, failing, driver.Features{})

		assert.ErrorIs(t, err, errSetup)
		assert.Nil(t, e)
	})
	t.Run("returns ErrNoScene for a setup without a scene", func(t *testing.T) {
		e, err := engine.New(engine.Config{}, setup(nil), driver.Features{})

		assert.ErrorIs(t, err, engine.ErrNoScene)
		assert.Nil(t, e)
	})
}

func TestEngine_Frame(t *testing.T) {
	t.Run("resets the frame first", func(t *testing.T) {
		g := start(t, &scripted{})

		g.step(3)
		assert.Equal(t, g.Frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
	})
	t.Run("quits on a close request, ticking and presenting nothing", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.step(1)
		g.Input.Close = true

		g.quits(1)
		assert.Empty(t, g.Frame.Clears)
		assert.Equal(t, scene.ticks, 1)
	})
	t.Run("exits every scene, top first, as the game ends", func(t *testing.T) {
		var events []string
		b := toldOf("b", &events)
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepNone)}
		g := start(t, a)
		g.step(1)
		events = nil
		g.Input.Close = true

		g.quits(1)
		assert.Equal(t, events, []string{"b exit", "a exit"})
	})
	t.Run("drops what the scenes queue as they exit at the end", func(t *testing.T) {
		var events []string
		a := toldOf("a", &events)
		a.exiting = push(toldOf("b", &events), engine.KeepNone)
		g := start(t, a)
		g.step(1)
		g.Input.Close = true
		g.quits(1)
		g.Input.Close = false

		g.quits(1)
		assert.Equal(t, events, []string{"a enter", "a tick", "a draw", "a exit"})
	})
	t.Run("ticks the scene, then fills the frame with what it draws", func(t *testing.T) {
		var events []string
		g := start(t, &scripted{name: "a", events: &events})

		g.step(1)
		assert.Equal(t, events, []string{"a tick", "a draw"})
		assert.Equal(t, g.Frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
		assert.Length(t, g.Frame.Vertices, 4)
	})
	t.Run("runs no tick in a frame shorter than a tick, and draws it all the same", func(t *testing.T) {
		var events []string
		scene := &scripted{name: "a", events: &events}
		g := start(t, scene)
		g.step(1)
		g.Input.Elapsed = tick / 2

		g.step(1)
		assert.Equal(t, events, []string{"a tick", "a draw", "a draw"})
		assert.Equal(t, scene.alpha, 0.5)
	})
	t.Run("enters the first scene at the start of the first tick, drawing nothing before it", func(t *testing.T) {
		var events []string
		g := start(t, toldOf("a", &events))
		g.Input.Elapsed = tick / 2
		g.step(1)
		assert.Empty(t, events)
		assert.Empty(t, g.Frame.Vertices)

		g.step(1)
		assert.Equal(t, events, []string{"a enter", "a tick", "a draw"})
	})
	t.Run("gives the first scene the screen and the random source as it enters", func(t *testing.T) {
		var screen geom.Size[int]
		var number int
		scene := toldOf("a", nil)
		scene.entering = func(context *engine.Context) {
			screen, number = context.Screen, context.Random.IntN(1<<30)
		}
		g := start(t, scene)
		g.Input.Screen = geom.Sz(800, 600)

		g.step(1)
		assert.Equal(t, screen, geom.Sz(800, 600))
		assert.Equal(t, number, drawn(t, 0)[0])
	})
	t.Run("runs the ticks the time of a frame owes, carrying the rest to the next", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Elapsed = tick + tick/2

		g.step(1)
		assert.Equal(t, scene.ticks, 1)
		g.step(1)
		assert.Equal(t, scene.ticks, 3)
	})
	t.Run("runs at most four ticks after a hitch", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Elapsed = time.Second

		g.step(1)
		assert.Equal(t, scene.ticks, 4)
		assert.Equal(t, scene.alpha, 0.0)
	})
	t.Run("drops the time beyond the four ticks, keeping none of it for later", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Elapsed = time.Second
		g.step(1)
		g.Input.Elapsed = tick / 2

		g.step(1)
		assert.Equal(t, scene.ticks, 4)
		assert.Equal(t, scene.alpha, 0.5)
	})
	t.Run("runs no tick for a negative time", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Elapsed = -time.Second

		g.step(1)
		assert.Equal(t, scene.ticks, 0)
		assert.Equal(t, scene.alpha, 0.0)
	})
	t.Run("quits in the tick that pops the last scene, running no further tick", func(t *testing.T) {
		scene := &scripted{script: script{2: pop}}
		g := start(t, scene)
		g.Input.Elapsed = 4 * tick

		g.quits(1)
		assert.Equal(t, scene.ticks, 2)
	})
	t.Run("quits once the last scene is popped, presenting nothing", func(t *testing.T) {
		g := start(t, &scripted{script: script{2: pop}})

		g.step(1)
		g.quits(1)
		assert.Empty(t, g.Frame.Clears)
		g.quits(1)
	})
	t.Run("draws the top scene the fraction of a tick past its last", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Elapsed = tick + tick/2

		g.step(1)
		assert.Equal(t, scene.alpha, 0.5)
	})
	t.Run("draws the scenes kept drawn below at their last tick", func(t *testing.T) {
		b := &scripted{}
		a := &scripted{script: script{1: push(b, engine.KeepBelowDrawn)}}
		g := start(t, a)
		g.Input.Elapsed = tick + tick/2

		g.step(1)
		assert.Equal(t, a.alpha, 1.0)
		assert.Equal(t, b.alpha, 0.5)
	})
	t.Run("draws the scenes kept ticking below at the fraction of a tick past their last", func(t *testing.T) {
		b := &scripted{}
		a := &scripted{script: script{1: push(b, engine.KeepBelowDrawn|engine.KeepBelowTicking)}}
		g := start(t, a)
		g.Input.Elapsed = tick + tick/2

		g.step(1)
		assert.Equal(t, a.alpha, 0.5)
		assert.Equal(t, b.alpha, 0.5)
	})
	t.Run("gives every tick the screen", func(t *testing.T) {
		var screens []geom.Size[int]
		scene := &scripted{every: func(context *engine.Context) {
			screens = append(screens, context.Screen)
		}}
		g := start(t, scene)
		g.Input.Elapsed = 2 * tick
		g.Input.Screen = geom.Sz(800, 600)

		g.step(1)
		assert.Equal(t, screens, []geom.Size[int]{geom.Sz(800, 600), geom.Sz(800, 600)})
	})
	t.Run("gives every tick the screen and the cursor in points of the scale", func(t *testing.T) {
		var screen geom.Size[int]
		scene := &scripted{every: func(context *engine.Context) {
			screen = context.Screen
		}}
		g := start(t, scene)
		g.Input.Screen, g.Input.Scale, g.Input.Cursor = geom.Sz(800, 600), 2, geom.Pt(10.0, 20.0)

		g.step(1)
		assert.Equal(t, screen, geom.Sz(400, 300))
		assert.Equal(t, scene.inputs[0].Mouse.Cursor, geom.Pt(5.0, 10.0))
	})
	t.Run("gives every tick the keys held and the cursor", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Elapsed = 2 * tick
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.Input.Cursor = geom.Pt(10.0, 20.0)

		g.step(1)
		for _, state := range scene.inputs {
			assert.Equal(t, state.Keys.Held, input.SetOf(input.KeySpace))
			assert.Equal(t, state.Mouse.Cursor, geom.Pt(10.0, 20.0))
		}
	})
	t.Run("gives a press and a scroll to the first tick of the frame alone", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Elapsed = 2 * tick
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Input.Wheel = geom.Vec(0.0, 1.0)

		g.step(1)
		assert.Equal(t, scene.inputs[0].Mouse.Pressed, input.SetOf(input.MouseButtonLeft))
		assert.Equal(t, scene.inputs[0].Mouse.Wheel, geom.Vec(0.0, 1.0))
		assert.Equal(t, scene.inputs[1].Mouse.Pressed, input.Set[input.MouseButton]{})
		assert.Equal(t, scene.inputs[1].Mouse.Wheel, geom.Vector[float64]{})
	})
	t.Run("gives a release to the first tick after the key goes up", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(1)
		g.Input.Keys = input.Set[input.Key]{}

		g.step(1)
		assert.Equal(t, scene.inputs[1].Keys, input.Buttons[input.Key]{Released: input.SetOf(input.KeySpace)})
	})
	t.Run("keeps the press, the release and the scroll of a frame that runs no tick for the next tick", func(t *testing.T) {
		scene := &scripted{}
		g := start(t, scene)
		g.Input.Elapsed = tick / 2
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.Input.Wheel = geom.Vec(0.0, 1.0)
		g.step(1)
		g.Input.Keys = input.Set[input.Key]{}

		g.step(1)
		assert.Equal(t, scene.inputs[0].Keys, input.Buttons[input.Key]{
			Pressed:  input.SetOf(input.KeySpace),
			Released: input.SetOf(input.KeySpace),
		})
		assert.Equal(t, scene.inputs[0].Mouse.Wheel, geom.Vec(0.0, 2.0))
	})
	t.Run("gives every tick the actions its scene binds", func(t *testing.T) {
		scene := &scripted{bindings: bindingsOf(jump, input.KeySpace)}
		g := start(t, scene)
		g.Input.Keys = input.SetOf(input.KeySpace)

		g.step(2)
		assert.Equal(t, scene.actions[0].Buttons, input.Buttons[input.Action]{Held: input.SetOf(jump), Pressed: input.SetOf(jump)})
		assert.Equal(t, scene.actions[1].Buttons, input.Buttons[input.Action]{Held: input.SetOf(jump)})
	})
	t.Run("reads the bindings of the top scene first, hiding what they bind from the scenes ticking below", func(t *testing.T) {
		top := &scripted{bindings: bindingsOf(back, input.KeyEscape)}
		below := &scripted{bindings: bindingsOf(jump, input.KeySpace), script: script{1: push(top, engine.KeepBelowTicking)}}
		below.bindings.BindKeys(pause, input.KeyEscape)
		g := start(t, below)
		g.step(1)
		g.Input.Keys = input.SetOf(input.KeySpace, input.KeyEscape)

		g.step(1)
		assert.Equal(t, top.actions[0].Held, input.SetOf(back))
		assert.Equal(t, below.actions[1].Held, input.SetOf(jump))
	})
	t.Run("gives each scene its own actions, numbered as it numbers them", func(t *testing.T) {
		top := &scripted{bindings: bindingsOf(jump, input.KeyEscape)}
		below := &scripted{bindings: bindingsOf(jump, input.KeySpace), script: script{1: push(top, engine.KeepBelowTicking)}}
		g := start(t, below)
		g.step(1)
		g.Input.Keys = input.SetOf(input.KeyEscape)

		g.step(1)
		assert.Equal(t, top.actions[0].Held, input.SetOf(jump))
		assert.True(t, below.actions[1].Held.IsEmpty())
	})
	t.Run("gives the scenes ticking below the input without the devices a scene above claims", func(t *testing.T) {
		top := &claiming{scripted: &scripted{}, devices: input.SetOf(input.DeviceMouse)}
		below := &scripted{script: script{1: push(top, engine.KeepBelowTicking)}}
		g := start(t, below)
		g.step(1)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)

		g.step(1)
		assert.Equal(t, top.inputs[0].Mouse.Held, input.SetOf(input.MouseButtonLeft))
		assert.True(t, below.inputs[1].Mouse.Held.IsEmpty())
		assert.Equal(t, below.inputs[1].Keys.Held, input.SetOf(input.KeySpace))
	})
	t.Run("hides the devices a scene claims from the bindings of the scenes ticking below", func(t *testing.T) {
		top := &claiming{scripted: &scripted{}, devices: input.SetOf(input.DeviceMouse)}
		below := &scripted{bindings: bindingsOf(jump, input.KeySpace), script: script{1: push(top, engine.KeepBelowTicking)}}
		below.bindings.BindMouse(fire, input.MouseButtonLeft)
		g := start(t, below)
		g.step(1)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)

		g.step(1)
		assert.Equal(t, below.actions[1].Held, input.SetOf(jump))
	})
	t.Run("asks a scene for its claim with the input the scenes above leave", func(t *testing.T) {
		top := &claiming{scripted: &scripted{}, devices: input.SetOf(input.DeviceMouse)}
		middle := &claiming{scripted: &scripted{script: script{1: push(top, engine.KeepBelowTicking)}}}
		below := &scripted{script: script{1: push(middle, engine.KeepBelowTicking)}}
		g := start(t, below)
		g.step(2)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)

		g.step(1)
		assert.True(t, middle.asked[len(middle.asked)-1].Mouse.Held.IsEmpty())
		assert.Equal(t, top.asked[len(top.asked)-1].Mouse.Held, input.SetOf(input.MouseButtonLeft))
	})
	t.Run("reads no bindings of a scene that does not tick", func(t *testing.T) {
		top := &scripted{}
		below := &scripted{bindings: bindingsOf(jump, input.KeySpace), script: script{1: push(top, engine.KeepBelowDrawn)}}
		g := start(t, below)
		g.step(1)
		g.Input.Keys = input.SetOf(input.KeySpace)

		g.step(1)
		assert.True(t, top.actions[0].Held.IsEmpty())
	})
	t.Run("holds an action of a scene pushed by a key it binds, without pressing it", func(t *testing.T) {
		top := &scripted{bindings: bindingsOf(back, input.KeyEscape)}
		below := &scripted{bindings: bindingsOf(pause, input.KeyEscape), script: script{1: push(top, engine.KeepNone)}}
		g := start(t, below)
		g.Input.Keys = input.SetOf(input.KeyEscape)

		g.step(2)
		assert.Equal(t, below.actions[0].Pressed, input.SetOf(pause))
		assert.Equal(t, top.actions[0].Buttons, input.Buttons[input.Action]{Held: input.SetOf(back)})
	})
	t.Run("gives the recorder what the scenes drew", func(t *testing.T) {
		b := &scripted{order: 2}
		a := &scripted{script: script{1: push(b, engine.KeepBelowDrawn)}}
		g := start(t, a)

		g.step(1)
		assert.Equal(t, g.recording.Clears, []draw.Clear{{Color: dark}, {Color: dark}})
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: unit, Transform: drawnAt(0), Style: draw.Style{}},
			{Sprite: unit, Transform: drawnAt(2), Style: draw.Style{Order: 2}, Layer: 1},
		})
	})
	t.Run("allocates nothing in the steady state", func(t *testing.T) {
		b := &scripted{bindings: bindingsOf(back, input.KeyEscape)}
		a := &scripted{bindings: bindingsOf(jump, input.KeySpace)}
		g := start(t, a)
		g.Input.Keys = input.SetOf(input.KeySpace, input.KeyEscape)
		a.every = push(b, engine.KeepBelowDrawn)
		b.every = pop
		g.step(2)
		for _, s := range []*scripted{a, b} {
			s.inputs = make([]input.State, 0, 512)
			s.actions = make([]input.Actions, 0, 512)
		}

		assert.Allocates(t, func() {
			g.step(2)
		}, 0)
	})
}

func BenchmarkEngine_Frame(b *testing.B) {
	e, err := engine.New(engine.Config{}, setup(&crowded{}), driver.Features{})
	assert.NoError(b, err)
	d := headless.New()
	for b.Loop() {
		if err := d.Step(e, 1); err != nil {
			b.Fatal(err)
		}
	}
}

func TestEngine_IsSettled(t *testing.T) {
	passing := &transition{}
	g := start(t, &scripted{script: script{2: func(context *engine.Context) {
		context.Scenes.Push(passing, engine.KeepNone)
	}}})

	assert.False(t, g.engine.IsSettled(), "before the first scene enters: ")
	g.step(1)
	assert.True(t, g.engine.IsSettled(), "with no Settler on the stack: ")
	g.step(1)
	assert.False(t, g.engine.IsSettled(), "with one going on to another: ")
	passing.settled = true
	assert.True(t, g.engine.IsSettled(), "with one that is done: ")
}

func TestEngine_Timeline(t *testing.T) {
	var c engine.Capture
	s := countedOf(nil)
	g := start(t, s)
	g.engine.Timeline().Capture(&c)
	g.step(3)
	g.engine.Timeline().Restore(&c)
	g.step(1)

	assert.Equal(t, s.count, int64(1))
}

func ExampleNew() {
	d := headless.New()

	recording := &engine.LastFrame{}

	e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		services.Watchers.Add(recording)

		return &scripted{}, nil
	}, driver.Features{})
	if err != nil {
		log.Fatal(err)
	}

	err = d.Step(e, 1)
	fmt.Println(err, recording.Clears, d.Frame.Clears)
	// Output: <nil> [{0 #181828ff}] [{0 {24 24 40 255}}]
}

// claiming is a scripted scene that claims the devices, and keeps the input it is asked with.
type claiming struct {
	*scripted
	devices input.Set[input.Device]
	asked   []input.State
}

func (c *claiming) Claim(state input.State) input.Set[input.Device] {
	c.asked = append(c.asked, state)

	return c.devices
}

// action is what a scripted scene does in a tick.
type action func(context *engine.Context)

// script is what a scripted scene does on the tick of each number, counted from one.
type script map[int]action

// scripted is a scene that runs the action its script holds for each tick number, and its every
// action on every tick; it reads its input through its bindings, clears the screen, draws one
// sprite at its order, keeps the alpha of its last draw and the input and actions of every tick,
// and notes its calls in its events when given them.
type scripted struct {
	name     string
	events   *[]string
	order    int32
	script   script
	every    action
	bindings *input.Bindings
	ticks    int
	inputs   []input.State
	actions  []input.Actions
	alpha    float64
}

func (s *scripted) Bindings() *input.Bindings {
	return s.bindings
}

func (s *scripted) Tick(context *engine.Context) {
	s.ticks++
	s.inputs = append(s.inputs, context.Input)
	s.actions = append(s.actions, context.Actions)
	s.note("tick")
	if step, ok := s.script[s.ticks]; ok {
		step(context)
	}
	if s.every != nil {
		s.every(context)
	}
}

func (s *scripted) Draw(screen *engine.Screen, alpha float64) {
	s.note("draw")
	s.alpha = alpha
	screen.Clear(dark)
	screen.Draw(unit, at(float64(s.order)), draw.Style{Order: s.order})
}

func (s *scripted) note(event string) {
	if s.events != nil {
		*s.events = append(*s.events, s.name+" "+event)
	}
}

// transition is a scene that goes on to another until it is settled.
type transition struct {
	settled bool
}

func (n *transition) IsSettled() bool {
	return n.settled
}

func (n *transition) Tick(*engine.Context) {
}

func (n *transition) Draw(*engine.Screen, float64) {
}

// at returns the transform a scene draws a sprite under, moved along x.
func at(x float64) geom.Matrix[float64] {
	return geom.TranslationMatrix[float64](x, 0)
}

// drawn returns the numbers the first tick of a game of the seed draws from its random source.
func drawn(t *testing.T, seed uint64) [4]int {
	t.Helper()
	var numbers [4]int
	s := &scripted{script: script{1: func(context *engine.Context) {
		for i := range numbers {
			numbers[i] = context.Random.IntN(1 << 30)
		}
	}}}
	startWith(t, engine.Config{Seed: seed}, s).step(1)

	return numbers
}

// game is a game run by a headless driver: the engine started with a scene, and the recording of
// what it draws when start made one.
type game struct {
	*headless.Driver
	t         *testing.T
	engine    *engine.Engine
	recording *engine.LastFrame
}

// step runs the given number of display frames of the game, failing the test on an error.
func (g *game) step(frames int) {
	g.t.Helper()
	assert.NoError(g.t, g.Step(g.engine, frames))
}

// quits runs the given number of display frames of the game, failing the test unless the last
// one quits.
func (g *game) quits(frames int) {
	g.t.Helper()
	assert.ErrorIs(g.t, g.Step(g.engine, frames), driver.ErrQuit)
}

// startWith returns the game of the config that starts with the scene, its frames a tick long,
// with no recording of its own.
func startWith(t *testing.T, config engine.Config, scene engine.Scene) *game {
	t.Helper()
	e, err := engine.New(config, setup(scene), driver.Features{})
	assert.NoError(t, err)

	return &game{Driver: screened(), t: t, engine: e}
}

// startWatched returns the game that starts with the scene, its frames a tick long and watched by
// the watcher.
func startWatched(t *testing.T, watcher engine.FrameWatcher, scene engine.Scene) *game {
	t.Helper()
	e, err := engine.New(engine.Config{}, watching(watcher, scene), driver.Features{})
	assert.NoError(t, err)

	return &game{Driver: screened(), t: t, engine: e}
}

// screened returns a headless driver of a screen of a few pixels, so what a frame draws on it
// reaches the frame.
func screened() *headless.Driver {
	d := headless.New()
	d.Input.Screen = geom.Sz(64, 64)

	return d
}

func setup(scene engine.Scene) engine.Setup {
	return func(engine.Services) (engine.Scene, error) {
		return scene, nil
	}
}

// watching returns the setup of the scene that adds the watcher to the watchers of the game.
func watching(watcher engine.FrameWatcher, scene engine.Scene) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		services.Watchers.Add(watcher)

		return scene, nil
	}
}

// start returns the game that starts with the scene, its frames a tick long.
func start(t *testing.T, scene engine.Scene) *game {
	t.Helper()
	recording := &engine.LastFrame{}
	g := startWatched(t, recording, scene)
	g.recording = recording

	return g
}

// crowded is a scene that draws a frame of a game: two thousand sprites, and fifty capsules filled
// and fifty stroked.
type crowded struct {
	capsule draw.Path
}

func (c *crowded) Tick(*engine.Context) {
}

func (c *crowded) Draw(screen *engine.Screen, _ float64) {
	if c.capsule.IsEmpty() {
		c.capsule.Capsule(geom.Cap(geom.Pt(0.0, 0.0), geom.Pt(40.0, 0.0), 10))
	}
	screen.Clear(dark)
	for i := range 2000 {
		screen.Draw(unit, at(float64(i%100)), draw.Style{Order: int32(i % 3)})
	}
	for i := range 50 {
		screen.Fill(&c.capsule, at(float64(i)), draw.Style{})
		screen.Stroke(&c.capsule, draw.Stroke{Width: 2, Join: draw.JoinRound}, at(float64(i)), draw.Style{})
	}
}

func failing(engine.Services) (engine.Scene, error) {
	return nil, errSetup
}

// told is a scripted scene told when it enters, exits, pauses and resumes, noting each in its
// events; it runs its entering and exiting actions as it enters and exits, and fails to enter
// with its failure.
type told struct {
	scripted
	entering action
	exiting  action
	failure  error
}

func (s *told) Enter(context *engine.Context) error {
	s.note("enter")
	if s.entering != nil {
		s.entering(context)
	}

	return s.failure
}

func (s *told) Exit(context *engine.Context) {
	s.note("exit")
	if s.exiting != nil {
		s.exiting(context)
	}
}

func (s *told) Pause(*engine.Context) {
	s.note("pause")
}

func (s *told) Resume(*engine.Context) {
	s.note("resume")
}

// toldOf returns the told scene of the name, noting its calls in the events when given them.
func toldOf(name string, events *[]string) *told {
	return &told{scripted: scripted{name: name, events: events}}
}

func push(scene engine.Scene, flags engine.SceneFlags) action {
	return func(context *engine.Context) {
		context.Scenes.Push(scene, flags)
	}
}

func replace(scene engine.Scene, flags engine.SceneFlags) action {
	return func(context *engine.Context) {
		context.Scenes.Replace(scene, flags)
	}
}

func replaceBelow(scene engine.Scene, flags engine.SceneFlags) action {
	return func(context *engine.Context) {
		context.Scenes.ReplaceBelow(scene, flags)
	}
}

func pop(context *engine.Context) {
	context.Scenes.Pop()
}

// bindingsOf returns the bindings of the keys to the action.
func bindingsOf(action input.Action, keys ...input.Key) *input.Bindings {
	var bindings input.Bindings
	bindings.BindKeys(action, keys...)

	return &bindings
}

// drawnAt returns the transform of at as a command records it.
func drawnAt(x float64) geom.Matrix[float32] {
	return at(x).Cast[float32]()
}

// layers returns the layers of the sprites the recording kept, in the order recorded.
func layers(recording *engine.LastFrame) []uint32 {
	var result []uint32
	for _, c := range recording.Commands {
		result = append(result, c.Layer)
	}

	return result
}

// sceneFunc is a scene that draws with the function and does nothing in a tick.
type sceneFunc func(screen *engine.Screen)

func (s sceneFunc) Tick(*engine.Context) {
}

func (s sceneFunc) Draw(screen *engine.Screen, _ float64) {
	s(screen)
}

// watcherFunc is a watcher that calls the function with the drawing.
type watcherFunc func(drawing engine.Drawing)

func (w watcherFunc) Watch(drawing engine.Drawing, _ []audio.Play, _ engine.FrameStatistics) {
	w(drawing)
}

var (
	dark              = draw.RGB(24, 24, 40)
	darkPremultiplied = color.RGBA{R: 24, G: 24, B: 40, A: 255}
	faint             = draw.NRGBA(128, 0, 0, 64)
	unit              = draw.UnitSprite()
	target            = draw.Texture{ID: 9, Size: geom.Sz(16, 8), Target: true}
	box               = func() draw.Path {
		var path draw.Path
		path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))

		return path
	}()

	errSetup = errors.New("setup")
)
