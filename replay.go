package engine

import (
	"fmt"

	"github.com/gravitton/engine/internal/journal"
)

// Replay is a recorded run of a game: the seed it ran with and, for each of its ticks, the input
// and the screen the tick was given. Config.Record records one and Config.Replay plays one back,
// which reproduces the run of a game whose ticks read nothing else. The ticks are kept as runs of
// equal input, so a run of ticks that held the same keys still takes the room of one. The zero
// value has recorded no tick.
type Replay struct {
	journal journal.Journal
}

// Seed returns the seed the game ran with.
func (r *Replay) Seed() uint64 {
	return r.journal.Seed()
}

// MarshalBinary implements encoding.BinaryMarshaler: a header of the format and the seed, and the
// runs of input, the same on every architecture. It never fails.
func (r *Replay) MarshalBinary() ([]byte, error) {
	return r.journal.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the bytes MarshalBinary writes. It
// fails with ErrNotReplay, naming the byte and leaving the replay as it was, for other bytes: no
// header, another version of the format, bytes cut short or left over, or a run of no tick, of
// more ticks than a replay holds, or of an input input.State does not read.
func (r *Replay) UnmarshalBinary(data []byte) error {
	if err := r.journal.UnmarshalBinary(data); err != nil {
		return fmt.Errorf("%w %w", ErrNotReplay, err)
	}

	return nil
}
