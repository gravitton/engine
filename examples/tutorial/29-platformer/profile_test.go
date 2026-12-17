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

func TestProfile_Load(t *testing.T) {
	t.Run("reads the profile kept", func(t *testing.T) {
		kept := profileIn(t, keeping(t, profileOf(profileVersion, 2, -20, -4, false)))

		assert.Equal(t, kept, profile{cleared: 2, music: -20, effects: -4, sound: false})
	})
	t.Run("leaves the profile new with none kept", func(t *testing.T) {
		assert.Equal(t, profileIn(t, t.TempDir()), newProfile())
	})
	t.Run("keeps the levels and the volumes within the game's", func(t *testing.T) {
		kept := profileIn(t, keeping(t, profileOf(profileVersion, 7, 12, -90, true)))

		assert.Equal(t, kept, profile{cleared: levelCount, music: loudest, effects: quietest, sound: true})
	})
	t.Run("leaves the profile new where the save holds no profile it reads", func(t *testing.T) {
		cutShort, _ := save.NewEncoder(profileVersion).AppendBinary(nil)
		unreadable := t.TempDir()
		assert.NoError(t, os.Mkdir(filepath.Join(unreadable, "profile.save"), 0o755))
		cases := []struct {
			name      string
			directory string
		}{
			{"bytes that are not a save", keeping(t, []byte("profile"))},
			{"another version", keeping(t, profileOf(profileVersion+1, 1, -10, -10, true))},
			{"no fields", keeping(t, cutShort)},
			{"no volume of the music", keeping(t, profileOf(profileVersion, 1, math.NaN(), -10, true))},
			{"no volume of the effects", keeping(t, profileOf(profileVersion, 1, -10, math.NaN(), true))},
			{"a file it cannot read", unreadable},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Equal(t, profileIn(t, c.directory), newProfile())
			})
		}
	})
}

func TestProfile_Encoder(t *testing.T) {
	directory := t.TempDir()
	kept := profile{cleared: 1, music: -24, effects: -8, sound: false}

	assert.NoError(t, kept.encoder().WriteFile(filepath.Join(directory, "profile.save")))
	assert.Equal(t, profileIn(t, directory), kept)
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

// keeping returns a directory of the test whose profile is a file holding the data.
func keeping(t *testing.T, data []byte) string {
	directory := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(directory, "profile.save"), data, 0o644))

	return directory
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
