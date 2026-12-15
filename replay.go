package engine

import (
	"os"

	"github.com/gravitton/engine/internal/journal"
	"github.com/gravitton/errors"
)

// Replay is a recorded run of a game: the seed and the length of the history it ran with, the hash
// of how the state it started from is laid out, its types and their fields, and, for each of its
// ticks, the input and the screen the tick was given and the hash of the state it left.
// Config.RecordTo records one and Config.PlayFrom plays one back. The ticks are kept as runs of
// equal input, so a run of ticks that held the same keys still takes the room of one. It is written
// as a save is, behind a checksum and the version of its format, and is bound to the build that
// recorded it: one of state laid out otherwise is refused before it ticks. The zero value has
// recorded no tick.
type Replay struct {
	journal journal.Journal
}

// Seed returns the seed the game ran with.
func (r *Replay) Seed() uint64 {
	return r.journal.Seed()
}

// MarshalBinary implements encoding.BinaryMarshaler: the save of the seed, the length of the
// history, the layout, the runs of input and the hash of every tick, the same on every architecture. It never
// fails.
func (r *Replay) MarshalBinary() ([]byte, error) {
	return r.journal.Encoder().AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the bytes MarshalBinary writes. It
// fails with ErrNotReplay, caused by an error with what was wrong as a field, and leaves the replay
// as it was, for other bytes: no whole save, a save of another version of the format, or a run of no
// tick, of more ticks than the hashes left or of an input input.State does not read.
func (r *Replay) UnmarshalBinary(data []byte) error {
	if err := r.journal.UnmarshalBinary(data); err != nil {
		return errors.Wrap(ErrNotReplay).WithCause(err)
	}

	return nil
}

// WriteFile writes the replay to the file of the path as save.Encoder.WriteFile writes a save:
// creating its directory, and leaving the file holding either what it held or the whole replay.
func (r *Replay) WriteFile(path string) error {
	return r.journal.Encoder().WriteFile(path)
}

// ReadFile reads the replay back from the file of the path, failing with the error of reading the
// file, matching fs.ErrNotExist for none, or as UnmarshalBinary does, the replay left as it was.
func (r *Replay) ReadFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return errors.Wrap(err)
	}

	return r.UnmarshalBinary(data)
}
