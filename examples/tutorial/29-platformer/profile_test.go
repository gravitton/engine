package main

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/save"
)

func TestProfilePath(t *testing.T) {
	t.Run("is the file given", func(t *testing.T) {
		path, err := profilePath("profile.save")

		assert.NoError(t, err)
		assert.Equal(t, path, "profile.save")
	})
	t.Run("is in the user's configuration directory with no file given", func(t *testing.T) {
		directory, _ := os.UserConfigDir()

		path, err := profilePath("")
		assert.NoError(t, err)
		assert.Equal(t, path, filepath.Join(directory, "gravitton", "platformer", "profile.save"))
	})
	t.Run("fails with no configuration directory", func(t *testing.T) {
		t.Setenv("HOME", "")
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("AppData", "")

		_, err := profilePath("")
		assert.Error(t, err)
	})
}

func TestProfile_Load(t *testing.T) {
	t.Run("reads the profile kept", func(t *testing.T) {
		p := newProfile()

		assert.NoError(t, p.load(profileFile(t, profileOf(profileVersion, 2, -20, -4, false))))
		assert.Equal(t, p, profile{cleared: 2, music: -20, effects: -4, sound: false})
	})
	t.Run("leaves the profile new with none kept", func(t *testing.T) {
		p := newProfile()

		assert.NoError(t, p.load(filepath.Join(t.TempDir(), "profile.save")))
		assert.Equal(t, p, newProfile())
	})
	t.Run("keeps the levels and the volumes within the game's", func(t *testing.T) {
		p := newProfile()

		assert.NoError(t, p.load(profileFile(t, profileOf(profileVersion, 7, 12, -90, true))))
		assert.Equal(t, p, profile{cleared: levelCount, music: loudest, effects: quietest, sound: true})
	})
	t.Run("fails where the file holds no profile it reads, leaving the profile new", func(t *testing.T) {
		cutShort, _ := save.NewEncoder(profileVersion).AppendBinary(nil)
		cases := []struct {
			name string
			path string
		}{
			{"bytes that are not a save", profileFile(t, []byte("profile"))},
			{"another version", profileFile(t, profileOf(profileVersion+1, 1, -10, -10, true))},
			{"no fields", profileFile(t, cutShort)},
			{"no volume of the music", profileFile(t, profileOf(profileVersion, 1, math.NaN(), -10, true))},
			{"no volume of the effects", profileFile(t, profileOf(profileVersion, 1, -10, math.NaN(), true))},
			{"a file it cannot read", t.TempDir()},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				p := newProfile()

				assert.Error(t, p.load(c.path))
				assert.Equal(t, p, newProfile())
			})
		}
	})
}

func TestProfile_Encoder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.save")
	kept := profile{cleared: 1, music: -24, effects: -8, sound: false}

	assert.NoError(t, kept.encoder().WriteFile(path))
	var read profile
	assert.NoError(t, read.load(path))
	assert.Equal(t, read, kept)
}

func TestProfile_HasProgress(t *testing.T) {
	cases := []struct {
		cleared  int
		progress bool
	}{
		{0, false},
		{1, true},
		{levelCount - 1, true},
		{levelCount, false},
	}
	for _, c := range cases {
		t.Run(strconv.Itoa(c.cleared)+" levels cleared", func(t *testing.T) {
			assert.Equal(t, profile{cleared: c.cleared}.hasProgress(), c.progress)
		})
	}
}

// profileFile returns the path of a file of a directory of the test holding the data.
func profileFile(t *testing.T, data []byte) string {
	path := filepath.Join(t.TempDir(), "profile.save")
	assert.NoError(t, os.WriteFile(path, data, 0o644))

	return path
}

// profileOf returns the bytes of a save of the version holding the levels cleared, the volumes of
// the music and the effects and whether the sound is on.
func profileOf(version uint32, cleared uint64, music, effects float64, sound bool) []byte {
	e := save.NewEncoder(version)
	e.Uint(cleared)
	e.Float(music)
	e.Float(effects)
	e.Bool(sound)
	data, _ := e.AppendBinary(nil)

	return data
}
