//go:build !js

package storage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/internal/storage"
	"github.com/gravitton/engine/save"
)

// testRead runs the sections of Store.Read that only files have.
func testRead(t *testing.T) {
	t.Run("fails with no configuration directory for a relative place", func(t *testing.T) {
		withoutConfiguration(t)

		_, err := storage.At("game").Read("slot")
		assert.Error(t, err)
	})
	t.Run("fails with the error of a file that is not a save", func(t *testing.T) {
		directory := t.TempDir()
		assert.NoError(t, os.WriteFile(filepath.Join(directory, "slot.save"), []byte("slot"), 0o644))

		_, err := storage.At(directory).Read("slot")
		assert.ErrorIs(t, err, save.ErrNotSave)
	})
}

// testWrite runs the sections of Store.Write that only files have.
func testWrite(t *testing.T) {
	t.Run("writes a file of the name in the directory of an absolute place", func(t *testing.T) {
		directory := t.TempDir()
		assert.NoError(t, storage.At(directory).Write("slot", encoded(3)))

		d, err := save.ReadFile(filepath.Join(directory, "slot.save"))
		assert.NoError(t, err)
		assert.Equal(t, d.Uint(), uint64(3))
	})
	t.Run("keeps a relative place in the user's configuration directory", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
		t.Setenv("AppData", filepath.Join(home, "AppData"))
		configuration, err := os.UserConfigDir()
		assert.NoError(t, err)
		assert.NoError(t, storage.At(filepath.Join("studio", "game")).Write("slot", encoded(4)))

		d, err := save.ReadFile(filepath.Join(configuration, "studio", "game", "slot.save"))
		assert.NoError(t, err)
		assert.Equal(t, d.Uint(), uint64(4))
	})
	t.Run("fails with no configuration directory for a relative place", func(t *testing.T) {
		withoutConfiguration(t)

		assert.Error(t, storage.At("game").Write("slot", encoded(1)))
	})
}

// testDelete runs the sections of Store.Delete that only files have.
func testDelete(t *testing.T) {
	t.Run("fails with the error of a file it cannot remove", func(t *testing.T) {
		directory := t.TempDir()
		assert.NoError(t, os.MkdirAll(filepath.Join(directory, "slot.save", "full"), 0o755))

		assert.Error(t, storage.At(directory).Delete("slot"))
	})
	t.Run("fails with no configuration directory for a relative place", func(t *testing.T) {
		withoutConfiguration(t)

		assert.Error(t, storage.At("game").Delete("slot"))
	})
}

// place returns a place of the test no save is kept in yet, a directory of its own.
func place(t *testing.T) string {
	return t.TempDir()
}

// withoutConfiguration leaves the user with no configuration directory while the test runs.
func withoutConfiguration(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("AppData", "")
}
