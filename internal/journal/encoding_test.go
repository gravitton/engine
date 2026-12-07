package journal_test

import (
	"encoding/binary"
	"testing"

	"github.com/gravitton/engine/internal/errorstest"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/internal/journal"
	geom "github.com/gravitton/geometry"
)

func TestJournal_AppendBinary(t *testing.T) {
	t.Run("opens with the format and the seed", func(t *testing.T) {
		var j journal.Journal
		j.Reset(0x0102)

		data, err := j.AppendBinary(nil)
		assert.NoError(t, err)
		assert.Equal(t, data, header(0x0102, 0))
	})
	t.Run("appends to the bytes given", func(t *testing.T) {
		var j journal.Journal

		data, _ := j.AppendBinary([]byte{7})
		assert.Equal(t, data, append([]byte{7}, header(0, 0)...))
	})
}

func TestJournal_UnmarshalBinary(t *testing.T) {
	t.Run("reads back the journal appended", func(t *testing.T) {
		j := &journal.Journal{}
		j.Reset(5)
		for i, tick := range []journal.Tick{idle, idle, pressed, {Screen: geom.Sz(-3, 5)}} {
			j.Append(tick, uint64(i))
		}
		data, _ := j.AppendBinary(nil)

		var read journal.Journal
		assert.NoError(t, read.UnmarshalBinary(data))
		assert.Equal(t, &read, j)
	})
	t.Run("fails for bytes it did not append, with the offset as a field, leaving the journal as it was", func(t *testing.T) {
		state, _ := input.State{}.AppendBinary(nil)
		run := func(ticks uint64, encoded []byte) []byte {
			data := binary.AppendUvarint(nil, ticks)
			data = append(data, 0, 0)
			data = binary.AppendUvarint(data, uint64(len(encoded)))
			return append(data, encoded...)
		}
		hashes := func(count int) []byte {
			return make([]byte, count*8)
		}
		cases := []struct {
			name   string
			data   []byte
			err    error
			fields map[string]any
		}{
			{"no bytes", nil, journal.ErrNotJournal, map[string]any{"reason": "no header", "offset": 0}},
			{"another header", []byte("GRVX\x01\x00\x00\x00"), journal.ErrNotJournal, map[string]any{"reason": "no header", "offset": 0}},
			{"a version cut short", []byte("GRVR\x01"), journal.ErrNotJournal, map[string]any{"reason": "cut short", "offset": 4}},
			{"another version", binary.LittleEndian.AppendUint32([]byte("GRVR"), 2), journal.ErrNotJournal, map[string]any{"reason": "another version", "offset": 4, "version": uint32(2)}},
			{"a header cut short", header(0, 0)[:10], journal.ErrNotJournal, map[string]any{"reason": "cut short", "offset": 8}},
			{"no count of runs", header(0, 0)[:16], journal.ErrNotJournal, map[string]any{"reason": "a number cut short or too long", "offset": 16}},
			{"a count of runs too long", append(header(0, 0)[:16], 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01), journal.ErrNotJournal, map[string]any{"reason": "a number cut short or too long", "offset": 16}},
			{"a run cut short", append(header(0, 1), run(1, state)[:20]...), journal.ErrNotJournal, map[string]any{"reason": "cut short", "offset": 21}},
			{"a run of no tick", append(append(header(0, 1), run(0, state)...), hashes(1)...), journal.ErrNotJournal, map[string]any{"reason": "a run of no tick or beyond the hashes left", "offset": 17, "ticks": uint64(0)}},
			{"a run beyond the hashes", append(append(header(0, 1), run(2, state)...), hashes(1)...), journal.ErrNotJournal, map[string]any{"reason": "a run of no tick or beyond the hashes left", "offset": 17, "ticks": uint64(2)}},
			{"runs beyond the hashes", append(append(append(header(0, 2), run(1, state)...), run(1, state)...), hashes(1)...), journal.ErrNotJournal, map[string]any{"reason": "runs beyond the hashes left", "offset": 243, "ticks": 2}},
			{"a state it does not read", append(append(header(0, 1), run(1, state[:90])...), hashes(1)...), input.ErrNotState, map[string]any{"reason": "of another length", "offset": 17, "size": 90}},
			{"bytes left over", append(append(append(header(0, 1), run(1, state)...), hashes(1)...), 0), journal.ErrNotJournal, map[string]any{"reason": "bytes left over", "offset": 138, "size": 1}},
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
		data := append(header(0, 1), 1, 0, 0, 0)
		data = append(data, make([]byte, 8)...)

		var j journal.Journal
		assert.ErrorIs(t, j.UnmarshalBinary(data), input.ErrNotState)
	})
}

// header returns the header of a journal of the seed, with the given count of runs.
func header(seed uint64, runs uint64) []byte {
	data := binary.LittleEndian.AppendUint32([]byte("GRVR"), 1)
	data = binary.LittleEndian.AppendUint64(data, seed)

	return binary.AppendUvarint(data, runs)
}
