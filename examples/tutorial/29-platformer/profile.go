package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

const (
	// profileVersion is the version of the save of the profile.
	profileVersion = 1
	// profileName is the name the profile is kept under.
	profileName = "profile"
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

// load reads the profile kept, leaving it as it is where none is kept, and returns an error for a
// save that holds no profile this game reads.
func (p *profile) load(saves *engine.Saves) error {
	d, status, err := saves.ReadVersion(profileName, profileVersion)
	switch status {
	case engine.SaveNone:
		return nil
	case engine.SaveUnreadable:
		return err
	case engine.SaveNewer:
		return errors.New("platformer: a profile of a newer version")
	case engine.SaveOlder:
		return errors.New("platformer: a profile of an older version").WithField("version", d.Version())
	case engine.SaveCurrent:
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
