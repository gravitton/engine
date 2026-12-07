package engine_test

import (
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/save"
)

func TestSaves_Write(t *testing.T) {
	t.Run("writes the save after the tick, landed once the game ends", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "game", "a.save")
		g := startWith(t, engine.Config{}, &scripted{script: script{1: writing(path, 7)}})

		g.step(1)
		g.Input.Close = true
		g.quits(1)
		assert.Equal(t, savedAt(t, path), uint64(7))
	})
	t.Run("lands the writes in the order asked", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.save")
		g := startWith(t, engine.Config{}, &scripted{script: script{1: writing(path, 1), 2: writing(path, 2), 3: writing(path, 3)}})

		g.step(3)
		g.Input.Close = true
		g.quits(1)
		assert.Equal(t, savedAt(t, path), uint64(3))
	})
	t.Run("logs a write that fails as a warning", func(t *testing.T) {
		logged := warnings(t)
		g := startWith(t, engine.Config{}, &scripted{script: script{1: writing(t.TempDir(), 1)}})

		g.step(1)
		g.Input.Close = true
		g.quits(1)
		assert.Contains(t, logged.String(), "engine: save not written")
	})
}

// writing returns the action that asks for a save of the number to be written to the file of the
// path.
func writing(path string, number uint64) func(*engine.Context) {
	return func(context *engine.Context) {
		e := save.NewEncoder(1)
		e.Uint(number)
		context.Saves.Write(path, e)
	}
}

// savedAt returns the number the save at the path holds.
func savedAt(t *testing.T, path string) uint64 {
	t.Helper()
	d, err := save.ReadFile(path)
	assert.NoError(t, err)
	number := d.Uint()
	assert.NoError(t, d.Err())

	return number
}
