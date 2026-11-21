package engine

import (
	"fmt"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/clock"
	"github.com/gravitton/engine/internal/journal"
	"github.com/gravitton/engine/internal/render"
	"github.com/gravitton/engine/internal/tracker"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/engine/snapshot"
	geom "github.com/gravitton/geometry"
)

const (
	// tickRate is the number of ticks per second.
	tickRate = 60
	// maxTicksPerFrame bounds the catch-up ticks of a display frame after a hitch.
	maxTicksPerFrame = 4
)

// Engine runs a stack of scenes, as the driver.Mixer of its driver. It is made by New; the zero
// value has no scene and is not ready to use.
type Engine struct {
	clock   clock.Clock
	tracker tracker.Tracker

	scenes  Scenes
	context Context
	random  random.Rand

	recording *Replay
	playing   *Replay
	player    journal.Player
	stream    snapshot.Stream

	textures Textures
	audio    Audio
	plays    []audio.Play

	screen   Screen
	renderer render.Renderer
	recorder FrameRecorder
}

// New returns the engine of the config and a stack holding the scene of setup alone, ready to be
// run by a driver, or the error of setup. It returns ErrNoScene when setup returns neither a scene
// nor an error. The window of the config is the driver's to open.
func New(config Config, setup Setup) (*Engine, error) {
	e := &Engine{
		clock:     clock.AtRate(tickRate, maxTicksPerFrame),
		recording: config.Record,
		playing:   config.Replay,
		recorder:  config.FrameRecorder,
	}
	seed := config.Seed
	if e.playing != nil {
		seed = e.playing.Seed()
		e.player = e.playing.journal.Player()
	}
	if e.recording != nil {
		e.recording.journal.Reset(seed)
	}
	e.random.Seed(seed)
	scene, err := setup(Services{Textures: &e.textures, Audio: &e.audio})
	if err != nil {
		return nil, err
	}
	if scene == nil {
		return nil, ErrNoScene
	}

	e.context.Scenes = &e.scenes
	e.context.Random = &e.random
	e.scenes.pushEntry(scene, KeepNone)

	return e, nil
}

// Frame runs one display frame: it runs the ticks the elapsed time owes, each ticking the scenes
// with the screen, the input and the actions of the tick and applying the changes of the stack
// they queued, and fills the frame with the textures created since the last frame and what the
// scenes draw between the last two ticks, which the recorder of the config is given first with the
// clips the ticks played. It returns driver.ErrQuit, presenting nothing, when the user asks to
// close the window, the stack is empty or the replay of the config has played, and an error
// matching ErrDiverged when a tick of the replay leaves another state than it left when recorded.
func (e *Engine) Frame(input *driver.Input, frame *driver.Frame) error {
	frame.Reset()
	if input.Close || e.scenes.isEmpty() {
		return driver.ErrQuit
	}

	e.tracker.Sample(input)
	e.clock.Advance(input.Elapsed)
	for e.clock.Step() {
		if e.playing != nil && e.player.IsDone() {
			return driver.ErrQuit
		}
		expected := e.read(input.Screen)
		e.scenes.tick(&e.context)
		e.tracker.Clear()
		e.scenes.apply()
		if err := e.follow(expected); err != nil {
			return err
		}
		if e.scenes.isEmpty() {
			return driver.ErrQuit
		}
	}

	e.plays = e.audio.played(e.plays)

	e.screen.reset(input.Screen)
	e.scenes.draw(&e.screen, e.clock.Alpha())
	e.record()
	e.textures.flush(frame)
	e.screen.flush(&e.renderer, frame)

	return nil
}

// Mix fills the samples with the next sound of the clips the scenes play, as the driver asks for
// it on a goroutine of its own.
func (e *Engine) Mix(samples []float32) {
	e.audio.mix(samples)
}

// read gives the tick its screen, its input and its actions: those of the replay of the config
// while it plays, and those of the driver otherwise. It returns the hash the replay recorded the
// tick with, and zero with no replay.
func (e *Engine) read(screen geom.Size[int]) uint64 {
	tick, expected := journal.Tick{Screen: screen, State: e.tracker.State()}, uint64(0)
	if e.playing != nil {
		tick, expected = e.player.Next()
	}

	e.context.Screen, e.context.Input = tick.Screen, tick.State
	e.context.Actions = e.scenes.actions(e.context.Actions, tick.State)

	return expected
}

// follow records the tick in the record of the config and checks it against the hash the replay of
// the config expects, with either set.
func (e *Engine) follow(expected uint64) error {
	if e.recording == nil && e.playing == nil {
		return nil
	}

	hash := e.hash()
	if e.recording != nil {
		e.recording.journal.Append(journal.Tick{Screen: e.context.Screen, State: e.context.Input}, hash)
	}
	if e.playing != nil && hash != expected {
		return fmt.Errorf("%w at tick %d of %d", ErrDiverged, e.player.Played(), e.playing.journal.Len())
	}

	return nil
}

// hash returns the hash of the state of the simulation.
func (e *Engine) hash() uint64 {
	e.stream = snapshot.Stream{}
	e.visit(&e.stream)

	return e.stream.Sum()
}

// visit passes the stream the state of the simulation: the random source, the actions and every
// scene on the stack that is a Snapshotter, bottom first.
func (e *Engine) visit(stream *snapshot.Stream) {
	stream.Value(&e.random)
	stream.Value(&e.context.Actions)
	for _, entry := range e.scenes.entries {
		if entry.snapshotter != nil {
			entry.snapshotter.Snapshot(stream)
		}
	}
}

// record gives the recorder of the config, if any, what the scenes drew and played in the frame.
func (e *Engine) record() {
	if e.recorder != nil {
		e.recorder.Record(e.screen.drawing, e.plays)
	}
}
