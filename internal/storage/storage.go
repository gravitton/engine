// Package storage keeps the saves of a game by name: as files of a directory on a desktop, and as
// keys of the local storage of the page in a browser.
package storage

import (
	"io/fs"

	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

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
// matching fs.ErrNotExist where none is kept or the store keeps none, ErrNoStorage where there is
// nowhere to read it from, the error of reading it, or the error of save.NewDecoder for what is
// not a save.
func (s Store) Read(name string) (*save.Decoder, error) {
	if s.place == "" {
		return nil, errors.Wrap(fs.ErrNotExist).WithField("name", name)
	}

	decoder, err := s.read(name)
	if err != nil {
		return nil, errors.Wrap(err).WithField("name", name)
	}

	return decoder, nil
}

// Write keeps the save of the encoder under the name, in place of the one kept there, or returns
// an error with the name as a field: ErrNoStorage where the store keeps none or there is nowhere to
// keep it, or the error of keeping it. A file is written as save.Encoder.WriteFile writes one.
func (s Store) Write(name string, encoder *save.Encoder) error {
	if s.place == "" {
		return errors.Wrap(ErrNoStorage).WithField("name", name)
	}

	if err := s.write(name, encoder); err != nil {
		return errors.Wrap(err).WithField("name", name)
	}

	return nil
}
