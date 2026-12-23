package engine

import (
	"io/fs"
	"log/slog"
	"slices"

	"github.com/gravitton/engine/internal/storage"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

// Saves keeps the saves of the game by name, where Config.Saves places them: files of a directory
// on a desktop, and keys of the local storage of the page in a browser. A tick asks for a save to
// be kept through its Context, and it is written after the tick and off the loop, so a tick run
// again writes nothing more and no frame waits on the disk. The writes of a game land in the order
// they were asked and the last before the game ends; a write that fails is logged as a warning
// through slog, since what the disk answers never reaches the simulation. A save is read back
// outside the ticks, in the setup, through the Services. A Saves made elsewhere keeps nothing.
type Saves struct {
	store   storage.Store
	phase   *phase
	asked   []write
	written chan struct{}
}

// Write asks for the save of the encoder to be kept under the name after the tick, in place of the
// one kept there, and logs a name no save is kept under, of ErrInvalidSaveName, as a write that
// fails. The encoder is the engine's from then on, and nothing more is written to it.
func (s *Saves) Write(name string, encoder *save.Encoder) {
	s.asked = append(s.asked, write{name: name, encoder: encoder})
}

// Read returns the decoder of the save kept under the name, once every write asked before has
// landed, or an error with the name as a field: one matching ErrInvalidSaveName for a name no save
// is kept under, fs.ErrNotExist where none is kept or Config.Saves places none, ErrNoStorage in a
// page with no local storage, the error of reading it, or one matching save.ErrNotSave for what is
// not a save. It panics with ErrInTick asked from a tick.
func (s *Saves) Read(name string) (*save.Decoder, error) {
	if s.phase.isTicking() {
		panic(ErrInTick)
	}
	s.wait()

	return s.store.Read(name)
}

// ReadVersion returns the decoder of the save kept under the name and its status by the version the
// game writes: SaveNone where no save is kept under the name, SaveUnreadable with the error of Read
// where what is kept is not a save, SaveFailed with the error of Read where it could not be read,
// SaveNewer, with no decoder, for one newer than the current version, SaveOlder for one older to
// migrate from, and SaveCurrent for one of the current version. It panics with ErrInTick asked from
// a tick.
func (s *Saves) ReadVersion(name string, current uint32) (*save.Decoder, SaveStatus, error) {
	d, err := s.Read(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, SaveNone, nil
	case errors.Is(err, save.ErrNotSave):
		return nil, SaveUnreadable, err
	case err != nil:
		return nil, SaveFailed, err
	case d.Version() > current:
		return nil, SaveNewer, nil
	case d.Version() < current:
		return d, SaveOlder, nil
	default:
		return d, SaveCurrent, nil
	}
}

// flush writes what the ticks asked since the last flush on a goroutine of its own, once every
// write asked before has landed, or drops it where the ticks wrote it when they first ran.
func (s *Saves) flush(written bool) {
	if written {
		clear(s.asked)
		s.asked = s.asked[:0]
	}
	if len(s.asked) == 0 {
		return
	}

	writes := slices.Clone(s.asked)
	clear(s.asked)
	s.asked = s.asked[:0]
	before, landed := s.written, make(chan struct{})
	s.written = landed

	go func() {
		if before != nil {
			<-before
		}
		for _, w := range writes {
			w.land(s.store)
		}
		close(landed)
	}()
}

// wait returns once every write flushed has landed.
func (s *Saves) wait() {
	if s.written != nil {
		<-s.written
	}
}

// write is a save asked to be kept under the name.
type write struct {
	name    string
	encoder *save.Encoder
}

// land keeps the save in the store, and logs the error of a write that fails as a warning.
func (w write) land(store storage.Store) {
	if err := store.Write(w.name, w.encoder); err != nil {
		slog.Warn("engine: save not written", "name", w.name, "err", err)
	}
}
