package engine

import (
	"log/slog"
	"time"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/clock"
	"github.com/gravitton/engine/internal/journal"
	"github.com/gravitton/engine/internal/render"
	"github.com/gravitton/engine/internal/storage"
	"github.com/gravitton/engine/internal/tracker"
	"github.com/gravitton/engine/internal/watch"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

const (
	// TickRate is the number of ticks of the simulation per second.
	TickRate = 60
	// maxTicksPerFrame bounds the catch-up ticks of a display frame after a hitch.
	maxTicksPerFrame = 4
)

// Engine runs a stack of scenes, as the driver.Mixer of its driver. It is made by New; the zero
// value has no scene and is not ready to use.
type Engine struct {
	clock   clock.Clock
	tracker tracker.Tracker

	first    Scene
	scenes   Scenes
	timeline Timeline
	context  Context
	random   random.Rand

	recordTo *Replay
	playFrom *Replay
	forward  bool
	resume   bool
	diverged bool
	checked  bool
	player   journal.Player
	stream   snapshot.Stream
	visitor  func(pointer any)

	textures Textures
	audio    Audio
	assets   Assets
	saves    Saves
	plays    []audio.Play
	phase    phase

	screen      Screen
	screenshots Screenshots
	window      Window
	watchers    Watchers
	statistics  FrameStatistics
	renderer    render.Renderer
}

// New returns the engine of the config with the scene of setup to enter its stack at the start of
// the first tick, ready to be run by a driver of the features, which setup is given, or the error
// of setup. It returns ErrNoScene when setup returns neither a scene nor an error. The window of
// the config is the driver's to open.
func New(config Config, setup Setup, features driver.Features) (*Engine, error) {
	e := &Engine{
		clock:    clock.AtRate(TickRate, maxTicksPerFrame),
		recordTo: config.RecordTo,
		playFrom: config.PlayFrom,
		forward:  config.FastForward,
		resume:   config.Resume,
		checked:  config.CheckHistory,
	}
	e.assets = Assets{
		files:     config.Files,
		hotReload: config.HotReload,
		watch:     watch.Every(reloadInterval, config.Files),
		textures:  &e.textures,
		audio:     &e.audio,
		phase:     &e.phase,

		loadedTextures: map[string]draw.Texture{},
		loadedClips:    map[string]audio.Clip{},
		encodedClips:   map[string]audio.Clip{},
	}
	e.context.Scenes = &e.scenes
	e.context.Timeline = &e.timeline
	e.saves = Saves{store: storage.At(config.Saves), phase: &e.phase}
	e.context.Saves = &e.saves
	e.textures.phase = &e.phase
	e.audio.phase = &e.phase
	e.watchers.phase = &e.phase
	e.context.Random = &e.random
	e.visitor = e.stream.Visit
	e.openReplays(config.Seed, int(max(config.Rewind, 0)/(time.Second/TickRate)))

	scene, err := setup(Services{Textures: &e.textures, Audio: &e.audio, Assets: &e.assets, Screenshots: &e.screenshots, Window: &e.window, Watchers: &e.watchers, Saves: &e.saves, Features: features})
	if err != nil {
		return nil, err
	}
	if scene == nil {
		return nil, ErrNoScene
	}
	e.first = scene

	return e, nil
}

// Frame runs one display frame: it loads again the files of the assets that changed, with hot
// reload on, and then runs the ticks the elapsed time owes, each ticking the scenes with the
// screen, the input and the actions of the tick and applying the changes of the stack they queued,
// and fills the frame with the textures created since the last frame and what the scenes draw
// between the last two ticks, which the watchers are then given with the clips the ticks played and
// the statistics of the frame, asking for the pixels of the screen where the screenshots were asked
// for them and keeping those the driver gave for the frame before, and asking for the window the
// game asked for. It returns driver.ErrQuit, presenting nothing, when the user asks to close the
// window, the stack is empty or the replay of the config has played, the error of a scene that
// fails to enter, ErrOtherLayout when the replay started from state laid out otherwise, before its
// first tick ticks a scene, an error matching ErrDiverged when a tick of the replay leaves another
// state than it left when recorded, and snapshot.ErrMismatch when a restore of the Timeline meets
// scenes that visit other values than they captured. Any error ends the game, every scene on the
// stack exiting, top first.
func (e *Engine) Frame(input *driver.Input, frame *driver.Frame) error {
	frame.Reset()
	e.screenshots.receive(input.Screenshot)
	e.audio.hear(input.Audio)

	if err := e.simulate(input); err != nil {
		e.scenes.end(&e.context)
		e.saves.flush(false)
		e.saves.wait()
		return err
	}
	e.present(input, frame)
	e.screenshots.request(frame)
	e.window.request(frame)

	return nil
}

// Timeline returns the history of the game, whose changes asked between frames are applied after
// the next tick.
func (e *Engine) Timeline() *Timeline {
	return &e.timeline
}

// Mix fills the samples with the next sound of the clips the scenes play, as the driver asks for it
// on a goroutine of its own.
func (e *Engine) Mix(samples []float32) {
	e.audio.mix(samples)
}

// openReplays readies the replay of the config to play and its record to record, and seeds the
// random source and sizes the history the run starts from: the replay's while one plays, and the
// seed and the number of ticks of history given otherwise.
func (e *Engine) openReplays(seed uint64, history int) {
	if e.playFrom != nil {
		seed, history = e.playFrom.journal.Seed(), e.playFrom.journal.History()
		e.player = e.playFrom.journal.Player()
	}
	if e.recordTo != nil {
		e.recordTo.journal.Reset(seed, history)
	}

	e.random.Seed(seed)
	e.timeline.capacity = history
}

// simulate runs the ticks the elapsed time of the frame owes, and returns the error that ends the
// game.
func (e *Engine) simulate(input *driver.Input) error {
	if input.Close || e.isEnded() {
		return driver.ErrQuit
	}

	e.assets.look(input.Elapsed)
	e.tracker.Sample(input, e.scale(input))
	e.statistics = FrameStatistics{Elapsed: input.Elapsed, Dropped: e.clock.Advance(input.Elapsed)}
	if e.clock.IsDue() && e.assets.reload() {
		e.recordTo = nil
	}
	if err := e.fastForward(e.points(input)); err != nil {
		return err
	}

	for e.clock.Step() {
		e.statistics.Ticks++
		if err := e.step(e.points(input)); err != nil {
			return err
		}
	}

	return nil
}

// step runs one tick: the scenes tick on the input of the tick, and the changes they asked of the
// stack and the timeline land in the same tick, so the state it leaves holds them, and the files
// they asked to write are written after it.
//
//engine:simulation
func (e *Engine) step(screen geom.Size[int]) error {
	if e.isReplayDone() && !e.resume {
		return driver.ErrQuit
	}
	if e.isReplayDone() {
		e.playFrom = nil
	}

	e.phase.ticking = true
	defer e.endTick()

	tick, recorded := e.read(screen)
	if err := e.start(); err != nil {
		return err
	}

	e.tick()
	if err := e.settle(tick); err != nil {
		return err
	}
	e.saves.flush(e.phase.unseen)

	if err := e.follow(tick, recorded); err != nil {
		return err
	}
	if e.isEnded() {
		return driver.ErrQuit
	}

	return nil
}

// endTick lets the textures and the assets be asked again once the tick is over.
//
//engine:simulation
func (e *Engine) endTick() {
	e.phase.ticking = false
}

// fastForward runs every tick the replay of the config has left to play, unseen, where it fast
// forwards, the screen given to the ticks that read it of the driver.
//
//engine:simulation
func (e *Engine) fastForward(screen geom.Size[int]) error {
	if !e.forward {
		return nil
	}

	e.phase.unseen = true
	defer e.endUnseen()

	for e.playFrom != nil && !e.player.IsDone() {
		if err := e.step(screen); err != nil {
			return err
		}
	}

	return nil
}

// endUnseen ends the ticks run unseen.
//
//engine:simulation
func (e *Engine) endUnseen() {
	e.phase.unseen = false
}

// isReplayDone reports whether the replay of the config has played its last tick.
//
//engine:simulation
func (e *Engine) isReplayDone() bool {
	return e.playFrom != nil && e.player.IsDone()
}

// read gives the tick its screen and its input: those of the replay of the config while it plays,
// and those of the driver otherwise. It returns them as read, before a scene can change them, and
// the hash the replay recorded the tick with, zero with no replay.
//
//engine:simulation
func (e *Engine) read(screen geom.Size[int]) (journal.Tick, uint64) {
	tick, recorded := journal.Tick{Screen: screen, State: e.tracker.State()}, uint64(0)
	if e.playFrom != nil {
		tick, recorded = e.player.Next()
	}

	e.context.Screen, e.context.Input = tick.Screen, tick.State

	return tick, recorded
}

// start enters the scene of setup at the start of the first tick, so it is given the screen and the
// input of the tick, and follows the layout of the state the run starts from then. It does nothing
// after.
//
//engine:simulation
func (e *Engine) start() error {
	if e.first == nil {
		return nil
	}

	first := e.first
	e.first = nil
	if err := e.scenes.enter(first, KeepNone, &e.context); err != nil {
		return err
	}

	return e.followLayout()
}

// tick ticks the scenes on the actions of the tick, read through their bindings, and clears what
// the input pressed, released, moved and scrolled once the tick has seen it.
//
//engine:simulation
func (e *Engine) tick() {
	e.context.Actions = e.scenes.actions(e.context.Actions, e.context.Input)
	e.scenes.tick(&e.context)
	e.tracker.Clear()
}

// settle applies what the tick asked of the stack and the timeline: a restore or a step in place of
// the changes of the stack, then the captures asked for, and then keeps a live tick, given its
// input, in the history.
//
//engine:simulation
func (e *Engine) settle(tick journal.Tick) error {
	restored, stepped := e.timeline.restored, e.timeline.stepped
	if restored == nil && !stepped {
		if err := e.scenes.apply(&e.context); err != nil {
			return err
		}
	}
	if restored != nil {
		if err := e.restore(restored, true); err != nil {
			return err
		}
	}
	if stepped {
		if err := e.rewind(); err != nil {
			return err
		}
	}

	for _, capture := range e.timeline.captures {
		e.capture(capture)
	}
	if e.timeline.isLive() {
		if err := e.keep(tick, restored != nil); err != nil {
			return err
		}
	}
	e.timeline.settle()

	return nil
}

// keep keeps a live tick, given its input, in the history, capturing it where it is a checkpoint,
// and with the history checked, its hash, and the ticks since the checkpoint before run again from
// it once it is taken.
//
//engine:simulation
func (e *Engine) keep(tick journal.Tick, restored bool) error {
	hash := uint64(0)
	if e.checked {
		hash = e.hash()
	}

	checkpoint := e.timeline.keep(tick, e.context.Actions, hash, restored)
	if checkpoint == nil {
		return nil
	}

	e.capture(checkpoint)
	if !e.checked || e.timeline.cursor == 0 {
		return nil
	}

	return e.check(restored)
}

// check runs the ticks between the checkpoint before the one just taken and it again, from that
// checkpoint, and fails with ErrRerunDiverged for one that leaves another state than it left live;
// a checkpoint after a restore is left out, since no tick before it gives its state. It puts the
// state of the checkpoint just taken back after, every voice playing still, and draws the scenes
// as the live tick left them.
//
//engine:simulation
func (e *Engine) check(restored bool) error {
	at := e.timeline.cursor
	last := at
	if restored {
		last--
	}

	if err := e.rerunFrom(e.timeline.checkpointAt(at-1), last, true); err != nil {
		return err
	}
	err := e.restore(e.timeline.moments.At(at).checkpoint, false)
	e.scenes.thaw()

	return err
}

// rewind puts the game back at the tick of the cursor of the history: it restores the checkpoint at
// or before it and runs the ticks after that again, unseen, and draws the scenes there with nothing
// interpolated.
//
//engine:simulation
func (e *Engine) rewind() error {
	at := e.timeline.cursor
	if err := e.rerunFrom(e.timeline.checkpointAt(at), at, false); err != nil {
		return err
	}
	e.scenes.freeze()

	return nil
}

// rerunFrom restores the checkpoint of the moment at from and runs the ticks of the moments after
// it again, up to the one at to, unseen, on the input and from the actions they were given, keeping
// the screen, the input and the actions of the tick that asked, and filling the captures those
// ticks ask for with the state each leaves. Checked, it stops every voice playing none, and fails
// with ErrRerunDiverged for a tick that leaves another state than it left live.
//
//engine:simulation
func (e *Engine) rerunFrom(from, to int, checked bool) error {
	if err := e.restore(e.timeline.moments.At(from).checkpoint, !checked); err != nil {
		return err
	}

	screen, state, actions, unseen := e.context.Screen, e.context.Input, e.context.Actions, e.phase.unseen
	e.phase.unseen, e.timeline.rerun = true, true
	e.context.Actions = e.timeline.moments.At(from).actions
	for index := from + 1; index <= to; index++ {
		moment := e.timeline.moments.At(index)
		if err := e.rerun(moment); err != nil {
			return err
		}
		if checked && e.hash() != moment.hash {
			return errors.Wrap(ErrRerunDiverged).WithField("tick", index-e.timeline.oldest)
		}
	}
	e.context.Screen, e.context.Input, e.context.Actions, e.phase.unseen = screen, state, actions, unseen
	e.timeline.rerun = false

	return nil
}

// rerun runs the tick of the moment again on the input it was given, and applies what it asks of
// the stack and the captures it fills; a step or a restore it asks is ignored, since the tick was
// live when it first ran, and the history is left as it is.
//
//engine:simulation
func (e *Engine) rerun(moment moment) error {
	e.context.Screen, e.context.Input = moment.tick.Screen, moment.tick.State
	e.context.Actions = e.scenes.actions(e.context.Actions, e.context.Input)
	captures, cursor := len(e.timeline.captures), e.timeline.cursor
	e.scenes.tick(&e.context)
	e.timeline.cursor, e.timeline.restored, e.timeline.stepped = cursor, nil, true

	if err := e.scenes.apply(&e.context); err != nil {
		return err
	}
	for _, capture := range e.timeline.captures[captures:] {
		e.capture(capture)
	}
	e.timeline.captures = e.timeline.captures[:captures]
	e.saves.flush(true)

	return nil
}

// capture fills the capture with the stack, the values of the state and the last voice numbered.
//
//engine:simulation
func (e *Engine) capture(capture *Capture) {
	clear(capture.entries)
	capture.entries = append(capture.entries[:0], e.scenes.entries...)
	capture.voice = e.audio.lastVoice()

	e.stream = snapshot.CaptureTo(&capture.values)
	e.visitCaptured()
}

// restore puts the stack and the values of the capture back, numbers the next voice after its last,
// stopping every voice numbered since where it stops them, and returns snapshot.ErrMismatch where
// the scenes visit other values than they captured.
//
//engine:simulation
func (e *Engine) restore(capture *Capture, stop bool) error {
	e.scenes.restore(capture.entries)
	e.audio.rewind(capture.voice, stop)

	e.stream = snapshot.RestoreFrom(&capture.values)
	e.visitCaptured()

	return e.stream.Err()
}

// followLayout records the hash of the layout of the state in the record of the config and checks
// it against the layout the replay of the config started from, with either set; resumed, a replay
// of another layout plays on unchecked.
//
//engine:simulation
func (e *Engine) followLayout() error {
	if e.recordTo == nil && e.playFrom == nil {
		return nil
	}

	e.stream = snapshot.HashLayout()
	e.visit()
	layout := e.stream.Sum()
	if e.recordTo != nil {
		e.recordTo.journal.SetLayout(layout)
	}

	if e.playFrom != nil && layout != e.playFrom.journal.Layout() && !e.resume {
		return errors.Wrap(ErrOtherLayout)
	}
	if e.playFrom != nil && layout != e.playFrom.journal.Layout() {
		slog.Warn("replay", "err", errors.Wrap(ErrOtherLayout))
		e.diverged = true
	}

	return nil
}

// follow records the tick, as it was read, in the record of the config and checks the state it
// left against the hash the replay of the config recorded it with, with either set, until a tick
// resumed has diverged.
//
//engine:simulation
func (e *Engine) follow(tick journal.Tick, recorded uint64) error {
	if e.recordTo == nil && e.playFrom == nil {
		return nil
	}

	hash := e.hash()
	if e.recordTo != nil {
		e.recordTo.journal.Append(tick, hash)
	}

	if e.playFrom != nil && !e.diverged && hash != recorded {
		diverged := errors.Wrap(ErrDiverged).WithField("tick", e.player.Played()).WithField("ticks", e.playFrom.journal.Len())
		if !e.resume {
			return diverged
		}

		slog.Warn("replay", "err", diverged)
		e.diverged = true
	}

	return nil
}

// hash returns the hash of the state of the simulation.
//
//engine:simulation
func (e *Engine) hash() uint64 {
	e.stream = snapshot.Stream{}
	e.visit()

	return e.stream.Sum()
}

// visit hands the stream of the engine the state of the simulation: the random source, the actions
// and every scene on the stack that is a Snapshotter, bottom first, each given the visitor bound
// once, so a visit allocates nothing.
//
//engine:simulation
func (e *Engine) visit() {
	e.stream.Value(&e.random)
	e.stream.Value(&e.context.Actions)
	e.scenes.visit(e.visitor)
}

// visitCaptured hands the stream of the engine the state a capture holds: the random source and
// every scene on the stack that is a Snapshotter, bottom first.
//
//engine:simulation
func (e *Engine) visitCaptured() {
	e.stream.Value(&e.random)
	e.scenes.visit(e.visitor)
}

// isEnded reports whether the game has ended: its first scene entered and its stack empty since.
//
//engine:simulation
func (e *Engine) isEnded() bool {
	return e.first == nil && e.scenes.isEmpty()
}

// present fills the frame with the textures created since the last frame and what the scenes draw
// on the screen of the input between the last two ticks, and gives the watchers what they drew, the
// clips the ticks played and the statistics of the frame.
func (e *Engine) present(input *driver.Input, frame *driver.Frame) {
	e.phase.drawing = true
	e.screen.reset(e.points(input), input.Screen, e.scale(input))
	e.scenes.draw(&e.screen, e.clock.Alpha())

	e.plays = e.audio.played(e.plays)

	e.textures.flush(frame)
	e.screen.flush(&e.renderer, frame)

	e.statistics.Draws, e.statistics.Vertices = len(frame.Draws), len(frame.Vertices)
	e.watchers.watch(e.screen.drawing, e.plays, e.statistics)
	e.phase.drawing = false
}

// scale returns how many pixels of the screen of the input a point spans, one where the driver
// reports none.
func (e *Engine) scale(input *driver.Input) float64 {
	if input.Scale > 0 {
		return input.Scale
	}

	return 1
}

// points returns the size of the screen of the input in points, rounded up to cover every pixel.
func (e *Engine) points(input *driver.Input) geom.Size[int] {
	scale := e.scale(input)

	return geom.Sz(float64(input.Screen.Width)/scale, float64(input.Screen.Height)/scale).Ceil().Int()
}
