package main

import (
	"io/fs"
	"math"
	"os"
	"path/filepath"

	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

const (
	// profileVersion is the version of the save of the profile.
	profileVersion = 1
	// quietest is the least volume of the profile, in decibels.
	quietest = -40
	// loudest is the most volume of the profile, in decibels.
	loudest = 0
)

// profile is what the player keeps between runs: the levels cleared, and the settings.
type profile struct {
	// cleared is the number of levels cleared, the number of the level a game continues from.
	cleared int
	// music is the volume of the tunes, in decibels.
	music float64
	// effects is the volume of the sounds of the play, in decibels.
	effects float64
	// sound is whether the sound is on.
	sound bool
}

// newProfile returns the profile of a player who has cleared no level, the sound on, the effects a
// little turned down and the music more.
func newProfile() profile {
	return profile{music: -12, effects: -6, sound: true}
}

// profilePath returns the path of the file the profile is kept in: the file given, or the game's
// in the user's configuration directory.
func profilePath(file string) (string, error) {
	if file != "" {
		return file, nil
	}

	directory, err := os.UserConfigDir()
	if err != nil {
		return "", errors.Wrap(err)
	}

	return filepath.Join(directory, "gravitton", "platformer", "profile.save"), nil
}

// load reads the profile kept in the file of the path, leaving it as it is where none is kept, and
// returns an error for a file that holds no profile this game reads.
func (p *profile) load(path string) error {
	d, err := save.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if d.Version() != profileVersion {
		return errors.New("platformer: a profile of another version").WithField("version", d.Version())
	}

	cleared, music, effects, sound := d.Uint(), d.Float(), d.Float(), d.Bool()
	if err := d.Err(); err != nil {
		return err
	}
	if math.IsNaN(music) || math.IsNaN(effects) {
		return errors.New("platformer: a profile of no volume")
	}
	*p = profile{cleared: int(min(cleared, levelCount)), music: volumeOf(music), effects: volumeOf(effects), sound: sound}

	return nil
}

// encoder returns the save of the profile, to write to its file.
//
//engine:simulation
func (p profile) encoder() *save.Encoder {
	e := save.NewEncoder(profileVersion)
	e.Uint(uint64(p.cleared))
	e.Float(p.music)
	e.Float(p.effects)
	e.Bool(p.sound)

	return e
}

// hasProgress reports whether the player has cleared some of the levels and not all of them, so a
// game may continue.
func (p profile) hasProgress() bool {
	return p.cleared > 0 && p.cleared < levelCount
}

// volumeOf returns the volume kept, within the game's.
func volumeOf(kept float64) float64 {
	return min(max(kept, quietest), loudest)
}
