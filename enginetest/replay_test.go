package enginetest_test

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
)

func TestCheckReplay(t *testing.T) {
	t.Run("passes a game whose replay ends where its recording did", func(t *testing.T) {
		failing := &failures{TB: t}
		played := 0

		enginetest.CheckReplay(failing, engine.Config{Seed: 3}, setupRestless(nil, &played), func(g *enginetest.Game) {
			g.Press(input.KeySpace)
			g.Step(3)
		})
		assert.Empty(t, failing.messages)
		assert.Equal(t, played, 1)
	})
	t.Run("fails a game whose replay diverges", func(t *testing.T) {
		failing := &failures{TB: t}
		hashed := func(r *restless, run int) {
			r.count += int64(run)
		}

		enginetest.CheckReplay(failing, engine.Config{}, setupRestless(hashed, nil), func(g *enginetest.Game) {
			g.Step(3)
		})
		assert.Equal(t, failing.messages, []string{
			`enginetest: the game failed: err.msg="engine: replay diverged" err.fields.tick=1 err.fields.ticks=3`,
			"enginetest: the scene played back ends with another *enginetest_test.restless.count than recorded",
		})
	})
	t.Run("fails a game whose replay ends holding another value than recorded, naming it", func(t *testing.T) {
		cases := []struct {
			name   string
			change func(r *restless, run int)
			path   string
		}{
			{"a bool", func(r *restless, run int) {
				r.hold.flag = run == 1
			}, "flag"},
			{"an integer", func(r *restless, run int) {
				r.hold.integer = run
			}, "integer"},
			{"an unsigned integer", func(r *restless, run int) {
				r.hold.unsigned = uint(run)
			}, "unsigned"},
			{"a zero of another sign", func(r *restless, run int) {
				r.hold.float = math.Copysign(0, 0.5-float64(run))
			}, "float"},
			{"a complex number", func(r *restless, run int) {
				r.hold.complex = complex(1, float64(run))
			}, "complex"},
			{"a string", func(r *restless, run int) {
				r.hold.text = string(rune('a' + run))
			}, "text"},
			{"an element of an array", func(r *restless, run int) {
				r.hold.array[1] = run
			}, "array[1]"},
			{"the length of a slice", func(r *restless, run int) {
				r.hold.slice = make([]int, run)
			}, "slice"},
			{"an element of a slice", func(r *restless, run int) {
				r.hold.slice = []int{0, run}
			}, "slice[1]"},
			{"the length of a map", func(r *restless, run int) {
				r.hold.table = map[string]int{}
				for i := range run {
					r.hold.table[string(rune('a'+i))] = i
				}
			}, "table"},
			{"a key of a map", func(r *restless, run int) {
				r.hold.table = map[string]int{string(rune('a' + run)): 0}
			}, "table[a]"},
			{"a value of a map", func(r *restless, run int) {
				r.hold.table = map[string]int{"a": run}
			}, "table[a]"},
			{"a nil pointer", func(r *restless, run int) {
				if run == 0 {
					r.hold.pointer = nil
				}
			}, "pointer"},
			{"what a pointer points to", func(r *restless, run int) {
				r.hold.pointer = &run
			}, "pointer"},
			{"a nil interface", func(r *restless, run int) {
				if run == 0 {
					r.hold.dynamic = nil
				}
			}, "dynamic"},
			{"the type an interface holds", func(r *restless, run int) {
				r.hold.dynamic = int(0)
				if run == 1 {
					r.hold.dynamic = ""
				}
			}, "dynamic"},
			{"what an interface holds", func(r *restless, run int) {
				r.hold.dynamic = run
			}, "dynamic"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				failing := &failures{TB: t}

				enginetest.CheckReplay(failing, engine.Config{}, setupRestless(c.change, nil), func(g *enginetest.Game) {
					g.Step(2)
				})
				assert.Equal(t, failing.messages, []string{"enginetest: the scene played back ends with another *enginetest_test.restless.hold." + c.path + " than recorded"})
			})
		}
	})
	t.Run("leaves functions and channels out, and follows a pointer back to its value once", func(t *testing.T) {
		failing := &failures{TB: t}
		elsewhere := func(r *restless, run int) {
			r.hold.function = func() {}
			r.hold.channel = make(chan int, run)
			r.hold.self = &r.hold
		}

		enginetest.CheckReplay(failing, engine.Config{}, setupRestless(elsewhere, nil), func(g *enginetest.Game) {
			g.Step(2)
		})
		assert.Empty(t, failing.messages)
	})
}

func TestCheckReplayFile(t *testing.T) {
	t.Run("passes a replay played back as it was recorded", func(t *testing.T) {
		failing := &failures{TB: t}
		path := recordedRestless(t, nil)

		enginetest.CheckReplayFile(failing, engine.Config{}, setupRestless(nil, nil), path)
		assert.Empty(t, failing.messages)
	})
	t.Run("fails a replay whose playback diverges", func(t *testing.T) {
		failing := &failures{TB: t}
		hashed := func(r *restless, run int) {
			r.count += int64(run)
		}
		setup := setupRestless(hashed, nil)
		path := recordedRestless(t, setup)

		enginetest.CheckReplayFile(failing, engine.Config{}, setup, path)
		assert.Equal(t, failing.messages, []string{`enginetest: the game failed: err.msg="engine: replay diverged" err.fields.tick=1 err.fields.ticks=4`})
	})
	t.Run("fails a replay of state laid out otherwise", func(t *testing.T) {
		failing := &failures{TB: t}
		path := recordedRestless(t, nil)

		enginetest.CheckReplayFile(failing, engine.Config{}, setupOf(&probe{}), path)
		assert.Equal(t, failing.messages, []string{`enginetest: the game failed: err.msg="engine: replay of another layout"`})
	})
	t.Run("fails a file that cannot be read", func(t *testing.T) {
		failing := &failures{TB: t}
		path := filepath.Join(t.TempDir(), "missing.replay")

		enginetest.CheckReplayFile(failing, engine.Config{}, setupRestless(nil, nil), path)
		assert.Equal(t, failing.messages, []string{"enginetest: the replay of " + path + ` could not be read: err.msg="open ` + path + `: no such file or directory"`})
	})
	t.Run("fails a file that holds no replay", func(t *testing.T) {
		failing := &failures{TB: t}
		path := filepath.Join(t.TempDir(), "text.replay")
		assert.NoError(t, os.WriteFile(path, []byte("no replay"), 0o644))

		enginetest.CheckReplayFile(failing, engine.Config{}, setupRestless(nil, nil), path)
		assert.Equal(t, failing.messages, []string{"enginetest: the replay of " + path + ` could not be read: err.msg="engine: not a replay" err.cause.msg="save: not a save" err.cause.fields.reason="no header" err.cause.fields.offset=0`})
	})
}

// held holds a value of every kind the comparison of CheckReplay reads.
type held struct {
	flag     bool
	integer  int
	unsigned uint
	float    float64
	complex  complex128
	text     string
	array    [2]int
	slice    []int
	table    map[string]int
	pointer  *int
	dynamic  any
	function func()
	channel  chan int
	self     *held
}

// restless is a scene of a count it raises from its random source and snapshots, and of values
// it holds and does not snapshot, which its setup may set otherwise on every run.
type restless struct {
	count int64
	hold  held
}

func (r *restless) Snapshot(stream *snapshot.Stream) {
	stream.Value(&r.count)
}

func (r *restless) Tick(context *engine.Context) {
	r.count += int64(context.Random.IntN(10))
	if context.Input.Keys.Pressed.Contains(input.KeySpace) {
		r.count += 100
	}
}

func (r *restless) Draw(*engine.Screen, float64) {
}

// setupRestless returns the setup of a restless scene, changed on the run of each number, zero
// first, and counting in played the runs set up after the first, if given.
func setupRestless(change func(r *restless, run int), played *int) engine.Setup {
	run := 0

	return func(engine.Services) (engine.Scene, error) {
		r := &restless{hold: held{table: map[string]int{"a": 1}, slice: []int{1}, dynamic: 1, pointer: new(int)}}
		if change != nil {
			change(r, run)
		}
		if played != nil && run > 0 {
			*played++
		}
		run++

		return r, nil
	}
}

// recordedRestless returns the file a short run of a restless scene of the setup, the plain one
// if nil, is written to.
func recordedRestless(t *testing.T, setup engine.Setup) string {
	if setup == nil {
		setup = setupRestless(nil, nil)
	}
	replay := &engine.Replay{}
	g := enginetest.Start(t, engine.Config{Seed: 5, RecordTo: replay}, setup)
	g.Press(input.KeySpace)
	g.Step(2)

	data, err := replay.MarshalBinary()
	assert.NoError(t, err)
	path := filepath.Join(t.TempDir(), "restless.replay")
	assert.NoError(t, os.WriteFile(path, data, 0o644))

	return path
}
