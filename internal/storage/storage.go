// Package storage keeps the saves of a game by name: as files of a directory on a desktop, and as
// keys of the local storage of the page in a browser.
package storage

import (
	"io/fs"
	"slices"

	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

// maxName is the most bytes the name of a save takes.
const maxName = 64

// Store is where the saves of a game are kept: its place is a directory on a desktop, under the
// user's configuration directory unless it is an absolute path, and the prefix of the keys of the
// local storage of the page in a browser. The zero value keeps none.
type Store struct {
	place string
}

// At returns the store of the place.
func At(place string) Store {
	return Store{place: place}
}

// Read returns the decoder of the save of the name, or an error with the name as a field: one
// matching ErrInvalidName for a name no save is kept under, fs.ErrNotExist where none is kept or
// the store keeps none, ErrNoStorage where there is nowhere to read it from, the error of reading
// it, or the error of save.NewDecoder for what is not a save.
func (s Store) Read(name string) (*save.Decoder, error) {
	if !s.isName(name) {
		return nil, errors.Wrap(ErrInvalidName).WithField("name", name)
	}
	if s.place == "" {
		return nil, errors.Wrap(fs.ErrNotExist).WithField("name", name)
	}

	decoder, err := s.read(name)
	if err != nil {
		return nil, errors.Wrap(err).WithField("name", name)
	}

	return decoder, nil
}

// Write keeps the save of the encoder under the name, in place of the one kept there, or returns an
// error with the name as a field: ErrInvalidName for a name no save is kept under, ErrNoStorage
// where the store keeps none or there is nowhere to keep it, or the error of keeping it. A file is
// written as save.Encoder.WriteFile writes one.
func (s Store) Write(name string, encoder *save.Encoder) error {
	if !s.isName(name) {
		return errors.Wrap(ErrInvalidName).WithField("name", name)
	}
	if s.place == "" {
		return errors.Wrap(ErrNoStorage).WithField("name", name)
	}

	if err := s.write(name, encoder); err != nil {
		return errors.Wrap(err).WithField("name", name)
	}

	return nil
}

// Delete deletes the save kept under the name, and nothing where none is kept or the store keeps
// none, or returns an error with the name as a field: ErrInvalidName for a name no save is kept
// under, ErrNoStorage where there is nowhere to delete it from, or the error of deleting it.
func (s Store) Delete(name string) error {
	if !s.isName(name) {
		return errors.Wrap(ErrInvalidName).WithField("name", name)
	}
	if s.place == "" {
		return nil
	}

	if err := s.delete(name); err != nil {
		return errors.Wrap(err).WithField("name", name)
	}

	return nil
}

// isName reports whether a save is kept under the name: one of one to maxName lower-case letters,
// digits, hyphens and underscores, other than a device name Windows reserves, so it is one file of
// the directory on every desktop and one key in a browser, the same name everywhere.
func (s Store) isName(name string) bool {
	if len(name) == 0 || len(name) > maxName || s.isReserved(name) {
		return false
	}

	for i := range len(name) {
		if !s.isNameByte(name[i]) {
			return false
		}
	}

	return true
}

// isNameByte reports whether the byte may stand in the name of a save.
func (s Store) isNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_'
}

// isReserved reports whether the name is a device name Windows reserves.
func (s Store) isReserved(name string) bool {
	reserved := s.reservedNames()
	if slices.Contains(reserved[:], name) {
		return true
	}

	numbered := name[:min(3, len(name))]

	if len(name) != 4 || numbered != "com" && numbered != "lpt" {
		return false
	}

	return name[3] >= '1' && name[3] <= '9'
}

// reservedNames returns the device names Windows reserves that take no number.
func (s Store) reservedNames() [4]string {
	return [4]string{"con", "prn", "aux", "nul"}
}
