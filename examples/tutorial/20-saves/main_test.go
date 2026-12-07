package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/save"
	geom "github.com/gravitton/geometry"
)

func TestScene(t *testing.T) {
	t.Run("places a box where the button went down, each in the next color", func(t *testing.T) {
		g, s := started(t, tempSave(t))

		placed(g, 3)
		assert.Equal(t, s.boxes, []box{{center: pointAt(0), color: 0}, {center: pointAt(1), color: 1}, {center: pointAt(2), color: 2}})
		assert.Length(t, g.CommandsOfOrder(orderBox), 3)
	})
	t.Run("places no more boxes than the board holds", func(t *testing.T) {
		g, s := started(t, tempSave(t))

		placed(g, maxBoxes+1)
		assert.Length(t, s.boxes, maxBoxes)
	})
	t.Run("deletes the box under a right click, the one placed last where they overlap", func(t *testing.T) {
		g, s := started(t, tempSave(t))
		placed(g, 3)

		g.Click(input.MouseButtonRight, pointAt(1))
		assert.Equal(t, s.boxes, []box{{center: pointAt(0), color: 0}, {center: pointAt(1), color: 1}})
		g.Click(input.MouseButtonRight, pointAt(1))
		assert.Equal(t, s.boxes, []box{{center: pointAt(0), color: 0}})
	})
	t.Run("deletes nothing where a right click meets no box", func(t *testing.T) {
		g, s := started(t, tempSave(t))
		placed(g, 2)

		g.Click(input.MouseButtonRight, geom.Pt(600.0, 300.0))
		assert.Length(t, s.boxes, 2)
	})
	t.Run("loads back the boxes it saved", func(t *testing.T) {
		g, s := started(t, tempSave(t))
		placed(g, 5)
		saved := slices.Clone(s.boxes)

		g.Press(input.KeyS)
		assert.Equal(t, s.status, "Saving 5 boxes")
		landed(t, s.path)
		g.Click(input.MouseButtonRight, pointAt(4))
		g.Click(input.MouseButtonLeft, geom.Pt(600.0, 300.0))
		g.Press(input.KeyL)
		assert.Equal(t, s.boxes, saved)
		assert.Equal(t, s.status, "Loaded 5 boxes from a save of version 2")
	})
	t.Run("starts with the boxes of its save, one of the first version in the first color", func(t *testing.T) {
		_, s := started(t, filepath.Join("testdata", "v1.save"))

		assert.Length(t, s.boxes, 5)
		for _, b := range s.boxes {
			assert.Equal(t, b.color, uint64(0))
		}
		assert.Equal(t, s.boxes[0].center, geom.Pt(120.0, 80.0))
		assert.Equal(t, s.status, "Loaded 5 boxes from a save of version 1")
	})
	t.Run("says nothing is saved yet with no file", func(t *testing.T) {
		g, s := started(t, tempSave(t))
		assert.Equal(t, s.status, "Nothing saved yet")

		g.Press(input.KeyL)
		assert.Equal(t, s.status, "Nothing saved yet")
	})
	t.Run("loads nothing it cannot read, starting empty and leaving the boxes as they were", func(t *testing.T) {
		tooMany := save.NewEncoder(version)
		tooMany.Uint(maxBoxes + 1)
		unknownColor := save.NewEncoder(version)
		unknownColor.Uint(1)
		unknownColor.Float(1)
		unknownColor.Float(2)
		unknownColor.Uint(colors)
		cutShort := save.NewEncoder(version)
		cutShort.Uint(1)
		cases := []struct {
			name   string
			save   []byte
			status string
		}{
			{"a version newer than the game", encoded(save.NewEncoder(version + 1)), "Not loaded: version 3 is not one this game reads"},
			{"a version before the first", encoded(save.NewEncoder(0)), "Not loaded: version 0 is not one this game reads"},
			{"bytes that are not a save", []byte("boxes"), "Not loaded: save: not a save"},
			{"more boxes than the board holds", encoded(tooMany), "Not loaded: saves: more boxes than the board holds"},
			{"a color the game does not know", encoded(unknownColor), "Not loaded: saves: a color the game does not know"},
			{"boxes cut short", encoded(cutShort), "Not loaded: save: not a save"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				path := tempSave(t)
				assert.NoError(t, os.WriteFile(path, c.save, 0o644))
				g, s := started(t, path)
				assert.Empty(t, s.boxes)
				assert.Equal(t, s.status, c.status)
				placed(g, 1)

				g.Press(input.KeyL)
				assert.Equal(t, s.boxes, []box{{center: pointAt(0)}})
				assert.Equal(t, s.status, c.status)
			})
		}
	})
	t.Run("loads nothing from a file it cannot read", func(t *testing.T) {
		g, s := started(t, t.TempDir())

		g.Press(input.KeyL)
		assert.HasPrefix(t, s.status, "Not loaded: ")
	})
}

func TestSavePath(t *testing.T) {
	t.Run("is the file given", func(t *testing.T) {
		path, err := savePath("slot.save")

		assert.NoError(t, err)
		assert.Equal(t, path, "slot.save")
	})
	t.Run("is in the user's configuration directory with no file given", func(t *testing.T) {
		t.Setenv("HOME", "/home/player")
		t.Setenv("XDG_CONFIG_HOME", "/home/player/.config")
		t.Setenv("AppData", `C:\Users\player\AppData\Roaming`)
		directory, _ := os.UserConfigDir()

		path, err := savePath("")
		assert.NoError(t, err)
		assert.Equal(t, path, filepath.Join(directory, "gravitton", "saves", "boxes.save"))
	})
	t.Run("fails with no configuration directory", func(t *testing.T) {
		t.Setenv("HOME", "")
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("AppData", "")

		_, err := savePath("")
		assert.Error(t, err)
	})
}

// started returns the game of the board kept in the save file of the path, its first frame run,
// and the scene it started with.
func started(t *testing.T, path string) (*enginetest.Game, *scene) {
	var started *scene
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		s, err := setupAt(path)(services)
		started = s.(*scene)

		return s, err
	})
	g.Step(1)

	return g, started
}

// landed waits for the save file of the path to be written, failing the test after a second.
func landed(t *testing.T, path string) {
	t.Helper()
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		if _, err := os.Stat(path); err == nil {
			return
		}
	}

	t.Fatalf("no save written to %s: ", path)
}

// placed clicks the first count points of pointAt.
func placed(g *enginetest.Game, count int) {
	for i := range count {
		g.Click(input.MouseButtonLeft, pointAt(i))
	}
}

// pointAt returns the point of the screen the box of the index is placed at in a test.
func pointAt(i int) geom.Point[float64] {
	return geom.Pt(float64(40+i*10), float64(60+i*5))
}

// tempSave returns the path of a save file in a directory of the test, not yet written.
func tempSave(t *testing.T) string {
	return filepath.Join(t.TempDir(), "boxes.save")
}

// encoded returns the bytes of the save of the encoder.
func encoded(e *save.Encoder) []byte {
	data, _ := e.AppendBinary(nil)

	return data
}
