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

func TestGame_LoadBest(t *testing.T) {
	t.Run("shows on the title the best score kept", func(t *testing.T) {
		g, opened := titledIn(t, keeping(t, bestOf(bestVersion, 1234)))
		assert.Equal(t, opened.game.best, 1234)
		assert.Contains(t, texts(g, opened.game.font), "BEST 1234")
	})
	t.Run("shows no best score with none kept", func(t *testing.T) {
		g, opened := titledIn(t, t.TempDir())

		assert.Equal(t, opened.game.best, 0)
		assert.NotContains(t, texts(g, opened.game.font), "BEST 0")
	})
	t.Run("starts from no best score where the saves hold none it reads", func(t *testing.T) {
		cutShort, _ := save.NewEncoder(bestVersion).AppendBinary(nil)
		unreadable := t.TempDir()
		assert.NoError(t, os.Mkdir(filepath.Join(unreadable, "best.save"), 0o755))
		cases := []struct {
			name      string
			directory string
		}{
			{"bytes that are not a save", keeping(t, []byte("best"))},
			{"another version", keeping(t, bestOf(bestVersion+1, 10))},
			{"no score", keeping(t, cutShort)},
			{"a file it cannot read", unreadable},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				_, opened := titledIn(t, c.directory)

				assert.Equal(t, opened.game.best, 0)
			})
		}
	})
}

func TestGame_Record(t *testing.T) {
	t.Run("keeps a score that beats the best, for the next run", func(t *testing.T) {
		directory := t.TempDir()
		_, opened := titledIn(t, directory)

		best := opened.game.record(500)
		assert.NoError(t, best.WriteFile(filepath.Join(directory, "best.save")))
		assert.Equal(t, opened.game.best, 500)
		_, again := titledIn(t, directory)
		assert.Equal(t, again.game.best, 500)
	})
	t.Run("asks for no write of a score that does not beat the best", func(t *testing.T) {
		_, opened := titledIn(t, t.TempDir())
		opened.game.record(500)

		assert.Nil(t, opened.game.record(300))
		assert.Nil(t, opened.game.record(500))
		assert.Equal(t, opened.game.best, 500)
	})
}

// titledIn returns the game keeping its best score in the directory, a frame into it, and the
// title it opened on.
func titledIn(t *testing.T, directory string) (*enginetest.Game, *title) {
	t.Helper()

	var opened *title
	run := config
	run.Saves = directory
	g := enginetest.Start(t, run, func(services engine.Services) (engine.Scene, error) {
		s, err := setup(services)
		opened = s.(*title)

		return s, err
	})
	g.Step(1)

	return g, opened
}

// keeping returns a directory of the test whose best score is a file holding the data.
func keeping(t *testing.T, data []byte) string {
	directory := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(directory, "best.save"), data, 0o644))

	return directory
}

// bestOf returns the bytes of a save of the version holding the best score.
func bestOf(version uint32, best uint64) []byte {
	e := save.NewEncoder(version)
	e.Uint(best)
	data, _ := e.AppendBinary(nil)

	return data
}
