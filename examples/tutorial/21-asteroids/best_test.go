package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/save"
)

func TestBestPath(t *testing.T) {
	t.Run("is the file given", func(t *testing.T) {
		path, err := bestPath("best.save")

		assert.NoError(t, err)
		assert.Equal(t, path, "best.save")
	})
	t.Run("is in the user's configuration directory with no file given", func(t *testing.T) {
		directory, _ := os.UserConfigDir()

		path, err := bestPath("")
		assert.NoError(t, err)
		assert.Equal(t, path, filepath.Join(directory, "gravitton", "asteroids", "best.save"))
	})
	t.Run("fails with no configuration directory", func(t *testing.T) {
		t.Setenv("HOME", "")
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("AppData", "")

		_, err := bestPath("")
		assert.Error(t, err)
	})
}

func TestGame_LoadBest(t *testing.T) {
	t.Run("shows on the title the best score kept", func(t *testing.T) {
		path := bestFile(t, bestOf(bestVersion, 1234))

		g, opened := titledAt(t, path)
		assert.Equal(t, opened.game.best, 1234)
		assert.Contains(t, texts(g, opened.game.font), "BEST 1234")
	})
	t.Run("shows no best score with none kept", func(t *testing.T) {
		g, opened := titledAt(t, filepath.Join(t.TempDir(), "best.save"))

		assert.Equal(t, opened.game.best, 0)
		assert.NotContains(t, texts(g, opened.game.font), "BEST 0")
	})
	t.Run("starts from no best score where the file holds none it reads", func(t *testing.T) {
		cutShort, _ := save.NewEncoder(bestVersion).AppendBinary(nil)
		cases := []struct {
			name string
			path string
		}{
			{"bytes that are not a save", bestFile(t, []byte("best"))},
			{"another version", bestFile(t, bestOf(bestVersion+1, 10))},
			{"no score", bestFile(t, cutShort)},
			{"a file it cannot read", t.TempDir()},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				_, opened := titledAt(t, c.path)

				assert.Equal(t, opened.game.best, 0)
			})
		}
	})
}

func TestGame_Record(t *testing.T) {
	t.Run("keeps a score that beats the best, for the next run", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "best.save")
		_, opened := titledAt(t, path)

		best := opened.game.record(500)
		assert.NoError(t, best.WriteFile(path))
		assert.Equal(t, opened.game.best, 500)
		_, again := titledAt(t, path)
		assert.Equal(t, again.game.best, 500)
	})
	t.Run("asks for no write of a score that does not beat the best", func(t *testing.T) {
		_, opened := titledAt(t, filepath.Join(t.TempDir(), "best.save"))
		opened.game.record(500)

		assert.Nil(t, opened.game.record(300))
		assert.Nil(t, opened.game.record(500))
		assert.Equal(t, opened.game.best, 500)
	})
}

// titledAt returns the game keeping its best score in the file of the path, a frame into it, and
// the title it opened on.
func titledAt(t *testing.T, path string) (*enginetest.Game, *title) {
	t.Helper()

	var opened *title
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		s, err := setupAt(path)(services)
		opened = s.(*title)

		return s, err
	})
	g.Step(1)

	return g, opened
}

// bestFile returns the path of a file of a directory of the test holding the data.
func bestFile(t *testing.T, data []byte) string {
	path := filepath.Join(t.TempDir(), "best.save")
	assert.NoError(t, os.WriteFile(path, data, 0o644))

	return path
}

// bestOf returns the bytes of a save of the version holding the best score.
func bestOf(version uint32, best uint64) []byte {
	e := save.NewEncoder(version)
	e.Uint(best)
	data, _ := e.AppendBinary(nil)

	return data
}
