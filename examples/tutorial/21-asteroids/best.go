package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

const (
	// bestVersion is the version of the save of the best score.
	bestVersion = 1
	// bestName is the name the best score is kept under.
	bestName = "best"
)

// loadBest reads the best score kept, leaving it zero where none is kept, and returns an error for
// a save that holds no best score this game reads.
func (g *game) loadBest(saves *engine.Saves) error {
	d, status, err := saves.ReadVersion(bestName, bestVersion)
	switch status {
	case engine.SaveNone:
		return nil
	case engine.SaveFailed, engine.SaveUnreadable:
		return err
	case engine.SaveNewer:
		return errors.New("asteroids: a best score of a newer version")
	case engine.SaveOlder:
		return errors.New("asteroids: a best score of an older version").WithField("version", d.Version())
	case engine.SaveCurrent:
	}

	best := d.Uint()
	if err := d.Err(); err != nil {
		return err
	}
	g.best = int(min(best, math.MaxInt32))

	return nil
}

// record keeps the score as the best where it beats it, and returns the save of it to keep, nil
// where it does not beat the best.
func (g *game) record(score int) *save.Encoder {
	if score <= g.best {
		return nil
	}

	g.best = score
	e := save.NewEncoder(bestVersion)
	e.Uint(uint64(score))

	return e
}
