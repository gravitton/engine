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
// be kept, or for one to be deleted, through its Context, and it is done after the tick and off the
// loop, so a tick run again changes nothing more and no frame waits on the disk. The changes of a
// game land in the order they were asked and the last before the game ends; one that fails is
// logged as a warning through slog, since what the disk answers never reaches the simulation. A
// save is read back outside the ticks, in the setup, through the Services. A Saves made elsewhere
// keeps nothing.
type Saves struct {
	store  storage.Store
	phase  *phase
	asked  []change
	landed chan struct{}
}

// Write asks for the save of the encoder to be kept under the name after the tick, in place of the
// one kept there, and logs a name no save is kept under, of ErrInvalidSaveName, as a write that
// fails. The encoder is the engine's from then on, and nothing more is written to it. It panics
// with ErrNoEncoder for no encoder.
func (s *Saves) Write(name string, encoder *save.Encoder) {
	if encoder == nil {
		panic(ErrNoEncoder)
	}

	s.asked = append(s.asked, change{name: name, encoder: encoder})
}

// Delete asks for the save kept under the name to be deleted after the tick, which deletes nothing
// where none is kept, and logs a name no save is kept under, of ErrInvalidSaveName, as one that
// fails.
func (s *Saves) Delete(name string) {
	s.asked = append(s.asked, change{name: name})
}

// Read returns the decoder of the save kept under the name, once every change asked before has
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

// flush makes the changes the ticks asked since the last flush on a goroutine of its own, once
// every change asked before has landed, or drops them where the ticks made them when they first
// ran.
func (s *Saves) flush(made bool) {
	if made {
		clear(s.asked)
		s.asked = s.asked[:0]
	}
	if len(s.asked) == 0 {
		return
	}

	changes := slices.Clone(s.asked)
	clear(s.asked)
	s.asked = s.asked[:0]
	before, landed := s.landed, make(chan struct{})
	s.landed = landed

	go func() {
		if before != nil {
			<-before
		}
		for _, c := range changes {
			c.land(s.store)
		}
		close(landed)
	}()
}

// wait returns once every change flushed has landed.
func (s *Saves) wait() {
	if s.landed != nil {
		<-s.landed
	}
}

// change is a save asked to be kept under the name, or deleted where it has no encoder.
type change struct {
	name    string
	encoder *save.Encoder
}

// land makes the change in the store, and logs the error of one that fails as a warning.
func (c change) land(store storage.Store) {
	if c.encoder == nil {
		if err := store.Delete(c.name); err != nil {
			slog.Warn("engine: save not deleted", "name", c.name, "err", err)
		}

		return
	}

	if err := store.Write(c.name, c.encoder); err != nil {
		slog.Warn("engine: save not written", "name", c.name, "err", err)
	}
}
