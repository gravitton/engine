//go:build !js

package storage

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

// extension ends the name of the file of every save.
const extension = ".save"

// read returns the decoder of the save in the file of the name.
func (s Store) read(name string) (*save.Decoder, error) {
	path, err := s.path(name)
	if err != nil {
		return nil, err
	}

	return save.ReadFile(path)
}

// write writes the save to the file of the name.
func (s Store) write(name string, encoder *save.Encoder) error {
	path, err := s.path(name)
	if err != nil {
		return err
	}

	return encoder.WriteFile(path)
}

// delete removes the file of the name, where there is one.
func (s Store) delete(name string) error {
	path, err := s.path(name)
	if err != nil {
		return err
	}

	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errors.Wrap(err)
	}

	return nil
}

// path returns the path of the file of the save of the name in the directory of the store, and the
// error of finding the user's configuration directory for a place that is not an absolute path.
func (s Store) path(name string) (string, error) {
	directory := s.place
	if !filepath.IsAbs(directory) {
		configuration, err := os.UserConfigDir()
		if err != nil {
			return "", errors.Wrap(err)
		}
		directory = filepath.Join(configuration, directory)
	}

	return filepath.Join(directory, name+extension), nil
}
