package engine_test

import (
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestReplay(t *testing.T) {
	t.Run("records the seed of the config", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{Seed: 9}, 1, nil)

		assert.Equal(t, replay.Seed(), uint64(9))
	})
	t.Run("plays every tick recorded and ends after the last", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{}, 5, nil)
		g, s := startTaped(t, engine.Config{PlayFrom: replay})

		g.step(5)
		assert.Equal(t, s.ticks, 5)
		g.quits(1)
		assert.Equal(t, s.ticks, 5)
	})
	t.Run("gives the ticks played back the input and the screen recorded, whatever the driver gives", func(t *testing.T) {
		var recorded *taped
		replay := recordTaped(t, engine.Config{}, 6, func(g *game, s *taped, frame int) {
			recorded = s
			g.Input.Screen = geom.Sz(100+frame, 50)
			g.Input.Cursor = geom.Pt(float64(frame), 2)
			g.Input.Keys = input.Set[input.Key]{}
			if frame%2 == 1 {
				g.Input.Keys = input.SetOf(input.KeySpace, input.KeyShiftLeft)
			}
		})
		g, s := startTaped(t, engine.Config{PlayFrom: replay})
		g.Input.Screen = geom.Sz(7, 7)
		g.Input.Keys = input.SetOf(input.KeyEscape)

		g.step(6)
		assert.Equal(t, s.inputs, recorded.inputs)
		assert.Equal(t, s.screens, recorded.screens)
	})
	t.Run("reads the actions of the ticks played back through the bindings", func(t *testing.T) {
		var recorded *taped
		replay := recordTaped(t, engine.Config{}, 6, func(g *game, s *taped, frame int) {
			recorded = s
			g.Input.Keys = input.Set[input.Key]{}
			if frame == 2 || frame == 4 {
				g.Input.Keys = input.SetOf(input.KeySpace)
			}
		})
		g, s := startTaped(t, engine.Config{PlayFrom: replay})

		g.step(6)
		assert.Equal(t, s.jumps, recorded.jumps)
		assert.Equal(t, s.jumps, []bool{false, false, true, false, true, false})
	})
	t.Run("runs from the seed of the replay in place of the config's", func(t *testing.T) {
		var recorded *taped
		replay := recordTaped(t, engine.Config{Seed: 3}, 8, func(_ *game, s *taped, _ int) {
			recorded = s
		})
		g, s := startTaped(t, engine.Config{Seed: 4, PlayFrom: replay})

		g.step(8)
		assert.Equal(t, s.counts, recorded.counts)
	})
	t.Run("runs with the history of the replay in place of the config's", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{Rewind: time.Second}, 1, nil)
		g, _ := startTaped(t, engine.Config{Rewind: 2 * time.Second, PlayFrom: replay})

		assert.Equal(t, g.engine.Timeline().Cap(), engine.TickRate)
	})
	t.Run("records the input as read, before a scene changes it", func(t *testing.T) {
		var recorded *taped
		replay := recordTaped(t, engine.Config{}, 3, func(g *game, s *taped, _ int) {
			recorded, s.hides = s, true
			g.Input.Keys = input.SetOf(input.KeySpace)
		})
		g, s := startTaped(t, engine.Config{PlayFrom: replay})

		g.step(3)
		assert.Equal(t, s.inputs, recorded.inputs)
		assert.True(t, s.inputs[2].Keys.Held.Contains(input.KeySpace))
	})
	t.Run("records a replay played back as it was recorded", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{Seed: 3}, 4, func(g *game, _ *taped, frame int) {
			g.Input.Keys = input.Set[input.Key]{}
			if frame == 1 {
				g.Input.Keys = input.SetOf(input.KeySpace)
			}
		})
		again := &engine.Replay{}
		g, _ := startTaped(t, engine.Config{PlayFrom: replay, RecordTo: again})

		g.step(4)
		assert.Equal(t, again, replay)
	})
	t.Run("empties the record given before it records", func(t *testing.T) {
		record := recordTaped(t, engine.Config{}, 9, nil)
		g, _ := startTaped(t, engine.Config{RecordTo: record})
		g.step(2)

		g, s := startTaped(t, engine.Config{PlayFrom: record})
		g.step(2)
		g.quits(1)
		assert.Equal(t, s.ticks, 2)
	})
	t.Run("records the tick that pops the last scene", func(t *testing.T) {
		replay := &engine.Replay{}
		g, s := startTaped(t, engine.Config{RecordTo: replay})
		s.pops = 3
		g.step(2)
		g.quits(1)

		g, s = startTaped(t, engine.Config{PlayFrom: replay})
		s.pops = 3
		g.step(2)
		g.quits(1)
		assert.Equal(t, s.ticks, 3)
	})
	t.Run("ends at once a game of a replay of no tick", func(t *testing.T) {
		g, s := startTaped(t, engine.Config{PlayFrom: &engine.Replay{}})

		g.quits(1)
		assert.Equal(t, s.ticks, 0)
	})
	t.Run("returns ErrOtherLayout for a replay that started from state laid out otherwise, before a scene ticks", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{}, 3, nil)
		var events []string
		g := startWith(t, engine.Config{PlayFrom: replay}, toldOf("other", &events))

		err := g.Step(g.engine, 1)
		assert.ErrorIs(t, err, engine.ErrOtherLayout)
		assert.Equal(t, err.Error(), "engine: replay of another layout")
		assert.Equal(t, events, []string{"other enter", "other exit"})
	})
	t.Run("plays a replay of another layout on to its last tick, logging it, and resumes the driver after", func(t *testing.T) {
		logged := warnings(t)
		replay := recordTaped(t, engine.Config{}, 3, func(g *game, _ *taped, _ int) {
			g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		})
		var events []string
		other := toldOf("other", &events)
		g := startWith(t, engine.Config{PlayFrom: replay, Resume: true}, other)

		g.step(4)
		assert.Equal(t, other.ticks, 4)
		assert.True(t, other.inputs[2].Keys.Held.Contains(input.KeyShiftLeft))
		assert.False(t, other.inputs[3].Keys.Held.Contains(input.KeyShiftLeft))
		assert.Contains(t, logged.String(), "engine: replay of another layout")
	})
	t.Run("returns ErrDiverged for a tick that leaves another state than it left when recorded", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{}, 5, nil)
		g, s := startTaped(t, engine.Config{PlayFrom: replay})
		s.drift = 3

		g.step(2)
		err := g.Step(g.engine, 1)
		assert.ErrorIs(t, err, engine.ErrDiverged)
		errorstest.AssertFields(t, err, map[string]any{"tick": 3, "ticks": 5})
	})
	t.Run("fast forwards every tick recorded in the first frame, and ends after the last", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{}, 5, nil)
		g, s := startTaped(t, engine.Config{PlayFrom: replay, FastForward: true})

		g.quits(1)
		assert.Equal(t, s.ticks, 5)
	})
	t.Run("returns ErrDiverged from the frame that fast forwards to a tick that diverges", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{}, 5, nil)
		g, s := startTaped(t, engine.Config{PlayFrom: replay, FastForward: true})
		s.drift = 3

		assert.ErrorIs(t, g.Step(g.engine, 1), engine.ErrDiverged)
		assert.Equal(t, s.ticks, 3)
	})
	t.Run("plays no sound and writes no save of a tick fast forwarded, numbering its voices", func(t *testing.T) {
		directory := t.TempDir()
		path := filepath.Join(directory, "a.save")
		var voices []audio.Voice
		replay := &engine.Replay{}
		recording := startSounding(t, engine.Config{RecordTo: replay, Saves: directory}, &voices)
		recording.step(3)
		recording.Input.Close = true
		recording.quits(1)
		assert.NoError(t, os.Remove(path))

		played := voices
		voices = nil
		g := startSounding(t, engine.Config{PlayFrom: replay, FastForward: true, Resume: true, Saves: directory}, &voices)
		g.step(1)
		assert.Equal(t, voices, append(played, played[len(played)-1]+1))
		assert.Equal(t, g.recording.Plays, []audio.Play{{Clip: 1}})
		g.Input.Close = true
		g.quits(1)
		assert.Equal(t, savedAt(t, path), uint64(4))
	})
	t.Run("resumes the input of the driver after the last tick", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{}, 5, nil)
		g, s := startTaped(t, engine.Config{PlayFrom: replay, FastForward: true, Resume: true})

		g.step(1)
		assert.Equal(t, s.ticks, 6)
		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.step(1)
		assert.Equal(t, s.ticks, 7)
		assert.True(t, s.inputs[6].Keys.Held.Contains(input.KeyShiftLeft))
	})
	t.Run("plays a replay that diverges on to its last tick, logging it once, and resumes the driver after", func(t *testing.T) {
		logged := warnings(t)
		replay := recordTaped(t, engine.Config{}, 5, func(g *game, _ *taped, _ int) {
			g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		})
		g, s := startTaped(t, engine.Config{PlayFrom: replay, Resume: true})
		s.drift = 3

		g.step(6)
		assert.Equal(t, s.ticks, 6)
		assert.True(t, s.inputs[4].Keys.Held.Contains(input.KeyShiftLeft))
		assert.False(t, s.inputs[5].Keys.Held.Contains(input.KeyShiftLeft))
		assert.Equal(t, strings.Count(logged.String(), "engine: replay diverged"), 1)
	})
	t.Run("checks the random source beside the scenes", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{}, 3, nil)
		g, s := startTaped(t, engine.Config{PlayFrom: replay})
		s.wastes = 2

		assert.ErrorIs(t, g.Step(g.engine, 1), engine.ErrDiverged)
	})
	t.Run("checks what a scene does as it enters with the tick that enters it", func(t *testing.T) {
		replay := &engine.Replay{}
		startWith(t, engine.Config{RecordTo: replay}, drawing(1)).step(2)

		startWith(t, engine.Config{PlayFrom: replay}, drawing(1)).step(2)
		g := startWith(t, engine.Config{PlayFrom: replay}, drawing(2))
		assert.ErrorIs(t, g.Step(g.engine, 1), engine.ErrDiverged)
	})
	t.Run("keeps a run of ticks of equal input as one", func(t *testing.T) {
		short, _ := recordTaped(t, engine.Config{}, 1, nil).MarshalBinary()
		long, _ := recordTaped(t, engine.Config{}, 100, nil).MarshalBinary()

		assert.Length(t, long, len(short)+99*8)
	})
	t.Run("tells a negative zero from a zero", func(t *testing.T) {
		var recorded *taped
		replay := recordTaped(t, engine.Config{}, 2, func(g *game, s *taped, frame int) {
			recorded = s
			g.Input.Cursor = geom.Pt(0.0, 0)
			if frame == 0 {
				g.Input.Cursor = geom.Pt(math.Copysign(0, -1), 0)
			}
		})
		g, s := startTaped(t, engine.Config{PlayFrom: replay})

		g.step(2)
		assert.Equal(t, math.Signbit(s.inputs[0].Mouse.Cursor.X), math.Signbit(recorded.inputs[0].Mouse.Cursor.X))
		assert.True(t, math.Signbit(s.inputs[0].Mouse.Cursor.X))
		assert.False(t, math.Signbit(s.inputs[1].Mouse.Cursor.X))
	})
	t.Run("allocates nothing recording or playing back, once grown", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{}, 300, nil)
		g, s := startTaped(t, engine.Config{RecordTo: replay})
		s.quiet = true
		assert.Allocates(t, func() {
			g.step(1)
		}, 0)
		g, s = startTaped(t, engine.Config{PlayFrom: replay})
		s.quiet = true
		assert.Allocates(t, func() {
			g.step(1)
		}, 0)
	})
}

func TestReplay_MarshalBinary(t *testing.T) {
	data, err := recordTaped(t, engine.Config{Seed: 0x0102, Rewind: time.Second}, 1, nil).MarshalBinary()
	assert.NoError(t, err)

	d, err := save.NewDecoder(data)
	assert.NoError(t, err)
	assert.Equal(t, d.Uint64(), uint64(0x0102))
	assert.Equal(t, d.Uint(), uint64(engine.TickRate))
	assert.NotEqual(t, d.Uint64(), uint64(0))
}

func TestReplay_UnmarshalBinary(t *testing.T) {
	t.Run("reads back the replay written", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{Seed: 5}, 6, func(g *game, _ *taped, frame int) {
			g.Input.Keys = input.Set[input.Key]{}
			if frame > 2 {
				g.Input.Keys = input.SetOf(input.KeySpace)
			}
		})
		data, _ := replay.MarshalBinary()

		var read engine.Replay
		assert.NoError(t, read.UnmarshalBinary(data))
		assert.Equal(t, &read, replay)
	})
	t.Run("fails with ErrNotReplay for bytes it did not write, caused by an error with what was wrong and the offset", func(t *testing.T) {
		var replay engine.Replay

		err := replay.UnmarshalBinary([]byte("GRVS"))
		assert.ErrorIs(t, err, engine.ErrNotReplay)
		assert.Equal(t, err.Error(), "engine: not a replay")
		errorstest.AssertCause(t, err, save.ErrNotSave, map[string]any{"reason": "no header", "offset": 0})
	})
	t.Run("fails with ErrNotReplay for a save of another version", func(t *testing.T) {
		data, _ := save.NewEncoder(2).AppendBinary(nil)

		var replay engine.Replay
		assert.ErrorIs(t, replay.UnmarshalBinary(data), engine.ErrNotReplay)
	})
}

func TestReplay_WriteFile(t *testing.T) {
	t.Run("writes the replay, creating its directory", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{Seed: 5}, 3, nil)
		path := filepath.Join(t.TempDir(), "runs", "flight.replay")

		assert.NoError(t, replay.WriteFile(path))
		data, _ := os.ReadFile(path)
		written, _ := replay.MarshalBinary()
		assert.Equal(t, data, written)
	})
	t.Run("fails where the file cannot be written", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file")
		assert.NoError(t, os.WriteFile(file, nil, 0o644))

		assert.Error(t, (&engine.Replay{}).WriteFile(filepath.Join(file, "flight.replay")))
	})
}

func TestReplay_ReadFile(t *testing.T) {
	t.Run("reads back the replay written", func(t *testing.T) {
		replay := recordTaped(t, engine.Config{Seed: 5}, 3, nil)
		path := filepath.Join(t.TempDir(), "flight.replay")
		assert.NoError(t, replay.WriteFile(path))

		var read engine.Replay
		assert.NoError(t, read.ReadFile(path))
		assert.Equal(t, &read, replay)
	})
	t.Run("fails with fs.ErrNotExist for no file", func(t *testing.T) {
		var replay engine.Replay

		assert.ErrorIs(t, replay.ReadFile(filepath.Join(t.TempDir(), "missing.replay")), fs.ErrNotExist)
	})
	t.Run("fails with ErrNotReplay for a file that holds no replay", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "text.replay")
		assert.NoError(t, os.WriteFile(path, []byte("text"), 0o644))

		var replay engine.Replay
		assert.ErrorIs(t, replay.ReadFile(path), engine.ErrNotReplay)
	})
}

// taped is a scene of a count, raised every tick by a number of the random source, by a jump and
// while Shift is held, the one value it snapshots, beside what it notes of every tick unless
// quiet. It raises the count once more on its tick of the number drift, draws as many numbers
// more as wastes on its first tick, and pops itself on its tick of the number pops, none for zero.
type taped struct {
	bindings input.Bindings
	count    int64
	drift    int
	wastes   int
	pops     int
	quiet    bool
	hides    bool
	ticks    int
	counts   []int64
	jumps    []bool
	inputs   []input.State
	screens  []geom.Size[int]
}

func (s *taped) Bindings() *input.Bindings {
	return &s.bindings
}

func (s *taped) Snapshot(stream *snapshot.Stream) {
	stream.Value(&s.count)
}

func (s *taped) Tick(context *engine.Context) {
	s.ticks++
	jumped := context.Actions.Pressed.Contains(jump)
	s.count += int64(context.Random.IntN(10))
	if jumped {
		s.count += 100
	}
	if context.Input.Keys.Held.Contains(input.KeyShiftLeft) {
		s.count++
	}
	if s.ticks == s.drift {
		s.count++
	}
	if s.ticks == 1 {
		for range s.wastes {
			context.Random.IntN(10)
		}
	}
	if s.ticks == s.pops {
		context.Scenes.Pop()
	}
	if !s.quiet {
		s.counts = append(s.counts, s.count)
		s.jumps = append(s.jumps, jumped)
		s.inputs = append(s.inputs, context.Input)
		s.screens = append(s.screens, context.Screen)
	}
	if s.hides {
		context.Input.Keys = input.Buttons[input.Key]{}
	}
}

func (s *taped) Draw(*engine.Screen, float64) {
}

// recordTaped returns the replay of the given number of frames of a game of a taped scene of the
// config, each given the input drive sets before it, if any.
func recordTaped(t *testing.T, config engine.Config, frames int, drive func(g *game, s *taped, frame int)) *engine.Replay {
	t.Helper()
	config.RecordTo = &engine.Replay{}
	g, s := startTaped(t, config)
	for frame := range frames {
		if drive != nil {
			drive(g, s, frame)
		}
		g.step(1)
	}

	return config.RecordTo
}

// startSounding returns the game of the config, its frames watched, whose scene plays a clip every
// tick, keeping the voice it plays in, and asks for a save of the number of the tick named a.
func startSounding(t *testing.T, config engine.Config, voices *[]audio.Voice) *game {
	t.Helper()
	recording := &engine.LastFrame{}
	var sounds *engine.Audio
	var clip audio.Clip
	ticks := uint64(0)
	scene := &scripted{every: func(context *engine.Context) {
		ticks++
		*voices = append(*voices, sounds.Play(clip, audio.Playback{}))
		writing("a", ticks)(context)
	}}
	e, err := engine.New(config, func(services engine.Services) (engine.Scene, error) {
		services.Watchers.Add(recording)
		sounds = services.Audio
		clip = sounds.Load(mono(0.5))

		return scene, nil
	}, driver.Features{})
	assert.NoError(t, err)

	return &game{Driver: headless.New(), t: t, engine: e, recording: recording}
}

// startTaped returns the game of a taped scene of the config, binding Space to jump.
func startTaped(t *testing.T, config engine.Config) (*game, *taped) {
	t.Helper()
	s := &taped{}
	s.bindings.BindKeys(jump, input.KeySpace)

	return startWith(t, config, s), s
}

// drawing returns a told scene that draws the given number of numbers from the random source as it
// enters.
func drawing(numbers int) *told {
	scene := toldOf("drawing", nil)
	scene.entering = func(context *engine.Context) {
		for range numbers {
			context.Random.IntN(10)
		}
	}

	return scene
}
