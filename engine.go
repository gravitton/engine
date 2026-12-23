package engine

import (
	"time"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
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

	replays replays
	stream  snapshot.Stream
	visitor func(pointer any)

	textures Textures
	audio    Audio
	assets   Assets
	saves    Saves
	shared   Shared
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
		clock: clock.AtRate(clock.TickRate, maxTicksPerFrame),
		replays: replays{
			record:  config.RecordTo,
			play:    config.PlayFrom,
			forward: config.FastForward,
			resume:  config.Resume,
		},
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
	seed, history := e.replays.open(config.Seed, int(max(config.History, 0)/(time.Second/clock.TickRate)))
	e.random.Seed(seed)
	e.timeline.open(history, config.CheckHistory)

	e.shared.open = true
	scene, err := setup(Services{
		Textures:    &e.textures,
		Audio:       &e.audio,
		Assets:      &e.assets,
		Screenshots: &e.screenshots,
		Window:      &e.window,
		Watchers:    &e.watchers,
		Saves:       &e.saves,
		Shared:      &e.shared,
		Features:    features,
	})
	e.shared.open = false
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
// state than it left when recorded, one matching ErrRerunDiverged when, with Config.CheckHistory, a
// tick of the history run again leaves another state than it left live, and snapshot.ErrMismatch
// when a restore of the Timeline meets scenes that visit other values than they captured. Any error
// ends the game, every scene on the stack exiting, top first.
func (e *Engine) Frame(input *driver.Input, frame *driver.Frame) error {
	frame.Reset()
	e.screenshots.receive(input.Screenshot)
	e.audio.hear(input.Audio)

	if err := e.simulate(input); err != nil {
		e.scenes.end(&e.context)
		e.saves.flush(e.phase.unseen || e.replays.isPlaying())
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

// IsSettled reports whether the first scene has entered and no scene on the stack is on its way to
// another, every Settler among them settled, so a test steps past a transition without counting its
// ticks.
func (e *Engine) IsSettled() bool {
	return e.first == nil && e.scenes.isSettled()
}

// Mix fills the samples with the next sound of the clips the scenes play, as the driver asks for it
// on a goroutine of its own.
func (e *Engine) Mix(samples []float32) {
	e.audio.mix(samples)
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
	if e.clock.IsDue() {
		e.assets.reload()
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
	e.assets.replay(e.replays.files())
	playing := e.replays.isPlaying()
	if e.replays.finish() {
		return driver.ErrQuit
	}
	if playing && !e.replays.isPlaying() {
		e.assets.endReplay()
	}
	made := e.assets.takeMade()
	e.replays.recordFiles(made)
	if len(made) > 0 {
		e.timeline.renew()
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
	e.saves.flush(e.phase.unseen || e.replays.isPlaying())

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
	if !e.replays.isFastForward() {
		return nil
	}

	e.phase.unseen = true
	defer e.endUnseen()

	for e.replays.isFastForward() {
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

// read gives the tick its screen and its input: those of the replay of the config while it plays,
// and those of the driver otherwise. It returns them as read, before a scene can change them, and
// the hash the replay recorded the tick with, zero with no replay.
//
//engine:simulation
func (e *Engine) read(screen geom.Size[int]) (journal.Tick, uint64) {
	tick, recorded := e.replays.next(journal.Tick{Screen: screen, State: e.tracker.State()})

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

// tick ticks the scenes, each on its own actions of the tick, read through its bindings, and clears
// what the input pressed, released, moved and scrolled once the tick has seen it.
//
//engine:simulation
func (e *Engine) tick() {
	e.scenes.read(e.context.Input)
	e.scenes.tick(&e.context)
	e.tracker.Clear()
}

// settle applies what the tick asked of the stack and the timeline: a restore or a step in place of
// the changes of the stack, then the captures asked for, and then keeps a live tick, given its
// input, in the history.
//
//engine:simulation
func (e *Engine) settle(tick journal.Tick) error {
	restored, stepped := e.timeline.asked()
	if restored == nil && !stepped {
		if err := e.scenes.apply(&e.context); err != nil {
			return err
		}
	}
	if restored != nil {
		e.scenes.holdActions()
		e.audio.rewind(restored.voice)
		if err := e.restore(restored); err != nil {
			return err
		}
		e.scenes.putActions()
	}
	if stepped {
		if err := e.rewind(); err != nil {
			return err
		}
	}

	for _, capture := range e.timeline.capturesAsked() {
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
// it once it is taken, unless a value of the assets was made since, which those ticks did not read.
//
//engine:simulation
func (e *Engine) keep(tick journal.Tick, restored bool) error {
	hash := uint64(0)
	if e.timeline.isChecked() {
		hash = e.hash()
	}

	renewed := e.timeline.takeRenewed()
	checkpoint := e.timeline.keep(tick, hash, restored || renewed)
	if checkpoint == nil {
		return nil
	}

	e.capture(checkpoint)
	if !e.timeline.isChecked() || renewed || e.timeline.at() == 0 {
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
	at := e.timeline.at()
	last := at
	if restored {
		last--
	}

	from := e.timeline.checkpointAt(at - 1)
	e.audio.renumber(e.timeline.momentAt(from).checkpoint.voice)
	if err := e.rerunFrom(from, last, true); err != nil {
		return err
	}

	taken := e.timeline.momentAt(at).checkpoint
	e.audio.renumber(taken.voice)
	err := e.restore(taken)
	e.scenes.thaw()

	return err
}

// rewind puts the game back at the tick of the cursor of the history: it restores the checkpoint at
// or before it and runs the ticks after that again, unseen, leaves each scene the actions it read
// last, as a restore the game asks does, stops every voice played after that tick, those before it
// playing still, and draws the scenes there with nothing interpolated.
//
//engine:simulation
func (e *Engine) rewind() error {
	at := e.timeline.at()
	from := e.timeline.checkpointAt(at)
	e.scenes.holdActions()
	e.audio.renumber(e.timeline.momentAt(from).checkpoint.voice)
	if err := e.rerunFrom(from, at, false); err != nil {
		return err
	}
	e.audio.rewind(e.audio.lastVoice())
	e.scenes.putActions()
	e.scenes.freeze()

	return nil
}

// rerunFrom restores the checkpoint of the moment at from and runs the ticks of the moments after
// it again, up to the one at to, unseen, on the input they were given from the actions of the
// checkpoint, keeping the screen and the input of the tick that asked, and filling the captures
// those ticks ask for with the state each leaves. The voices are the caller's to put back. Checked,
// it fails with ErrRerunDiverged for a tick that leaves another state than it left live.
//
//engine:simulation
func (e *Engine) rerunFrom(from, to int, checked bool) error {
	if err := e.restore(e.timeline.momentAt(from).checkpoint); err != nil {
		return err
	}

	screen, state, unseen := e.context.Screen, e.context.Input, e.phase.unseen
	e.phase.unseen = true
	e.timeline.beginRerun()
	for index := from + 1; index <= to; index++ {
		moment := e.timeline.momentAt(index)
		if err := e.rerun(moment); err != nil {
			return err
		}
		if checked && e.hash() != moment.hash {
			return errors.Wrap(ErrRerunDiverged).WithField("tick", e.timeline.relative(index))
		}
	}
	e.context.Screen, e.context.Input, e.phase.unseen = screen, state, unseen
	e.timeline.endRerun()

	return nil
}

// rerun runs the tick of the moment again on the input it was given, and applies what it asks of
// the stack and the captures it fills; a step or a restore it asks is ignored, since the tick was
// live when it first ran, and the history is left as it is.
//
//engine:simulation
func (e *Engine) rerun(moment moment) error {
	e.context.Screen, e.context.Input = moment.tick.Screen, moment.tick.State
	e.scenes.read(e.context.Input)
	mark := e.timeline.mark()
	e.scenes.tick(&e.context)
	e.timeline.unask(mark)

	if err := e.scenes.apply(&e.context); err != nil {
		return err
	}
	for _, capture := range e.timeline.takeCaptures(mark) {
		e.capture(capture)
	}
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

// restore puts the stack and the values of the capture back, and returns snapshot.ErrMismatch where
// the scenes visit other values than they captured. The voices and the actions the scenes read last
// are the caller's to put back.
//
//engine:simulation
func (e *Engine) restore(capture *Capture) error {
	e.scenes.restore(capture.entries)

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
	if e.replays.isOff() {
		return nil
	}

	e.stream = snapshot.HashLayout()
	e.visit()

	return e.replays.followLayout(e.stream.Sum())
}

// follow records the tick, as it was read, in the record of the config and checks the state it
// left against the hash the replay of the config recorded it with, with either set, until a tick
// resumed has diverged.
//
//engine:simulation
func (e *Engine) follow(tick journal.Tick, recorded uint64) error {
	if e.replays.isOff() {
		return nil
	}

	return e.replays.follow(tick, e.hash(), recorded)
}

// hash returns the hash of the state of the simulation.
//
//engine:simulation
func (e *Engine) hash() uint64 {
	e.stream = snapshot.Stream{}
	e.visit()

	return e.stream.Sum()
}

// visit hands the stream of the engine the state of the simulation: the random source, the state
// shared, the actions of every scene on the stack and every scene that is a Snapshotter, bottom
// first, each given the visitor bound once, so a visit allocates nothing.
//
//engine:simulation
func (e *Engine) visit() {
	e.stream.Value(&e.random)
	e.shared.visit(e.visitor)
	e.scenes.visitActions(e.visitor)
	e.scenes.visit(e.visitor)
}

// visitCaptured hands the stream of the engine the state a capture holds: the random source, the
// state shared and every scene on the stack that is a Snapshotter, bottom first.
//
//engine:simulation
func (e *Engine) visitCaptured() {
	e.stream.Value(&e.random)
	e.shared.visit(e.visitor)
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
	e.textures.bakeAt(e.scale(input))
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
