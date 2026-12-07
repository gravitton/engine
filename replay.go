package engine

import (
	"github.com/gravitton/engine/internal/journal"
	"github.com/gravitton/errors"
)

// Replay is a recorded run of a game: the seed it ran with and, for each of its ticks, the input
// and the screen the tick was given and the hash of the state it left. Config.RecordTo records one
// and Config.PlayFrom plays one back. The ticks are kept as runs of equal input, so a run of ticks
// that held the same keys still takes the room of one. The zero value has recorded no tick.
type Replay struct {
	journal journal.Journal
}

// Seed returns the seed the game ran with.
func (r *Replay) Seed() uint64 {
	return r.journal.Seed()
}

// MarshalBinary implements encoding.BinaryMarshaler: a header of the format and the seed, the
// runs of input, and the hash of every tick, the same on every architecture. It never fails.
func (r *Replay) MarshalBinary() ([]byte, error) {
	return r.journal.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the bytes MarshalBinary writes. It
// fails with ErrNotReplay, caused by an error with what was wrong and the offset as fields, and
// leaves the replay as it was, for other bytes: no header, another version of the format, bytes cut
// short or left over, or a run of no tick or of an input input.State does not read.
func (r *Replay) UnmarshalBinary(data []byte) error {
	if err := r.journal.UnmarshalBinary(data); err != nil {
		return errors.Wrap(ErrNotReplay).WithCause(err)
	}

	return nil
}
