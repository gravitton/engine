package engine

import (
	"log/slog"
	"os"

	"github.com/gravitton/engine/internal/journal"
	"github.com/gravitton/errors"
)

// Replay is a recorded run of a game: the seed and the length of the history it ran with, the hash
// of how the state it started from is laid out, its types and their fields, and, for each of its
// ticks, the input and the screen the tick was given, the hash of the state it left and the files
// the values of Assets.Load were made of before it. Config.RecordTo records one and Config.PlayFrom
// plays one back. The ticks are kept as runs of equal input, each holding its input encoded, so a
// run of ticks that held the same keys still takes the room of the encoding of one. It is written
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
// history, the layout, the runs of input, the hash of every tick and the files values were made of,
// the same on every architecture. It never fails.
func (r *Replay) MarshalBinary() ([]byte, error) {
	return r.journal.Encoder().AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the bytes MarshalBinary writes. It
// fails with ErrNotReplay, caused by an error with what was wrong as a field, and leaves the replay
// as it was, for other bytes: no whole save, a save of another version of the format, a run of no
// tick, of more ticks than the hashes left or of an input input.State does not read, or a file past
// the ticks or before the one before it.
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

// replays is what a run records and plays back: the replay of Config.RecordTo it records, the
// replay of Config.PlayFrom it plays back with the player reading it, whether it fast forwards the
// replay and resumes the game after it, and whether a replay resumed has diverged, after which it
// plays on unchecked.
type replays struct {
	record   *Replay
	play     *Replay
	player   journal.Player
	forward  bool
	resume   bool
	diverged bool
}

// open readies the replay to play and the record to record, and returns the seed and the number of
// ticks of history the run starts from: the replay's while one plays, and those given otherwise.
func (r *replays) open(seed uint64, history int) (uint64, int) {
	if r.play != nil {
		seed, history = r.play.journal.Seed(), r.play.journal.History()
		r.player = r.play.journal.Player()
	}
	if r.record != nil {
		r.record.journal.Reset(seed, history)
	}

	return seed, history
}

// isOff reports whether the run neither records nor plays back.
//
//engine:simulation
func (r *replays) isOff() bool {
	return r.record == nil && r.play == nil
}

// isPlaying reports whether a replay plays.
//
//engine:simulation
func (r *replays) isPlaying() bool {
	return r.play != nil
}

// isFastForward reports whether a replay fast forwarded has ticks left to play.
//
//engine:simulation
func (r *replays) isFastForward() bool {
	return r.forward && r.play != nil && !r.player.IsDone()
}

// finish ends the replay once it has played its last tick and reports whether the game ends with
// it: it plays on live where it resumes.
//
//engine:simulation
func (r *replays) finish() bool {
	if r.play == nil || !r.player.IsDone() {
		return false
	}
	if r.resume {
		r.play = nil

		return false
	}

	return true
}

// next returns the tick of the replay to play, with the hash it was recorded with, or the live tick
// with no hash while none plays.
//
//engine:simulation
func (r *replays) next(live journal.Tick) (journal.Tick, uint64) {
	if r.play != nil {
		return r.player.Next()
	}

	return live, 0
}

// recordFiles records the files values were made of before the next tick.
//
//engine:simulation
func (r *replays) recordFiles(files []journal.File) {
	if r.record != nil {
		r.record.journal.AppendFiles(files)
	}
}

// files returns the files the replay recorded values were made of before its next tick, none while
// none plays.
//
//engine:simulation
func (r *replays) files() []journal.File {
	if r.play == nil {
		return nil
	}

	return r.player.Files()
}

// followLayout records the hash of the layout of the state the run starts from and checks it
// against the layout the replay started from, failing with ErrOtherLayout where they differ; a
// replay resumed plays on unchecked.
//
//engine:simulation
func (r *replays) followLayout(layout uint64) error {
	if r.record != nil {
		r.record.journal.SetLayout(layout)
	}
	if r.play == nil || layout == r.play.journal.Layout() {
		return nil
	}

	if !r.resume {
		return errors.Wrap(ErrOtherLayout)
	}
	slog.Warn("engine: replay", "err", errors.Wrap(ErrOtherLayout))
	r.diverged = true

	return nil
}

// follow records the tick, as it was read, with the hash of the state it left, and checks the hash
// against the one the replay recorded the tick with, failing with an error matching ErrDiverged
// where they differ, until a replay resumed has diverged.
//
//engine:simulation
func (r *replays) follow(tick journal.Tick, hash, recorded uint64) error {
	if r.record != nil {
		r.record.journal.Append(tick, hash)
	}
	if r.play == nil || r.diverged || hash == recorded {
		return nil
	}

	diverged := errors.Wrap(ErrDiverged).WithField("tick", r.player.Played()).WithField("ticks", r.play.journal.Len())
	if !r.resume {
		return diverged
	}
	slog.Warn("engine: replay", "err", diverged)
	r.diverged = true

	return nil
}
