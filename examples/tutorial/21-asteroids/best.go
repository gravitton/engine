package main

import (
	"io/fs"
	"math"
	"os"
	"path/filepath"

	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

// bestVersion is the version of the save of the best score.
const bestVersion = 1

// bestPath returns the path of the file the best score is kept in: the file given, or the game's
// in the user's configuration directory.
func bestPath(file string) (string, error) {
	if file != "" {
		return file, nil
	}

	directory, err := os.UserConfigDir()
	if err != nil {
		return "", errors.Wrap(err)
	}

	return filepath.Join(directory, "gravitton", "asteroids", "best.save"), nil
}

// loadBest reads the best score kept in the file of the game, leaving it zero where none is kept,
// and returns an error for a file that holds no best score this game reads.
func (g *game) loadBest() error {
	data, err := os.ReadFile(g.bestFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return errors.Wrap(err)
	}

	d, err := save.NewDecoder(data)
	if err != nil {
		return err
	}
	if d.Version() != bestVersion {
		return errors.New("asteroids: a best score of another version").WithField("version", d.Version())
	}

	best := d.Uint()
	if err := d.Err(); err != nil {
		return err
	}
	g.best = int(min(best, math.MaxInt32))

	return nil
}

// record keeps the score as the best where it beats it, written to the file of the game, and
// returns the error of a write that failed, the best kept in memory all the same.
func (g *game) record(score int) error {
	if score <= g.best {
		return nil
	}

	g.best = score
	e := save.NewEncoder(bestVersion)
	e.Uint(uint64(score))

	return e.WriteFile(g.bestFile)
}
