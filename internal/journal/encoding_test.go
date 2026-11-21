package journal_test

import (
	"encoding/binary"
	"math"
	"testing"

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
		for _, tick := range []journal.Tick{idle, idle, pressed, {Screen: geom.Sz(-3, 5)}} {
			j.Append(tick)
		}
		data, _ := j.AppendBinary(nil)

		var read journal.Journal
		assert.NoError(t, read.UnmarshalBinary(data))
		assert.Equal(t, &read, j)
	})
	t.Run("fails for bytes it did not append, naming the byte and leaving the journal as it was", func(t *testing.T) {
		state, _ := input.State{}.AppendBinary(nil)
		run := func(ticks uint64, encoded []byte) []byte {
			data := binary.AppendUvarint(nil, ticks)
			data = append(data, 0, 0)
			data = binary.AppendUvarint(data, uint64(len(encoded)))
			return append(data, encoded...)
		}
		cases := []struct {
			name    string
			data    []byte
			message string
		}{
			{"no bytes", nil, "at byte 0: no header"},
			{"another header", []byte("GRVX\x01\x00\x00\x00"), "at byte 0: no header"},
			{"a version cut short", []byte("GRVR\x01"), "at byte 4: cut short"},
			{"another version", binary.LittleEndian.AppendUint32([]byte("GRVR"), 2), "at byte 4: version 2, not 1"},
			{"a header cut short", header(0, 0)[:10], "at byte 8: cut short"},
			{"no count of runs", header(0, 0)[:16], "at byte 16: a number cut short or too long"},
			{"a count of runs too long", append(header(0, 0)[:16], 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01), "at byte 16: a number cut short or too long"},
			{"a run cut short", append(header(0, 1), run(1, state)[:20]...), "at byte 21: cut short"},
			{"a run of no tick", append(header(0, 1), run(0, state)...), "at byte 17: a run of 0 ticks"},
			{"runs of more ticks than a journal holds", append(append(header(0, 2), run(math.MaxInt64, state)...), run(1, state)...), "at byte 122: a run of 1 ticks"},
			{"a state it does not read", append(header(0, 1), run(1, state[:90])...), "at byte 17: input: not a state of input: 90 bytes, not 93"},
			{"bytes left over", append(append(header(0, 1), run(1, state)...), 0), "at byte 114: 1 bytes left over"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				j := journalOf(idle, pressed)
				before := *j

				err := j.UnmarshalBinary(c.data)
				assert.Error(t, err)
				assert.Equal(t, err.Error(), c.message)
				assert.Equal(t, *j, before)
			})
		}
	})
	t.Run("matches the error of the state it does not read", func(t *testing.T) {
		data := append(header(0, 1), 1, 0, 0, 0)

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
