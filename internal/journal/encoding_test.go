package journal_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/internal/journal"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestJournal_Encoder(t *testing.T) {
	t.Run("writes a save of the seed, the history, the layout and the counts of runs and files", func(t *testing.T) {
		var j journal.Journal
		j.Reset(0x0102, 30)
		j.SetLayout(0x0304)

		data, _ := j.Encoder().AppendBinary(nil)
		d, err := save.NewDecoder(data)
		assert.NoError(t, err)
		assert.Equal(t, d.Version(), uint32(1))
		assert.Equal(t, d.Uint64(), uint64(0x0102))
		assert.Equal(t, d.Uint(), uint64(30))
		assert.Equal(t, d.Uint64(), uint64(0x0304))
		assert.Equal(t, d.Uint(), uint64(0))
		assert.Equal(t, d.Uint(), uint64(0))
		assert.NoError(t, d.Err())
	})
}

func TestJournal_UnmarshalBinary(t *testing.T) {
	t.Run("reads back the journal encoded", func(t *testing.T) {
		j := &journal.Journal{}
		j.Reset(5, 600)
		j.SetLayout(7)
		j.AppendFiles([]journal.File{{Path: "level.txt", Data: []byte("#.#")}})
		for i, tick := range []journal.Tick{idle, idle, pressed, {Screen: geom.Sz(-3, 5)}} {
			j.Append(tick, uint64(i))
			j.AppendFiles([]journal.File{{Path: "a", Data: []byte{byte(i)}}})
		}
		data, _ := j.Encoder().AppendBinary(nil)

		var read journal.Journal
		assert.NoError(t, read.UnmarshalBinary(data))
		assert.Equal(t, &read, j)
	})
	t.Run("fails for a save it did not encode, leaving the journal as it was", func(t *testing.T) {
		state, _ := input.State{}.AppendBinary(nil)
		cases := []struct {
			name   string
			data   []byte
			err    error
			fields map[string]any
		}{
			{"no save", nil, save.ErrNotSave, map[string]any{"reason": "no header", "offset": 0}},
			{"another version", savedOf(2, func(*save.Encoder) {}), journal.ErrNotJournal, map[string]any{"reason": "another version", "version": uint32(2)}},
			{"a header cut short", savedOf(1, func(e *save.Encoder) {
				e.Uint64(0)
			}), save.ErrNotSave, map[string]any{"reason": "cut short", "offset": 21}},
			{"a run cut short", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 1)
				e.Uint(1)
			}), save.ErrNotSave, map[string]any{"reason": "cut short", "offset": 32}},
			{"a run of no tick", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 1)
				runOf(e, 0, state)
				e.Uint64(0)
			}), journal.ErrNotJournal, map[string]any{"reason": "a run of no tick or beyond the hashes left", "ticks": uint64(0)}},
			{"a run beyond the hashes", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 1)
				runOf(e, 2, state)
				e.Uint64(0)
			}), journal.ErrNotJournal, map[string]any{"reason": "a run of no tick or beyond the hashes left", "ticks": uint64(2)}},
			{"runs beyond the hashes", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 2)
				runOf(e, 1, state)
				runOf(e, 1, state)
				e.Uint64(0)
			}), journal.ErrNotJournal, map[string]any{"reason": "a run of no tick or beyond the hashes left", "ticks": uint64(1)}},
			{"a state it does not read", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 1)
				runOf(e, 1, state[:90])
				e.Uint64(0)
			}), journal.ErrNotJournal, map[string]any{"reason": "a state input does not read"}},
			{"a file cut short", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 1)
				runOf(e, 1, state)
				e.Uint64(0)
				e.Uint(1)
				e.Uint(0)
			}), save.ErrNotSave, map[string]any{"reason": "cut short", "offset": 505}},
			{"a file past the ticks", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 1)
				runOf(e, 1, state)
				e.Uint64(0)
				e.Uint(1)
				fileOf(e, 2)
			}), journal.ErrNotJournal, map[string]any{"reason": "a file past the ticks or before the one before it", "tick": 2}},
			{"a file before the one before it", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 1)
				runOf(e, 1, state)
				e.Uint64(0)
				e.Uint(2)
				fileOf(e, 1)
				fileOf(e, 0)
			}), journal.ErrNotJournal, map[string]any{"reason": "a file past the ticks or before the one before it", "tick": 0}},
			{"fields left over", savedOf(1, func(e *save.Encoder) {
				headerOf(e, 1)
				runOf(e, 1, state)
				e.Uint64(0)
				e.Uint(0)
				e.Bool(true)
			}), save.ErrNotSave, map[string]any{"reason": "fields left over", "offset": 504, "size": 1}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				j := journalOf(idle, pressed)
				before := *j

				err := j.UnmarshalBinary(c.data)
				assert.ErrorIs(t, err, c.err)
				errorstest.AssertFields(t, err, c.fields)
				assert.Equal(t, *j, before)
			})
		}
	})
	t.Run("matches the error of the state it does not read", func(t *testing.T) {
		state, _ := input.State{}.AppendBinary(nil)
		data := savedOf(1, func(e *save.Encoder) {
			headerOf(e, 1)
			runOf(e, 1, state[:90])
			e.Uint64(0)
		})

		var j journal.Journal
		assert.ErrorIs(t, j.UnmarshalBinary(data), input.ErrNotState)
	})
}

func FuzzJournal_UnmarshalBinary(f *testing.F) {
	whole, _ := journalOf(idle, idle, pressed).Encoder().AppendBinary(nil)
	f.Add(whole)
	f.Add(savedOf(1, func(e *save.Encoder) {
		headerOf(e, 1)
		e.Uint(1 << 60)
	}))
	f.Fuzz(func(t *testing.T, data []byte) {
		var j journal.Journal
		if err := j.UnmarshalBinary(data); err != nil {
			assert.Equal(t, j.Len(), 0)
			return
		}

		again, _ := j.Encoder().AppendBinary(nil)
		var read journal.Journal
		assert.NoError(t, read.UnmarshalBinary(again))
		assert.Equal(t, read.Len(), j.Len())
	})
}

// savedOf returns the bytes of a save of the version holding what write writes.
func savedOf(version uint32, write func(e *save.Encoder)) []byte {
	e := save.NewEncoder(version)
	write(e)
	data, _ := e.AppendBinary(nil)

	return data
}

// headerOf writes the header of a journal of seed zero, no history and a layout of zero, with the
// count of runs.
func headerOf(e *save.Encoder, runs uint64) {
	e.Uint64(0)
	e.Uint(0)
	e.Uint64(0)
	e.Uint(runs)
}

// fileOf writes a file before the tick of a file of no path and no bytes.
func fileOf(e *save.Encoder, tick uint64) {
	e.Uint(tick)
	e.Text("")
	e.Text("")
}

// runOf writes a run of the ticks on a screen of no size, of the encoded state.
func runOf(e *save.Encoder, ticks uint64, state []byte) {
	e.Uint(ticks)
	e.Int(0)
	e.Int(0)
	e.Text(string(state))
}
