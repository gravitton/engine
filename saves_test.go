package engine_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors/errorstest"
)

func TestSaves_Write(t *testing.T) {
	t.Run("writes the save after the tick, landed once the game ends", func(t *testing.T) {
		directory := filepath.Join(t.TempDir(), "game")
		g := startWith(t, engine.Config{Saves: directory}, &scripted{script: script{1: writing("slot", 7)}})

		g.step(1)
		g.Input.Close = true
		g.quits(1)
		assert.Equal(t, savedAt(t, filepath.Join(directory, "slot.save")), uint64(7))
	})
	t.Run("lands the writes in the order asked", func(t *testing.T) {
		directory := t.TempDir()
		g := startWith(t, engine.Config{Saves: directory}, &scripted{script: script{1: writing("slot", 1), 2: writing("slot", 2), 3: writing("slot", 3)}})

		g.step(3)
		g.Input.Close = true
		g.quits(1)
		assert.Equal(t, savedAt(t, filepath.Join(directory, "slot.save")), uint64(3))
	})
	t.Run("writes nothing a replay asks for, nor as it ends", func(t *testing.T) {
		replay := &engine.Replay{}
		saving := func() *scripted {
			return &scripted{every: writing("slot", 1)}
		}
		g := startWith(t, engine.Config{RecordTo: replay}, saving())
		g.step(3)

		directory := filepath.Join(t.TempDir(), "game")
		g = startWith(t, engine.Config{PlayFrom: replay, Saves: directory}, saving())
		g.step(3)
		g.quits(1)
		_, err := os.Stat(directory)
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("logs a write that fails as a warning", func(t *testing.T) {
		directory := t.TempDir()
		assert.NoError(t, os.Mkdir(filepath.Join(directory, "slot.save"), 0o755))
		logged := warnings(t)
		g := startWith(t, engine.Config{Saves: directory}, &scripted{script: script{1: writing("slot", 1)}})

		g.step(1)
		g.Input.Close = true
		g.quits(1)
		assert.Contains(t, logged.String(), "engine: save not written")
	})
	t.Run("logs a write of a name no save is kept under as a warning, writing nothing", func(t *testing.T) {
		logged := warnings(t)
		g, saves := startSaving(t, engine.Config{Saves: t.TempDir()}, &scripted{script: script{1: writing("../slot", 3)}})

		g.step(1)
		_, err := saves.Read("slot")
		assert.Contains(t, logged.String(), "engine: invalid save name")
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("logs a write of a config that places no saves as a warning", func(t *testing.T) {
		logged := warnings(t)
		g := startWith(t, engine.Config{}, &scripted{script: script{1: writing("slot", 1)}})

		g.step(1)
		g.Input.Close = true
		g.quits(1)
		assert.Contains(t, logged.String(), engine.ErrNoStorage.Error())
	})
	t.Run("panics with ErrNoEncoder for no encoder, leaving the save kept", func(t *testing.T) {
		g, saves := startSaving(t, engine.Config{Saves: t.TempDir()}, &scripted{script: script{
			1: writing("slot", 7),
			2: func(context *engine.Context) {
				assert.PanicsWith(t, func() {
					context.Saves.Write("slot", nil)
				}, engine.ErrNoEncoder)
			},
		}})

		g.step(2)
		d, err := saves.Read("slot")
		assert.NoError(t, err)
		assert.Equal(t, d.Uint(), uint64(7))
	})
}

func TestSaves_Delete(t *testing.T) {
	t.Run("deletes the save after the tick, in the order asked", func(t *testing.T) {
		g, saves := startSaving(t, engine.Config{Saves: t.TempDir()}, &scripted{script: script{
			1: writing("first", 1), 2: deleting("first"), 3: deleting("second"), 4: writing("second", 2),
		}})

		g.step(4)
		_, err := saves.Read("first")
		assert.ErrorIs(t, err, fs.ErrNotExist)
		d, err := saves.Read("second")
		assert.NoError(t, err)
		assert.Equal(t, d.Uint(), uint64(2))
	})
	t.Run("deletes nothing a replay asks for", func(t *testing.T) {
		replay := &engine.Replay{}
		g := startWith(t, engine.Config{RecordTo: replay}, &scripted{every: deleting("slot")})
		g.step(3)

		directory := t.TempDir()
		assert.NoError(t, encoded(5).WriteFile(filepath.Join(directory, "slot.save")))
		g = startWith(t, engine.Config{PlayFrom: replay, Saves: directory}, &scripted{every: deleting("slot")})
		g.step(3)
		g.quits(1)
		assert.Equal(t, savedAt(t, filepath.Join(directory, "slot.save")), uint64(5))
	})
	t.Run("logs one of a name no save is kept under as a warning", func(t *testing.T) {
		logged := warnings(t)
		g := startWith(t, engine.Config{Saves: t.TempDir()}, &scripted{script: script{1: deleting("../slot")}})

		g.step(1)
		g.Input.Close = true
		g.quits(1)
		assert.Contains(t, logged.String(), "engine: save not deleted")
	})
}

func TestSaves_Read(t *testing.T) {
	t.Run("fails with ErrInvalidSaveName for a name no save is kept under", func(t *testing.T) {
		_, err := savesOf(t, engine.Config{Saves: t.TempDir()}).Read("../slot")

		assert.ErrorIs(t, err, engine.ErrInvalidSaveName)
		errorstest.AssertFields(t, err, map[string]any{"name": "../slot"})
	})
	t.Run("reads back the save kept under the name", func(t *testing.T) {
		directory := t.TempDir()
		assert.NoError(t, encoded(5).WriteFile(filepath.Join(directory, "slot.save")))

		d, err := savesOf(t, engine.Config{Saves: directory}).Read("slot")
		assert.NoError(t, err)
		assert.Equal(t, d.Uint(), uint64(5))
	})
	t.Run("reads a save written by a tick once it has landed", func(t *testing.T) {
		g, saves := startSaving(t, engine.Config{Saves: t.TempDir()}, &scripted{script: script{1: writing("slot", 9)}})

		g.step(1)
		d, err := saves.Read("slot")
		assert.NoError(t, err)
		assert.Equal(t, d.Uint(), uint64(9))
	})
	t.Run("fails with fs.ErrNotExist for a name of no save", func(t *testing.T) {
		_, err := savesOf(t, engine.Config{Saves: t.TempDir()}).Read("slot")

		assert.ErrorIs(t, err, fs.ErrNotExist)
		errorstest.AssertFields(t, err, map[string]any{"name": "slot"})
	})
	t.Run("fails with fs.ErrNotExist in a config that places no saves", func(t *testing.T) {
		_, err := savesOf(t, engine.Config{}).Read("slot")

		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("fails with save.ErrNotSave for what is not a save", func(t *testing.T) {
		directory := t.TempDir()
		assert.NoError(t, os.WriteFile(filepath.Join(directory, "slot.save"), []byte("slot"), 0o644))

		_, err := savesOf(t, engine.Config{Saves: directory}).Read("slot")
		assert.ErrorIs(t, err, save.ErrNotSave)
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			_, _ = services.Saves.Read("slot")
		})
	})
}

func TestSaves_ReadVersion(t *testing.T) {
	written := func(t *testing.T, version uint32) *engine.Saves {
		directory := t.TempDir()
		e := save.NewEncoder(version)
		e.Uint(5)
		assert.NoError(t, e.WriteFile(filepath.Join(directory, "slot.save")))

		return savesOf(t, engine.Config{Saves: directory})
	}
	for _, row := range []struct {
		name    string
		version uint32
		found   engine.SaveStatus
	}{
		{"finds a save of the current version", 2, engine.SaveCurrent},
		{"finds an older save to migrate from", 1, engine.SaveOlder},
	} {
		t.Run(row.name, func(t *testing.T) {
			d, found, err := written(t, row.version).ReadVersion("slot", 2)

			assert.NoError(t, err)
			assert.Equal(t, found, row.found)
			assert.Equal(t, d.Uint(), uint64(5))
		})
	}
	t.Run("finds a newer save, and gives no decoder of it", func(t *testing.T) {
		d, found, err := written(t, 3).ReadVersion("slot", 2)

		assert.NoError(t, err)
		assert.Equal(t, found, engine.SaveNewer)
		assert.Nil(t, d)
	})
	t.Run("finds none where none is kept", func(t *testing.T) {
		d, found, err := savesOf(t, engine.Config{Saves: t.TempDir()}).ReadVersion("slot", 2)

		assert.NoError(t, err)
		assert.Equal(t, found, engine.SaveNone)
		assert.Nil(t, d)
	})
	t.Run("fails for a name no save is kept under, with the error", func(t *testing.T) {
		d, found, err := savesOf(t, engine.Config{Saves: t.TempDir()}).ReadVersion("../slot", 2)

		assert.ErrorIs(t, err, engine.ErrInvalidSaveName)
		assert.Equal(t, found, engine.SaveFailed)
		assert.Nil(t, d)
	})
	t.Run("fails for a save it could not read, with the error of reading it", func(t *testing.T) {
		directory := t.TempDir()
		assert.NoError(t, os.Mkdir(filepath.Join(directory, "slot.save"), 0o755))

		d, found, err := savesOf(t, engine.Config{Saves: directory}).ReadVersion("slot", 2)
		assert.Error(t, err)
		assert.Equal(t, found, engine.SaveFailed)
		assert.Nil(t, d)
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			_, _, _ = services.Saves.ReadVersion("slot", 1)
		})
	})
	t.Run("finds what is not a save unreadable, with the error", func(t *testing.T) {
		directory := t.TempDir()
		assert.NoError(t, os.WriteFile(filepath.Join(directory, "slot.save"), []byte("not a save"), 0o644))

		d, found, err := savesOf(t, engine.Config{Saves: directory}).ReadVersion("slot", 2)
		assert.ErrorIs(t, err, save.ErrNotSave)
		assert.Equal(t, found, engine.SaveUnreadable)
		assert.Nil(t, d)
	})
}

// writing returns the action that asks for a save of the number to be kept under the name.
func writing(name string, number uint64) func(*engine.Context) {
	return func(context *engine.Context) {
		context.Saves.Write(name, encoded(number))
	}
}

// deleting returns the action that asks for the save kept under the name to be deleted.
func deleting(name string) func(*engine.Context) {
	return func(context *engine.Context) {
		context.Saves.Delete(name)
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

// savesOf returns the saves the setup of a game of the config is given.
func savesOf(t *testing.T, config engine.Config) *engine.Saves {
	t.Helper()
	_, saves := startSaving(t, config, &scripted{})

	return saves
}

// startSaving returns the game of the config that starts with the scene, as startWith does, and
// the saves its setup is given.
func startSaving(t *testing.T, config engine.Config, scene engine.Scene) (*game, *engine.Saves) {
	t.Helper()
	var saves *engine.Saves
	e, err := engine.New(config, func(services engine.Services) (engine.Scene, error) {
		saves = services.Saves
		return scene, nil
	}, driver.Features{})
	assert.NoError(t, err)

	return &game{Driver: headless.New(), t: t, engine: e}, saves
}

// encoded returns the encoder of a save of the number.
func encoded(number uint64) *save.Encoder {
	e := save.NewEncoder(1)
	e.Uint(number)

	return e
}
